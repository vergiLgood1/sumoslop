package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/config"
	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/user"
)

// RegisterInput carries the values accepted at sign-up.
type RegisterInput struct {
	Email    string
	Name     string
	Password string
}

// Session is an authenticated session with its raw token, ready to be set as a cookie.
type Session struct {
	RawToken  string
	User      user.User
	ExpiresAt time.Time
}

// Service implements registration, login, session lookup and password changes.
type Service struct {
	pool    *store.Pool
	cfg     config.Config
	auditor *audit.Service
}

// NewService wires the service to its storage and configuration.
func NewService(pool *store.Pool, cfg config.Config) *Service {
	return &Service{pool: pool, cfg: cfg}
}

// WithAudit attaches an audit log. It returns the receiver for chaining.
func (s *Service) WithAudit(a *audit.Service) *Service {
	s.auditor = a
	return s
}

const minPasswordLen = 8

func validateRegister(in RegisterInput) error {
	fields := map[string]string{}
	if _, err := mail.ParseAddress(in.Email); err != nil {
		fields["email"] = "format email tidak valid"
	}
	if strings.TrimSpace(in.Name) == "" {
		fields["name"] = "nama wajib diisi"
	}
	if utf8.RuneCountInString(in.Password) < minPasswordLen {
		fields["password"] = "password minimal 8 karakter"
	}
	if len(fields) > 0 {
		return httpx.Validation(fields)
	}
	return nil
}

// Register creates the account, its wallet, and an initial session.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*Session, error) {
	if err := validateRegister(in); err != nil {
		return nil, err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	var created user.User
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error {
		u, err := store.CreateUser(ctx, tx, store.CreateUserInput{
			Email: in.Email, Name: strings.TrimSpace(in.Name), PasswordHash: hash,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("email sudah terdaftar")
			}
			return err
		}
		if err := store.CreateWalletForUser(ctx, tx, u.ID); err != nil {
			return err
		}
		created = u
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.issue(ctx, s.pool, created, "", "")
}

// Login verifies credentials and returns a fresh session. The error is identical for an
// unknown email, a wrong password, and a suspended account.
func (s *Service) Login(ctx context.Context, email, password string) (*Session, error) {
	u, err := store.GetUserByEmail(ctx, s.pool, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			DummyVerify(password)
			s.auditor.Log(ctx, audit.Entry{Action: "auth.login_failed", Target: strings.ToLower(email)})
			return nil, httpx.Unauthorized()
		}
		return nil, err
	}
	if u.Status == user.StatusSuspended {
		DummyVerify(password)
		return nil, httpx.Unauthorized()
	}

	stored, err := store.PasswordHash(ctx, s.pool, u.ID)
	if err != nil {
		return nil, err
	}
	ok, err := VerifyPassword(stored, password)
	if err != nil || !ok {
		s.auditor.Log(ctx, audit.Entry{Action: "auth.login_failed", Target: u.Email})
		return nil, httpx.Unauthorized()
	}

	return s.issue(ctx, s.pool, u, "", "")
}

// Logout removes the session matching the raw token.
func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return store.DeleteSessionByHash(ctx, s.pool, HashToken(rawToken))
}

// SessionByToken resolves a raw cookie token to its user.
func (s *Service) SessionByToken(ctx context.Context, rawToken string) (*Session, error) {
	if rawToken == "" {
		return nil, httpx.Unauthorized()
	}
	row, err := store.GetSessionByHash(ctx, s.pool, HashToken(rawToken))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, httpx.Unauthorized()
		}
		return nil, err
	}
	if row.User.Status == user.StatusSuspended {
		// Defence in depth: a suspended account must not keep usable session rows, even if
		// the suspension happened outside the admin endpoint.
		_ = store.DeleteSessionsForUser(ctx, s.pool, row.User.ID)
		return nil, httpx.Unauthorized()
	}
	return &Session{RawToken: rawToken, User: row.User, ExpiresAt: row.ExpiresAt}, nil
}

// ChangePassword verifies the old password, stores a new hash, and drops other sessions.
func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, oldPass, newPass, currentToken string) error {
	if utf8.RuneCountInString(newPass) < minPasswordLen {
		return httpx.Validation(map[string]string{"new_password": "password minimal 8 karakter"})
	}
	stored, err := store.PasswordHash(ctx, s.pool, userID)
	if err != nil {
		return err
	}
	ok, err := VerifyPassword(stored, oldPass)
	if err != nil || !ok {
		return httpx.Validation(map[string]string{"old_password": "password lama salah"})
	}
	hash, err := HashPassword(newPass)
	if err != nil {
		return err
	}
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error {
		if err := store.UpdatePassword(ctx, tx, userID, hash); err != nil {
			return err
		}
		if currentToken == "" {
			return store.DeleteSessionsForUser(ctx, tx, userID)
		}
		return store.DeleteOtherSessions(ctx, tx, userID, HashToken(currentToken))
	})
	if err == nil {
		s.auditor.Log(ctx, audit.Entry{ActorID: &userID, Action: "auth.password_changed"})
	}
	return err
}

func (s *Service) issue(ctx context.Context, db store.DBTX, u user.User, ip, ua string) (*Session, error) {
	raw, hash, err := NewToken()
	if err != nil {
		return nil, err
	}
	expires := time.Now().Add(s.cfg.SessionTTL)
	if err := store.CreateSession(ctx, db, u.ID, hash, expires, ip, ua); err != nil {
		return nil, err
	}
	return &Session{RawToken: raw, User: u, ExpiresAt: expires}, nil
}

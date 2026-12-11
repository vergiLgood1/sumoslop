package user

import (
	"context"
	"net/url"

	"github.com/google/uuid"

	"sumoslop/api/internal/httpx"
)

// UpdateInput carries mutable profile fields. Nil members are left unchanged.
type UpdateInput struct {
	Name     *string
	ImageURL *string
}

// Repository is the persistence surface the service needs. Declaring it here keeps the
// domain package independent of the SQL package that implements it.
type Repository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, name string, imageURL *string) (User, error)
	List(ctx context.Context, p ListParams) ([]User, int, error)
	ApplyAdminUpdate(ctx context.Context, in AdminUpdate) (User, error)
}

// Service reads and updates accounts.
type Service struct {
	repo Repository
}

// NewService builds the user service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Get returns one account.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (User, error) {
	return s.repo.GetUserByID(ctx, id)
}

// UpdateProfile changes name and avatar URL for the given account.
func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, in UpdateInput) (User, error) {
	current, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return User{}, err
	}

	name := current.Name
	if in.Name != nil {
		if *in.Name == "" {
			return User{}, httpx.Validation(map[string]string{"name": "nama tidak boleh kosong"})
		}
		name = *in.Name
	}

	imageURL := current.ImageURL
	if in.ImageURL != nil {
		u, err := url.Parse(*in.ImageURL)
		if *in.ImageURL != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https")) {
			return User{}, httpx.Validation(map[string]string{"image_url": "harus URL http atau https"})
		}
		imageURL = in.ImageURL
	}

	return s.repo.UpdateProfile(ctx, id, name, imageURL)
}

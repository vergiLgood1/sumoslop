package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// LedgerEntry is one stored ledger row.
type LedgerEntry struct {
	ID        int64
	Amount    int64
	Kind      string
	RefType   *string
	RefID     *string
	CreatedAt time.Time
}

// ListLedgerParams slices the ledger for one user.
type ListLedgerParams struct {
	UserID uuid.UUID
	Page   int
	Limit  int
	Kind   string
}

// ListLedger returns the newest entries first with the total matching count.
func ListLedger(ctx context.Context, db DBTX, p ListLedgerParams) ([]LedgerEntry, int, error) {
	args := []any{p.UserID}
	where := []string{"user_id = $1"}
	if p.Kind != "" {
		args = append(args, p.Kind)
		where = append(where, "kind = $"+strconv.Itoa(len(args)))
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM ledger_entries WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, p.Limit, (p.Page-1)*p.Limit)
	rows, err := db.Query(ctx, `SELECT id, amount, kind, ref_type, ref_id::text, created_at
		FROM ledger_entries WHERE `+clause+` ORDER BY created_at DESC, id DESC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]LedgerEntry, 0, p.Limit)
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.Amount, &e.Kind, &e.RefType, &e.RefID, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

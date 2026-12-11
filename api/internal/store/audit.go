package store

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// AuditEntry is one security-relevant action.
type AuditEntry struct {
	ActorID *uuid.UUID
	Action  string
	Target  string
	Meta    map[string]any
	IP      string
}

// InsertAudit appends an audit row. A nil meta is stored as null.
func InsertAudit(ctx context.Context, db DBTX, e AuditEntry) error {
	var meta []byte
	if e.Meta != nil {
		raw, err := json.Marshal(e.Meta)
		if err != nil {
			return err
		}
		meta = raw
	}
	_, err := db.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target, meta, ip)
		VALUES ($1, $2, $3, $4, NULLIF($5,'')::inet)`,
		e.ActorID, e.Action, nullIfEmpty(e.Target), meta, e.IP)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

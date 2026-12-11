package audit

import "github.com/google/uuid"

// Entry is one security-relevant action.
type Entry struct {
	ActorID *uuid.UUID
	Action  string
	Target  string
	Meta    map[string]any
	IP      string
}

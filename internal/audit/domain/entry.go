package domain

import "time"

// Entry represents an immutable security or operational audit event.
type Entry struct {
	ID          string
	ActorUserID *string
	Action      string
	EntityType  string
	EntityID    string
	Metadata    map[string]any
	IPAddress   string
	CreatedAt   time.Time
}

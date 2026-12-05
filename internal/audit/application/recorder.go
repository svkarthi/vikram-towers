package application

import (
	"context"

	"github.com/vikram-towers/hotel-management/internal/audit/domain"
)

// Repository persists append-only audit log entries.
type Repository interface {
	Insert(ctx context.Context, entry domain.Entry) error
}

// Recorder records security and operational audit events.
type Recorder struct {
	repo Repository
}

// NewRecorder constructs an audit Recorder with an explicit repository port.
func NewRecorder(repo Repository) *Recorder {
	return &Recorder{repo: repo}
}

// Record persists an audit event.
func (r *Recorder) Record(ctx context.Context, entry domain.Entry) error {
	if entry.Metadata == nil {
		entry.Metadata = map[string]any{}
	}
	return r.repo.Insert(ctx, entry)
}

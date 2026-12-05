package audit

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/audit/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/audit/application"
)

// Module wires the audit feature components.
type Module struct {
	Recorder *application.Recorder
}

// NewModule constructs the audit module with explicit dependencies.
func NewModule(pool *pgxpool.Pool) *Module {
	repo := postgres.NewRepository(pool)
	return &Module{
		Recorder: application.NewRecorder(repo),
	}
}

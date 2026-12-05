package reservation

import (
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	auditapp "github.com/vikram-towers/hotel-management/internal/audit/application"
	auditdomain "github.com/vikram-towers/hotel-management/internal/audit/domain"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	reshttp "github.com/vikram-towers/hotel-management/internal/reservation/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/reservation/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/reservation/application"
)

type auditAdapter struct {
	recorder *auditapp.Recorder
}

func (a auditAdapter) RecordReservationEvent(ctx context.Context, event application.AuditEvent) error {
	if a.recorder == nil {
		return nil
	}
	return a.recorder.Record(ctx, auditdomain.Entry{
		ActorUserID: event.ActorUserID,
		Action:      event.Action,
		EntityType:  event.EntityType,
		EntityID:    event.EntityID,
		Metadata:    event.Metadata,
		IPAddress:   event.IPAddress,
	})
}

// Module wires reservation use cases, persistence, and HTTP routes.
type Module struct {
	Service *application.Service
	Handler *reshttp.Handler
}

// NewModule constructs the reservation module with explicit dependencies.
func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier, auditRecorder *auditapp.Recorder) *Module {
	repo := postgres.NewRepository(pool)
	svc := application.NewService(repo, auditAdapter{recorder: auditRecorder})
	handler := reshttp.NewHandler(svc, verifier)
	return &Module{Service: svc, Handler: handler}
}

// RegisterRoutes mounts availability and reservation endpoints on /api/v1.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

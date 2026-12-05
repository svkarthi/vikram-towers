package billing

import (
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	auditapp "github.com/vikram-towers/hotel-management/internal/audit/application"
	auditdomain "github.com/vikram-towers/hotel-management/internal/audit/domain"
	billinghttp "github.com/vikram-towers/hotel-management/internal/billing/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/billing/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/billing/application"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
)

type auditAdapter struct {
	recorder *auditapp.Recorder
}

func (a auditAdapter) RecordBillingEvent(ctx context.Context, event application.AuditEvent) error {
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

type Module struct {
	Service *application.Service
	Handler *billinghttp.Handler
}

func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier, auditRecorder *auditapp.Recorder) *Module {
	repo := postgres.NewRepository(pool)
	svc := application.NewService(repo, auditAdapter{recorder: auditRecorder})
	handler := billinghttp.NewHandler(svc, verifier)
	return &Module{Service: svc, Handler: handler}
}

func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

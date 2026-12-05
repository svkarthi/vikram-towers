package identity

import (
	"context"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	auditapp "github.com/vikram-towers/hotel-management/internal/audit/application"
	auditdomain "github.com/vikram-towers/hotel-management/internal/audit/domain"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/identity/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/identity/application"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type jwtAdapter struct {
	*security.JWTManager
}

func (a jwtAdapter) HashRefreshToken(rawToken string) string {
	return security.HashOpaqueToken(rawToken)
}

type auditAdapter struct {
	recorder *auditapp.Recorder
}

func (a auditAdapter) RecordSecurityEvent(ctx context.Context, event application.AuditEvent) error {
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

// Module wires all identity use cases, repositories, and HTTP routes.
type Module struct {
	AuthService  *application.AuthService
	StaffService *application.StaffService
	Handler      *identityhttp.Handler
	JWTManager   *security.JWTManager
}

// NewModule constructs the identity module with explicit dependencies.
func NewModule(
	pool *pgxpool.Pool,
	jwtManager *security.JWTManager,
	auditRecorder *auditapp.Recorder,
) *Module {
	userRepo := postgres.NewRepository(pool)
	tokenRepo := postgres.NewRefreshTokenRepo(pool)
	hasher := security.NewArgon2idHasher()
	auditPort := auditAdapter{recorder: auditRecorder}
	issuerPort := jwtAdapter{JWTManager: jwtManager}

	authSvc := application.NewAuthService(userRepo, tokenRepo, hasher, issuerPort, auditPort)
	staffSvc := application.NewStaffService(userRepo, tokenRepo, hasher, auditPort)
	limiter := security.NewFixedWindowLimiter(20, time.Minute)
	handler := identityhttp.NewHandler(authSvc, staffSvc, jwtManager, limiter)

	return &Module{
		AuthService:  authSvc,
		StaffService: staffSvc,
		Handler:      handler,
		JWTManager:   jwtManager,
	}
}

// RegisterRoutes mounts identity routes on an /api/v1 chi.Router.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

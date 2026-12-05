package guest

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	guesthttp "github.com/vikram-towers/hotel-management/internal/guest/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/guest/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/guest/application"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
)

// Module wires guest management components.
type Module struct {
	Service *application.Service
	Handler *guesthttp.Handler
}

// NewModule constructs the guest module with explicit dependencies.
func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier) *Module {
	repo := postgres.NewRepository(pool)
	svc := application.NewService(repo)
	handler := guesthttp.NewHandler(svc, verifier)
	return &Module{Service: svc, Handler: handler}
}

// RegisterRoutes mounts guest endpoints on /api/v1.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

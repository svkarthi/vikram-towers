package room

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	roomhttp "github.com/vikram-towers/hotel-management/internal/room/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/room/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/room/application"
)

// Module wires room management components.
type Module struct {
	Service *application.Service
	Handler *roomhttp.Handler
}

// NewModule constructs the room module with explicit dependencies.
func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier) *Module {
	repo := postgres.NewRepository(pool)
	svc := application.NewService(repo)
	handler := roomhttp.NewHandler(svc, verifier)
	return &Module{Service: svc, Handler: handler}
}

// RegisterRoutes mounts room endpoints on /api/v1.
func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

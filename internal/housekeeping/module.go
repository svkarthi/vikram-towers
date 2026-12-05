package housekeeping

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	hkhttp "github.com/vikram-towers/hotel-management/internal/housekeeping/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/application"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
)

type Module struct {
	Service *application.Service
	Handler *hkhttp.Handler
}

func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier) *Module {
	repo := postgres.NewRepository(pool)
	svc := application.NewService(repo)
	handler := hkhttp.NewHandler(svc, verifier)
	return &Module{Service: svc, Handler: handler}
}

func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

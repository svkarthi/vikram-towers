package reporting

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	rephttp "github.com/vikram-towers/hotel-management/internal/reporting/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/reporting/adapter/postgres"
)

type Module struct {
	Handler *rephttp.Handler
}

func NewModule(pool *pgxpool.Pool, verifier identityhttp.TokenVerifier) *Module {
	repo := postgres.NewRepository(pool)
	return &Module{Handler: rephttp.NewHandler(repo, verifier)}
}

func (m *Module) RegisterRoutes(r chi.Router) {
	m.Handler.RegisterRoutes(r)
}

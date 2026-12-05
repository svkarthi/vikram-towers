package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vikram-towers/hotel-management/platform/config"
)

// ReadinessChecker checks external dependencies required to serve traffic.
type ReadinessChecker interface {
	CheckReadiness(ctx context.Context) error
}

// Dependencies groups explicit inputs required to build the HTTP router.
type Dependencies struct {
	Config            config.Config
	Logger            *slog.Logger
	Readiness         ReadinessChecker
	Version           string
	RegisterAPIRoutes func(r chi.Router)
}

// NewRouter constructs the Chi router with middleware and foundational health/readiness endpoints.
func NewRouter(deps Dependencies) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(SecurityHeaders)
	r.Use(CORS(deps.Config.CORSAllowedOrigins))
	r.Use(BodyLimit(deps.Config.MaxRequestBytes))
	r.Use(RequestLogger(deps.Logger))
	r.Use(middleware.Recoverer)

	version := deps.Version
	if version == "" {
		version = "0.1.0-dev"
	}

	healthHandler := func(w http.ResponseWriter, _ *http.Request) {
		WriteData(w, http.StatusOK, map[string]any{
			"status":    "ok",
			"service":   "vikram-towers-api",
			"version":   version,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}

	readinessHandler := func(w http.ResponseWriter, r *http.Request) {
		if deps.Readiness == nil {
			WriteError(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "database checker not configured", nil)
			return
		}
		if err := deps.Readiness.CheckReadiness(r.Context()); err != nil {
			deps.Logger.Error("readiness check failed", "error", err)
			WriteError(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "database is not ready", nil)
			return
		}
		WriteData(w, http.StatusOK, map[string]any{
			"status":    "ready",
			"database":  "ok",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}

	r.Get("/healthz", healthHandler)
	r.Get("/readyz", readinessHandler)

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", healthHandler)
		api.Get("/ready", readinessHandler)
		if deps.RegisterAPIRoutes != nil {
			deps.RegisterAPIRoutes(api)
		}
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
	})

	return r
}

// NewHTTPServer builds a configured *http.Server with safe timeouts.
func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Address(),
		Handler:           handler,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
}

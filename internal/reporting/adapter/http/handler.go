package http

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/internal/reporting/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
)

type Reader interface {
	GetDashboard(ctx context.Context) (domain.DashboardMetrics, error)
	GetRevenueReport(ctx context.Context, fromDate, toDate time.Time) (domain.RevenueReport, error)
	GetOccupancyReport(ctx context.Context, fromDate, toDate time.Time) (domain.OccupancyReport, error)
}

type Handler struct {
	reader   Reader
	verifier identityhttp.TokenVerifier
}

func NewHandler(reader Reader, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{reader: reader, verifier: verifier}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(identityhttp.Authenticate(h.verifier))

		authed.Get("/dashboard", h.dashboard)

		authed.Group(func(reports chi.Router) {
			reports.Use(identityhttp.RequireRoles(
				identitydomain.RoleAdministrator,
				identitydomain.RoleManager,
			))
			reports.Get("/reports/occupancy", h.occupancy)
			reports.Get("/reports/revenue", h.revenue)
			reports.Get("/reports/collections", h.revenue)
		})
	})
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	m, err := h.reader.GetDashboard(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unable to load dashboard metrics", nil)
		return
	}
	httpserver.WriteData(w, http.StatusOK, m)
}

func (h *Handler) occupancy(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid from/to date range (use YYYY-MM-DD)", nil)
		return
	}
	rep, err := h.reader.GetOccupancyReport(r.Context(), from, to)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unable to load occupancy report", nil)
		return
	}
	httpserver.WriteData(w, http.StatusOK, rep)
}

func (h *Handler) revenue(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "invalid from/to date range (use YYYY-MM-DD)", nil)
		return
	}
	rep, err := h.reader.GetRevenueReport(r.Context(), from, to)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unable to load revenue report", nil)
		return
	}
	httpserver.WriteData(w, http.StatusOK, rep)
}

func parseRange(r *http.Request) (time.Time, time.Time, error) {
	now := time.Now().UTC()
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if fromStr == "" {
		fromStr = now.AddDate(0, 0, -6).Format("2006-01-02")
	}
	if toStr == "" {
		toStr = now.Format("2006-01-02")
	}
	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil || to.Before(from) {
		return time.Time{}, time.Time{}, http.ErrNotSupported
	}
	return from, to, nil
}

package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vikram-towers/hotel-management/internal/guest/application"
	"github.com/vikram-towers/hotel-management/internal/guest/domain"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
)

type guestResponse struct {
	ID          string    `json:"id"`
	GuestRef    string    `json:"guest_ref"`
	FullName    string    `json:"full_name"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Address     string    `json:"address"`
	Nationality string    `json:"nationality"`
	IDDocType   string    `json:"id_doc_type"`
	IDDocMasked string    `json:"id_doc_masked"`
	Notes       string    `json:"notes"`
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type createGuestRequest struct {
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Address     string `json:"address"`
	Nationality string `json:"nationality"`
	IDDocType   string `json:"id_doc_type"`
	IDDocNumber string `json:"id_doc_number"`
	Notes       string `json:"notes"`
}

type updateGuestRequest struct {
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Address     string `json:"address"`
	Nationality string `json:"nationality"`
	IDDocType   string `json:"id_doc_type"`
	IDDocNumber string `json:"id_doc_number"`
	Notes       string `json:"notes"`
	Version     int    `json:"version"`
}

// Handler exposes HTTP endpoints for guest management.
type Handler struct {
	service  *application.Service
	verifier identityhttp.TokenVerifier
}

// NewHandler constructs the guest HTTP adapter.
func NewHandler(service *application.Service, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{service: service, verifier: verifier}
}

// RegisterRoutes mounts guest routes under /api/v1.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/guests", func(guests chi.Router) {
		guests.Use(identityhttp.Authenticate(h.verifier))
		guests.Use(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
			identitydomain.RoleReceptionist,
		))
		guests.Get("/", h.searchGuests)
		guests.Post("/", h.createGuest)
		guests.Get("/{id}", h.getGuest)
		guests.Patch("/{id}", h.updateGuest)
	})
}

func (h *Handler) searchGuests(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	list, err := h.service.SearchGuests(r.Context(), application.SearchFilter{
		Query:  q.Get("q"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		writeGuestError(w, err)
		return
	}
	out := make([]guestResponse, 0, len(list))
	for _, g := range list {
		out = append(out, toGuestResponse(g))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) getGuest(w http.ResponseWriter, r *http.Request) {
	g, err := h.service.GetGuest(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeGuestError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toGuestResponse(g))
}

func (h *Handler) createGuest(w http.ResponseWriter, r *http.Request) {
	var req createGuestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.service.CreateGuest(r.Context(), application.CreateGuestCommand{
		FullName:    req.FullName,
		Phone:       req.Phone,
		Email:       req.Email,
		Address:     req.Address,
		Nationality: req.Nationality,
		IDDocType:   req.IDDocType,
		IDDocNumber: req.IDDocNumber,
		Notes:       req.Notes,
	})
	if err != nil {
		writeGuestError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toGuestResponse(created))
}

func (h *Handler) updateGuest(w http.ResponseWriter, r *http.Request) {
	var req updateGuestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateGuest(r.Context(), application.UpdateGuestCommand{
		ID:              chi.URLParam(r, "id"),
		FullName:        req.FullName,
		Phone:           req.Phone,
		Email:           req.Email,
		Address:         req.Address,
		Nationality:     req.Nationality,
		IDDocType:       req.IDDocType,
		IDDocNumber:     req.IDDocNumber,
		Notes:           req.Notes,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeGuestError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toGuestResponse(updated))
}

func toGuestResponse(g domain.Guest) guestResponse {
	return guestResponse{
		ID:          g.ID,
		GuestRef:    g.GuestRef,
		FullName:    g.FullName,
		Phone:       g.Phone,
		Email:       g.Email,
		Address:     g.Address,
		Nationality: g.Nationality,
		IDDocType:   g.IDDocType,
		IDDocMasked: g.IDDocMasked,
		Notes:       g.Notes,
		Version:     g.Version,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
}

func writeGuestError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrGuestNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "CONFLICT", "record was modified concurrently; refresh and retry", nil)
	case errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

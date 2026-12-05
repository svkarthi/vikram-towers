package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/internal/stay/application"
	"github.com/vikram-towers/hotel-management/internal/stay/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type checkInRequest struct {
	Notes string `json:"notes"`
}

type checkOutRequest struct {
	Notes              string `json:"notes"`
	SettlementOverride bool   `json:"settlement_override"`
}

type stayResponse struct {
	ID                 string     `json:"id"`
	ReservationID      string     `json:"reservation_id"`
	ConfirmationNo     string     `json:"confirmation_no"`
	GuestName          string     `json:"guest_name"`
	RoomNumbers        []string   `json:"room_numbers"`
	CheckedInAt        time.Time  `json:"checked_in_at"`
	CheckedOutAt       *time.Time `json:"checked_out_at,omitempty"`
	CheckInNotes       string     `json:"check_in_notes"`
	CheckOutNotes      string     `json:"check_out_notes"`
	SettlementOverride bool       `json:"settlement_override"`
	Version            int        `json:"version"`
}

// Handler exposes HTTP endpoints for check-in, check-out, and stays.
type Handler struct {
	service  *application.Service
	verifier identityhttp.TokenVerifier
}

func NewHandler(service *application.Service, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{service: service, verifier: verifier}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(identityhttp.Authenticate(h.verifier))
		authed.Use(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
			identitydomain.RoleReceptionist,
		))
		authed.Post("/reservations/{id}/check-in", h.checkIn)
		authed.Post("/reservations/{id}/check-out", h.checkOut)
		authed.Get("/stays", h.listStays)
	})
}

func (h *Handler) checkIn(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req checkInRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	stay, err := h.service.CheckIn(r.Context(), application.CheckInCommand{
		ReservationID: chi.URLParam(r, "id"),
		Notes:         req.Notes,
		ActorUserID:   actor.UserID,
		IPAddress:     security.ClientIP(r),
	})
	if err != nil {
		writeStayError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toStayResponse(stay))
}

func (h *Handler) checkOut(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req checkOutRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	allowOverride := identitydomain.HasAnyRole(actor.Roles, identitydomain.RoleAdministrator, identitydomain.RoleManager)
	override := req.SettlementOverride && allowOverride

	stay, err := h.service.CheckOut(r.Context(), application.CheckOutCommand{
		ReservationID:      chi.URLParam(r, "id"),
		Notes:              req.Notes,
		SettlementOverride: override,
		ActorUserID:        actor.UserID,
		IPAddress:          security.ClientIP(r),
	})
	if err != nil {
		writeStayError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toStayResponse(stay))
}

func (h *Handler) listStays(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") == "true"
	stays, err := h.service.ListStays(r.Context(), activeOnly)
	if err != nil {
		writeStayError(w, err)
		return
	}
	out := make([]stayResponse, 0, len(stays))
	for _, s := range stays {
		out = append(out, toStayResponse(s))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func toStayResponse(s domain.Stay) stayResponse {
	return stayResponse{
		ID:                 s.ID,
		ReservationID:      s.ReservationID,
		ConfirmationNo:     s.ConfirmationNo,
		GuestName:          s.GuestName,
		RoomNumbers:        s.RoomNumbers,
		CheckedInAt:        s.CheckedInAt,
		CheckedOutAt:       s.CheckedOutAt,
		CheckInNotes:       s.CheckInNotes,
		CheckOutNotes:      s.CheckOutNotes,
		SettlementOverride: s.SettlementOverride,
		Version:            s.Version,
	}
}

func writeStayError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrReservationNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrAlreadyCheckedIn), errors.Is(err, domain.ErrAlreadyCheckedOut), errors.Is(err, domain.ErrRoomNotReady), errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "STAY_CONFLICT", err.Error(), nil)
	case errors.Is(err, domain.ErrNotCheckedIn), errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_TRANSITION", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/internal/reservation/application"
	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type availableRoomResponse struct {
	ID                string `json:"id"`
	RoomNumber        string `json:"room_number"`
	Floor             string `json:"floor"`
	RoomTypeID        string `json:"room_type_id"`
	RoomTypeName      string `json:"room_type_name"`
	BaseTariffPaise   int64  `json:"base_tariff_paise"`
	CurrencyCode      string `json:"currency_code"`
	MaxAdults         int    `json:"max_adults"`
	MaxChildren       int    `json:"max_children"`
	OperationalStatus string `json:"operational_status"`
}

type allocatedRoomResponse struct {
	ID               string `json:"id"`
	RoomID           string `json:"room_id"`
	RoomNumber       string `json:"room_number"`
	RoomTypeName     string `json:"room_type_name"`
	NightlyRatePaise int64  `json:"nightly_rate_paise"`
	CurrencyCode     string `json:"currency_code"`
	IsActive         bool   `json:"is_active"`
}

type statusHistoryResponse struct {
	ID              string    `json:"id"`
	PreviousStatus  string    `json:"previous_status"`
	NewStatus       string    `json:"new_status"`
	Reason          string    `json:"reason"`
	ChangedByUserID *string   `json:"changed_by_user_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type reservationResponse struct {
	ID                 string                  `json:"id"`
	ConfirmationNo     string                  `json:"confirmation_no"`
	GuestID            string                  `json:"guest_id"`
	GuestName          string                  `json:"guest_name"`
	GuestPhone         string                  `json:"guest_phone"`
	CheckInDate        string                  `json:"check_in_date"`
	CheckOutDate       string                  `json:"check_out_date"`
	Nights             int                     `json:"nights"`
	Adults             int                     `json:"adults"`
	Children           int                     `json:"children"`
	BookingSource      string                  `json:"booking_source"`
	Status             string                  `json:"status"`
	RoomSubtotalPaise  int64                   `json:"room_subtotal_paise"`
	DiscountPaise      int64                   `json:"discount_paise"`
	CurrencyCode       string                  `json:"currency_code"`
	Notes              string                  `json:"notes"`
	CancellationReason string                  `json:"cancellation_reason"`
	Rooms              []allocatedRoomResponse `json:"rooms"`
	History            []statusHistoryResponse `json:"history,omitempty"`
	Version            int                     `json:"version"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

type createReservationRequest struct {
	GuestID       string   `json:"guest_id"`
	CheckInDate   string   `json:"check_in_date"`
	CheckOutDate  string   `json:"check_out_date"`
	RoomIDs       []string `json:"room_ids"`
	Adults        int      `json:"adults"`
	Children      int      `json:"children"`
	BookingSource string   `json:"booking_source"`
	DiscountPaise int64    `json:"discount_paise"`
	Notes         string   `json:"notes"`
}

type modifyReservationRequest struct {
	CheckInDate   string `json:"check_in_date"`
	CheckOutDate  string `json:"check_out_date"`
	Adults        int    `json:"adults"`
	Children      int    `json:"children"`
	DiscountPaise int64  `json:"discount_paise"`
	Notes         string `json:"notes"`
	Version       int    `json:"version"`
}

type cancelReservationRequest struct {
	Reason  string `json:"reason"`
	Version int    `json:"version"`
}

// Handler exposes HTTP endpoints for availability and reservations.
type Handler struct {
	service  *application.Service
	verifier identityhttp.TokenVerifier
}

// NewHandler constructs the reservation HTTP adapter.
func NewHandler(service *application.Service, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{service: service, verifier: verifier}
}

// RegisterRoutes mounts availability and reservation routes under /api/v1.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(identityhttp.Authenticate(h.verifier))
		authed.Use(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
			identitydomain.RoleReceptionist,
		))

		authed.Get("/availability", h.searchAvailability)

		authed.Route("/reservations", func(res chi.Router) {
			res.Get("/", h.listReservations)
			res.Post("/", h.createReservation)
			res.Get("/{id}", h.getReservation)
			res.Patch("/{id}", h.modifyReservation)
			res.Post("/{id}/cancel", h.cancelReservation)
		})
	})
}

func (h *Handler) searchAvailability(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rooms, err := h.service.SearchAvailability(r.Context(), q.Get("check_in"), q.Get("check_out"), q.Get("room_type_id"))
	if err != nil {
		writeReservationError(w, err)
		return
	}
	out := make([]availableRoomResponse, 0, len(rooms))
	for _, rm := range rooms {
		out = append(out, availableRoomResponse{
			ID:                rm.ID,
			RoomNumber:        rm.RoomNumber,
			Floor:             rm.Floor,
			RoomTypeID:        rm.RoomTypeID,
			RoomTypeName:      rm.RoomTypeName,
			BaseTariffPaise:   rm.BaseTariffPaise,
			CurrencyCode:      rm.CurrencyCode,
			MaxAdults:         rm.MaxAdults,
			MaxChildren:       rm.MaxChildren,
			OperationalStatus: rm.OperationalStatus,
		})
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) listReservations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := application.ListFilter{
		Query:  q.Get("q"),
		Limit:  limit,
		Offset: offset,
	}
	if st := q.Get("status"); st != "" {
		s := domain.Status(st)
		filter.Status = &s
	}
	if fromStr := q.Get("from"); fromStr != "" {
		if t, err := domain.ParseDate(fromStr); err == nil {
			filter.From = &t
		}
	}
	if toStr := q.Get("to"); toStr != "" {
		if t, err := domain.ParseDate(toStr); err == nil {
			filter.To = &t
		}
	}

	list, err := h.service.ListReservations(r.Context(), filter)
	if err != nil {
		writeReservationError(w, err)
		return
	}
	out := make([]reservationResponse, 0, len(list))
	for _, res := range list {
		out = append(out, toReservationResponse(res))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) getReservation(w http.ResponseWriter, r *http.Request) {
	res, err := h.service.GetReservation(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeReservationError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toReservationResponse(res))
}

func (h *Handler) createReservation(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req createReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}

	allowDiscount := identitydomain.HasAnyRole(actor.Roles, identitydomain.RoleAdministrator, identitydomain.RoleManager)
	created, err := h.service.CreateReservation(r.Context(), application.CreateReservationCommand{
		GuestID:       req.GuestID,
		CheckInDate:   req.CheckInDate,
		CheckOutDate:  req.CheckOutDate,
		RoomIDs:       req.RoomIDs,
		Adults:        req.Adults,
		Children:      req.Children,
		BookingSource: domain.BookingSource(req.BookingSource),
		DiscountPaise: req.DiscountPaise,
		Notes:         req.Notes,
		ActorUserID:   actor.UserID,
		AllowDiscount: allowDiscount,
		IPAddress:     security.ClientIP(r),
	})
	if err != nil {
		writeReservationError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toReservationResponse(created))
}

func (h *Handler) modifyReservation(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req modifyReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}

	allowDiscount := identitydomain.HasAnyRole(actor.Roles, identitydomain.RoleAdministrator, identitydomain.RoleManager)
	updated, err := h.service.ModifyReservation(r.Context(), application.ModifyReservationCommand{
		ReservationID:   chi.URLParam(r, "id"),
		CheckInDate:     req.CheckInDate,
		CheckOutDate:    req.CheckOutDate,
		Adults:          req.Adults,
		Children:        req.Children,
		DiscountPaise:   req.DiscountPaise,
		Notes:           req.Notes,
		ActorUserID:     actor.UserID,
		AllowDiscount:   allowDiscount,
		ExpectedVersion: req.Version,
		IPAddress:       security.ClientIP(r),
	})
	if err != nil {
		writeReservationError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toReservationResponse(updated))
}

func (h *Handler) cancelReservation(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req cancelReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}

	cancelled, err := h.service.CancelReservation(r.Context(), application.CancelReservationCommand{
		ReservationID:   chi.URLParam(r, "id"),
		Reason:          req.Reason,
		ActorUserID:     actor.UserID,
		ExpectedVersion: req.Version,
		IPAddress:       security.ClientIP(r),
	})
	if err != nil {
		writeReservationError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toReservationResponse(cancelled))
}

func toReservationResponse(res domain.Reservation) reservationResponse {
	rooms := make([]allocatedRoomResponse, 0, len(res.Rooms))
	for _, rm := range res.Rooms {
		rooms = append(rooms, allocatedRoomResponse{
			ID:               rm.ID,
			RoomID:           rm.RoomID,
			RoomNumber:       rm.RoomNumber,
			RoomTypeName:     rm.RoomTypeName,
			NightlyRatePaise: rm.NightlyRatePaise,
			CurrencyCode:     rm.CurrencyCode,
			IsActive:         rm.IsActive,
		})
	}
	history := make([]statusHistoryResponse, 0, len(res.History))
	for _, h := range res.History {
		history = append(history, statusHistoryResponse{
			ID:              h.ID,
			PreviousStatus:  string(h.PreviousStatus),
			NewStatus:       string(h.NewStatus),
			Reason:          h.Reason,
			ChangedByUserID: h.ChangedByUserID,
			CreatedAt:       h.CreatedAt,
		})
	}

	return reservationResponse{
		ID:                 res.ID,
		ConfirmationNo:     res.ConfirmationNo,
		GuestID:            res.GuestID,
		GuestName:          res.GuestName,
		GuestPhone:         res.GuestPhone,
		CheckInDate:        res.CheckInDate.Format("2006-01-02"),
		CheckOutDate:       res.CheckOutDate.Format("2006-01-02"),
		Nights:             res.Nights(),
		Adults:             res.Adults,
		Children:           res.Children,
		BookingSource:      string(res.BookingSource),
		Status:             string(res.Status),
		RoomSubtotalPaise:  res.RoomSubtotalPaise(),
		DiscountPaise:      res.DiscountPaise,
		CurrencyCode:       res.CurrencyCode,
		Notes:              res.Notes,
		CancellationReason: res.CancellationReason,
		Rooms:              rooms,
		History:            history,
		Version:            res.Version,
		CreatedAt:          res.CreatedAt,
		UpdatedAt:          res.UpdatedAt,
	}
}

func writeReservationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrReservationNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrRoomUnavailable):
		httpserver.WriteError(w, http.StatusConflict, "ROOM_UNAVAILABLE", err.Error(), nil)
	case errors.Is(err, domain.ErrRoomNotAllocatable):
		httpserver.WriteError(w, http.StatusConflict, "ROOM_NOT_ALLOCATABLE", err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "CONFLICT", "record was modified concurrently; refresh and retry", nil)
	case errors.Is(err, domain.ErrDiscountForbidden):
		httpserver.WriteError(w, http.StatusForbidden, "DISCOUNT_FORBIDDEN", err.Error(), nil)
	case errors.Is(err, domain.ErrInvalidDates), errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrInvalidTransition):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

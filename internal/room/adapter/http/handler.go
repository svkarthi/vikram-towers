package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/internal/room/application"
	"github.com/vikram-towers/hotel-management/internal/room/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
)

type roomTypeResponse struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	MaxAdults       int       `json:"max_adults"`
	MaxChildren     int       `json:"max_children"`
	BaseTariffPaise int64     `json:"base_tariff_paise"`
	CurrencyCode    string    `json:"currency_code"`
	IsActive        bool      `json:"is_active"`
	Version         int       `json:"version"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type roomResponse struct {
	ID                string    `json:"id"`
	RoomNumber        string    `json:"room_number"`
	Floor             string    `json:"floor"`
	RoomTypeID        string    `json:"room_type_id"`
	RoomTypeName      string    `json:"room_type_name"`
	BaseTariffPaise   int64     `json:"base_tariff_paise"`
	CurrencyCode      string    `json:"currency_code"`
	MaxAdults         int       `json:"max_adults"`
	MaxChildren       int       `json:"max_children"`
	OperationalStatus string    `json:"operational_status"`
	Notes             string    `json:"notes"`
	IsActive          bool      `json:"is_active"`
	Version           int       `json:"version"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type createRoomTypeRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	MaxAdults       int    `json:"max_adults"`
	MaxChildren     int    `json:"max_children"`
	BaseTariffPaise int64  `json:"base_tariff_paise"`
	CurrencyCode    string `json:"currency_code"`
}

type updateRoomTypeRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	MaxAdults       int    `json:"max_adults"`
	MaxChildren     int    `json:"max_children"`
	BaseTariffPaise int64  `json:"base_tariff_paise"`
	CurrencyCode    string `json:"currency_code"`
	IsActive        bool   `json:"is_active"`
	Version         int    `json:"version"`
}

type createRoomRequest struct {
	RoomNumber        string `json:"room_number"`
	Floor             string `json:"floor"`
	RoomTypeID        string `json:"room_type_id"`
	OperationalStatus string `json:"operational_status"`
	Notes             string `json:"notes"`
}

type updateRoomRequest struct {
	RoomNumber string `json:"room_number"`
	Floor      string `json:"floor"`
	RoomTypeID string `json:"room_type_id"`
	Notes      string `json:"notes"`
	IsActive   bool   `json:"is_active"`
	Version    int    `json:"version"`
}

type updateRoomStatusRequest struct {
	OperationalStatus string `json:"operational_status"`
	Reason            string `json:"reason"`
	Version           int    `json:"version"`
}

// Handler exposes HTTP endpoints for room types and rooms.
type Handler struct {
	service  *application.Service
	verifier identityhttp.TokenVerifier
}

// NewHandler constructs the room HTTP adapter.
func NewHandler(service *application.Service, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{service: service, verifier: verifier}
}

// RegisterRoutes mounts room and room-type routes under /api/v1.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(identityhttp.Authenticate(h.verifier))

		authed.Get("/room-types", h.listRoomTypes)
		authed.With(identityhttp.RequireRoles(identitydomain.RoleAdministrator, identitydomain.RoleManager)).
			Post("/room-types", h.createRoomType)
		authed.With(identityhttp.RequireRoles(identitydomain.RoleAdministrator, identitydomain.RoleManager)).
			Patch("/room-types/{id}", h.updateRoomType)

		authed.Get("/rooms", h.listRooms)
		authed.Get("/rooms/{id}", h.getRoom)
		authed.With(identityhttp.RequireRoles(identitydomain.RoleAdministrator, identitydomain.RoleManager)).
			Post("/rooms", h.createRoom)
		authed.With(identityhttp.RequireRoles(identitydomain.RoleAdministrator, identitydomain.RoleManager)).
			Patch("/rooms/{id}", h.updateRoom)
		authed.With(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
			identitydomain.RoleReceptionist,
			identitydomain.RoleHousekeeping,
		)).Patch("/rooms/{id}/status", h.updateRoomStatus)
	})
}

func (h *Handler) listRoomTypes(w http.ResponseWriter, r *http.Request) {
	includeInactive := r.URL.Query().Get("include_inactive") == "true"
	list, err := h.service.ListRoomTypes(r.Context(), includeInactive)
	if err != nil {
		writeRoomError(w, err)
		return
	}
	out := make([]roomTypeResponse, 0, len(list))
	for _, rt := range list {
		out = append(out, toRoomTypeResponse(rt))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) createRoomType(w http.ResponseWriter, r *http.Request) {
	var req createRoomTypeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.service.CreateRoomType(r.Context(), application.CreateRoomTypeCommand{
		Name:            req.Name,
		Description:     req.Description,
		MaxAdults:       req.MaxAdults,
		MaxChildren:     req.MaxChildren,
		BaseTariffPaise: req.BaseTariffPaise,
		CurrencyCode:    req.CurrencyCode,
	})
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toRoomTypeResponse(created))
}

func (h *Handler) updateRoomType(w http.ResponseWriter, r *http.Request) {
	var req updateRoomTypeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateRoomType(r.Context(), application.UpdateRoomTypeCommand{
		ID:              chi.URLParam(r, "id"),
		Name:            req.Name,
		Description:     req.Description,
		MaxAdults:       req.MaxAdults,
		MaxChildren:     req.MaxChildren,
		BaseTariffPaise: req.BaseTariffPaise,
		CurrencyCode:    req.CurrencyCode,
		IsActive:        req.IsActive,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRoomTypeResponse(updated))
}

func (h *Handler) listRooms(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := application.RoomFilter{
		RoomTypeID:      q.Get("room_type_id"),
		IncludeInactive: q.Get("include_inactive") == "true",
	}
	if statusStr := q.Get("status"); statusStr != "" {
		st := domain.OperationalStatus(statusStr)
		filter.Status = &st
	}
	rooms, err := h.service.ListRooms(r.Context(), filter)
	if err != nil {
		writeRoomError(w, err)
		return
	}
	out := make([]roomResponse, 0, len(rooms))
	for _, rm := range rooms {
		out = append(out, toRoomResponse(rm))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) getRoom(w http.ResponseWriter, r *http.Request) {
	rm, err := h.service.GetRoom(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRoomResponse(rm))
}

func (h *Handler) createRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.service.CreateRoom(r.Context(), application.CreateRoomCommand{
		RoomNumber:        req.RoomNumber,
		Floor:             req.Floor,
		RoomTypeID:        req.RoomTypeID,
		OperationalStatus: domain.OperationalStatus(req.OperationalStatus),
		Notes:             req.Notes,
	})
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toRoomResponse(created))
}

func (h *Handler) updateRoom(w http.ResponseWriter, r *http.Request) {
	var req updateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateRoom(r.Context(), application.UpdateRoomCommand{
		ID:              chi.URLParam(r, "id"),
		RoomNumber:      req.RoomNumber,
		Floor:           req.Floor,
		RoomTypeID:      req.RoomTypeID,
		Notes:           req.Notes,
		IsActive:        req.IsActive,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRoomResponse(updated))
}

func (h *Handler) updateRoomStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req updateRoomStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateRoomStatus(r.Context(), application.UpdateRoomStatusCommand{
		RoomID:          chi.URLParam(r, "id"),
		NewStatus:       domain.OperationalStatus(req.OperationalStatus),
		Reason:          req.Reason,
		ActorUserID:     actor.UserID,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeRoomError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRoomResponse(updated))
}

func toRoomTypeResponse(rt domain.RoomType) roomTypeResponse {
	return roomTypeResponse{
		ID:              rt.ID,
		Name:            rt.Name,
		Description:     rt.Description,
		MaxAdults:       rt.MaxAdults,
		MaxChildren:     rt.MaxChildren,
		BaseTariffPaise: rt.BaseTariffPaise,
		CurrencyCode:    rt.CurrencyCode,
		IsActive:        rt.IsActive,
		Version:         rt.Version,
		CreatedAt:       rt.CreatedAt,
		UpdatedAt:       rt.UpdatedAt,
	}
}

func toRoomResponse(rm domain.Room) roomResponse {
	return roomResponse{
		ID:                rm.ID,
		RoomNumber:        rm.RoomNumber,
		Floor:             rm.Floor,
		RoomTypeID:        rm.RoomTypeID,
		RoomTypeName:      rm.RoomTypeName,
		BaseTariffPaise:   rm.BaseTariffPaise,
		CurrencyCode:      rm.CurrencyCode,
		MaxAdults:         rm.MaxAdults,
		MaxChildren:       rm.MaxChildren,
		OperationalStatus: string(rm.OperationalStatus),
		Notes:             rm.Notes,
		IsActive:          rm.IsActive,
		Version:           rm.Version,
		CreatedAt:         rm.CreatedAt,
		UpdatedAt:         rm.UpdatedAt,
	}
}

func writeRoomError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrRoomTypeNotFound), errors.Is(err, domain.ErrRoomNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrRoomTypeExists), errors.Is(err, domain.ErrRoomExists):
		httpserver.WriteError(w, http.StatusConflict, "ALREADY_EXISTS", err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "CONFLICT", "record was modified concurrently; refresh and retry", nil)
	case errors.Is(err, domain.ErrInvalidStatus), errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/application"
	"github.com/vikram-towers/hotel-management/internal/housekeeping/domain"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
)

type taskResponse struct {
	ID             string     `json:"id"`
	RoomID         string     `json:"room_id"`
	RoomNumber     string     `json:"room_number"`
	AssignedUserID *string    `json:"assigned_user_id,omitempty"`
	AssignedName   string     `json:"assigned_name"`
	TaskType       string     `json:"task_type"`
	Status         string     `json:"status"`
	Priority       string     `json:"priority"`
	Notes          string     `json:"notes"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	Version        int        `json:"version"`
	CreatedAt      time.Time  `json:"created_at"`
}

type issueResponse struct {
	ID               string     `json:"id"`
	RoomID           string     `json:"room_id"`
	RoomNumber       string     `json:"room_number"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Severity         string     `json:"severity"`
	Status           string     `json:"status"`
	MarkOutOfService bool       `json:"mark_out_of_service"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`
	Version          int        `json:"version"`
	CreatedAt        time.Time  `json:"created_at"`
}

type createTaskRequest struct {
	RoomID         string  `json:"room_id"`
	AssignedUserID *string `json:"assigned_user_id,omitempty"`
	TaskType       string  `json:"task_type"`
	Priority       string  `json:"priority"`
	Notes          string  `json:"notes"`
}

type updateTaskRequest struct {
	Status         string  `json:"status"`
	AssignedUserID *string `json:"assigned_user_id,omitempty"`
	Notes          string  `json:"notes"`
	Version        int     `json:"version"`
}

type createIssueRequest struct {
	RoomID           string `json:"room_id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	Severity         string `json:"severity"`
	MarkOutOfService bool   `json:"mark_out_of_service"`
}

type resolveIssueRequest struct {
	Version int `json:"version"`
}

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

		authed.Get("/housekeeping/tasks", h.listTasks)
		authed.Post("/housekeeping/tasks", h.createTask)
		authed.Patch("/housekeeping/tasks/{id}", h.updateTask)

		authed.Get("/maintenance/issues", h.listIssues)
		authed.Post("/maintenance/issues", h.reportIssue)
		authed.With(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
			identitydomain.RoleHousekeeping,
		)).Post("/maintenance/issues/{id}/resolve", h.resolveIssue)
	})
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.ListTasks(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	out := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toTaskResponse(t))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.service.CreateTask(r.Context(), application.CreateTaskCommand{
		RoomID:         req.RoomID,
		AssignedUserID: req.AssignedUserID,
		TaskType:       domain.TaskType(req.TaskType),
		Priority:       domain.Priority(req.Priority),
		Notes:          req.Notes,
	})
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toTaskResponse(created))
}

func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateTask(r.Context(), application.UpdateTaskCommand{
		TaskID:          chi.URLParam(r, "id"),
		Status:          domain.TaskStatus(req.Status),
		AssignedUserID:  req.AssignedUserID,
		Notes:           req.Notes,
		ActorUserID:     actor.UserID,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toTaskResponse(updated))
}

func (h *Handler) listIssues(w http.ResponseWriter, r *http.Request) {
	issues, err := h.service.ListIssues(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	out := make([]issueResponse, 0, len(issues))
	for _, iss := range issues {
		out = append(out, toIssueResponse(iss))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) reportIssue(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req createIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.service.ReportIssue(r.Context(), application.ReportIssueCommand{
		RoomID:           req.RoomID,
		Title:            req.Title,
		Description:      req.Description,
		Severity:         domain.Severity(req.Severity),
		MarkOutOfService: req.MarkOutOfService,
		ActorUserID:      actor.UserID,
	})
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toIssueResponse(created))
}

func (h *Handler) resolveIssue(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req resolveIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	resolved, err := h.service.ResolveIssue(r.Context(), application.ResolveIssueCommand{
		IssueID:         chi.URLParam(r, "id"),
		ActorUserID:     actor.UserID,
		ExpectedVersion: req.Version,
	})
	if err != nil {
		writeHousekeepingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toIssueResponse(resolved))
}

func toTaskResponse(t domain.Task) taskResponse {
	return taskResponse{
		ID:             t.ID,
		RoomID:         t.RoomID,
		RoomNumber:     t.RoomNumber,
		AssignedUserID: t.AssignedUserID,
		AssignedName:   t.AssignedName,
		TaskType:       string(t.TaskType),
		Status:         string(t.Status),
		Priority:       string(t.Priority),
		Notes:          t.Notes,
		CompletedAt:    t.CompletedAt,
		Version:        t.Version,
		CreatedAt:      t.CreatedAt,
	}
}

func toIssueResponse(m domain.MaintenanceIssue) issueResponse {
	return issueResponse{
		ID:               m.ID,
		RoomID:           m.RoomID,
		RoomNumber:       m.RoomNumber,
		Title:            m.Title,
		Description:      m.Description,
		Severity:         string(m.Severity),
		Status:           string(m.Status),
		MarkOutOfService: m.MarkOutOfService,
		ResolvedAt:       m.ResolvedAt,
		Version:          m.Version,
		CreatedAt:        m.CreatedAt,
	}
}

func writeHousekeepingError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound), errors.Is(err, domain.ErrIssueNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "CONFLICT", "record was modified concurrently; refresh and retry", nil)
	case errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

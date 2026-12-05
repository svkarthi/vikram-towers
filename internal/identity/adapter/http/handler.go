package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/vikram-towers/hotel-management/internal/identity/application"
	"github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/security"
)

// Handler exposes HTTP endpoints for authentication and staff management.
type Handler struct {
	auth        *application.AuthService
	staff       *application.StaffService
	verifier    TokenVerifier
	authLimiter *security.FixedWindowLimiter
}

// NewHandler constructs the identity HTTP adapter.
func NewHandler(
	auth *application.AuthService,
	staff *application.StaffService,
	verifier TokenVerifier,
	authLimiter *security.FixedWindowLimiter,
) *Handler {
	return &Handler{
		auth:        auth,
		staff:       staff,
		verifier:    verifier,
		authLimiter: authLimiter,
	}
}

// RegisterRoutes mounts identity and staff routes under /api/v1.
func (h *Handler) RegisterRoutes(r chi.Router) {
	rateLimitMiddleware := h.authLimiter.Middleware(func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteError(w, http.StatusTooManyRequests, "RATE_LIMITED", "too many authentication attempts; please try again shortly", nil)
	})

	r.Route("/auth", func(auth chi.Router) {
		auth.With(rateLimitMiddleware).Post("/login", h.login)
		auth.With(rateLimitMiddleware).Post("/refresh", h.refresh)

		auth.Group(func(protected chi.Router) {
			protected.Use(Authenticate(h.verifier))
			protected.Post("/logout", h.logout)
			protected.Get("/me", h.me)
			protected.Post("/change-password", h.changePassword)
		})
	})

	r.Route("/users", func(users chi.Router) {
		users.Use(Authenticate(h.verifier))
		users.Use(RequireRoles(domain.RoleAdministrator))
		users.Get("/", h.listUsers)
		users.Post("/", h.createUser)
		users.Patch("/{id}", h.updateUser)
		users.Post("/{id}/reset-password", h.adminResetPassword)
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}

	res, err := h.auth.Login(r.Context(), req.Email, req.Password, security.ClientIP(r))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toAuthResponse(res))
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}

	res, err := h.auth.Refresh(r.Context(), req.RefreshToken, security.ClientIP(r))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toAuthResponse(res))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	var req logoutRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if err := h.auth.Logout(r.Context(), actor.UserID, req.RefreshToken, security.ClientIP(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	user, err := h.auth.GetCurrentUser(r.Context(), actor.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toUserResponse(user))
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	if err := h.auth.ChangePassword(r.Context(), actor.UserID, req.CurrentPassword, req.NewPassword, security.ClientIP(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]string{"status": "password_updated"})
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.staff.ListStaff(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]userResponse, 0, len(users))
	for _, u := range users {
		out = append(out, toUserResponse(u))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	created, err := h.staff.CreateStaff(r.Context(), actor.UserID, application.CreateStaffCommand{
		Email:    req.Email,
		FullName: req.FullName,
		Password: req.Password,
		Roles:    parseRoles(req.Roles),
	}, security.ClientIP(r))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toUserResponse(created))
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	targetID := chi.URLParam(r, "id")
	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.staff.UpdateStaff(r.Context(), actor.UserID, application.UpdateStaffCommand{
		UserID:          targetID,
		FullName:        req.FullName,
		IsActive:        req.IsActive,
		Roles:           parseRoles(req.Roles),
		ExpectedVersion: req.Version,
	}, security.ClientIP(r))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toUserResponse(updated))
}

func (h *Handler) adminResetPassword(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	targetID := chi.URLParam(r, "id")
	var req adminResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	if err := h.staff.AdminResetPassword(r.Context(), actor.UserID, targetID, req.NewPassword, security.ClientIP(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]string{"status": "password_reset"})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		httpserver.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password", nil)
	case errors.Is(err, domain.ErrUserInactive):
		httpserver.WriteError(w, http.StatusForbidden, "ACCOUNT_INACTIVE", "user account is inactive", nil)
	case errors.Is(err, domain.ErrInvalidToken), errors.Is(err, domain.ErrTokenReused):
		httpserver.WriteError(w, http.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired token", nil)
	case errors.Is(err, domain.ErrForbidden):
		httpserver.WriteError(w, http.StatusForbidden, "FORBIDDEN", "insufficient permissions", nil)
	case errors.Is(err, domain.ErrUserNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "USER_NOT_FOUND", "user not found", nil)
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		httpserver.WriteError(w, http.StatusConflict, "EMAIL_ALREADY_EXISTS", "email is already registered", nil)
	case errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "CONFLICT", "record was modified concurrently; refresh and retry", nil)
	case errors.Is(err, domain.ErrWeakPassword):
		httpserver.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", "password must be at least 10 characters", nil)
	case errors.Is(err, domain.ErrInvalidRole):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_ROLE", "one or more roles are invalid", nil)
	case errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request contains invalid fields", nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

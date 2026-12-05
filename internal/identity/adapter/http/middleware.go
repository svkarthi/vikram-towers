package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type actorContextKey struct{}

// Actor represents the authenticated staff principal extracted from a verified JWT.
type Actor struct {
	UserID string
	Email  string
	Roles  []domain.Role
}

// TokenVerifier validates raw JWT access tokens.
type TokenVerifier interface {
	VerifyAccessToken(rawToken string) (security.AccessClaims, error)
}

// ActorFromContext retrieves the authenticated Actor from r.Context().
func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	return actor, ok
}

// Authenticate verifies the Bearer JWT access token and attaches the Actor to request context.
func Authenticate(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				httpserver.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid authorization header", nil)
				return
			}
			rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if rawToken == "" {
				httpserver.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing bearer token", nil)
				return
			}

			claims, err := verifier.VerifyAccessToken(rawToken)
			if err != nil {
				httpserver.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired access token", nil)
				return
			}

			roles := make([]domain.Role, 0, len(claims.Roles))
			for _, roleName := range claims.Roles {
				roles = append(roles, domain.Role(roleName))
			}

			ctx := context.WithValue(r.Context(), actorContextKey{}, Actor{
				UserID: claims.UserID,
				Email:  claims.Email,
				Roles:  roles,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles enforces backend role-based authorization.
func RequireRoles(allowed ...domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := ActorFromContext(r.Context())
			if !ok {
				httpserver.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
				return
			}
			if !domain.HasAnyRole(actor.Roles, allowed...) {
				httpserver.WriteError(w, http.StatusForbidden, "FORBIDDEN", "you do not have permission to perform this action", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

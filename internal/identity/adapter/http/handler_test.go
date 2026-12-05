package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/identity/application"
	"github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type memUsers struct {
	byID map[string]domain.User
	seq  int
}

func (m *memUsers) GetByID(_ context.Context, id string) (domain.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func (m *memUsers) GetByEmail(_ context.Context, email string) (domain.User, error) {
	for _, u := range m.byID {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (m *memUsers) List(_ context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(m.byID))
	for _, u := range m.byID {
		out = append(out, u)
	}
	return out, nil
}
func (m *memUsers) Create(_ context.Context, email, fullName, passwordHash string, roles []domain.Role) (domain.User, error) {
	m.seq++
	id := fmt.Sprintf("u-%d", m.seq)
	u := domain.User{ID: id, Email: email, FullName: fullName, PasswordHash: passwordHash, IsActive: true, Roles: roles, Version: 1}
	m.byID[id] = u
	return u, nil
}
func (m *memUsers) Update(_ context.Context, id, fullName string, isActive bool, roles []domain.Role, expectedVersion int) (domain.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	if u.Version != expectedVersion {
		return domain.User{}, domain.ErrConflict
	}
	u.FullName, u.IsActive, u.Roles, u.Version = fullName, isActive, roles, u.Version+1
	m.byID[id] = u
	return u, nil
}
func (m *memUsers) UpdatePasswordHash(_ context.Context, id, hash string) error {
	u, ok := m.byID[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.PasswordHash = hash
	m.byID[id] = u
	return nil
}

type memTokens struct {
	byHash map[string]domain.RefreshToken
	seq    int
}

func (m *memTokens) Create(_ context.Context, userID, tokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	m.seq++
	tok := domain.RefreshToken{ID: fmt.Sprintf("t-%d", m.seq), UserID: userID, TokenHash: tokenHash, FamilyID: familyID, ExpiresAt: expiresAt}
	m.byHash[tokenHash] = tok
	return tok, nil
}
func (m *memTokens) GetByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	tok, ok := m.byHash[tokenHash]
	if !ok {
		return domain.RefreshToken{}, domain.ErrInvalidToken
	}
	return tok, nil
}
func (m *memTokens) Rotate(_ context.Context, oldID, userID, newHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	now := time.Now().UTC()
	for k, v := range m.byHash {
		if v.ID == oldID {
			v.RevokedAt = &now
			m.byHash[k] = v
		}
	}
	return m.Create(context.Background(), userID, newHash, familyID, expiresAt)
}
func (m *memTokens) RevokeByHash(_ context.Context, tokenHash string) error {
	if tok, ok := m.byHash[tokenHash]; ok {
		now := time.Now().UTC()
		tok.RevokedAt = &now
		m.byHash[tokenHash] = tok
	}
	return nil
}
func (m *memTokens) RevokeFamily(_ context.Context, familyID string) error {
	now := time.Now().UTC()
	for k, v := range m.byHash {
		if v.FamilyID == familyID {
			v.RevokedAt = &now
			m.byHash[k] = v
		}
	}
	return nil
}
func (m *memTokens) RevokeAllForUser(_ context.Context, userID string) error {
	now := time.Now().UTC()
	for k, v := range m.byHash {
		if v.UserID == userID {
			v.RevokedAt = &now
			m.byHash[k] = v
		}
	}
	return nil
}

type jwtIssuerAdapter struct{ *security.JWTManager }

func (j jwtIssuerAdapter) HashRefreshToken(raw string) string { return security.HashOpaqueToken(raw) }

func TestIdentityHTTP_AuthAndRBAC(t *testing.T) {
	jwtMgr, err := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("jwt manager: %v", err)
	}
	hasher := security.NewArgon2idHasher()
	users := &memUsers{byID: make(map[string]domain.User)}
	tokens := &memTokens{byHash: make(map[string]domain.RefreshToken)}

	authSvc := application.NewAuthService(users, tokens, hasher, jwtIssuerAdapter{jwtMgr}, nil)
	staffSvc := application.NewStaffService(users, tokens, hasher, nil)

	_, err = staffSvc.CreateStaff(context.Background(), "", application.CreateStaffCommand{
		Email:    "admin@vikramtowers.local",
		FullName: "Admin",
		Password: "AdminPassword123!",
		Roles:    []domain.Role{domain.RoleAdministrator},
	}, "127.0.0.1")
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	_, err = staffSvc.CreateStaff(context.Background(), "", application.CreateStaffCommand{
		Email:    "desk@vikramtowers.local",
		FullName: "Desk",
		Password: "DeskPassword123!",
		Roles:    []domain.Role{domain.RoleReceptionist},
	}, "127.0.0.1")
	if err != nil {
		t.Fatalf("seed receptionist: %v", err)
	}

	router := chi.NewRouter()
	handler := identityhttp.NewHandler(authSvc, staffSvc, jwtMgr, security.NewFixedWindowLimiter(20, time.Minute))
	router.Route("/api/v1", handler.RegisterRoutes)

	// 1. Unauthenticated access to /me returns 401
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /me, got %d", rec.Code)
	}

	// 2. Receptionist logs in -> /me returns 200, /users returns 403
	deskToken := loginForToken(t, router, "desk@vikramtowers.local", "DeskPassword123!")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+deskToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for receptionist /me, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+deskToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for receptionist accessing /users, got %d", rec.Code)
	}

	// 3. Administrator logs in -> /users returns 200
	adminToken := loginForToken(t, router, "admin@vikramtowers.local", "AdminPassword123!")
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin accessing /users, got %d", rec.Code)
	}
}

func loginForToken(t *testing.T, router http.Handler, email, password string) string {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed for %s: status=%d body=%s", email, rec.Code, rec.Body.String())
	}
	var resp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	return resp.Data.AccessToken
}

package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	guesthttp "github.com/vikram-towers/hotel-management/internal/guest/adapter/http"
	"github.com/vikram-towers/hotel-management/internal/guest/application"
	"github.com/vikram-towers/hotel-management/internal/guest/domain"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type memGuestRepo struct{ items []domain.Guest }

func (m *memGuestRepo) Search(_ context.Context, _ application.SearchFilter) ([]domain.Guest, error) {
	return m.items, nil
}
func (m *memGuestRepo) GetByID(_ context.Context, _ string) (domain.Guest, error) {
	return domain.Guest{}, domain.ErrGuestNotFound
}
func (m *memGuestRepo) Create(_ context.Context, g domain.Guest) (domain.Guest, error) {
	g.ID = "g-1"
	g.Version = 1
	m.items = append(m.items, g)
	return g, nil
}
func (m *memGuestRepo) Update(_ context.Context, g domain.Guest, _ int) (domain.Guest, error) {
	return g, nil
}

func TestGuestHTTP_RBACEnforcement(t *testing.T) {
	jwtMgr, err := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("jwt manager: %v", err)
	}
	svc := application.NewService(&memGuestRepo{})
	handler := guesthttp.NewHandler(svc, jwtMgr)
	r := chi.NewRouter()
	r.Route("/api/v1", handler.RegisterRoutes)

	hkToken, _, _ := jwtMgr.IssueAccessToken("hk-1", "hk@vikramtowers.local", []string{"housekeeping"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/guests", nil)
	req.Header.Set("Authorization", "Bearer "+hkToken)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for housekeeping accessing guests, got %d", rec.Code)
	}

	deskToken, _, _ := jwtMgr.IssueAccessToken("desk-1", "desk@vikramtowers.local", []string{"receptionist"})
	body, _ := json.Marshal(map[string]string{"full_name": "Priya Nair", "phone": "+919876543211", "id_doc_type": "Aadhaar", "id_doc_number": "123456789012"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/guests", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+deskToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for receptionist creating guest, got %d body=%s", rec.Code, rec.Body.String())
	}
}

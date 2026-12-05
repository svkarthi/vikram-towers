package application_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/vikram-towers/hotel-management/internal/guest/application"
	"github.com/vikram-towers/hotel-management/internal/guest/domain"
)

type fakeGuestRepo struct {
	guests map[string]domain.Guest
	seq    int
}

func (r *fakeGuestRepo) Search(_ context.Context, filter application.SearchFilter) ([]domain.Guest, error) {
	q := strings.ToLower(filter.Query)
	var out []domain.Guest
	for _, g := range r.guests {
		if q == "" || strings.Contains(strings.ToLower(g.FullName), q) || strings.Contains(g.Phone, q) || strings.Contains(strings.ToLower(g.GuestRef), q) {
			out = append(out, g)
		}
	}
	return out, nil
}
func (r *fakeGuestRepo) GetByID(_ context.Context, id string) (domain.Guest, error) {
	g, ok := r.guests[id]
	if !ok {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	return g, nil
}
func (r *fakeGuestRepo) Create(_ context.Context, g domain.Guest) (domain.Guest, error) {
	r.seq++
	g.ID = fmt.Sprintf("g-%d", r.seq)
	g.Version = 1
	r.guests[g.ID] = g
	return g, nil
}
func (r *fakeGuestRepo) Update(_ context.Context, g domain.Guest, expectedVersion int) (domain.Guest, error) {
	existing, ok := r.guests[g.ID]
	if !ok {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	if existing.Version != expectedVersion {
		return domain.Guest{}, domain.ErrConflict
	}
	g.GuestRef = existing.GuestRef
	g.Version = existing.Version + 1
	r.guests[g.ID] = g
	return g, nil
}

func TestGuestService_CreateMasksIDAndSearchWorks(t *testing.T) {
	ctx := context.Background()
	svc := application.NewService(&fakeGuestRepo{guests: make(map[string]domain.Guest)})

	created, err := svc.CreateGuest(ctx, application.CreateGuestCommand{
		FullName:    "Aarav Sharma",
		Phone:       "+919876543210",
		Email:       "Aarav@Example.com",
		IDDocType:   "Passport",
		IDDocNumber: "Z9876543",
	})
	if err != nil {
		t.Fatalf("create guest: %v", err)
	}
	if created.IDDocMasked != "****6543" {
		t.Fatalf("expected masked ID ****6543, got %q", created.IDDocMasked)
	}
	if created.Email != "aarav@example.com" {
		t.Fatalf("expected normalized email, got %q", created.Email)
	}
	if !strings.HasPrefix(created.GuestRef, "GST-") {
		t.Fatalf("expected GST- reference, got %q", created.GuestRef)
	}

	found, err := svc.SearchGuests(ctx, application.SearchFilter{Query: "9876543210"})
	if err != nil || len(found) != 1 {
		t.Fatalf("expected 1 search result, got %d err=%v", len(found), err)
	}
}

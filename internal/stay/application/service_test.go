package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vikram-towers/hotel-management/internal/stay/application"
	"github.com/vikram-towers/hotel-management/internal/stay/domain"
)

type fakeStayRepo struct {
	stays        map[string]domain.Stay
	roomStatuses map[string]string
}

func (r *fakeStayRepo) CheckIn(_ context.Context, reservationID, notes, actorUserID string) (domain.Stay, error) {
	if _, exists := r.stays[reservationID]; exists {
		return domain.Stay{}, domain.ErrAlreadyCheckedIn
	}
	if r.roomStatuses["101"] != "available" {
		return domain.Stay{}, domain.ErrRoomNotReady
	}
	r.roomStatuses["101"] = "occupied"
	s := domain.Stay{
		ID:            "stay-1",
		ReservationID: reservationID,
		RoomNumbers:   []string{"101"},
		CheckedInAt:   time.Now().UTC(),
		CheckInNotes:  notes,
		Version:       1,
	}
	if actorUserID != "" {
		s.CheckedInByUserID = &actorUserID
	}
	r.stays[reservationID] = s
	return s, nil
}

func (r *fakeStayRepo) CheckOut(_ context.Context, reservationID, notes string, override bool, actorUserID string) (domain.Stay, error) {
	s, exists := r.stays[reservationID]
	if !exists {
		return domain.Stay{}, domain.ErrNotCheckedIn
	}
	if s.CheckedOutAt != nil {
		return domain.Stay{}, domain.ErrAlreadyCheckedOut
	}
	now := time.Now().UTC()
	s.CheckedOutAt = &now
	s.CheckOutNotes = notes
	s.SettlementOverride = override
	if actorUserID != "" {
		s.CheckedOutByUserID = &actorUserID
	}
	r.roomStatuses["101"] = "dirty"
	r.stays[reservationID] = s
	return s, nil
}

func (r *fakeStayRepo) ListStays(_ context.Context, activeOnly bool) ([]domain.Stay, error) {
	var out []domain.Stay
	for _, s := range r.stays {
		if activeOnly && s.CheckedOutAt != nil {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

func TestStayService_CheckInOutTransitionsAndDuplicatePrevention(t *testing.T) {
	ctx := context.Background()
	repo := &fakeStayRepo{
		stays:        make(map[string]domain.Stay),
		roomStatuses: map[string]string{"101": "available"},
	}
	svc := application.NewService(repo, nil)

	// Check-in succeeds and marks room occupied
	stay, err := svc.CheckIn(ctx, application.CheckInCommand{ReservationID: "res-1", ActorUserID: "desk-1"})
	if err != nil {
		t.Fatalf("check-in failed: %v", err)
	}
	if repo.roomStatuses["101"] != "occupied" {
		t.Fatalf("expected room 101 occupied, got %q", repo.roomStatuses["101"])
	}

	// Duplicate check-in fails
	if _, err := svc.CheckIn(ctx, application.CheckInCommand{ReservationID: "res-1"}); !errors.Is(err, domain.ErrAlreadyCheckedIn) {
		t.Fatalf("expected ErrAlreadyCheckedIn, got %v", err)
	}

	// Check-out succeeds and moves room to dirty
	checkedOut, err := svc.CheckOut(ctx, application.CheckOutCommand{ReservationID: stay.ReservationID, ActorUserID: "desk-1"})
	if err != nil {
		t.Fatalf("check-out failed: %v", err)
	}
	if checkedOut.CheckedOutAt == nil || repo.roomStatuses["101"] != "dirty" {
		t.Fatalf("expected checked_out_at set and room dirty, got status=%q", repo.roomStatuses["101"])
	}

	// Duplicate check-out fails
	if _, err := svc.CheckOut(ctx, application.CheckOutCommand{ReservationID: stay.ReservationID}); !errors.Is(err, domain.ErrAlreadyCheckedOut) {
		t.Fatalf("expected ErrAlreadyCheckedOut, got %v", err)
	}
}

package application_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/vikram-towers/hotel-management/internal/reservation/application"
	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
)

type fakeReservationRepo struct {
	mu           sync.Mutex
	rooms        map[string]domain.AvailableRoom
	reservations map[string]domain.Reservation
	seq          int
}

func newFakeReservationRepo() *fakeReservationRepo {
	return &fakeReservationRepo{
		rooms: map[string]domain.AvailableRoom{
			"room-101": {ID: "room-101", RoomNumber: "101", RoomTypeName: "Deluxe", BaseTariffPaise: 300000, CurrencyCode: "INR", OperationalStatus: "available"},
			"room-102": {ID: "room-102", RoomNumber: "102", RoomTypeName: "Deluxe", BaseTariffPaise: 300000, CurrencyCode: "INR", OperationalStatus: "maintenance"},
		},
		reservations: make(map[string]domain.Reservation),
	}
}

func (r *fakeReservationRepo) hasOverlapLocked(roomID string, checkIn, checkOut time.Time, ignoreResID string) bool {
	for _, res := range r.reservations {
		if res.ID == ignoreResID || !res.Status.BlocksAvailability() {
			continue
		}
		for _, rm := range res.Rooms {
			if rm.IsActive && rm.RoomID == roomID && domain.IntervalsOverlap(res.CheckInDate, res.CheckOutDate, checkIn, checkOut) {
				return true
			}
		}
	}
	return false
}

func (r *fakeReservationRepo) FindAvailableRooms(_ context.Context, checkIn, checkOut time.Time, _ string) ([]domain.AvailableRoom, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.AvailableRoom
	for _, rm := range r.rooms {
		if rm.OperationalStatus == "maintenance" || rm.OperationalStatus == "out_of_service" {
			continue
		}
		if !r.hasOverlapLocked(rm.ID, checkIn, checkOut, "") {
			out = append(out, rm)
		}
	}
	return out, nil
}

func (r *fakeReservationRepo) List(_ context.Context, _ application.ListFilter) ([]domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Reservation
	for _, res := range r.reservations {
		out = append(out, res)
	}
	return out, nil
}

func (r *fakeReservationRepo) GetByID(_ context.Context, id string) (domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	res, ok := r.reservations[id]
	if !ok {
		return domain.Reservation{}, domain.ErrReservationNotFound
	}
	return res, nil
}

func (r *fakeReservationRepo) Create(_ context.Context, p application.CreateParams) (domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var allocated []domain.AllocatedRoom
	for _, roomID := range p.RoomIDs {
		rm, ok := r.rooms[roomID]
		if !ok {
			return domain.Reservation{}, domain.ErrInvalidInput
		}
		if rm.OperationalStatus == "maintenance" || rm.OperationalStatus == "out_of_service" {
			return domain.Reservation{}, domain.ErrRoomNotAllocatable
		}
		if r.hasOverlapLocked(roomID, p.CheckInDate, p.CheckOutDate, "") {
			return domain.Reservation{}, domain.ErrRoomUnavailable
		}
		allocated = append(allocated, domain.AllocatedRoom{
			RoomID:           rm.ID,
			RoomNumber:       rm.RoomNumber,
			RoomTypeName:     rm.RoomTypeName,
			NightlyRatePaise: rm.BaseTariffPaise,
			CurrencyCode:     rm.CurrencyCode,
			IsActive:         true,
		})
	}

	r.seq++
	id := fmt.Sprintf("res-%d", r.seq)
	res := domain.Reservation{
		ID:             id,
		ConfirmationNo: p.ConfirmationNo,
		GuestID:        p.GuestID,
		CheckInDate:    p.CheckInDate,
		CheckOutDate:   p.CheckOutDate,
		Adults:         p.Adults,
		Children:       p.Children,
		BookingSource:  p.BookingSource,
		Status:         p.Status,
		DiscountPaise:  p.DiscountPaise,
		CurrencyCode:   "INR",
		Notes:          p.Notes,
		Rooms:          allocated,
		Version:        1,
	}
	r.reservations[id] = res
	return res, nil
}

func (r *fakeReservationRepo) Modify(_ context.Context, p application.ModifyParams) (domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	res, ok := r.reservations[p.ReservationID]
	if !ok {
		return domain.Reservation{}, domain.ErrReservationNotFound
	}
	if res.Version != p.ExpectedVersion {
		return domain.Reservation{}, domain.ErrConflict
	}
	for _, rm := range res.Rooms {
		if r.hasOverlapLocked(rm.RoomID, p.CheckInDate, p.CheckOutDate, res.ID) {
			return domain.Reservation{}, domain.ErrRoomUnavailable
		}
	}
	res.CheckInDate = p.CheckInDate
	res.CheckOutDate = p.CheckOutDate
	res.Adults = p.Adults
	res.Children = p.Children
	res.DiscountPaise = p.DiscountPaise
	res.Notes = p.Notes
	res.Version++
	r.reservations[res.ID] = res
	return res, nil
}

func (r *fakeReservationRepo) Cancel(_ context.Context, id, reason, _ string, expectedVersion int) (domain.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	res, ok := r.reservations[id]
	if !ok {
		return domain.Reservation{}, domain.ErrReservationNotFound
	}
	if res.Version != expectedVersion {
		return domain.Reservation{}, domain.ErrConflict
	}
	res.Status = domain.StatusCancelled
	res.CancellationReason = reason
	for i := range res.Rooms {
		res.Rooms[i].IsActive = false
	}
	res.Version++
	r.reservations[res.ID] = res
	return res, nil
}

func TestCriticalReservationRules(t *testing.T) {
	ctx := context.Background()
	repo := newFakeReservationRepo()
	svc := application.NewService(repo, nil)

	// 1. Maintenance room cannot be allocated
	if _, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		GuestID:       "g-1",
		CheckInDate:   "2026-12-05",
		CheckOutDate:  "2026-12-07",
		RoomIDs:       []string{"room-102"},
		Adults:        2,
		BookingSource: domain.SourceWalkIn,
	}); !errors.Is(err, domain.ErrRoomNotAllocatable) {
		t.Fatalf("expected ErrRoomNotAllocatable for maintenance room, got %v", err)
	}

	// 2. First reservation succeeds
	first, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		GuestID:       "g-1",
		CheckInDate:   "2026-12-05",
		CheckOutDate:  "2026-12-07",
		RoomIDs:       []string{"room-101"},
		Adults:        2,
		BookingSource: domain.SourcePhone,
	})
	if err != nil {
		t.Fatalf("first reservation failed: %v", err)
	}

	// 3. Overlapping reservation for the same room MUST fail
	if _, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		GuestID:       "g-2",
		CheckInDate:   "2026-12-06",
		CheckOutDate:  "2026-12-08",
		RoomIDs:       []string{"room-101"},
		Adults:        1,
		BookingSource: domain.SourceWebsite,
	}); !errors.Is(err, domain.ErrRoomUnavailable) {
		t.Fatalf("expected ErrRoomUnavailable for overlapping reservation, got %v", err)
	}

	// 4. Same-day checkout/check-in [Dec 7, Dec 9) succeeds under half-open rule
	if _, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		GuestID:       "g-2",
		CheckInDate:   "2026-12-07",
		CheckOutDate:  "2026-12-09",
		RoomIDs:       []string{"room-101"},
		Adults:        2,
		BookingSource: domain.SourceWalkIn,
	}); err != nil {
		t.Fatalf("expected same-day checkout/check-in to succeed, got %v", err)
	}

	// 5. Cancelled reservation releases room for rebooking
	if _, err := svc.CancelReservation(ctx, application.CancelReservationCommand{
		ReservationID:   first.ID,
		Reason:          "Guest changed travel plans",
		ActorUserID:     "staff-1",
		ExpectedVersion: first.Version,
	}); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if _, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
		GuestID:       "g-3",
		CheckInDate:   "2026-12-05",
		CheckOutDate:  "2026-12-07",
		RoomIDs:       []string{"room-101"},
		Adults:        2,
		BookingSource: domain.SourceWalkIn,
	}); err != nil {
		t.Fatalf("expected cancelled slot to be rebookable, got %v", err)
	}

	// 6. Concurrent requests for the same room cannot oversell
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateReservation(ctx, application.CreateReservationCommand{
				GuestID:       fmt.Sprintf("concurrent-%d", idx),
				CheckInDate:   "2026-12-20",
				CheckOutDate:  "2026-12-22",
				RoomIDs:       []string{"room-101"},
				Adults:        1,
				BookingSource: domain.SourceWalkIn,
			})
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("expected exactly 1 concurrent booking to succeed, got %d", successes)
	}
}

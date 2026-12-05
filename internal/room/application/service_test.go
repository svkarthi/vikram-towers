package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/vikram-towers/hotel-management/internal/room/application"
	"github.com/vikram-towers/hotel-management/internal/room/domain"
)

type fakeRoomRepo struct {
	types map[string]domain.RoomType
	rooms map[string]domain.Room
	seq   int
}

func newFakeRoomRepo() *fakeRoomRepo {
	return &fakeRoomRepo{
		types: make(map[string]domain.RoomType),
		rooms: make(map[string]domain.Room),
	}
}

func (r *fakeRoomRepo) ListRoomTypes(_ context.Context, includeInactive bool) ([]domain.RoomType, error) {
	var out []domain.RoomType
	for _, rt := range r.types {
		if includeInactive || rt.IsActive {
			out = append(out, rt)
		}
	}
	return out, nil
}
func (r *fakeRoomRepo) GetRoomTypeByID(_ context.Context, id string) (domain.RoomType, error) {
	rt, ok := r.types[id]
	if !ok {
		return domain.RoomType{}, domain.ErrRoomTypeNotFound
	}
	return rt, nil
}
func (r *fakeRoomRepo) CreateRoomType(_ context.Context, rt domain.RoomType) (domain.RoomType, error) {
	r.seq++
	rt.ID = fmt.Sprintf("rt-%d", r.seq)
	rt.Version = 1
	r.types[rt.ID] = rt
	return rt, nil
}
func (r *fakeRoomRepo) UpdateRoomType(_ context.Context, rt domain.RoomType, expectedVersion int) (domain.RoomType, error) {
	existing, ok := r.types[rt.ID]
	if !ok {
		return domain.RoomType{}, domain.ErrRoomTypeNotFound
	}
	if existing.Version != expectedVersion {
		return domain.RoomType{}, domain.ErrConflict
	}
	rt.Version = existing.Version + 1
	r.types[rt.ID] = rt
	return rt, nil
}
func (r *fakeRoomRepo) ListRooms(_ context.Context, filter application.RoomFilter) ([]domain.Room, error) {
	var out []domain.Room
	for _, rm := range r.rooms {
		if !filter.IncludeInactive && !rm.IsActive {
			continue
		}
		if filter.Status != nil && rm.OperationalStatus != *filter.Status {
			continue
		}
		if filter.RoomTypeID != "" && rm.RoomTypeID != filter.RoomTypeID {
			continue
		}
		out = append(out, rm)
	}
	return out, nil
}
func (r *fakeRoomRepo) GetRoomByID(_ context.Context, id string) (domain.Room, error) {
	rm, ok := r.rooms[id]
	if !ok {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	return rm, nil
}
func (r *fakeRoomRepo) CreateRoom(_ context.Context, rm domain.Room) (domain.Room, error) {
	r.seq++
	rm.ID = fmt.Sprintf("rm-%d", r.seq)
	rm.Version = 1
	r.rooms[rm.ID] = rm
	return rm, nil
}
func (r *fakeRoomRepo) UpdateRoom(_ context.Context, rm domain.Room, expectedVersion int) (domain.Room, error) {
	existing, ok := r.rooms[rm.ID]
	if !ok {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	if existing.Version != expectedVersion {
		return domain.Room{}, domain.ErrConflict
	}
	rm.OperationalStatus = existing.OperationalStatus
	rm.Version = existing.Version + 1
	r.rooms[rm.ID] = rm
	return rm, nil
}
func (r *fakeRoomRepo) UpdateRoomStatus(_ context.Context, roomID string, newStatus domain.OperationalStatus, _ string, _ string, expectedVersion int) (domain.Room, error) {
	existing, ok := r.rooms[roomID]
	if !ok {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	if existing.Version != expectedVersion {
		return domain.Room{}, domain.ErrConflict
	}
	existing.OperationalStatus = newStatus
	existing.Version++
	r.rooms[roomID] = existing
	return existing, nil
}

func TestRoomService_CreateAndStatusTransitions(t *testing.T) {
	ctx := context.Background()
	svc := application.NewService(newFakeRoomRepo())

	rt, err := svc.CreateRoomType(ctx, application.CreateRoomTypeCommand{
		Name:            "Deluxe AC",
		MaxAdults:       2,
		MaxChildren:     1,
		BaseTariffPaise: 350000,
	})
	if err != nil {
		t.Fatalf("create room type: %v", err)
	}
	if rt.CurrencyCode != "INR" {
		t.Fatalf("expected default INR, got %q", rt.CurrencyCode)
	}

	rm, err := svc.CreateRoom(ctx, application.CreateRoomCommand{
		RoomNumber: "101",
		Floor:      "1",
		RoomTypeID: rt.ID,
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if rm.OperationalStatus != domain.StatusAvailable {
		t.Fatalf("expected default available status, got %q", rm.OperationalStatus)
	}

	updated, err := svc.UpdateRoomStatus(ctx, application.UpdateRoomStatusCommand{
		RoomID:          rm.ID,
		NewStatus:       domain.StatusCleaning,
		Reason:          "Turnover",
		ActorUserID:     "hk-1",
		ExpectedVersion: rm.Version,
	})
	if err != nil {
		t.Fatalf("update status: %v", err)
	}
	if updated.OperationalStatus != domain.StatusCleaning || updated.Version != 2 {
		t.Fatalf("unexpected updated room: %+v", updated)
	}

	if _, err := svc.UpdateRoomStatus(ctx, application.UpdateRoomStatusCommand{
		RoomID:          rm.ID,
		NewStatus:       domain.OperationalStatus("invalid_status"),
		ExpectedVersion: updated.Version,
	}); !errors.Is(err, domain.ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
}

package application

import (
	"context"

	"github.com/vikram-towers/hotel-management/internal/room/domain"
)

// RoomFilter narrows room listings.
type RoomFilter struct {
	Status          *domain.OperationalStatus
	RoomTypeID      string
	IncludeInactive bool
}

// Repository persists room types, rooms, and operational status transitions.
type Repository interface {
	ListRoomTypes(ctx context.Context, includeInactive bool) ([]domain.RoomType, error)
	GetRoomTypeByID(ctx context.Context, id string) (domain.RoomType, error)
	CreateRoomType(ctx context.Context, rt domain.RoomType) (domain.RoomType, error)
	UpdateRoomType(ctx context.Context, rt domain.RoomType, expectedVersion int) (domain.RoomType, error)

	ListRooms(ctx context.Context, filter RoomFilter) ([]domain.Room, error)
	GetRoomByID(ctx context.Context, id string) (domain.Room, error)
	CreateRoom(ctx context.Context, rm domain.Room) (domain.Room, error)
	UpdateRoom(ctx context.Context, rm domain.Room, expectedVersion int) (domain.Room, error)
	UpdateRoomStatus(ctx context.Context, roomID string, newStatus domain.OperationalStatus, reason, actorUserID string, expectedVersion int) (domain.Room, error)
}

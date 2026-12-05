package application

import (
	"context"
	"time"

	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
)

type ListFilter struct {
	Status *domain.Status
	Query  string
	From   *time.Time
	To     *time.Time
	Limit  int
	Offset int
}

type CreateParams struct {
	ConfirmationNo string
	GuestID        string
	CheckInDate    time.Time
	CheckOutDate   time.Time
	RoomIDs        []string
	Adults         int
	Children       int
	BookingSource  domain.BookingSource
	Status         domain.Status
	DiscountPaise  int64
	Notes          string
	ActorUserID    string
}

type ModifyParams struct {
	ReservationID   string
	CheckInDate     time.Time
	CheckOutDate    time.Time
	Adults          int
	Children        int
	DiscountPaise   int64
	Notes           string
	ActorUserID     string
	ExpectedVersion int
}

// Repository handles transactional reservation persistence and availability queries.
type Repository interface {
	FindAvailableRooms(ctx context.Context, checkIn, checkOut time.Time, roomTypeID string) ([]domain.AvailableRoom, error)
	List(ctx context.Context, filter ListFilter) ([]domain.Reservation, error)
	GetByID(ctx context.Context, id string) (domain.Reservation, error)
	Create(ctx context.Context, params CreateParams) (domain.Reservation, error)
	Modify(ctx context.Context, params ModifyParams) (domain.Reservation, error)
	Cancel(ctx context.Context, id, reason, actorUserID string, expectedVersion int) (domain.Reservation, error)
}

// AuditEvent captures reservation mutations for the audit log.
type AuditEvent struct {
	ActorUserID *string
	Action      string
	EntityType  string
	EntityID    string
	Metadata    map[string]any
	IPAddress   string
}

// AuditRecorder persists reservation audit events.
type AuditRecorder interface {
	RecordReservationEvent(ctx context.Context, event AuditEvent) error
}

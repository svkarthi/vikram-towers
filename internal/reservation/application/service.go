package application

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
)

type CreateReservationCommand struct {
	GuestID       string
	CheckInDate   string
	CheckOutDate  string
	RoomIDs       []string
	Adults        int
	Children      int
	BookingSource domain.BookingSource
	DiscountPaise int64
	Notes         string
	ActorUserID   string
	AllowDiscount bool
	IPAddress     string
}

type ModifyReservationCommand struct {
	ReservationID   string
	CheckInDate     string
	CheckOutDate    string
	Adults          int
	Children        int
	DiscountPaise   int64
	Notes           string
	ActorUserID     string
	AllowDiscount   bool
	ExpectedVersion int
	IPAddress       string
}

type CancelReservationCommand struct {
	ReservationID   string
	Reason          string
	ActorUserID     string
	ExpectedVersion int
	IPAddress       string
}

// Service implements availability search and reservation lifecycle use cases.
type Service struct {
	repo  Repository
	audit AuditRecorder
	now   func() time.Time
}

// NewService constructs a reservation Service with explicit ports.
func NewService(repo Repository, audit AuditRecorder) *Service {
	return &Service{
		repo:  repo,
		audit: audit,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) SearchAvailability(ctx context.Context, rawCheckIn, rawCheckOut, roomTypeID string) ([]domain.AvailableRoom, error) {
	checkIn, err := domain.ParseDate(rawCheckIn)
	if err != nil {
		return nil, err
	}
	checkOut, err := domain.ParseDate(rawCheckOut)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidateDateRange(checkIn, checkOut); err != nil {
		return nil, err
	}
	return s.repo.FindAvailableRooms(ctx, checkIn, checkOut, strings.TrimSpace(roomTypeID))
}

func (s *Service) ListReservations(ctx context.Context, filter ListFilter) ([]domain.Reservation, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, domain.ErrInvalidInput
	}
	filter.Query = strings.TrimSpace(filter.Query)
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.repo.List(ctx, filter)
}

func (s *Service) GetReservation(ctx context.Context, id string) (domain.Reservation, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Reservation{}, domain.ErrInvalidInput
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) CreateReservation(ctx context.Context, cmd CreateReservationCommand) (domain.Reservation, error) {
	if strings.TrimSpace(cmd.GuestID) == "" || cmd.Adults < 1 || cmd.Children < 0 || cmd.DiscountPaise < 0 {
		return domain.Reservation{}, domain.ErrInvalidInput
	}
	if cmd.DiscountPaise > 0 && !cmd.AllowDiscount {
		return domain.Reservation{}, domain.ErrDiscountForbidden
	}

	source := cmd.BookingSource
	if source == "" {
		source = domain.SourceWalkIn
	}
	if !source.IsValid() {
		return domain.Reservation{}, domain.ErrInvalidInput
	}

	checkIn, err := domain.ParseDate(cmd.CheckInDate)
	if err != nil {
		return domain.Reservation{}, err
	}
	checkOut, err := domain.ParseDate(cmd.CheckOutDate)
	if err != nil {
		return domain.Reservation{}, err
	}
	if err := domain.ValidateDateRange(checkIn, checkOut); err != nil {
		return domain.Reservation{}, err
	}

	roomIDs := deduplicateNonEmpty(cmd.RoomIDs)
	if len(roomIDs) == 0 {
		return domain.Reservation{}, domain.ErrInvalidInput
	}

	confNo, err := domain.GenerateConfirmationNo(s.now())
	if err != nil {
		return domain.Reservation{}, err
	}

	created, err := s.repo.Create(ctx, CreateParams{
		ConfirmationNo: confNo,
		GuestID:        cmd.GuestID,
		CheckInDate:    checkIn,
		CheckOutDate:   checkOut,
		RoomIDs:        roomIDs,
		Adults:         cmd.Adults,
		Children:       cmd.Children,
		BookingSource:  source,
		Status:         domain.StatusConfirmed,
		DiscountPaise:  cmd.DiscountPaise,
		Notes:          strings.TrimSpace(cmd.Notes),
		ActorUserID:    cmd.ActorUserID,
	})
	if err != nil {
		return domain.Reservation{}, err
	}

	s.recordAudit(ctx, cmd.ActorUserID, "reservation.created", created.ID, map[string]any{
		"confirmation_no": created.ConfirmationNo,
		"source":          created.BookingSource,
		"discount_paise":  created.DiscountPaise,
		"rooms":           len(created.Rooms),
	}, cmd.IPAddress)
	return created, nil
}

func (s *Service) ModifyReservation(ctx context.Context, cmd ModifyReservationCommand) (domain.Reservation, error) {
	if strings.TrimSpace(cmd.ReservationID) == "" || cmd.Adults < 1 || cmd.Children < 0 || cmd.DiscountPaise < 0 || cmd.ExpectedVersion < 1 {
		return domain.Reservation{}, domain.ErrInvalidInput
	}
	existing, err := s.repo.GetByID(ctx, cmd.ReservationID)
	if err != nil {
		return domain.Reservation{}, err
	}
	if !existing.Status.CanModify() {
		return domain.Reservation{}, domain.ErrInvalidTransition
	}
	if cmd.DiscountPaise != existing.DiscountPaise && cmd.DiscountPaise > 0 && !cmd.AllowDiscount {
		return domain.Reservation{}, domain.ErrDiscountForbidden
	}

	checkIn, err := domain.ParseDate(cmd.CheckInDate)
	if err != nil {
		return domain.Reservation{}, err
	}
	checkOut, err := domain.ParseDate(cmd.CheckOutDate)
	if err != nil {
		return domain.Reservation{}, err
	}
	if err := domain.ValidateDateRange(checkIn, checkOut); err != nil {
		return domain.Reservation{}, err
	}

	updated, err := s.repo.Modify(ctx, ModifyParams{
		ReservationID:   cmd.ReservationID,
		CheckInDate:     checkIn,
		CheckOutDate:    checkOut,
		Adults:          cmd.Adults,
		Children:        cmd.Children,
		DiscountPaise:   cmd.DiscountPaise,
		Notes:           strings.TrimSpace(cmd.Notes),
		ActorUserID:     cmd.ActorUserID,
		ExpectedVersion: cmd.ExpectedVersion,
	})
	if err != nil {
		return domain.Reservation{}, err
	}

	s.recordAudit(ctx, cmd.ActorUserID, "reservation.modified", updated.ID, map[string]any{
		"check_in":       cmd.CheckInDate,
		"check_out":      cmd.CheckOutDate,
		"discount_paise": updated.DiscountPaise,
	}, cmd.IPAddress)
	return updated, nil
}

func (s *Service) CancelReservation(ctx context.Context, cmd CancelReservationCommand) (domain.Reservation, error) {
	reason := strings.TrimSpace(cmd.Reason)
	if strings.TrimSpace(cmd.ReservationID) == "" || reason == "" || cmd.ExpectedVersion < 1 {
		return domain.Reservation{}, domain.ErrInvalidInput
	}
	existing, err := s.repo.GetByID(ctx, cmd.ReservationID)
	if err != nil {
		return domain.Reservation{}, err
	}
	if !existing.Status.CanCancel() {
		return domain.Reservation{}, domain.ErrInvalidTransition
	}

	cancelled, err := s.repo.Cancel(ctx, cmd.ReservationID, reason, cmd.ActorUserID, cmd.ExpectedVersion)
	if err != nil {
		return domain.Reservation{}, err
	}

	s.recordAudit(ctx, cmd.ActorUserID, "reservation.cancelled", cancelled.ID, map[string]any{
		"reason": reason,
	}, cmd.IPAddress)
	return cancelled, nil
}

func (s *Service) recordAudit(ctx context.Context, actorUserID, action, entityID string, metadata map[string]any, ip string) {
	if s.audit == nil {
		return
	}
	var actor *string
	if actorUserID != "" {
		actor = &actorUserID
	}
	_ = s.audit.RecordReservationEvent(ctx, AuditEvent{
		ActorUserID: actor,
		Action:      action,
		EntityType:  "reservation",
		EntityID:    entityID,
		Metadata:    metadata,
		IPAddress:   ip,
	})
}

func deduplicateNonEmpty(items []string) []string {
	var out []string
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" && !slices.Contains(out, trimmed) {
			out = append(out, trimmed)
		}
	}
	return out
}

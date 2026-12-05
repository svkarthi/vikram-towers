package application

import (
	"context"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/stay/domain"
)

type CheckInCommand struct {
	ReservationID string
	Notes         string
	ActorUserID   string
	IPAddress     string
}

type CheckOutCommand struct {
	ReservationID      string
	Notes              string
	SettlementOverride bool
	ActorUserID        string
	IPAddress          string
}

// Repository executes transactional stay check-in and check-out operations.
type Repository interface {
	CheckIn(ctx context.Context, reservationID, notes, actorUserID string) (domain.Stay, error)
	CheckOut(ctx context.Context, reservationID, notes string, settlementOverride bool, actorUserID string) (domain.Stay, error)
	ListStays(ctx context.Context, activeOnly bool) ([]domain.Stay, error)
}

type AuditEvent struct {
	ActorUserID *string
	Action      string
	EntityType  string
	EntityID    string
	Metadata    map[string]any
	IPAddress   string
}

type AuditRecorder interface {
	RecordStayEvent(ctx context.Context, event AuditEvent) error
}

// Service implements check-in, check-out, and stay listing use cases.
type Service struct {
	repo  Repository
	audit AuditRecorder
}

// NewService constructs a stay Service with explicit ports.
func NewService(repo Repository, audit AuditRecorder) *Service {
	return &Service{repo: repo, audit: audit}
}

func (s *Service) CheckIn(ctx context.Context, cmd CheckInCommand) (domain.Stay, error) {
	if strings.TrimSpace(cmd.ReservationID) == "" {
		return domain.Stay{}, domain.ErrInvalidInput
	}
	stay, err := s.repo.CheckIn(ctx, cmd.ReservationID, strings.TrimSpace(cmd.Notes), cmd.ActorUserID)
	if err != nil {
		return domain.Stay{}, err
	}
	s.recordAudit(ctx, cmd.ActorUserID, "stay.checked_in", stay.ID, map[string]any{
		"reservation_id": stay.ReservationID,
		"rooms":          stay.RoomNumbers,
	}, cmd.IPAddress)
	return stay, nil
}

func (s *Service) CheckOut(ctx context.Context, cmd CheckOutCommand) (domain.Stay, error) {
	if strings.TrimSpace(cmd.ReservationID) == "" {
		return domain.Stay{}, domain.ErrInvalidInput
	}
	stay, err := s.repo.CheckOut(ctx, cmd.ReservationID, strings.TrimSpace(cmd.Notes), cmd.SettlementOverride, cmd.ActorUserID)
	if err != nil {
		return domain.Stay{}, err
	}
	s.recordAudit(ctx, cmd.ActorUserID, "stay.checked_out", stay.ID, map[string]any{
		"reservation_id":      stay.ReservationID,
		"rooms":               stay.RoomNumbers,
		"settlement_override": stay.SettlementOverride,
	}, cmd.IPAddress)
	return stay, nil
}

func (s *Service) ListStays(ctx context.Context, activeOnly bool) ([]domain.Stay, error) {
	return s.repo.ListStays(ctx, activeOnly)
}

func (s *Service) recordAudit(ctx context.Context, actorUserID, action, entityID string, metadata map[string]any, ip string) {
	if s.audit == nil {
		return
	}
	var actor *string
	if actorUserID != "" {
		actor = &actorUserID
	}
	_ = s.audit.RecordStayEvent(ctx, AuditEvent{
		ActorUserID: actor,
		Action:      action,
		EntityType:  "stay",
		EntityID:    entityID,
		Metadata:    metadata,
		IPAddress:   ip,
	})
}

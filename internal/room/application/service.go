package application

import (
	"context"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/room/domain"
)

type CreateRoomTypeCommand struct {
	Name            string
	Description     string
	MaxAdults       int
	MaxChildren     int
	BaseTariffPaise int64
	CurrencyCode    string
}

type UpdateRoomTypeCommand struct {
	ID              string
	Name            string
	Description     string
	MaxAdults       int
	MaxChildren     int
	BaseTariffPaise int64
	CurrencyCode    string
	IsActive        bool
	ExpectedVersion int
}

type CreateRoomCommand struct {
	RoomNumber        string
	Floor             string
	RoomTypeID        string
	OperationalStatus domain.OperationalStatus
	Notes             string
}

type UpdateRoomCommand struct {
	ID              string
	RoomNumber      string
	Floor           string
	RoomTypeID      string
	Notes           string
	IsActive        bool
	ExpectedVersion int
}

type UpdateRoomStatusCommand struct {
	RoomID          string
	NewStatus       domain.OperationalStatus
	Reason          string
	ActorUserID     string
	ExpectedVersion int
}

// Service implements room type and physical room management use cases.
type Service struct {
	repo Repository
}

// NewService constructs a room Service with an explicit repository port.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListRoomTypes(ctx context.Context, includeInactive bool) ([]domain.RoomType, error) {
	return s.repo.ListRoomTypes(ctx, includeInactive)
}

func (s *Service) CreateRoomType(ctx context.Context, cmd CreateRoomTypeCommand) (domain.RoomType, error) {
	name, currency, err := domain.ValidateRoomTypeInput(cmd.Name, cmd.MaxAdults, cmd.MaxChildren, cmd.BaseTariffPaise, cmd.CurrencyCode)
	if err != nil {
		return domain.RoomType{}, err
	}
	return s.repo.CreateRoomType(ctx, domain.RoomType{
		Name:            name,
		Description:     strings.TrimSpace(cmd.Description),
		MaxAdults:       cmd.MaxAdults,
		MaxChildren:     cmd.MaxChildren,
		BaseTariffPaise: cmd.BaseTariffPaise,
		CurrencyCode:    currency,
		IsActive:        true,
	})
}

func (s *Service) UpdateRoomType(ctx context.Context, cmd UpdateRoomTypeCommand) (domain.RoomType, error) {
	if cmd.ID == "" || cmd.ExpectedVersion < 1 {
		return domain.RoomType{}, domain.ErrInvalidInput
	}
	name, currency, err := domain.ValidateRoomTypeInput(cmd.Name, cmd.MaxAdults, cmd.MaxChildren, cmd.BaseTariffPaise, cmd.CurrencyCode)
	if err != nil {
		return domain.RoomType{}, err
	}
	return s.repo.UpdateRoomType(ctx, domain.RoomType{
		ID:              cmd.ID,
		Name:            name,
		Description:     strings.TrimSpace(cmd.Description),
		MaxAdults:       cmd.MaxAdults,
		MaxChildren:     cmd.MaxChildren,
		BaseTariffPaise: cmd.BaseTariffPaise,
		CurrencyCode:    currency,
		IsActive:        cmd.IsActive,
	}, cmd.ExpectedVersion)
}

func (s *Service) ListRooms(ctx context.Context, filter RoomFilter) ([]domain.Room, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}
	return s.repo.ListRooms(ctx, filter)
}

func (s *Service) GetRoom(ctx context.Context, id string) (domain.Room, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Room{}, domain.ErrInvalidInput
	}
	return s.repo.GetRoomByID(ctx, id)
}

func (s *Service) CreateRoom(ctx context.Context, cmd CreateRoomCommand) (domain.Room, error) {
	roomNumber := strings.TrimSpace(cmd.RoomNumber)
	if roomNumber == "" || strings.TrimSpace(cmd.RoomTypeID) == "" {
		return domain.Room{}, domain.ErrInvalidInput
	}
	status := cmd.OperationalStatus
	if status == "" {
		status = domain.StatusAvailable
	}
	if !status.IsValid() {
		return domain.Room{}, domain.ErrInvalidStatus
	}
	if _, err := s.repo.GetRoomTypeByID(ctx, cmd.RoomTypeID); err != nil {
		return domain.Room{}, err
	}
	return s.repo.CreateRoom(ctx, domain.Room{
		RoomNumber:        roomNumber,
		Floor:             strings.TrimSpace(cmd.Floor),
		RoomTypeID:        cmd.RoomTypeID,
		OperationalStatus: status,
		Notes:             strings.TrimSpace(cmd.Notes),
		IsActive:          true,
	})
}

func (s *Service) UpdateRoom(ctx context.Context, cmd UpdateRoomCommand) (domain.Room, error) {
	roomNumber := strings.TrimSpace(cmd.RoomNumber)
	if cmd.ID == "" || roomNumber == "" || cmd.RoomTypeID == "" || cmd.ExpectedVersion < 1 {
		return domain.Room{}, domain.ErrInvalidInput
	}
	if _, err := s.repo.GetRoomTypeByID(ctx, cmd.RoomTypeID); err != nil {
		return domain.Room{}, err
	}
	return s.repo.UpdateRoom(ctx, domain.Room{
		ID:         cmd.ID,
		RoomNumber: roomNumber,
		Floor:      strings.TrimSpace(cmd.Floor),
		RoomTypeID: cmd.RoomTypeID,
		Notes:      strings.TrimSpace(cmd.Notes),
		IsActive:   cmd.IsActive,
	}, cmd.ExpectedVersion)
}

func (s *Service) UpdateRoomStatus(ctx context.Context, cmd UpdateRoomStatusCommand) (domain.Room, error) {
	if cmd.RoomID == "" || cmd.ExpectedVersion < 1 {
		return domain.Room{}, domain.ErrInvalidInput
	}
	if !cmd.NewStatus.IsValid() {
		return domain.Room{}, domain.ErrInvalidStatus
	}
	return s.repo.UpdateRoomStatus(ctx, cmd.RoomID, cmd.NewStatus, strings.TrimSpace(cmd.Reason), cmd.ActorUserID, cmd.ExpectedVersion)
}

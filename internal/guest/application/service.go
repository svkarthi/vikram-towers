package application

import (
	"context"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/guest/domain"
)

// SearchFilter specifies guest search and pagination parameters.
type SearchFilter struct {
	Query  string
	Limit  int
	Offset int
}

// Repository persists and searches guest profiles.
type Repository interface {
	Search(ctx context.Context, filter SearchFilter) ([]domain.Guest, error)
	GetByID(ctx context.Context, id string) (domain.Guest, error)
	Create(ctx context.Context, guest domain.Guest) (domain.Guest, error)
	Update(ctx context.Context, guest domain.Guest, expectedVersion int) (domain.Guest, error)
}

type CreateGuestCommand struct {
	FullName    string
	Phone       string
	Email       string
	Address     string
	Nationality string
	IDDocType   string
	IDDocNumber string
	Notes       string
}

type UpdateGuestCommand struct {
	ID              string
	FullName        string
	Phone           string
	Email           string
	Address         string
	Nationality     string
	IDDocType       string
	IDDocNumber     string
	Notes           string
	ExpectedVersion int
}

// Service implements guest registry use cases.
type Service struct {
	repo Repository
}

// NewService constructs a guest Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SearchGuests(ctx context.Context, filter SearchFilter) ([]domain.Guest, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 25
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	return s.repo.Search(ctx, filter)
}

func (s *Service) GetGuest(ctx context.Context, id string) (domain.Guest, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Guest{}, domain.ErrInvalidInput
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) CreateGuest(ctx context.Context, cmd CreateGuestCommand) (domain.Guest, error) {
	ref, err := domain.GenerateGuestRef()
	if err != nil {
		return domain.Guest{}, err
	}
	normalized, err := domain.ValidateAndNormalize(domain.Guest{
		GuestRef:    ref,
		FullName:    cmd.FullName,
		Phone:       cmd.Phone,
		Email:       cmd.Email,
		Address:     cmd.Address,
		Nationality: cmd.Nationality,
		IDDocType:   cmd.IDDocType,
		IDDocMasked: cmd.IDDocNumber,
		Notes:       cmd.Notes,
	})
	if err != nil {
		return domain.Guest{}, err
	}
	return s.repo.Create(ctx, normalized)
}

func (s *Service) UpdateGuest(ctx context.Context, cmd UpdateGuestCommand) (domain.Guest, error) {
	if cmd.ID == "" || cmd.ExpectedVersion < 1 {
		return domain.Guest{}, domain.ErrInvalidInput
	}
	normalized, err := domain.ValidateAndNormalize(domain.Guest{
		ID:          cmd.ID,
		FullName:    cmd.FullName,
		Phone:       cmd.Phone,
		Email:       cmd.Email,
		Address:     cmd.Address,
		Nationality: cmd.Nationality,
		IDDocType:   cmd.IDDocType,
		IDDocMasked: cmd.IDDocNumber,
		Notes:       cmd.Notes,
	})
	if err != nil {
		return domain.Guest{}, err
	}
	return s.repo.Update(ctx, normalized, cmd.ExpectedVersion)
}

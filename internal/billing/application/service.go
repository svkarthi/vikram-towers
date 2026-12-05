package application

import (
	"context"
	"strings"
	"time"

	"github.com/vikram-towers/hotel-management/internal/billing/domain"
)

type AddItemCommand struct {
	InvoiceID      string
	ItemType       domain.ItemType
	Description    string
	Quantity       int
	UnitPricePaise int64
}

type RecordPaymentCommand struct {
	InvoiceID         string
	AmountPaise       int64
	PaymentMethod     domain.PaymentMethod
	ExternalReference string
	Notes             string
	ActorUserID       string
	IPAddress         string
}

type RefundPaymentCommand struct {
	PaymentID   string
	AmountPaise int64
	Reason      string
	ActorUserID string
	IPAddress   string
}

type UpdateSettingsCommand struct {
	HotelName          string
	Address            string
	Phone              string
	Email              string
	Timezone           string
	CurrencyCode       string
	CheckInTime        string
	CheckOutTime       string
	InvoicePrefix      string
	TaxRateBps         int
	TaxLabel           string
	CancellationPolicy string
	ExpectedVersion    int
	ActorUserID        string
	IPAddress          string
}

type Repository interface {
	GetSettings(ctx context.Context) (domain.HotelSettings, error)
	UpdateSettings(ctx context.Context, cmd UpdateSettingsCommand) (domain.HotelSettings, error)

	ListInvoices(ctx context.Context, status string) ([]domain.Invoice, error)
	GetInvoiceByID(ctx context.Context, id string) (domain.Invoice, error)
	GenerateInvoiceForReservation(ctx context.Context, reservationID string) (domain.Invoice, error)
	AddInvoiceItem(ctx context.Context, cmd AddItemCommand) (domain.Invoice, error)
	RecordPayment(ctx context.Context, cmd RecordPaymentCommand) (domain.Invoice, domain.Payment, error)
	RefundPayment(ctx context.Context, cmd RefundPaymentCommand) (domain.Invoice, domain.PaymentRefund, error)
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
	RecordBillingEvent(ctx context.Context, event AuditEvent) error
}

type Service struct {
	repo  Repository
	audit AuditRecorder
}

func NewService(repo Repository, audit AuditRecorder) *Service {
	return &Service{repo: repo, audit: audit}
}

func (s *Service) GetSettings(ctx context.Context) (domain.HotelSettings, error) {
	return s.repo.GetSettings(ctx)
}

func (s *Service) UpdateSettings(ctx context.Context, cmd UpdateSettingsCommand) (domain.HotelSettings, error) {
	cmd.HotelName = strings.TrimSpace(cmd.HotelName)
	cmd.Timezone = strings.TrimSpace(cmd.Timezone)
	cmd.CurrencyCode = strings.ToUpper(strings.TrimSpace(cmd.CurrencyCode))
	cmd.InvoicePrefix = strings.ToUpper(strings.TrimSpace(cmd.InvoicePrefix))
	cmd.TaxLabel = strings.TrimSpace(cmd.TaxLabel)

	if cmd.HotelName == "" || cmd.ExpectedVersion < 1 || cmd.TaxRateBps < 0 || cmd.TaxRateBps > 5000 || len(cmd.CurrencyCode) != 3 || cmd.InvoicePrefix == "" {
		return domain.HotelSettings{}, domain.ErrInvalidInput
	}
	if _, err := time.LoadLocation(cmd.Timezone); err != nil {
		return domain.HotelSettings{}, domain.ErrInvalidInput
	}
	if cmd.TaxLabel == "" {
		cmd.TaxLabel = "Tax"
	}

	updated, err := s.repo.UpdateSettings(ctx, cmd)
	if err != nil {
		return domain.HotelSettings{}, err
	}
	s.recordAudit(ctx, cmd.ActorUserID, "settings.updated", "hotel_settings", "1", map[string]any{
		"hotel_name":   updated.HotelName,
		"tax_rate_bps": updated.TaxRateBps,
	}, cmd.IPAddress)
	return updated, nil
}

func (s *Service) ListInvoices(ctx context.Context, status string) ([]domain.Invoice, error) {
	return s.repo.ListInvoices(ctx, status)
}

func (s *Service) GetInvoice(ctx context.Context, id string) (domain.Invoice, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Invoice{}, domain.ErrInvalidInput
	}
	return s.repo.GetInvoiceByID(ctx, id)
}

func (s *Service) GenerateInvoiceForReservation(ctx context.Context, reservationID string) (domain.Invoice, error) {
	if strings.TrimSpace(reservationID) == "" {
		return domain.Invoice{}, domain.ErrInvalidInput
	}
	return s.repo.GenerateInvoiceForReservation(ctx, reservationID)
}

func (s *Service) AddInvoiceItem(ctx context.Context, cmd AddItemCommand) (domain.Invoice, error) {
	cmd.Description = strings.TrimSpace(cmd.Description)
	if strings.TrimSpace(cmd.InvoiceID) == "" || cmd.Description == "" || cmd.Quantity < 1 || cmd.UnitPricePaise < 0 {
		return domain.Invoice{}, domain.ErrInvalidInput
	}
	if cmd.ItemType == "" {
		cmd.ItemType = domain.ItemOther
	}
	if !cmd.ItemType.IsValid() {
		return domain.Invoice{}, domain.ErrInvalidInput
	}
	return s.repo.AddInvoiceItem(ctx, cmd)
}

func (s *Service) RecordPayment(ctx context.Context, cmd RecordPaymentCommand) (domain.Invoice, domain.Payment, error) {
	if strings.TrimSpace(cmd.InvoiceID) == "" || cmd.AmountPaise <= 0 {
		return domain.Invoice{}, domain.Payment{}, domain.ErrInvalidInput
	}
	if cmd.PaymentMethod == "" {
		cmd.PaymentMethod = domain.MethodCash
	}
	if !cmd.PaymentMethod.IsValid() {
		return domain.Invoice{}, domain.Payment{}, domain.ErrInvalidInput
	}
	cmd.ExternalReference = strings.TrimSpace(cmd.ExternalReference)
	cmd.Notes = strings.TrimSpace(cmd.Notes)

	inv, pay, err := s.repo.RecordPayment(ctx, cmd)
	if err != nil {
		return domain.Invoice{}, domain.Payment{}, err
	}
	s.recordAudit(ctx, cmd.ActorUserID, "payment.recorded", "payment", pay.ID, map[string]any{
		"invoice_id":     inv.ID,
		"amount_paise":   pay.AmountPaise,
		"payment_method": pay.PaymentMethod,
	}, cmd.IPAddress)
	return inv, pay, nil
}

func (s *Service) RefundPayment(ctx context.Context, cmd RefundPaymentCommand) (domain.Invoice, domain.PaymentRefund, error) {
	cmd.Reason = strings.TrimSpace(cmd.Reason)
	if strings.TrimSpace(cmd.PaymentID) == "" || cmd.AmountPaise <= 0 || cmd.Reason == "" {
		return domain.Invoice{}, domain.PaymentRefund{}, domain.ErrInvalidInput
	}

	inv, ref, err := s.repo.RefundPayment(ctx, cmd)
	if err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, err
	}
	s.recordAudit(ctx, cmd.ActorUserID, "payment.refunded", "payment_refund", ref.ID, map[string]any{
		"payment_id":   ref.PaymentID,
		"invoice_id":   inv.ID,
		"amount_paise": ref.AmountPaise,
		"reason":       ref.Reason,
	}, cmd.IPAddress)
	return inv, ref, nil
}

func (s *Service) recordAudit(ctx context.Context, actorUserID, action, entityType, entityID string, metadata map[string]any, ip string) {
	if s.audit == nil {
		return
	}
	var actor *string
	if actorUserID != "" {
		actor = &actorUserID
	}
	_ = s.audit.RecordBillingEvent(ctx, AuditEvent{
		ActorUserID: actor,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Metadata:    metadata,
		IPAddress:   ip,
	})
}

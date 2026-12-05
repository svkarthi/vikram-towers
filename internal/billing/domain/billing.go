package domain

import (
	"errors"
	"slices"
	"time"
)

var (
	ErrInvoiceNotFound     = errors.New("invoice not found")
	ErrReservationNotFound = errors.New("reservation not found")
	ErrPaymentNotFound     = errors.New("payment not found")
	ErrInvalidInput        = errors.New("invalid billing input")
	ErrOverpayment         = errors.New("payment exceeds remaining invoice balance")
	ErrRefundExceedsPaid   = errors.New("refund exceeds remaining refundable amount on payment")
	ErrConflict            = errors.New("concurrent modification conflict")
)

type InvoiceStatus string

const (
	InvoiceOpen          InvoiceStatus = "open"
	InvoicePartiallyPaid InvoiceStatus = "partially_paid"
	InvoicePaid          InvoiceStatus = "paid"
	InvoiceVoid          InvoiceStatus = "void"
)

type ItemType string

const (
	ItemRoomCharge  ItemType = "room_charge"
	ItemExtraPerson ItemType = "extra_person"
	ItemFood        ItemType = "food"
	ItemService     ItemType = "service"
	ItemOther       ItemType = "other"
)

type PaymentMethod string

const (
	MethodCash         PaymentMethod = "cash"
	MethodUPI          PaymentMethod = "upi"
	MethodCard         PaymentMethod = "card"
	MethodBankTransfer PaymentMethod = "bank_transfer"
	MethodOther        PaymentMethod = "other"
)

func (t ItemType) IsValid() bool {
	return slices.Contains([]ItemType{ItemRoomCharge, ItemExtraPerson, ItemFood, ItemService, ItemOther}, t)
}

func (m PaymentMethod) IsValid() bool {
	return slices.Contains([]PaymentMethod{MethodCash, MethodUPI, MethodCard, MethodBankTransfer, MethodOther}, m)
}

type HotelSettings struct {
	HotelName          string
	Address            string
	Phone              string
	Email              string
	Timezone           string
	CurrencyCode       string
	CheckInTime        string
	CheckOutTime       string
	InvoicePrefix      string
	NextInvoiceSeq     int64
	TaxRateBps         int
	TaxLabel           string
	CancellationPolicy string
	Version            int
	UpdatedAt          time.Time
}

type InvoiceItem struct {
	ID             string
	InvoiceID      string
	ItemType       ItemType
	Description    string
	Quantity       int
	UnitPricePaise int64
	AmountPaise    int64
	CreatedAt      time.Time
}

type Payment struct {
	ID                string
	InvoiceID         string
	AmountPaise       int64
	CurrencyCode      string
	PaymentMethod     PaymentMethod
	ExternalReference string
	Notes             string
	ReceivedByUserID  *string
	ReceivedAt        time.Time
}

type PaymentRefund struct {
	ID               string
	PaymentID        string
	InvoiceID        string
	AmountPaise      int64
	Reason           string
	RefundedByUserID *string
	RefundedAt       time.Time
}

type Invoice struct {
	ID              string
	InvoiceNumber   string
	ReservationID   string
	ConfirmationNo  string
	GuestID         string
	GuestName       string
	GuestPhone      string
	Status          InvoiceStatus
	SubtotalPaise   int64
	DiscountPaise   int64
	TaxRateBps      int
	TaxPaise        int64
	TotalPaise      int64
	AmountPaidPaise int64
	BalancePaise    int64
	CurrencyCode    string
	Notes           string
	Items           []InvoiceItem
	Payments        []Payment
	Refunds         []PaymentRefund
	Version         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Totals holds integer minor-unit (paise) financial totals.
type Totals struct {
	SubtotalPaise   int64
	DiscountPaise   int64
	TaxPaise        int64
	TotalPaise      int64
	AmountPaidPaise int64
	BalancePaise    int64
	Status          InvoiceStatus
}

// CalculateTotals computes invoice financials strictly in integer minor units (paise).
// taxRateBps uses basis points (e.g., 1200 = 12.00%, 0 = no tax) with half-up rounding.
func CalculateTotals(subtotalPaise, discountPaise int64, taxRateBps int, netPaidPaise int64) Totals {
	if subtotalPaise < 0 {
		subtotalPaise = 0
	}
	if discountPaise < 0 {
		discountPaise = 0
	}
	if discountPaise > subtotalPaise {
		discountPaise = subtotalPaise
	}
	taxable := subtotalPaise - discountPaise
	taxPaise := (taxable*int64(taxRateBps) + 5000) / 10000
	totalPaise := taxable + taxPaise

	if netPaidPaise < 0 {
		netPaidPaise = 0
	}
	balance := totalPaise - netPaidPaise
	if balance < 0 {
		balance = 0
	}

	status := InvoiceOpen
	if totalPaise == 0 || balance == 0 {
		status = InvoicePaid
	} else if netPaidPaise > 0 {
		status = InvoicePartiallyPaid
	}

	return Totals{
		SubtotalPaise:   subtotalPaise,
		DiscountPaise:   discountPaise,
		TaxPaise:        taxPaise,
		TotalPaise:      totalPaise,
		AmountPaidPaise: netPaidPaise,
		BalancePaise:    balance,
		Status:          status,
	}
}

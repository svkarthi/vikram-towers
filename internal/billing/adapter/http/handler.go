package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vikram-towers/hotel-management/internal/billing/application"
	"github.com/vikram-towers/hotel-management/internal/billing/domain"
	identityhttp "github.com/vikram-towers/hotel-management/internal/identity/adapter/http"
	identitydomain "github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/security"
)

type settingsResponse struct {
	HotelName          string    `json:"hotel_name"`
	Address            string    `json:"address"`
	Phone              string    `json:"phone"`
	Email              string    `json:"email"`
	Timezone           string    `json:"timezone"`
	CurrencyCode       string    `json:"currency_code"`
	CheckInTime        string    `json:"check_in_time"`
	CheckOutTime       string    `json:"check_out_time"`
	InvoicePrefix      string    `json:"invoice_prefix"`
	TaxRateBps         int       `json:"tax_rate_bps"`
	TaxLabel           string    `json:"tax_label"`
	CancellationPolicy string    `json:"cancellation_policy"`
	Version            int       `json:"version"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type updateSettingsRequest struct {
	HotelName          string `json:"hotel_name"`
	Address            string `json:"address"`
	Phone              string `json:"phone"`
	Email              string `json:"email"`
	Timezone           string `json:"timezone"`
	CurrencyCode       string `json:"currency_code"`
	CheckInTime        string `json:"check_in_time"`
	CheckOutTime       string `json:"check_out_time"`
	InvoicePrefix      string `json:"invoice_prefix"`
	TaxRateBps         int    `json:"tax_rate_bps"`
	TaxLabel           string `json:"tax_label"`
	CancellationPolicy string `json:"cancellation_policy"`
	Version            int    `json:"version"`
}

type invoiceItemResponse struct {
	ID             string    `json:"id"`
	ItemType       string    `json:"item_type"`
	Description    string    `json:"description"`
	Quantity       int       `json:"quantity"`
	UnitPricePaise int64     `json:"unit_price_paise"`
	AmountPaise    int64     `json:"amount_paise"`
	CreatedAt      time.Time `json:"created_at"`
}

type paymentResponse struct {
	ID                string    `json:"id"`
	InvoiceID         string    `json:"invoice_id"`
	AmountPaise       int64     `json:"amount_paise"`
	CurrencyCode      string    `json:"currency_code"`
	PaymentMethod     string    `json:"payment_method"`
	ExternalReference string    `json:"external_reference"`
	Notes             string    `json:"notes"`
	ReceivedAt        time.Time `json:"received_at"`
}

type refundResponse struct {
	ID          string    `json:"id"`
	PaymentID   string    `json:"payment_id"`
	AmountPaise int64     `json:"amount_paise"`
	Reason      string    `json:"reason"`
	RefundedAt  time.Time `json:"refunded_at"`
}

type invoiceResponse struct {
	ID              string                `json:"id"`
	InvoiceNumber   string                `json:"invoice_number"`
	ReservationID   string                `json:"reservation_id"`
	ConfirmationNo  string                `json:"confirmation_no"`
	GuestID         string                `json:"guest_id"`
	GuestName       string                `json:"guest_name"`
	GuestPhone      string                `json:"guest_phone"`
	Status          string                `json:"status"`
	SubtotalPaise   int64                 `json:"subtotal_paise"`
	DiscountPaise   int64                 `json:"discount_paise"`
	TaxRateBps      int                   `json:"tax_rate_bps"`
	TaxPaise        int64                 `json:"tax_paise"`
	TotalPaise      int64                 `json:"total_paise"`
	AmountPaidPaise int64                 `json:"amount_paid_paise"`
	BalancePaise    int64                 `json:"balance_paise"`
	CurrencyCode    string                `json:"currency_code"`
	Items           []invoiceItemResponse `json:"items,omitempty"`
	Payments        []paymentResponse     `json:"payments,omitempty"`
	Refunds         []refundResponse      `json:"refunds,omitempty"`
	Version         int                   `json:"version"`
	CreatedAt       time.Time             `json:"created_at"`
}

type addItemRequest struct {
	ItemType       string `json:"item_type"`
	Description    string `json:"description"`
	Quantity       int    `json:"quantity"`
	UnitPricePaise int64  `json:"unit_price_paise"`
}

type recordPaymentRequest struct {
	AmountPaise       int64  `json:"amount_paise"`
	PaymentMethod     string `json:"payment_method"`
	ExternalReference string `json:"external_reference"`
	Notes             string `json:"notes"`
}

type refundPaymentRequest struct {
	AmountPaise int64  `json:"amount_paise"`
	Reason      string `json:"reason"`
}

type Handler struct {
	service  *application.Service
	verifier identityhttp.TokenVerifier
}

func NewHandler(service *application.Service, verifier identityhttp.TokenVerifier) *Handler {
	return &Handler{service: service, verifier: verifier}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(authed chi.Router) {
		authed.Use(identityhttp.Authenticate(h.verifier))

		authed.Get("/settings", h.getSettings)
		authed.With(identityhttp.RequireRoles(identitydomain.RoleAdministrator)).
			Patch("/settings", h.updateSettings)

		authed.Group(func(billing chi.Router) {
			billing.Use(identityhttp.RequireRoles(
				identitydomain.RoleAdministrator,
				identitydomain.RoleManager,
				identitydomain.RoleReceptionist,
			))
			billing.Get("/invoices", h.listInvoices)
			billing.Post("/reservations/{id}/invoice", h.generateInvoice)
			billing.Get("/invoices/{id}", h.getInvoice)
			billing.Post("/invoices/{id}/items", h.addItem)
			billing.Post("/invoices/{id}/payments", h.recordPayment)
		})

		authed.With(identityhttp.RequireRoles(
			identitydomain.RoleAdministrator,
			identitydomain.RoleManager,
		)).Post("/payments/{id}/refund", h.refundPayment)
	})
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.service.GetSettings(r.Context())
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toSettingsResponse(s))
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req updateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	updated, err := h.service.UpdateSettings(r.Context(), application.UpdateSettingsCommand{
		HotelName:          req.HotelName,
		Address:            req.Address,
		Phone:              req.Phone,
		Email:              req.Email,
		Timezone:           req.Timezone,
		CurrencyCode:       req.CurrencyCode,
		CheckInTime:        req.CheckInTime,
		CheckOutTime:       req.CheckOutTime,
		InvoicePrefix:      req.InvoicePrefix,
		TaxRateBps:         req.TaxRateBps,
		TaxLabel:           req.TaxLabel,
		CancellationPolicy: req.CancellationPolicy,
		ExpectedVersion:    req.Version,
		ActorUserID:        actor.UserID,
		IPAddress:          security.ClientIP(r),
	})
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toSettingsResponse(updated))
}

func (h *Handler) listInvoices(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListInvoices(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeBillingError(w, err)
		return
	}
	out := make([]invoiceResponse, 0, len(list))
	for _, inv := range list {
		out = append(out, toInvoiceResponse(inv))
	}
	httpserver.WriteData(w, http.StatusOK, out)
}

func (h *Handler) generateInvoice(w http.ResponseWriter, r *http.Request) {
	inv, err := h.service.GenerateInvoiceForReservation(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toInvoiceResponse(inv))
}

func (h *Handler) getInvoice(w http.ResponseWriter, r *http.Request) {
	inv, err := h.service.GetInvoice(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toInvoiceResponse(inv))
}

func (h *Handler) addItem(w http.ResponseWriter, r *http.Request) {
	var req addItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	inv, err := h.service.AddInvoiceItem(r.Context(), application.AddItemCommand{
		InvoiceID:      chi.URLParam(r, "id"),
		ItemType:       domain.ItemType(req.ItemType),
		Description:    req.Description,
		Quantity:       req.Quantity,
		UnitPricePaise: req.UnitPricePaise,
	})
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toInvoiceResponse(inv))
}

func (h *Handler) recordPayment(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req recordPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	inv, _, err := h.service.RecordPayment(r.Context(), application.RecordPaymentCommand{
		InvoiceID:         chi.URLParam(r, "id"),
		AmountPaise:       req.AmountPaise,
		PaymentMethod:     domain.PaymentMethod(req.PaymentMethod),
		ExternalReference: req.ExternalReference,
		Notes:             req.Notes,
		ActorUserID:       actor.UserID,
		IPAddress:         security.ClientIP(r),
	})
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toInvoiceResponse(inv))
}

func (h *Handler) refundPayment(w http.ResponseWriter, r *http.Request) {
	actor, _ := identityhttp.ActorFromContext(r.Context())
	var req refundPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "malformed request body", nil)
		return
	}
	inv, _, err := h.service.RefundPayment(r.Context(), application.RefundPaymentCommand{
		PaymentID:   chi.URLParam(r, "id"),
		AmountPaise: req.AmountPaise,
		Reason:      req.Reason,
		ActorUserID: actor.UserID,
		IPAddress:   security.ClientIP(r),
	})
	if err != nil {
		writeBillingError(w, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toInvoiceResponse(inv))
}

func toSettingsResponse(s domain.HotelSettings) settingsResponse {
	return settingsResponse{
		HotelName:          s.HotelName,
		Address:            s.Address,
		Phone:              s.Phone,
		Email:              s.Email,
		Timezone:           s.Timezone,
		CurrencyCode:       s.CurrencyCode,
		CheckInTime:        s.CheckInTime,
		CheckOutTime:       s.CheckOutTime,
		InvoicePrefix:      s.InvoicePrefix,
		TaxRateBps:         s.TaxRateBps,
		TaxLabel:           s.TaxLabel,
		CancellationPolicy: s.CancellationPolicy,
		Version:            s.Version,
		UpdatedAt:          s.UpdatedAt,
	}
}

func toInvoiceResponse(inv domain.Invoice) invoiceResponse {
	items := make([]invoiceItemResponse, 0, len(inv.Items))
	for _, it := range inv.Items {
		items = append(items, invoiceItemResponse{
			ID:             it.ID,
			ItemType:       string(it.ItemType),
			Description:    it.Description,
			Quantity:       it.Quantity,
			UnitPricePaise: it.UnitPricePaise,
			AmountPaise:    it.AmountPaise,
			CreatedAt:      it.CreatedAt,
		})
	}
	payments := make([]paymentResponse, 0, len(inv.Payments))
	for _, p := range inv.Payments {
		payments = append(payments, paymentResponse{
			ID:                p.ID,
			InvoiceID:         p.InvoiceID,
			AmountPaise:       p.AmountPaise,
			CurrencyCode:      p.CurrencyCode,
			PaymentMethod:     string(p.PaymentMethod),
			ExternalReference: p.ExternalReference,
			Notes:             p.Notes,
			ReceivedAt:        p.ReceivedAt,
		})
	}
	refunds := make([]refundResponse, 0, len(inv.Refunds))
	for _, rf := range inv.Refunds {
		refunds = append(refunds, refundResponse{
			ID:          rf.ID,
			PaymentID:   rf.PaymentID,
			AmountPaise: rf.AmountPaise,
			Reason:      rf.Reason,
			RefundedAt:  rf.RefundedAt,
		})
	}
	return invoiceResponse{
		ID:              inv.ID,
		InvoiceNumber:   inv.InvoiceNumber,
		ReservationID:   inv.ReservationID,
		ConfirmationNo:  inv.ConfirmationNo,
		GuestID:         inv.GuestID,
		GuestName:       inv.GuestName,
		GuestPhone:      inv.GuestPhone,
		Status:          string(inv.Status),
		SubtotalPaise:   inv.SubtotalPaise,
		DiscountPaise:   inv.DiscountPaise,
		TaxRateBps:      inv.TaxRateBps,
		TaxPaise:        inv.TaxPaise,
		TotalPaise:      inv.TotalPaise,
		AmountPaidPaise: inv.AmountPaidPaise,
		BalancePaise:    inv.BalancePaise,
		CurrencyCode:    inv.CurrencyCode,
		Items:           items,
		Payments:        payments,
		Refunds:         refunds,
		Version:         inv.Version,
		CreatedAt:       inv.CreatedAt,
	}
}

func writeBillingError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvoiceNotFound), errors.Is(err, domain.ErrReservationNotFound), errors.Is(err, domain.ErrPaymentNotFound):
		httpserver.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, domain.ErrOverpayment), errors.Is(err, domain.ErrRefundExceedsPaid), errors.Is(err, domain.ErrConflict):
		httpserver.WriteError(w, http.StatusConflict, "BILLING_CONFLICT", err.Error(), nil)
	case errors.Is(err, domain.ErrInvalidInput):
		httpserver.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error(), nil)
	default:
		httpserver.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
	}
}

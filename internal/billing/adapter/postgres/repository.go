package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/billing/application"
	"github.com/vikram-towers/hotel-management/internal/billing/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetSettings(ctx context.Context) (domain.HotelSettings, error) {
	const query = `
		SELECT hotel_name, address, phone, email, timezone, currency_code,
		       check_in_time, check_out_time, invoice_prefix, next_invoice_seq,
		       tax_rate_bps, tax_label, cancellation_policy, version, updated_at
		FROM hotel_settings
		WHERE id = 1
	`
	var s domain.HotelSettings
	err := r.pool.QueryRow(ctx, query).Scan(
		&s.HotelName, &s.Address, &s.Phone, &s.Email, &s.Timezone, &s.CurrencyCode,
		&s.CheckInTime, &s.CheckOutTime, &s.InvoicePrefix, &s.NextInvoiceSeq,
		&s.TaxRateBps, &s.TaxLabel, &s.CancellationPolicy, &s.Version, &s.UpdatedAt,
	)
	if err != nil {
		return domain.HotelSettings{}, fmt.Errorf("get hotel settings: %w", err)
	}
	return s, nil
}

func (r *Repository) UpdateSettings(ctx context.Context, cmd application.UpdateSettingsCommand) (domain.HotelSettings, error) {
	const query = `
		UPDATE hotel_settings
		SET hotel_name = $1, address = $2, phone = $3, email = $4, timezone = $5,
		    currency_code = $6, check_in_time = $7, check_out_time = $8,
		    invoice_prefix = $9, tax_rate_bps = $10, tax_label = $11,
		    cancellation_policy = $12, version = version + 1, updated_at = NOW()
		WHERE id = 1 AND version = $13
	`
	tag, err := r.pool.Exec(ctx, query,
		cmd.HotelName, cmd.Address, cmd.Phone, cmd.Email, cmd.Timezone,
		cmd.CurrencyCode, cmd.CheckInTime, cmd.CheckOutTime,
		cmd.InvoicePrefix, cmd.TaxRateBps, cmd.TaxLabel,
		cmd.CancellationPolicy, cmd.ExpectedVersion,
	)
	if err != nil {
		return domain.HotelSettings{}, fmt.Errorf("update hotel settings: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.HotelSettings{}, domain.ErrConflict
	}
	return r.GetSettings(ctx)
}

func (r *Repository) ListInvoices(ctx context.Context, status string) ([]domain.Invoice, error) {
	var args []any
	query := `
		SELECT inv.id::text, inv.invoice_number, inv.reservation_id::text, res.confirmation_no,
		       inv.guest_id::text, g.full_name, g.phone, inv.status,
		       inv.subtotal_paise, inv.discount_paise, inv.tax_rate_bps, inv.tax_paise,
		       inv.total_paise, inv.amount_paid_paise, inv.balance_paise, inv.currency_code,
		       inv.notes, inv.version, inv.created_at, inv.updated_at
		FROM invoices inv
		JOIN reservations res ON res.id = inv.reservation_id
		JOIN guests g ON g.id = inv.guest_id
	`
	if status != "" {
		query += ` WHERE inv.status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY inv.created_at DESC LIMIT 100`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	defer rows.Close()

	var out []domain.Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (r *Repository) GetInvoiceByID(ctx context.Context, id string) (domain.Invoice, error) {
	const query = `
		SELECT inv.id::text, inv.invoice_number, inv.reservation_id::text, res.confirmation_no,
		       inv.guest_id::text, g.full_name, g.phone, inv.status,
		       inv.subtotal_paise, inv.discount_paise, inv.tax_rate_bps, inv.tax_paise,
		       inv.total_paise, inv.amount_paid_paise, inv.balance_paise, inv.currency_code,
		       inv.notes, inv.version, inv.created_at, inv.updated_at
		FROM invoices inv
		JOIN reservations res ON res.id = inv.reservation_id
		JOIN guests g ON g.id = inv.guest_id
		WHERE inv.id = $1::uuid
	`
	inv, err := scanInvoice(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, domain.ErrInvoiceNotFound
	}
	if err != nil {
		return domain.Invoice{}, err
	}

	items, err := r.loadItems(ctx, inv.ID)
	if err != nil {
		return domain.Invoice{}, err
	}
	payments, err := r.loadPayments(ctx, inv.ID)
	if err != nil {
		return domain.Invoice{}, err
	}
	refunds, err := r.loadRefunds(ctx, inv.ID)
	if err != nil {
		return domain.Invoice{}, err
	}
	inv.Items = items
	inv.Payments = payments
	inv.Refunds = refunds
	return inv, nil
}

func (r *Repository) GenerateInvoiceForReservation(ctx context.Context, reservationID string) (domain.Invoice, error) {
	// Return existing invoice if already created for this reservation.
	var existingID string
	err := r.pool.QueryRow(ctx, `SELECT id::text FROM invoices WHERE reservation_id = $1::uuid`, reservationID).Scan(&existingID)
	if err == nil {
		return r.GetInvoiceByID(ctx, existingID)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("begin generate invoice tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var guestID, currencyCode string
	var checkIn, checkOut time.Time
	var discountPaise int64
	err = tx.QueryRow(ctx, `
		SELECT guest_id::text, check_in_date, check_out_date, discount_paise, currency_code
		FROM reservations
		WHERE id = $1::uuid
		FOR SHARE
	`, reservationID).Scan(&guestID, &checkIn, &checkOut, &discountPaise, &currencyCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("load reservation for invoice: %w", err)
	}

	nights := int(checkOut.Sub(checkIn).Hours() / 24)
	if nights < 1 {
		nights = 1
	}

	var prefix string
	var seq int64
	var taxRateBps int
	err = tx.QueryRow(ctx, `
		SELECT invoice_prefix, next_invoice_seq, tax_rate_bps
		FROM hotel_settings
		WHERE id = 1
		FOR UPDATE
	`).Scan(&prefix, &seq, &taxRateBps)
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("lock hotel settings for invoice sequence: %w", err)
	}

	invoiceNumber := fmt.Sprintf("%s-%s-%05d", prefix, time.Now().UTC().Format("2006"), seq)
	if _, err := tx.Exec(ctx, `UPDATE hotel_settings SET next_invoice_seq = next_invoice_seq + 1 WHERE id = 1`); err != nil {
		return domain.Invoice{}, fmt.Errorf("increment invoice seq: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT rm.room_number, rt.name, rr.nightly_rate_paise
		FROM reservation_rooms rr
		JOIN rooms rm ON rm.id = rr.room_id
		JOIN room_types rt ON rt.id = rm.room_type_id
		WHERE rr.reservation_id = $1::uuid
		ORDER BY rm.room_number ASC
	`, reservationID)
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("load reservation rooms for invoice: %w", err)
	}
	type roomCharge struct {
		desc      string
		unitPrice int64
		amount    int64
	}
	var charges []roomCharge
	var subtotal int64
	for rows.Next() {
		var roomNo, rtName string
		var rate int64
		if err := rows.Scan(&roomNo, &rtName, &rate); err != nil {
			rows.Close()
			return domain.Invoice{}, err
		}
		amt := rate * int64(nights)
		subtotal += amt
		charges = append(charges, roomCharge{
			desc:      fmt.Sprintf("Room %s (%s) — %d night(s)", roomNo, rtName, nights),
			unitPrice: rate,
			amount:    amt,
		})
	}
	rows.Close()

	tot := domain.CalculateTotals(subtotal, discountPaise, taxRateBps, 0)

	var invoiceID string
	err = tx.QueryRow(ctx, `
		INSERT INTO invoices (
			invoice_number, reservation_id, guest_id, status,
			subtotal_paise, discount_paise, tax_rate_bps, tax_paise,
			total_paise, amount_paid_paise, balance_paise, currency_code
		)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, 0, $10, $11)
		RETURNING id::text
	`, invoiceNumber, reservationID, guestID, string(tot.Status),
		tot.SubtotalPaise, tot.DiscountPaise, taxRateBps, tot.TaxPaise,
		tot.TotalPaise, tot.BalancePaise, currencyCode,
	).Scan(&invoiceID)
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("insert invoice: %w", err)
	}

	for _, c := range charges {
		if _, err := tx.Exec(ctx, `
			INSERT INTO invoice_items (invoice_id, item_type, description, quantity, unit_price_paise, amount_paise)
			VALUES ($1::uuid, 'room_charge', $2, $3, $4, $5)
		`, invoiceID, c.desc, nights, c.unitPrice, c.amount); err != nil {
			return domain.Invoice{}, fmt.Errorf("insert room charge item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Invoice{}, fmt.Errorf("commit generate invoice tx: %w", err)
	}
	return r.GetInvoiceByID(ctx, invoiceID)
}

func (r *Repository) AddInvoiceItem(ctx context.Context, cmd application.AddItemCommand) (domain.Invoice, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Invoice{}, fmt.Errorf("begin add item tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	amount := int64(cmd.Quantity) * cmd.UnitPricePaise
	if _, err := tx.Exec(ctx, `
		INSERT INTO invoice_items (invoice_id, item_type, description, quantity, unit_price_paise, amount_paise)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
	`, cmd.InvoiceID, string(cmd.ItemType), cmd.Description, cmd.Quantity, cmd.UnitPricePaise, amount); err != nil {
		return domain.Invoice{}, fmt.Errorf("insert invoice item: %w", err)
	}

	if err := recalculateInvoiceTx(ctx, tx, cmd.InvoiceID); err != nil {
		return domain.Invoice{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Invoice{}, fmt.Errorf("commit add item tx: %w", err)
	}
	return r.GetInvoiceByID(ctx, cmd.InvoiceID)
}

func (r *Repository) RecordPayment(ctx context.Context, cmd application.RecordPaymentCommand) (domain.Invoice, domain.Payment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Invoice{}, domain.Payment{}, fmt.Errorf("begin record payment tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var balancePaise int64
	var currency string
	err = tx.QueryRow(ctx, `SELECT balance_paise, currency_code FROM invoices WHERE id = $1::uuid FOR UPDATE`, cmd.InvoiceID).Scan(&balancePaise, &currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, domain.Payment{}, domain.ErrInvoiceNotFound
	}
	if err != nil {
		return domain.Invoice{}, domain.Payment{}, fmt.Errorf("lock invoice for payment: %w", err)
	}
	if cmd.AmountPaise > balancePaise {
		return domain.Invoice{}, domain.Payment{}, domain.ErrOverpayment
	}

	var actorPtr *string
	if cmd.ActorUserID != "" {
		actorPtr = &cmd.ActorUserID
	}

	var pay domain.Payment
	var method string
	err = tx.QueryRow(ctx, `
		INSERT INTO payments (invoice_id, amount_paise, currency_code, payment_method, external_reference, notes, received_by_user_id)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::uuid)
		RETURNING id::text, invoice_id::text, amount_paise, currency_code, payment_method, external_reference, notes, received_by_user_id::text, received_at
	`, cmd.InvoiceID, cmd.AmountPaise, currency, string(cmd.PaymentMethod), cmd.ExternalReference, cmd.Notes, actorPtr).Scan(
		&pay.ID, &pay.InvoiceID, &pay.AmountPaise, &pay.CurrencyCode, &method,
		&pay.ExternalReference, &pay.Notes, &pay.ReceivedByUserID, &pay.ReceivedAt,
	)
	if err != nil {
		return domain.Invoice{}, domain.Payment{}, fmt.Errorf("insert payment: %w", err)
	}
	pay.PaymentMethod = domain.PaymentMethod(method)

	if err := recalculateInvoiceTx(ctx, tx, cmd.InvoiceID); err != nil {
		return domain.Invoice{}, domain.Payment{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Invoice{}, domain.Payment{}, fmt.Errorf("commit record payment tx: %w", err)
	}

	inv, err := r.GetInvoiceByID(ctx, cmd.InvoiceID)
	return inv, pay, err
}

func (r *Repository) RefundPayment(ctx context.Context, cmd application.RefundPaymentCommand) (domain.Invoice, domain.PaymentRefund, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, fmt.Errorf("begin refund tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var invoiceID string
	var paidAmount int64
	err = tx.QueryRow(ctx, `SELECT invoice_id::text, amount_paise FROM payments WHERE id = $1::uuid FOR UPDATE`, cmd.PaymentID).Scan(&invoiceID, &paidAmount)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, domain.PaymentRefund{}, domain.ErrPaymentNotFound
	}
	if err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, fmt.Errorf("lock payment for refund: %w", err)
	}

	var alreadyRefunded int64
	_ = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_paise), 0) FROM payment_refunds WHERE payment_id = $1::uuid`, cmd.PaymentID).Scan(&alreadyRefunded)
	if cmd.AmountPaise > (paidAmount - alreadyRefunded) {
		return domain.Invoice{}, domain.PaymentRefund{}, domain.ErrRefundExceedsPaid
	}

	var actorPtr *string
	if cmd.ActorUserID != "" {
		actorPtr = &cmd.ActorUserID
	}

	var ref domain.PaymentRefund
	err = tx.QueryRow(ctx, `
		INSERT INTO payment_refunds (payment_id, invoice_id, amount_paise, reason, refunded_by_user_id)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5::uuid)
		RETURNING id::text, payment_id::text, invoice_id::text, amount_paise, reason, refunded_by_user_id::text, refunded_at
	`, cmd.PaymentID, invoiceID, cmd.AmountPaise, cmd.Reason, actorPtr).Scan(
		&ref.ID, &ref.PaymentID, &ref.InvoiceID, &ref.AmountPaise, &ref.Reason, &ref.RefundedByUserID, &ref.RefundedAt,
	)
	if err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, fmt.Errorf("insert payment refund: %w", err)
	}

	if err := recalculateInvoiceTx(ctx, tx, invoiceID); err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Invoice{}, domain.PaymentRefund{}, fmt.Errorf("commit refund tx: %w", err)
	}

	inv, err := r.GetInvoiceByID(ctx, invoiceID)
	return inv, ref, err
}

func recalculateInvoiceTx(ctx context.Context, tx pgx.Tx, invoiceID string) error {
	var discountPaise int64
	var taxRateBps int
	err := tx.QueryRow(ctx, `SELECT discount_paise, tax_rate_bps FROM invoices WHERE id = $1::uuid FOR UPDATE`, invoiceID).Scan(&discountPaise, &taxRateBps)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrInvoiceNotFound
	}
	if err != nil {
		return err
	}

	var subtotal, totalPaid, totalRefunded int64
	_ = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_paise), 0) FROM invoice_items WHERE invoice_id = $1::uuid`, invoiceID).Scan(&subtotal)
	_ = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_paise), 0) FROM payments WHERE invoice_id = $1::uuid`, invoiceID).Scan(&totalPaid)
	_ = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_paise), 0) FROM payment_refunds WHERE invoice_id = $1::uuid`, invoiceID).Scan(&totalRefunded)

	tot := domain.CalculateTotals(subtotal, discountPaise, taxRateBps, totalPaid-totalRefunded)
	_, err = tx.Exec(ctx, `
		UPDATE invoices
		SET subtotal_paise = $2, tax_paise = $3, total_paise = $4,
		    amount_paid_paise = $5, balance_paise = $6, status = $7,
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, invoiceID, tot.SubtotalPaise, tot.TaxPaise, tot.TotalPaise, tot.AmountPaidPaise, tot.BalancePaise, string(tot.Status))
	return err
}

func (r *Repository) loadItems(ctx context.Context, invoiceID string) ([]domain.InvoiceItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, invoice_id::text, item_type, description, quantity, unit_price_paise, amount_paise, created_at
		FROM invoice_items
		WHERE invoice_id = $1::uuid
		ORDER BY created_at ASC
	`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.InvoiceItem
	for rows.Next() {
		var it domain.InvoiceItem
		var t string
		if err := rows.Scan(&it.ID, &it.InvoiceID, &t, &it.Description, &it.Quantity, &it.UnitPricePaise, &it.AmountPaise, &it.CreatedAt); err != nil {
			return nil, err
		}
		it.ItemType = domain.ItemType(t)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *Repository) loadPayments(ctx context.Context, invoiceID string) ([]domain.Payment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, invoice_id::text, amount_paise, currency_code, payment_method, external_reference, notes, received_by_user_id::text, received_at
		FROM payments
		WHERE invoice_id = $1::uuid
		ORDER BY received_at ASC
	`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Payment
	for rows.Next() {
		var p domain.Payment
		var m string
		if err := rows.Scan(&p.ID, &p.InvoiceID, &p.AmountPaise, &p.CurrencyCode, &m, &p.ExternalReference, &p.Notes, &p.ReceivedByUserID, &p.ReceivedAt); err != nil {
			return nil, err
		}
		p.PaymentMethod = domain.PaymentMethod(m)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repository) loadRefunds(ctx context.Context, invoiceID string) ([]domain.PaymentRefund, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, payment_id::text, invoice_id::text, amount_paise, reason, refunded_by_user_id::text, refunded_at
		FROM payment_refunds
		WHERE invoice_id = $1::uuid
		ORDER BY refunded_at ASC
	`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PaymentRefund
	for rows.Next() {
		var rf domain.PaymentRefund
		if err := rows.Scan(&rf.ID, &rf.PaymentID, &rf.InvoiceID, &rf.AmountPaise, &rf.Reason, &rf.RefundedByUserID, &rf.RefundedAt); err != nil {
			return nil, err
		}
		out = append(out, rf)
	}
	return out, rows.Err()
}

func scanInvoice(row pgx.Row) (domain.Invoice, error) {
	var inv domain.Invoice
	var status string
	err := row.Scan(
		&inv.ID, &inv.InvoiceNumber, &inv.ReservationID, &inv.ConfirmationNo,
		&inv.GuestID, &inv.GuestName, &inv.GuestPhone, &status,
		&inv.SubtotalPaise, &inv.DiscountPaise, &inv.TaxRateBps, &inv.TaxPaise,
		&inv.TotalPaise, &inv.AmountPaidPaise, &inv.BalancePaise, &inv.CurrencyCode,
		&inv.Notes, &inv.Version, &inv.CreatedAt, &inv.UpdatedAt,
	)
	inv.Status = domain.InvoiceStatus(status)
	return inv, err
}

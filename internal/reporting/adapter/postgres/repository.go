package postgres

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/reporting/domain"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) hotelLocation(ctx context.Context) (*time.Location, string) {
	var tz, currency string
	if err := r.pool.QueryRow(ctx, `SELECT timezone, currency_code FROM hotel_settings WHERE id = 1`).Scan(&tz, &currency); err != nil {
		tz = "Asia/Kolkata"
		currency = "INR"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	return loc, currency
}

func (r *Repository) GetDashboard(ctx context.Context) (domain.DashboardMetrics, error) {
	loc, currency := r.hotelLocation(ctx)
	nowLocal := time.Now().In(loc)
	todayStr := nowLocal.Format("2006-01-02")
	dayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.Add(24 * time.Hour)

	var m domain.DashboardMetrics
	m.CurrencyCode = currency

	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE is_active = TRUE),
			COUNT(*) FILTER (WHERE is_active = TRUE AND operational_status = 'available'),
			COUNT(*) FILTER (WHERE is_active = TRUE AND operational_status = 'occupied'),
			COUNT(*) FILTER (WHERE is_active = TRUE AND operational_status IN ('dirty', 'cleaning')),
			COUNT(*) FILTER (WHERE is_active = TRUE AND operational_status IN ('maintenance', 'out_of_service'))
		FROM rooms
	`).Scan(&m.TotalRooms, &m.AvailableRooms, &m.OccupiedRooms, &m.DirtyOrCleaningRooms, &m.MaintenanceRooms)
	if err != nil {
		return domain.DashboardMetrics{}, fmt.Errorf("dashboard room counts: %w", err)
	}

	if m.TotalRooms > 0 {
		m.OccupancyPercent = math.Round((float64(m.OccupiedRooms)/float64(m.TotalRooms))*1000) / 10
	}

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM reservations
		WHERE check_in_date = $1::date AND status IN ('pending', 'confirmed')
	`, todayStr).Scan(&m.ExpectedArrivalsToday)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM stays WHERE checked_in_at >= $1 AND checked_in_at < $2
	`, dayStart, dayEnd).Scan(&m.TodayCheckIns)

	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM stays WHERE checked_out_at >= $1 AND checked_out_at < $2
	`, dayStart, dayEnd).Scan(&m.TodayCheckOuts)

	var paidToday, refundedToday int64
	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_paise), 0) FROM payments WHERE received_at >= $1 AND received_at < $2
	`, dayStart, dayEnd).Scan(&paidToday)
	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_paise), 0) FROM payment_refunds WHERE refunded_at >= $1 AND refunded_at < $2
	`, dayStart, dayEnd).Scan(&refundedToday)
	m.TodayCollectionPaise = paidToday - refundedToday

	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(balance_paise), 0) FROM invoices WHERE status IN ('open', 'partially_paid')
	`).Scan(&m.OutstandingBalancePaise)

	return m, nil
}

func (r *Repository) GetRevenueReport(ctx context.Context, fromDate, toDate time.Time) (domain.RevenueReport, error) {
	loc, currency := r.hotelLocation(ctx)
	start := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, loc)
	end := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 0, 0, 0, 0, loc).Add(24 * time.Hour)

	rep := domain.RevenueReport{
		From:         fromDate.Format("2006-01-02"),
		To:           toDate.Format("2006-01-02"),
		CurrencyCode: currency,
	}

	_ = r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(subtotal_paise), 0),
			COALESCE(SUM(discount_paise), 0),
			COALESCE(SUM(tax_paise), 0),
			COALESCE(SUM(total_paise), 0)
		FROM invoices
		WHERE status <> 'void' AND created_at >= $1 AND created_at < $2
	`, start, end).Scan(&rep.BilledSubtotalPaise, &rep.BilledDiscountPaise, &rep.BilledTaxPaise, &rep.BilledTotalPaise)

	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_paise), 0) FROM payments WHERE received_at >= $1 AND received_at < $2
	`, start, end).Scan(&rep.GrossCollectionsPaise)

	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_paise), 0) FROM payment_refunds WHERE refunded_at >= $1 AND refunded_at < $2
	`, start, end).Scan(&rep.RefundsPaise)

	rep.NetCollectionsPaise = rep.GrossCollectionsPaise - rep.RefundsPaise

	_ = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(balance_paise), 0) FROM invoices WHERE status IN ('open', 'partially_paid')
	`).Scan(&rep.OutstandingBalancePaise)

	rows, err := r.pool.Query(ctx, `
		SELECT payment_method, COALESCE(SUM(amount_paise), 0), COUNT(*)
		FROM payments
		WHERE received_at >= $1 AND received_at < $2
		GROUP BY payment_method
		ORDER BY SUM(amount_paise) DESC
	`, start, end)
	if err != nil {
		return domain.RevenueReport{}, fmt.Errorf("payment method summary: %w", err)
	}
	defer rows.Close()

	rep.ByPaymentMethod = []domain.PaymentMethodTotal{}
	for rows.Next() {
		var pm domain.PaymentMethodTotal
		if err := rows.Scan(&pm.PaymentMethod, &pm.AmountPaise, &pm.Count); err != nil {
			return domain.RevenueReport{}, err
		}
		rep.ByPaymentMethod = append(rep.ByPaymentMethod, pm)
	}
	return rep, rows.Err()
}

func (r *Repository) GetOccupancyReport(ctx context.Context, fromDate, toDate time.Time) (domain.OccupancyReport, error) {
	days := int(toDate.Sub(fromDate).Hours()/24) + 1
	if days < 1 {
		days = 1
	}

	rep := domain.OccupancyReport{
		From: fromDate.Format("2006-01-02"),
		To:   toDate.Format("2006-01-02"),
	}

	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM rooms WHERE is_active = TRUE`).Scan(&rep.TotalActiveRooms)
	rep.RoomNightsAvailable = rep.TotalActiveRooms * days

	toExclusive := toDate.AddDate(0, 0, 1).Format("2006-01-02")
	fromStr := fromDate.Format("2006-01-02")

	_ = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(DISTINCT rr.reservation_id),
			COALESCE(SUM(
				upper(rr.stay_period * daterange($1::date, $2::date, '[)'))
				- lower(rr.stay_period * daterange($1::date, $2::date, '[)'))
			), 0)
		FROM reservation_rooms rr
		WHERE rr.is_active = TRUE
		  AND rr.stay_period && daterange($1::date, $2::date, '[)')
	`, fromStr, toExclusive).Scan(&rep.TotalReservations, &rep.RoomNightsBooked)

	if rep.RoomNightsAvailable > 0 {
		rep.OccupancyPercent = math.Round((float64(rep.RoomNightsBooked)/float64(rep.RoomNightsAvailable))*1000) / 10
	}
	return rep, nil
}

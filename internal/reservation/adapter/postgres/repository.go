package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/reservation/application"
	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
)

// Repository implements concurrency-safe reservation persistence against PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgreSQL reservation repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) FindAvailableRooms(ctx context.Context, checkIn, checkOut time.Time, roomTypeID string) ([]domain.AvailableRoom, error) {
	args := []any{checkIn.Format("2006-01-02"), checkOut.Format("2006-01-02")}
	query := `
		SELECT rm.id::text, rm.room_number, rm.floor, rm.room_type_id::text,
		       rt.name, rt.base_tariff_paise, rt.currency_code, rt.max_adults, rt.max_children,
		       rm.operational_status
		FROM rooms rm
		JOIN room_types rt ON rt.id = rm.room_type_id
		WHERE rm.is_active = TRUE
		  AND rt.is_active = TRUE
		  AND rm.operational_status NOT IN ('maintenance', 'out_of_service')
		  AND NOT EXISTS (
		      SELECT 1
		      FROM reservation_rooms rr
		      WHERE rr.room_id = rm.id
		        AND rr.is_active = TRUE
		        AND rr.stay_period && daterange($1::date, $2::date, '[)')
		  )
	`
	if roomTypeID != "" {
		query += ` AND rm.room_type_id = $3::uuid`
		args = append(args, roomTypeID)
	}
	query += ` ORDER BY rm.room_number ASC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("find available rooms: %w", err)
	}
	defer rows.Close()

	var result []domain.AvailableRoom
	for rows.Next() {
		var rm domain.AvailableRoom
		if err := rows.Scan(
			&rm.ID, &rm.RoomNumber, &rm.Floor, &rm.RoomTypeID,
			&rm.RoomTypeName, &rm.BaseTariffPaise, &rm.CurrencyCode,
			&rm.MaxAdults, &rm.MaxChildren, &rm.OperationalStatus,
		); err != nil {
			return nil, fmt.Errorf("scan available room: %w", err)
		}
		result = append(result, rm)
	}
	return result, rows.Err()
}

func (r *Repository) List(ctx context.Context, filter application.ListFilter) ([]domain.Reservation, error) {
	var where []string
	var args []any
	idx := 1

	if filter.Status != nil {
		where = append(where, fmt.Sprintf("res.status = $%d", idx))
		args = append(args, string(*filter.Status))
		idx++
	}
	if filter.Query != "" {
		where = append(where, fmt.Sprintf("(res.confirmation_no ILIKE $%d OR g.full_name ILIKE $%d OR g.phone ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+filter.Query+"%")
		idx++
	}
	if filter.From != nil {
		where = append(where, fmt.Sprintf("res.check_out_date > $%d::date", idx))
		args = append(args, filter.From.Format("2006-01-02"))
		idx++
	}
	if filter.To != nil {
		where = append(where, fmt.Sprintf("res.check_in_date < $%d::date", idx))
		args = append(args, filter.To.Format("2006-01-02"))
		idx++
	}

	query := `
		SELECT res.id::text, res.confirmation_no, res.guest_id::text, g.full_name, g.phone,
		       res.check_in_date, res.check_out_date, res.adults, res.children,
		       res.booking_source, res.status, res.discount_paise, res.currency_code,
		       res.notes, res.cancellation_reason, res.version, res.created_at, res.updated_at
		FROM reservations res
		JOIN guests g ON g.id = res.guest_id
	`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += fmt.Sprintf(" ORDER BY res.check_in_date DESC, res.created_at DESC LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list reservations: %w", err)
	}
	defer rows.Close()

	var result []domain.Reservation
	for rows.Next() {
		res, err := scanReservation(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, res)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range result {
		rooms, err := r.loadAllocatedRooms(ctx, result[i].ID)
		if err != nil {
			return nil, err
		}
		result[i].Rooms = rooms
	}
	return result, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (domain.Reservation, error) {
	const query = `
		SELECT res.id::text, res.confirmation_no, res.guest_id::text, g.full_name, g.phone,
		       res.check_in_date, res.check_out_date, res.adults, res.children,
		       res.booking_source, res.status, res.discount_paise, res.currency_code,
		       res.notes, res.cancellation_reason, res.version, res.created_at, res.updated_at
		FROM reservations res
		JOIN guests g ON g.id = res.guest_id
		WHERE res.id = $1::uuid
	`
	res, err := scanReservation(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reservation{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Reservation{}, err
	}

	rooms, err := r.loadAllocatedRooms(ctx, res.ID)
	if err != nil {
		return domain.Reservation{}, err
	}
	res.Rooms = rooms

	history, err := r.loadStatusHistory(ctx, res.ID)
	if err != nil {
		return domain.Reservation{}, err
	}
	res.History = history
	return res, nil
}

func (r *Repository) Create(ctx context.Context, p application.CreateParams) (domain.Reservation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("begin create reservation tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var actorPtr *string
	if p.ActorUserID != "" {
		actorPtr = &p.ActorUserID
	}

	var resID string
	const insertRes = `
		INSERT INTO reservations (
			confirmation_no, guest_id, check_in_date, check_out_date,
			adults, children, booking_source, status, discount_paise,
			currency_code, notes, created_by_user_id
		)
		VALUES ($1, $2::uuid, $3::date, $4::date, $5, $6, $7, $8, $9, 'INR', $10, $11::uuid)
		RETURNING id::text
	`
	err = tx.QueryRow(ctx, insertRes,
		p.ConfirmationNo, p.GuestID,
		p.CheckInDate.Format("2006-01-02"), p.CheckOutDate.Format("2006-01-02"),
		p.Adults, p.Children, string(p.BookingSource), string(p.Status),
		p.DiscountPaise, p.Notes, actorPtr,
	).Scan(&resID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.Reservation{}, domain.ErrInvalidInput
		}
		return domain.Reservation{}, fmt.Errorf("insert reservation: %w", err)
	}

	for _, roomID := range p.RoomIDs {
		var opStatus string
		var isActive bool
		var baseTariff int64
		var currency string

		err := tx.QueryRow(ctx, `
			SELECT rm.operational_status, rm.is_active, rt.base_tariff_paise, rt.currency_code
			FROM rooms rm
			JOIN room_types rt ON rt.id = rm.room_type_id
			WHERE rm.id = $1::uuid
			FOR SHARE OF rm
		`, roomID).Scan(&opStatus, &isActive, &baseTariff, &currency)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Reservation{}, domain.ErrInvalidInput
		}
		if err != nil {
			return domain.Reservation{}, fmt.Errorf("load room for reservation: %w", err)
		}
		if !isActive || opStatus == "maintenance" || opStatus == "out_of_service" {
			return domain.Reservation{}, domain.ErrRoomNotAllocatable
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO reservation_rooms (reservation_id, room_id, stay_period, nightly_rate_paise, currency_code, is_active)
			VALUES ($1::uuid, $2::uuid, daterange($3::date, $4::date, '[)'), $5, $6, TRUE)
		`, resID, roomID, p.CheckInDate.Format("2006-01-02"), p.CheckOutDate.Format("2006-01-02"), baseTariff, currency)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
				// PostgreSQL exclusion constraint violation -> concurrency-safe ROOM_UNAVAILABLE
				return domain.Reservation{}, domain.ErrRoomUnavailable
			}
			return domain.Reservation{}, fmt.Errorf("allocate reservation room: %w", err)
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO reservation_status_history (reservation_id, previous_status, new_status, reason, changed_by_user_id)
		VALUES ($1::uuid, '', $2, 'Reservation created', $3::uuid)
	`, resID, string(p.Status), actorPtr)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("insert reservation history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Reservation{}, fmt.Errorf("commit create reservation tx: %w", err)
	}
	return r.GetByID(ctx, resID)
}

func (r *Repository) Modify(ctx context.Context, p application.ModifyParams) (domain.Reservation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("begin modify reservation tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE reservations
		SET check_in_date = $2::date, check_out_date = $3::date,
		    adults = $4, children = $5, discount_paise = $6, notes = $7,
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid AND version = $8
	`, p.ReservationID,
		p.CheckInDate.Format("2006-01-02"), p.CheckOutDate.Format("2006-01-02"),
		p.Adults, p.Children, p.DiscountPaise, p.Notes, p.ExpectedVersion,
	)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("update reservation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.Reservation{}, domain.ErrConflict
	}

	_, err = tx.Exec(ctx, `
		UPDATE reservation_rooms
		SET stay_period = daterange($2::date, $3::date, '[)')
		WHERE reservation_id = $1::uuid AND is_active = TRUE
	`, p.ReservationID, p.CheckInDate.Format("2006-01-02"), p.CheckOutDate.Format("2006-01-02"))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			return domain.Reservation{}, domain.ErrRoomUnavailable
		}
		return domain.Reservation{}, fmt.Errorf("update reservation room stay period: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Reservation{}, fmt.Errorf("commit modify reservation tx: %w", err)
	}
	return r.GetByID(ctx, p.ReservationID)
}

func (r *Repository) Cancel(ctx context.Context, id, reason, actorUserID string, expectedVersion int) (domain.Reservation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("begin cancel reservation tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prevStatus string
	var currentVersion int
	err = tx.QueryRow(ctx, `SELECT status, version FROM reservations WHERE id = $1::uuid FOR UPDATE`, id).Scan(&prevStatus, &currentVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Reservation{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("lock reservation for cancel: %w", err)
	}
	if currentVersion != expectedVersion {
		return domain.Reservation{}, domain.ErrConflict
	}
	if !domain.Status(prevStatus).CanCancel() {
		return domain.Reservation{}, domain.ErrInvalidTransition
	}

	_, err = tx.Exec(ctx, `
		UPDATE reservations
		SET status = 'cancelled', cancellation_reason = $2, version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, id, reason)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("cancel reservation: %w", err)
	}

	// Deactivate room allocations so the exclusion constraint immediately releases the dates.
	_, err = tx.Exec(ctx, `UPDATE reservation_rooms SET is_active = FALSE WHERE reservation_id = $1::uuid`, id)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("release reservation rooms: %w", err)
	}

	var actorPtr *string
	if actorUserID != "" {
		actorPtr = &actorUserID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO reservation_status_history (reservation_id, previous_status, new_status, reason, changed_by_user_id)
		VALUES ($1::uuid, $2, 'cancelled', $3, $4::uuid)
	`, id, prevStatus, reason, actorPtr)
	if err != nil {
		return domain.Reservation{}, fmt.Errorf("insert cancellation history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Reservation{}, fmt.Errorf("commit cancel reservation tx: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) loadAllocatedRooms(ctx context.Context, reservationID string) ([]domain.AllocatedRoom, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rr.id::text, rr.room_id::text, rm.room_number, rt.name,
		       rr.nightly_rate_paise, rr.currency_code, rr.is_active
		FROM reservation_rooms rr
		JOIN rooms rm ON rm.id = rr.room_id
		JOIN room_types rt ON rt.id = rm.room_type_id
		WHERE rr.reservation_id = $1::uuid
		ORDER BY rm.room_number ASC
	`, reservationID)
	if err != nil {
		return nil, fmt.Errorf("load allocated rooms: %w", err)
	}
	defer rows.Close()

	var rooms []domain.AllocatedRoom
	for rows.Next() {
		var rm domain.AllocatedRoom
		if err := rows.Scan(&rm.ID, &rm.RoomID, &rm.RoomNumber, &rm.RoomTypeName, &rm.NightlyRatePaise, &rm.CurrencyCode, &rm.IsActive); err != nil {
			return nil, err
		}
		rooms = append(rooms, rm)
	}
	return rooms, rows.Err()
}

func (r *Repository) loadStatusHistory(ctx context.Context, reservationID string) ([]domain.StatusHistoryEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, previous_status, new_status, reason, changed_by_user_id::text, created_at
		FROM reservation_status_history
		WHERE reservation_id = $1::uuid
		ORDER BY created_at DESC
	`, reservationID)
	if err != nil {
		return nil, fmt.Errorf("load reservation history: %w", err)
	}
	defer rows.Close()

	var entries []domain.StatusHistoryEntry
	for rows.Next() {
		var e domain.StatusHistoryEntry
		var prev, next string
		if err := rows.Scan(&e.ID, &prev, &next, &e.Reason, &e.ChangedByUserID, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.PreviousStatus = domain.Status(prev)
		e.NewStatus = domain.Status(next)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func scanReservation(row pgx.Row) (domain.Reservation, error) {
	var res domain.Reservation
	var source, status string
	err := row.Scan(
		&res.ID, &res.ConfirmationNo, &res.GuestID, &res.GuestName, &res.GuestPhone,
		&res.CheckInDate, &res.CheckOutDate, &res.Adults, &res.Children,
		&source, &status, &res.DiscountPaise, &res.CurrencyCode,
		&res.Notes, &res.CancellationReason, &res.Version, &res.CreatedAt, &res.UpdatedAt,
	)
	res.BookingSource = domain.BookingSource(source)
	res.Status = domain.Status(status)
	return res, err
}

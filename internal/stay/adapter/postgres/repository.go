package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/stay/domain"
)

// Repository implements transactional stay check-in and check-out against PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgreSQL stay repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CheckIn(ctx context.Context, reservationID, notes, actorUserID string) (domain.Stay, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Stay{}, fmt.Errorf("begin check-in tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var resStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM reservations WHERE id = $1::uuid FOR UPDATE`, reservationID).Scan(&resStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Stay{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Stay{}, fmt.Errorf("lock reservation for check-in: %w", err)
	}
	if resStatus == "checked_in" {
		return domain.Stay{}, domain.ErrAlreadyCheckedIn
	}
	if resStatus != "confirmed" && resStatus != "pending" {
		return domain.Stay{}, domain.ErrInvalidTransition
	}

	rows, err := tx.Query(ctx, `
		SELECT rm.id::text, rm.room_number, rm.operational_status, rm.is_active
		FROM reservation_rooms rr
		JOIN rooms rm ON rm.id = rr.room_id
		WHERE rr.reservation_id = $1::uuid AND rr.is_active = TRUE
		FOR UPDATE OF rm
	`, reservationID)
	if err != nil {
		return domain.Stay{}, fmt.Errorf("lock allocated rooms for check-in: %w", err)
	}

	type roomInfo struct {
		id     string
		number string
		status string
		active bool
	}
	var rooms []roomInfo
	for rows.Next() {
		var rm roomInfo
		if err := rows.Scan(&rm.id, &rm.number, &rm.status, &rm.active); err != nil {
			rows.Close()
			return domain.Stay{}, err
		}
		rooms = append(rooms, rm)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return domain.Stay{}, err
	}
	if len(rooms) == 0 {
		return domain.Stay{}, domain.ErrRoomNotReady
	}
	for _, rm := range rooms {
		if !rm.active || rm.status != "available" {
			return domain.Stay{}, domain.ErrRoomNotReady
		}
	}

	var actorPtr *string
	if actorUserID != "" {
		actorPtr = &actorUserID
	}

	var stayID string
	err = tx.QueryRow(ctx, `
		INSERT INTO stays (reservation_id, checked_in_by_user_id, check_in_notes)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id::text
	`, reservationID, actorPtr, notes).Scan(&stayID)
	if err != nil {
		return domain.Stay{}, fmt.Errorf("insert stay: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE reservations
		SET status = 'checked_in', version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, reservationID); err != nil {
		return domain.Stay{}, fmt.Errorf("update reservation checked_in: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO reservation_status_history (reservation_id, previous_status, new_status, reason, changed_by_user_id)
		VALUES ($1::uuid, $2, 'checked_in', 'Guest checked in', $3::uuid)
	`, reservationID, resStatus, actorPtr); err != nil {
		return domain.Stay{}, fmt.Errorf("insert check-in history: %w", err)
	}

	for _, rm := range rooms {
		if _, err := tx.Exec(ctx, `
			UPDATE rooms
			SET operational_status = 'occupied', version = version + 1, updated_at = NOW()
			WHERE id = $1::uuid
		`, rm.id); err != nil {
			return domain.Stay{}, fmt.Errorf("mark room occupied: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
			VALUES ($1::uuid, $2, 'occupied', 'Guest check-in', $3::uuid)
		`, rm.id, rm.status, actorPtr); err != nil {
			return domain.Stay{}, fmt.Errorf("insert room occupied history: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Stay{}, fmt.Errorf("commit check-in tx: %w", err)
	}
	return r.getByID(ctx, stayID)
}

func (r *Repository) CheckOut(ctx context.Context, reservationID, notes string, settlementOverride bool, actorUserID string) (domain.Stay, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Stay{}, fmt.Errorf("begin check-out tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var resStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM reservations WHERE id = $1::uuid FOR UPDATE`, reservationID).Scan(&resStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Stay{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Stay{}, fmt.Errorf("lock reservation for check-out: %w", err)
	}
	if resStatus == "checked_out" {
		return domain.Stay{}, domain.ErrAlreadyCheckedOut
	}
	if resStatus != "checked_in" {
		return domain.Stay{}, domain.ErrNotCheckedIn
	}

	var stayID string
	var checkedOutAt *any
	err = tx.QueryRow(ctx, `SELECT id::text, checked_out_at FROM stays WHERE reservation_id = $1::uuid FOR UPDATE`, reservationID).Scan(&stayID, &checkedOutAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Stay{}, domain.ErrNotCheckedIn
	}
	if err != nil {
		return domain.Stay{}, fmt.Errorf("lock stay for check-out: %w", err)
	}
	if checkedOutAt != nil {
		return domain.Stay{}, domain.ErrAlreadyCheckedOut
	}

	var actorPtr *string
	if actorUserID != "" {
		actorPtr = &actorUserID
	}

	if _, err := tx.Exec(ctx, `
		UPDATE stays
		SET checked_out_at = NOW(), checked_out_by_user_id = $2::uuid,
		    check_out_notes = $3, settlement_override = $4,
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, stayID, actorPtr, notes, settlementOverride); err != nil {
		return domain.Stay{}, fmt.Errorf("update stay checked_out: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE reservations
		SET status = 'checked_out', version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, reservationID); err != nil {
		return domain.Stay{}, fmt.Errorf("update reservation checked_out: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO reservation_status_history (reservation_id, previous_status, new_status, reason, changed_by_user_id)
		VALUES ($1::uuid, 'checked_in', 'checked_out', 'Guest checked out', $2::uuid)
	`, reservationID, actorPtr); err != nil {
		return domain.Stay{}, fmt.Errorf("insert check-out history: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT rm.id::text, rm.operational_status
		FROM reservation_rooms rr
		JOIN rooms rm ON rm.id = rr.room_id
		WHERE rr.reservation_id = $1::uuid AND rr.is_active = TRUE
		FOR UPDATE OF rm
	`, reservationID)
	if err != nil {
		return domain.Stay{}, fmt.Errorf("load rooms for check-out: %w", err)
	}
	type roomStatus struct {
		id     string
		status string
	}
	var rooms []roomStatus
	for rows.Next() {
		var rs roomStatus
		if err := rows.Scan(&rs.id, &rs.status); err != nil {
			rows.Close()
			return domain.Stay{}, err
		}
		rooms = append(rooms, rs)
	}
	rows.Close()

	for _, rm := range rooms {
		if _, err := tx.Exec(ctx, `
			UPDATE rooms
			SET operational_status = 'dirty', version = version + 1, updated_at = NOW()
			WHERE id = $1::uuid
		`, rm.id); err != nil {
			return domain.Stay{}, fmt.Errorf("mark room dirty on checkout: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
			VALUES ($1::uuid, $2, 'dirty', 'Guest check-out', $3::uuid)
		`, rm.id, rm.status, actorPtr); err != nil {
			return domain.Stay{}, fmt.Errorf("insert room dirty history: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO housekeeping_tasks (room_id, task_type, status, priority, notes)
			VALUES ($1::uuid, 'cleaning', 'pending', 'high', 'Post-checkout room turnover')
		`, rm.id); err != nil {
			return domain.Stay{}, fmt.Errorf("create checkout housekeeping task: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Stay{}, fmt.Errorf("commit check-out tx: %w", err)
	}
	return r.getByID(ctx, stayID)
}

func (r *Repository) ListStays(ctx context.Context, activeOnly bool) ([]domain.Stay, error) {
	query := `
		SELECT s.id::text, s.reservation_id::text, res.confirmation_no, g.full_name,
		       COALESCE(ARRAY_AGG(rm.room_number ORDER BY rm.room_number) FILTER (WHERE rm.room_number IS NOT NULL), '{}'),
		       s.checked_in_at, s.checked_in_by_user_id::text,
		       s.checked_out_at, s.checked_out_by_user_id::text,
		       s.check_in_notes, s.check_out_notes, s.settlement_override,
		       s.version, s.created_at, s.updated_at
		FROM stays s
		JOIN reservations res ON res.id = s.reservation_id
		JOIN guests g ON g.id = res.guest_id
		LEFT JOIN reservation_rooms rr ON rr.reservation_id = res.id AND rr.is_active = TRUE
		LEFT JOIN rooms rm ON rm.id = rr.room_id
	`
	if activeOnly {
		query += ` WHERE s.checked_out_at IS NULL`
	}
	query += ` GROUP BY s.id, res.confirmation_no, g.full_name ORDER BY s.checked_in_at DESC LIMIT 100`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list stays: %w", err)
	}
	defer rows.Close()

	var out []domain.Stay
	for rows.Next() {
		st, err := scanStay(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (r *Repository) getByID(ctx context.Context, id string) (domain.Stay, error) {
	const query = `
		SELECT s.id::text, s.reservation_id::text, res.confirmation_no, g.full_name,
		       COALESCE(ARRAY_AGG(rm.room_number ORDER BY rm.room_number) FILTER (WHERE rm.room_number IS NOT NULL), '{}'),
		       s.checked_in_at, s.checked_in_by_user_id::text,
		       s.checked_out_at, s.checked_out_by_user_id::text,
		       s.check_in_notes, s.check_out_notes, s.settlement_override,
		       s.version, s.created_at, s.updated_at
		FROM stays s
		JOIN reservations res ON res.id = s.reservation_id
		JOIN guests g ON g.id = res.guest_id
		LEFT JOIN reservation_rooms rr ON rr.reservation_id = res.id AND rr.is_active = TRUE
		LEFT JOIN rooms rm ON rm.id = rr.room_id
		WHERE s.id = $1::uuid
		GROUP BY s.id, res.confirmation_no, g.full_name
	`
	return scanStay(r.pool.QueryRow(ctx, query, id))
}

func scanStay(row pgx.Row) (domain.Stay, error) {
	var st domain.Stay
	err := row.Scan(
		&st.ID, &st.ReservationID, &st.ConfirmationNo, &st.GuestName, &st.RoomNumbers,
		&st.CheckedInAt, &st.CheckedInByUserID, &st.CheckedOutAt, &st.CheckedOutByUserID,
		&st.CheckInNotes, &st.CheckOutNotes, &st.SettlementOverride,
		&st.Version, &st.CreatedAt, &st.UpdatedAt,
	)
	return st, err
}

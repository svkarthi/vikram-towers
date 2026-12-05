package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/room/application"
	"github.com/vikram-towers/hotel-management/internal/room/domain"
)

// Repository implements room persistence against PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgreSQL room repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListRoomTypes(ctx context.Context, includeInactive bool) ([]domain.RoomType, error) {
	query := `
		SELECT id::text, name, description, max_adults, max_children, base_tariff_paise,
		       currency_code, is_active, version, created_at, updated_at
		FROM room_types
	`
	if !includeInactive {
		query += ` WHERE is_active = TRUE`
	}
	query += ` ORDER BY name ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list room types: %w", err)
	}
	defer rows.Close()

	var result []domain.RoomType
	for rows.Next() {
		rt, err := scanRoomType(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rt)
	}
	return result, rows.Err()
}

func (r *Repository) GetRoomTypeByID(ctx context.Context, id string) (domain.RoomType, error) {
	const query = `
		SELECT id::text, name, description, max_adults, max_children, base_tariff_paise,
		       currency_code, is_active, version, created_at, updated_at
		FROM room_types
		WHERE id = $1::uuid
	`
	rt, err := scanRoomType(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RoomType{}, domain.ErrRoomTypeNotFound
	}
	return rt, err
}

func (r *Repository) CreateRoomType(ctx context.Context, rt domain.RoomType) (domain.RoomType, error) {
	const query = `
		INSERT INTO room_types (name, description, max_adults, max_children, base_tariff_paise, currency_code, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, name, description, max_adults, max_children, base_tariff_paise,
		          currency_code, is_active, version, created_at, updated_at
	`
	created, err := scanRoomType(r.pool.QueryRow(ctx, query,
		rt.Name, rt.Description, rt.MaxAdults, rt.MaxChildren, rt.BaseTariffPaise, rt.CurrencyCode, rt.IsActive,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.RoomType{}, domain.ErrRoomTypeExists
		}
		return domain.RoomType{}, fmt.Errorf("create room type: %w", err)
	}
	return created, nil
}

func (r *Repository) UpdateRoomType(ctx context.Context, rt domain.RoomType, expectedVersion int) (domain.RoomType, error) {
	const query = `
		UPDATE room_types
		SET name = $2, description = $3, max_adults = $4, max_children = $5,
		    base_tariff_paise = $6, currency_code = $7, is_active = $8,
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid AND version = $9
		RETURNING id::text, name, description, max_adults, max_children, base_tariff_paise,
		          currency_code, is_active, version, created_at, updated_at
	`
	updated, err := scanRoomType(r.pool.QueryRow(ctx, query,
		rt.ID, rt.Name, rt.Description, rt.MaxAdults, rt.MaxChildren,
		rt.BaseTariffPaise, rt.CurrencyCode, rt.IsActive, expectedVersion,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.RoomType{}, domain.ErrRoomTypeExists
		}
		if errors.Is(err, pgx.ErrNoRows) {
			if _, getErr := r.GetRoomTypeByID(ctx, rt.ID); errors.Is(getErr, domain.ErrRoomTypeNotFound) {
				return domain.RoomType{}, domain.ErrRoomTypeNotFound
			}
			return domain.RoomType{}, domain.ErrConflict
		}
		return domain.RoomType{}, fmt.Errorf("update room type: %w", err)
	}
	return updated, nil
}

func (r *Repository) ListRooms(ctx context.Context, filter application.RoomFilter) ([]domain.Room, error) {
	var where []string
	var args []any
	argIdx := 1

	if !filter.IncludeInactive {
		where = append(where, "rm.is_active = TRUE")
	}
	if filter.Status != nil {
		where = append(where, fmt.Sprintf("rm.operational_status = $%d", argIdx))
		args = append(args, string(*filter.Status))
		argIdx++
	}
	if filter.RoomTypeID != "" {
		where = append(where, fmt.Sprintf("rm.room_type_id = $%d::uuid", argIdx))
		args = append(args, filter.RoomTypeID)
		argIdx++
	}

	query := `
		SELECT rm.id::text, rm.room_number, rm.floor, rm.room_type_id::text,
		       rt.name, rt.base_tariff_paise, rt.currency_code, rt.max_adults, rt.max_children,
		       rm.operational_status, rm.notes, rm.is_active, rm.version, rm.created_at, rm.updated_at
		FROM rooms rm
		JOIN room_types rt ON rt.id = rm.room_type_id
	`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY rm.room_number ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	var result []domain.Room
	for rows.Next() {
		rm, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rm)
	}
	return result, rows.Err()
}

func (r *Repository) GetRoomByID(ctx context.Context, id string) (domain.Room, error) {
	const query = `
		SELECT rm.id::text, rm.room_number, rm.floor, rm.room_type_id::text,
		       rt.name, rt.base_tariff_paise, rt.currency_code, rt.max_adults, rt.max_children,
		       rm.operational_status, rm.notes, rm.is_active, rm.version, rm.created_at, rm.updated_at
		FROM rooms rm
		JOIN room_types rt ON rt.id = rm.room_type_id
		WHERE rm.id = $1::uuid
	`
	rm, err := scanRoom(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	return rm, err
}

func (r *Repository) CreateRoom(ctx context.Context, rm domain.Room) (domain.Room, error) {
	var id string
	const query = `
		INSERT INTO rooms (room_number, floor, room_type_id, operational_status, notes, is_active)
		VALUES ($1, $2, $3::uuid, $4, $5, $6)
		RETURNING id::text
	`
	err := r.pool.QueryRow(ctx, query,
		rm.RoomNumber, rm.Floor, rm.RoomTypeID, string(rm.OperationalStatus), rm.Notes, rm.IsActive,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Room{}, domain.ErrRoomExists
		}
		return domain.Room{}, fmt.Errorf("create room: %w", err)
	}
	return r.GetRoomByID(ctx, id)
}

func (r *Repository) UpdateRoom(ctx context.Context, rm domain.Room, expectedVersion int) (domain.Room, error) {
	const query = `
		UPDATE rooms
		SET room_number = $2, floor = $3, room_type_id = $4::uuid, notes = $5, is_active = $6,
		    version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid AND version = $7
	`
	tag, err := r.pool.Exec(ctx, query,
		rm.ID, rm.RoomNumber, rm.Floor, rm.RoomTypeID, rm.Notes, rm.IsActive, expectedVersion,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Room{}, domain.ErrRoomExists
		}
		return domain.Room{}, fmt.Errorf("update room: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if _, getErr := r.GetRoomByID(ctx, rm.ID); errors.Is(getErr, domain.ErrRoomNotFound) {
			return domain.Room{}, domain.ErrRoomNotFound
		}
		return domain.Room{}, domain.ErrConflict
	}
	return r.GetRoomByID(ctx, rm.ID)
}

func (r *Repository) UpdateRoomStatus(ctx context.Context, roomID string, newStatus domain.OperationalStatus, reason, actorUserID string, expectedVersion int) (domain.Room, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Room{}, fmt.Errorf("begin room status tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prevStatus string
	var currentVersion int
	err = tx.QueryRow(ctx, `SELECT operational_status, version FROM rooms WHERE id = $1::uuid FOR UPDATE`, roomID).Scan(&prevStatus, &currentVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	if err != nil {
		return domain.Room{}, fmt.Errorf("lock room for status update: %w", err)
	}
	if currentVersion != expectedVersion {
		return domain.Room{}, domain.ErrConflict
	}

	_, err = tx.Exec(ctx, `
		UPDATE rooms
		SET operational_status = $2, version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`, roomID, string(newStatus))
	if err != nil {
		return domain.Room{}, fmt.Errorf("update room status: %w", err)
	}

	var actorPtr *string
	if actorUserID != "" {
		actorPtr = &actorUserID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO room_status_history (room_id, previous_status, new_status, reason, changed_by_user_id)
		VALUES ($1::uuid, $2, $3, $4, $5::uuid)
	`, roomID, prevStatus, string(newStatus), reason, actorPtr)
	if err != nil {
		return domain.Room{}, fmt.Errorf("insert room status history: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Room{}, fmt.Errorf("commit room status tx: %w", err)
	}
	return r.GetRoomByID(ctx, roomID)
}

func scanRoomType(row pgx.Row) (domain.RoomType, error) {
	var rt domain.RoomType
	err := row.Scan(
		&rt.ID, &rt.Name, &rt.Description, &rt.MaxAdults, &rt.MaxChildren,
		&rt.BaseTariffPaise, &rt.CurrencyCode, &rt.IsActive, &rt.Version, &rt.CreatedAt, &rt.UpdatedAt,
	)
	return rt, err
}

func scanRoom(row pgx.Row) (domain.Room, error) {
	var rm domain.Room
	var status string
	err := row.Scan(
		&rm.ID, &rm.RoomNumber, &rm.Floor, &rm.RoomTypeID,
		&rm.RoomTypeName, &rm.BaseTariffPaise, &rm.CurrencyCode, &rm.MaxAdults, &rm.MaxChildren,
		&status, &rm.Notes, &rm.IsActive, &rm.Version, &rm.CreatedAt, &rm.UpdatedAt,
	)
	rm.OperationalStatus = domain.OperationalStatus(status)
	return rm, err
}

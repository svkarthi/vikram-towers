package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/guest/application"
	"github.com/vikram-towers/hotel-management/internal/guest/domain"
)

// Repository implements guest persistence against PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgreSQL guest repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Search(ctx context.Context, filter application.SearchFilter) ([]domain.Guest, error) {
	var rows pgx.Rows
	var err error
	if filter.Query == "" {
		const query = `
			SELECT id::text, guest_ref, full_name, phone, email, address, nationality,
			       id_doc_type, id_doc_masked, notes, version, created_at, updated_at
			FROM guests
			ORDER BY updated_at DESC
			LIMIT $1 OFFSET $2
		`
		rows, err = r.pool.Query(ctx, query, filter.Limit, filter.Offset)
	} else {
		pattern := "%" + filter.Query + "%"
		const query = `
			SELECT id::text, guest_ref, full_name, phone, email, address, nationality,
			       id_doc_type, id_doc_masked, notes, version, created_at, updated_at
			FROM guests
			WHERE full_name ILIKE $1 OR phone ILIKE $1 OR guest_ref ILIKE $1
			ORDER BY updated_at DESC
			LIMIT $2 OFFSET $3
		`
		rows, err = r.pool.Query(ctx, query, pattern, filter.Limit, filter.Offset)
	}
	if err != nil {
		return nil, fmt.Errorf("search guests: %w", err)
	}
	defer rows.Close()

	var result []domain.Guest
	for rows.Next() {
		g, err := scanGuest(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, g)
	}
	return result, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id string) (domain.Guest, error) {
	const query = `
		SELECT id::text, guest_ref, full_name, phone, email, address, nationality,
		       id_doc_type, id_doc_masked, notes, version, created_at, updated_at
		FROM guests
		WHERE id = $1::uuid
	`
	g, err := scanGuest(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	return g, err
}

func (r *Repository) Create(ctx context.Context, g domain.Guest) (domain.Guest, error) {
	const query = `
		INSERT INTO guests (guest_ref, full_name, phone, email, address, nationality, id_doc_type, id_doc_masked, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, guest_ref, full_name, phone, email, address, nationality,
		          id_doc_type, id_doc_masked, notes, version, created_at, updated_at
	`
	created, err := scanGuest(r.pool.QueryRow(ctx, query,
		g.GuestRef, g.FullName, g.Phone, g.Email, g.Address, g.Nationality, g.IDDocType, g.IDDocMasked, g.Notes,
	))
	if err != nil {
		return domain.Guest{}, fmt.Errorf("create guest: %w", err)
	}
	return created, nil
}

func (r *Repository) Update(ctx context.Context, g domain.Guest, expectedVersion int) (domain.Guest, error) {
	const query = `
		UPDATE guests
		SET full_name = $2, phone = $3, email = $4, address = $5, nationality = $6,
		    id_doc_type = $7,
		    id_doc_masked = CASE WHEN $8 <> '' THEN $8 ELSE id_doc_masked END,
		    notes = $9, version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid AND version = $10
		RETURNING id::text, guest_ref, full_name, phone, email, address, nationality,
		          id_doc_type, id_doc_masked, notes, version, created_at, updated_at
	`
	updated, err := scanGuest(r.pool.QueryRow(ctx, query,
		g.ID, g.FullName, g.Phone, g.Email, g.Address, g.Nationality, g.IDDocType, g.IDDocMasked, g.Notes, expectedVersion,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if _, getErr := r.GetByID(ctx, g.ID); errors.Is(getErr, domain.ErrGuestNotFound) {
				return domain.Guest{}, domain.ErrGuestNotFound
			}
			return domain.Guest{}, domain.ErrConflict
		}
		return domain.Guest{}, fmt.Errorf("update guest: %w", err)
	}
	return updated, nil
}

func scanGuest(row pgx.Row) (domain.Guest, error) {
	var g domain.Guest
	err := row.Scan(
		&g.ID, &g.GuestRef, &g.FullName, &g.Phone, &g.Email, &g.Address,
		&g.Nationality, &g.IDDocType, &g.IDDocMasked, &g.Notes, &g.Version, &g.CreatedAt, &g.UpdatedAt,
	)
	return g, err
}

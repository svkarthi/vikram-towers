package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/identity/domain"
)

// Repository implements UserRepository and RefreshTokenRepository against PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgreSQL identity repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetByID(ctx context.Context, id string) (domain.User, error) {
	const query = `
		SELECT u.id::text, u.email, u.full_name, u.password_hash, u.is_active, u.version, u.created_at, u.updated_at,
		       COALESCE(ARRAY_AGG(ro.name ORDER BY ro.name) FILTER (WHERE ro.name IS NOT NULL), '{}') AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles ro ON ro.id = ur.role_id
		WHERE u.id = $1::uuid
		GROUP BY u.id
	`
	return r.scanUser(r.pool.QueryRow(ctx, query, id))
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `
		SELECT u.id::text, u.email, u.full_name, u.password_hash, u.is_active, u.version, u.created_at, u.updated_at,
		       COALESCE(ARRAY_AGG(ro.name ORDER BY ro.name) FILTER (WHERE ro.name IS NOT NULL), '{}') AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles ro ON ro.id = ur.role_id
		WHERE LOWER(u.email) = LOWER($1)
		GROUP BY u.id
	`
	return r.scanUser(r.pool.QueryRow(ctx, query, email))
}

func (r *Repository) List(ctx context.Context) ([]domain.User, error) {
	const query = `
		SELECT u.id::text, u.email, u.full_name, u.password_hash, u.is_active, u.version, u.created_at, u.updated_at,
		       COALESCE(ARRAY_AGG(ro.name ORDER BY ro.name) FILTER (WHERE ro.name IS NOT NULL), '{}') AS roles
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles ro ON ro.id = ur.role_id
		GROUP BY u.id
		ORDER BY u.created_at ASC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var result []domain.User
	for rows.Next() {
		u, err := r.scanUser(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return result, nil
}

func (r *Repository) Create(ctx context.Context, email, fullName, passwordHash string, roles []domain.Role) (domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("begin create user tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	const insertUser = `
		INSERT INTO users (email, full_name, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id::text
	`
	if err := tx.QueryRow(ctx, insertUser, email, fullName, passwordHash).Scan(&userID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}

	if err := replaceUserRolesTx(ctx, tx, userID, roles); err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, fmt.Errorf("commit create user tx: %w", err)
	}
	return r.GetByID(ctx, userID)
}

func (r *Repository) Update(ctx context.Context, id, fullName string, isActive bool, roles []domain.Role, expectedVersion int) (domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("begin update user tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const updateUser = `
		UPDATE users
		SET full_name = $2, is_active = $3, version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid AND version = $4
	`
	tag, err := tx.Exec(ctx, updateUser, id, fullName, isActive, expectedVersion)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var exists bool
		_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1::uuid)`, id).Scan(&exists)
		if !exists {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, domain.ErrConflict
	}

	if err := replaceUserRolesTx(ctx, tx, id, roles); err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, fmt.Errorf("commit update user tx: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, id, passwordHash string) error {
	const query = `
		UPDATE users
		SET password_hash = $2, version = version + 1, updated_at = NOW()
		WHERE id = $1::uuid
	`
	tag, err := r.pool.Exec(ctx, query, id, passwordHash)
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *Repository) CreateRefreshToken(ctx context.Context, userID, tokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, family_id, expires_at)
		VALUES ($1::uuid, $2, $3::uuid, $4)
		RETURNING id::text, user_id::text, token_hash, family_id::text, expires_at, revoked_at, replaced_by_id::text, created_at
	`
	return scanRefreshToken(r.pool.QueryRow(ctx, query, userID, tokenHash, familyID, expiresAt))
}

// Create satisfies RefreshTokenRepository via a thin wrapper type below.
type RefreshTokenRepo struct {
	pool *pgxpool.Pool
}

// NewRefreshTokenRepo constructs a PostgreSQL refresh token repository.
func NewRefreshTokenRepo(pool *pgxpool.Pool) *RefreshTokenRepo {
	return &RefreshTokenRepo{pool: pool}
}

func (r *RefreshTokenRepo) Create(ctx context.Context, userID, tokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, family_id, expires_at)
		VALUES ($1::uuid, $2, $3::uuid, $4)
		RETURNING id::text, user_id::text, token_hash, family_id::text, expires_at, revoked_at, replaced_by_id::text, created_at
	`
	return scanRefreshToken(r.pool.QueryRow(ctx, query, userID, tokenHash, familyID, expiresAt))
}

func (r *RefreshTokenRepo) GetByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	const query = `
		SELECT id::text, user_id::text, token_hash, family_id::text, expires_at, revoked_at, replaced_by_id::text, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`
	tok, err := scanRefreshToken(r.pool.QueryRow(ctx, query, tokenHash))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrInvalidToken
	}
	return tok, err
}

func (r *RefreshTokenRepo) Rotate(ctx context.Context, oldTokenID, userID, newTokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.RefreshToken{}, fmt.Errorf("begin rotate token tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertNew = `
		INSERT INTO refresh_tokens (user_id, token_hash, family_id, expires_at)
		VALUES ($1::uuid, $2, $3::uuid, $4)
		RETURNING id::text, user_id::text, token_hash, family_id::text, expires_at, revoked_at, replaced_by_id::text, created_at
	`
	newTok, err := scanRefreshToken(tx.QueryRow(ctx, insertNew, userID, newTokenHash, familyID, expiresAt))
	if err != nil {
		return domain.RefreshToken{}, fmt.Errorf("insert rotated refresh token: %w", err)
	}

	const revokeOld = `
		UPDATE refresh_tokens
		SET revoked_at = NOW(), replaced_by_id = $2::uuid
		WHERE id = $1::uuid AND revoked_at IS NULL
	`
	tag, err := tx.Exec(ctx, revokeOld, oldTokenID, newTok.ID)
	if err != nil {
		return domain.RefreshToken{}, fmt.Errorf("revoke previous refresh token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.RefreshToken{}, domain.ErrTokenReused
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.RefreshToken{}, fmt.Errorf("commit rotate token tx: %w", err)
	}
	return newTok, nil
}

func (r *RefreshTokenRepo) RevokeByHash(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}

func (r *RefreshTokenRepo) RevokeFamily(ctx context.Context, familyID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE family_id = $1::uuid AND revoked_at IS NULL`, familyID)
	return err
}

func (r *RefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1::uuid AND revoked_at IS NULL`, userID)
	return err
}

func replaceUserRolesTx(ctx context.Context, tx pgx.Tx, userID string, roles []domain.Role) error {
	if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1::uuid`, userID); err != nil {
		return fmt.Errorf("clear user roles: %w", err)
	}
	for _, role := range roles {
		tag, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1::uuid, id FROM roles WHERE name = $2
		`, userID, string(role))
		if err != nil {
			return fmt.Errorf("assign role %s: %w", role, err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrInvalidRole
		}
	}
	return nil
}

func (r *Repository) scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	var roleNames []string
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.FullName,
		&u.PasswordHash,
		&u.IsActive,
		&u.Version,
		&u.CreatedAt,
		&u.UpdatedAt,
		&roleNames,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	u.Roles = make([]domain.Role, 0, len(roleNames))
	for _, name := range roleNames {
		u.Roles = append(u.Roles, domain.Role(name))
	}
	return u, nil
}

func scanRefreshToken(row pgx.Row) (domain.RefreshToken, error) {
	var tok domain.RefreshToken
	err := row.Scan(
		&tok.ID,
		&tok.UserID,
		&tok.TokenHash,
		&tok.FamilyID,
		&tok.ExpiresAt,
		&tok.RevokedAt,
		&tok.ReplacedByID,
		&tok.CreatedAt,
	)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	return tok, nil
}

package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vikram-towers/hotel-management/internal/audit/domain"
)

// Repository stores audit entries in PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a PostgreSQL audit repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Insert appends an audit event to audit_logs.
func (r *Repository) Insert(ctx context.Context, entry domain.Entry) error {
	metaBytes, err := json.Marshal(entry.Metadata)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}

	const query = `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, metadata, ip_address)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6)
	`
	_, err = r.pool.Exec(ctx, query,
		entry.ActorUserID,
		entry.Action,
		entry.EntityType,
		entry.EntityID,
		string(metaBytes),
		entry.IPAddress,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

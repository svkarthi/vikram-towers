package application

import (
	"context"
	"time"

	"github.com/vikram-towers/hotel-management/internal/identity/domain"
)

// UserRepository manages staff accounts and role assignments.
type UserRepository interface {
	GetByID(ctx context.Context, id string) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	Create(ctx context.Context, email, fullName, passwordHash string, roles []domain.Role) (domain.User, error)
	Update(ctx context.Context, id, fullName string, isActive bool, roles []domain.Role, expectedVersion int) (domain.User, error)
	UpdatePasswordHash(ctx context.Context, id, passwordHash string) error
}

// RefreshTokenRepository manages opaque refresh token families and rotation.
type RefreshTokenRepository interface {
	Create(ctx context.Context, userID, tokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error)
	GetByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error)
	Rotate(ctx context.Context, oldTokenID, userID, newTokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error)
	RevokeByHash(ctx context.Context, tokenHash string) error
	RevokeFamily(ctx context.Context, familyID string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

// PasswordHasher hashes and verifies staff passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) (bool, error)
}

// TokenIssuer creates and verifies access tokens and opaque refresh tokens.
type TokenIssuer interface {
	IssueAccessToken(userID, email string, roles []string) (string, time.Time, error)
	GenerateRefreshToken() (rawToken, tokenHash string, expiresAt time.Time, err error)
	HashRefreshToken(rawToken string) string
}

// AuditEvent is the identity module's narrow contract for security auditing.
type AuditEvent struct {
	ActorUserID *string
	Action      string
	EntityType  string
	EntityID    string
	Metadata    map[string]any
	IPAddress   string
}

// AuditRecorder persists security audit events.
type AuditRecorder interface {
	RecordSecurityEvent(ctx context.Context, event AuditEvent) error
}

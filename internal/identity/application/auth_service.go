package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/vikram-towers/hotel-management/internal/identity/domain"
)

// AuthResult contains issued tokens and the authenticated user profile.
type AuthResult struct {
	AccessToken  string
	ExpiresAt    time.Time
	RefreshToken string
	User         domain.User
}

// AuthService implements authentication, token rotation, logout, and password change use cases.
type AuthService struct {
	users  UserRepository
	tokens RefreshTokenRepository
	hasher PasswordHasher
	issuer TokenIssuer
	audit  AuditRecorder
	now    func() time.Time
}

// NewAuthService constructs an AuthService with explicit ports.
func NewAuthService(
	users UserRepository,
	tokens RefreshTokenRepository,
	hasher PasswordHasher,
	issuer TokenIssuer,
	audit AuditRecorder,
) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
		hasher: hasher,
		issuer: issuer,
		audit:  audit,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Login authenticates a staff member and issues an access token + refresh token pair.
func (s *AuthService) Login(ctx context.Context, rawEmail, password, ipAddress string) (AuthResult, error) {
	email, err := domain.NormalizeEmail(rawEmail)
	if err != nil || password == "" {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			s.recordAudit(ctx, nil, "auth.login_failed", "user", email, map[string]any{"reason": "not_found"}, ipAddress)
			return AuthResult{}, domain.ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if !user.IsActive {
		s.recordAudit(ctx, &user.ID, "auth.login_failed", "user", user.ID, map[string]any{"reason": "inactive"}, ipAddress)
		return AuthResult{}, domain.ErrUserInactive
	}

	ok, err := s.hasher.Verify(password, user.PasswordHash)
	if err != nil || !ok {
		s.recordAudit(ctx, &user.ID, "auth.login_failed", "user", user.ID, map[string]any{"reason": "bad_password"}, ipAddress)
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	accessToken, expiresAt, err := s.issuer.IssueAccessToken(user.ID, user.Email, user.RoleStrings())
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue access token: %w", err)
	}

	rawRefresh, hashRefresh, refreshExpires, err := s.issuer.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}

	familyID, err := newUUIDv4()
	if err != nil {
		return AuthResult{}, err
	}

	if _, err := s.tokens.Create(ctx, user.ID, hashRefresh, familyID, refreshExpires); err != nil {
		return AuthResult{}, fmt.Errorf("store refresh token: %w", err)
	}

	s.recordAudit(ctx, &user.ID, "auth.login_succeeded", "user", user.ID, map[string]any{"roles": user.RoleStrings()}, ipAddress)

	return AuthResult{
		AccessToken:  accessToken,
		ExpiresAt:    expiresAt,
		RefreshToken: rawRefresh,
		User:         user,
	}, nil
}

// Refresh rotates a valid refresh token. Reusing a revoked token revokes the entire token family.
func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken, ipAddress string) (AuthResult, error) {
	if rawRefreshToken == "" {
		return AuthResult{}, domain.ErrInvalidToken
	}

	tokenHash := s.issuer.HashRefreshToken(rawRefreshToken)
	existing, err := s.tokens.GetByHash(ctx, tokenHash)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidToken
	}

	if existing.RevokedAt != nil {
		// Reuse of a rotated/revoked token indicates potential compromise: revoke entire family.
		_ = s.tokens.RevokeFamily(ctx, existing.FamilyID)
		s.recordAudit(ctx, &existing.UserID, "auth.refresh_token_reused", "refresh_token", existing.FamilyID, nil, ipAddress)
		return AuthResult{}, domain.ErrTokenReused
	}

	if s.now().After(existing.ExpiresAt) {
		return AuthResult{}, domain.ErrInvalidToken
	}

	user, err := s.users.GetByID(ctx, existing.UserID)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidToken
	}
	if !user.IsActive {
		_ = s.tokens.RevokeAllForUser(ctx, user.ID)
		return AuthResult{}, domain.ErrUserInactive
	}

	accessToken, expiresAt, err := s.issuer.IssueAccessToken(user.ID, user.Email, user.RoleStrings())
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue access token: %w", err)
	}

	newRawRefresh, newHashRefresh, newRefreshExpires, err := s.issuer.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}

	if _, err := s.tokens.Rotate(ctx, existing.ID, user.ID, newHashRefresh, existing.FamilyID, newRefreshExpires); err != nil {
		return AuthResult{}, fmt.Errorf("rotate refresh token: %w", err)
	}

	return AuthResult{
		AccessToken:  accessToken,
		ExpiresAt:    expiresAt,
		RefreshToken: newRawRefresh,
		User:         user,
	}, nil
}

// Logout revokes the provided refresh token (or all tokens for the user if no token is supplied).
func (s *AuthService) Logout(ctx context.Context, userID, rawRefreshToken, ipAddress string) error {
	if rawRefreshToken != "" {
		tokenHash := s.issuer.HashRefreshToken(rawRefreshToken)
		if err := s.tokens.RevokeByHash(ctx, tokenHash); err != nil {
			return err
		}
	} else if userID != "" {
		if err := s.tokens.RevokeAllForUser(ctx, userID); err != nil {
			return err
		}
	}
	var actor *string
	if userID != "" {
		actor = &userID
	}
	s.recordAudit(ctx, actor, "auth.logout", "user", userID, nil, ipAddress)
	return nil
}

// GetCurrentUser loads the latest active profile for an authenticated staff user.
func (s *AuthService) GetCurrentUser(ctx context.Context, userID string) (domain.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	if !user.IsActive {
		return domain.User{}, domain.ErrUserInactive
	}
	return user, nil
}

// ChangePassword lets an authenticated user change their own password and revokes existing refresh tokens.
func (s *AuthService) ChangePassword(ctx context.Context, userID, currentPassword, newPassword, ipAddress string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return err
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	ok, err := s.hasher.Verify(currentPassword, user.PasswordHash)
	if err != nil || !ok {
		return domain.ErrInvalidCredentials
	}
	newHash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if err := s.users.UpdatePasswordHash(ctx, user.ID, newHash); err != nil {
		return err
	}
	if err := s.tokens.RevokeAllForUser(ctx, user.ID); err != nil {
		return err
	}
	s.recordAudit(ctx, &user.ID, "auth.password_changed", "user", user.ID, nil, ipAddress)
	return nil
}

func (s *AuthService) recordAudit(ctx context.Context, actorUserID *string, action, entityType, entityID string, metadata map[string]any, ip string) {
	if s.audit == nil {
		return
	}
	_ = s.audit.RecordSecurityEvent(ctx, AuditEvent{
		ActorUserID: actorUserID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Metadata:    metadata,
		IPAddress:   ip,
	})
}

func newUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

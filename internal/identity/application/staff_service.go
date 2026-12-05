package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/vikram-towers/hotel-management/internal/identity/domain"
)

// CreateStaffCommand holds validated inputs for creating a new staff account.
type CreateStaffCommand struct {
	Email    string
	FullName string
	Password string
	Roles    []domain.Role
}

// UpdateStaffCommand holds inputs for updating a staff account.
type UpdateStaffCommand struct {
	UserID          string
	FullName        string
	IsActive        bool
	Roles           []domain.Role
	ExpectedVersion int
}

// StaffService implements administrator staff-management use cases.
type StaffService struct {
	users  UserRepository
	tokens RefreshTokenRepository
	hasher PasswordHasher
	audit  AuditRecorder
}

// NewStaffService constructs a StaffService with explicit ports.
func NewStaffService(
	users UserRepository,
	tokens RefreshTokenRepository,
	hasher PasswordHasher,
	audit AuditRecorder,
) *StaffService {
	return &StaffService{
		users:  users,
		tokens: tokens,
		hasher: hasher,
		audit:  audit,
	}
}

// ListStaff returns all staff accounts.
func (s *StaffService) ListStaff(ctx context.Context) ([]domain.User, error) {
	return s.users.List(ctx)
}

// CreateStaff creates a staff account with Argon2id-hashed password and assigned roles.
func (s *StaffService) CreateStaff(ctx context.Context, actorUserID string, cmd CreateStaffCommand, ipAddress string) (domain.User, error) {
	email, err := domain.NormalizeEmail(cmd.Email)
	if err != nil {
		return domain.User{}, err
	}
	fullName := strings.TrimSpace(cmd.FullName)
	if fullName == "" {
		return domain.User{}, domain.ErrInvalidInput
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return domain.User{}, err
	}
	roles, err := domain.ValidateRoles(cmd.Roles)
	if err != nil {
		return domain.User{}, err
	}

	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, email, fullName, hash, roles)
	if err != nil {
		return domain.User{}, err
	}

	if s.audit != nil {
		var actor *string
		if actorUserID != "" {
			actor = &actorUserID
		}
		_ = s.audit.RecordSecurityEvent(ctx, AuditEvent{
			ActorUserID: actor,
			Action:      "staff.created",
			EntityType:  "user",
			EntityID:    user.ID,
			Metadata:    map[string]any{"roles": user.RoleStrings()},
			IPAddress:   ipAddress,
		})
	}
	return user, nil
}

// UpdateStaff modifies a staff member's name, active state, and roles, revoking sessions on deactivation.
func (s *StaffService) UpdateStaff(ctx context.Context, actorUserID string, cmd UpdateStaffCommand, ipAddress string) (domain.User, error) {
	fullName := strings.TrimSpace(cmd.FullName)
	if cmd.UserID == "" || fullName == "" || cmd.ExpectedVersion < 1 {
		return domain.User{}, domain.ErrInvalidInput
	}
	roles, err := domain.ValidateRoles(cmd.Roles)
	if err != nil {
		return domain.User{}, err
	}

	updated, err := s.users.Update(ctx, cmd.UserID, fullName, cmd.IsActive, roles, cmd.ExpectedVersion)
	if err != nil {
		return domain.User{}, err
	}

	if !updated.IsActive {
		_ = s.tokens.RevokeAllForUser(ctx, updated.ID)
	}

	if s.audit != nil {
		var actor *string
		if actorUserID != "" {
			actor = &actorUserID
		}
		_ = s.audit.RecordSecurityEvent(ctx, AuditEvent{
			ActorUserID: actor,
			Action:      "staff.updated",
			EntityType:  "user",
			EntityID:    updated.ID,
			Metadata:    map[string]any{"is_active": updated.IsActive, "roles": updated.RoleStrings()},
			IPAddress:   ipAddress,
		})
	}
	return updated, nil
}

// AdminResetPassword resets a staff member's password and revokes their existing refresh tokens.
func (s *StaffService) AdminResetPassword(ctx context.Context, actorUserID, targetUserID, newPassword, ipAddress string) error {
	if targetUserID == "" {
		return domain.ErrInvalidInput
	}
	if err := domain.ValidatePassword(newPassword); err != nil {
		return err
	}
	if _, err := s.users.GetByID(ctx, targetUserID); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if err := s.users.UpdatePasswordHash(ctx, targetUserID, hash); err != nil {
		return err
	}
	if err := s.tokens.RevokeAllForUser(ctx, targetUserID); err != nil {
		return err
	}
	if s.audit != nil {
		var actor *string
		if actorUserID != "" {
			actor = &actorUserID
		}
		_ = s.audit.RecordSecurityEvent(ctx, AuditEvent{
			ActorUserID: actor,
			Action:      "staff.password_reset",
			EntityType:  "user",
			EntityID:    targetUserID,
			IPAddress:   ipAddress,
		})
	}
	return nil
}

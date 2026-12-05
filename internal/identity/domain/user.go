package domain

import (
	"net/mail"
	"strings"
	"time"
)

const MinPasswordLength = 10

// User represents a hotel staff account.
type User struct {
	ID           string
	Email        string
	FullName     string
	PasswordHash string
	IsActive     bool
	Roles        []Role
	Version      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken represents a persisted opaque refresh token record.
type RefreshToken struct {
	ID           string
	UserID       string
	TokenHash    string
	FamilyID     string
	ExpiresAt    time.Time
	RevokedAt    *time.Time
	ReplacedByID *string
	CreatedAt    time.Time
}

// NormalizeEmail trims and lowercases an email address and validates its format.
func NormalizeEmail(raw string) (string, error) {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return "", ErrInvalidInput
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", ErrInvalidInput
	}
	return trimmed, nil
}

// ValidatePassword checks baseline password strength requirements.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return ErrWeakPassword
	}
	return nil
}

// RoleStrings converts typed roles to plain string names.
func (u User) RoleStrings() []string {
	out := make([]string, len(u.Roles))
	for i, r := range u.Roles {
		out[i] = string(r)
	}
	return out
}

package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrGuestNotFound = errors.New("guest not found")
	ErrInvalidInput  = errors.New("invalid guest input")
	ErrConflict      = errors.New("concurrent modification conflict")
)

// Guest represents a hotel guest profile.
// Full identity document numbers are never stored raw; only masked references are persisted.
type Guest struct {
	ID          string
	GuestRef    string
	FullName    string
	Phone       string
	Email       string
	Address     string
	Nationality string
	IDDocType   string
	IDDocMasked string
	Notes       string
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// MaskIDDocument retains at most the last 4 visible characters to protect guest PII.
func MaskIDDocument(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	if len(cleaned) <= 4 {
		return strings.Repeat("*", len(cleaned))
	}
	return strings.Repeat("*", len(cleaned)-4) + cleaned[len(cleaned)-4:]
}

// GenerateGuestRef creates a readable unique guest reference (e.g. GST-A1B2C3D4).
func GenerateGuestRef() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "GST-" + strings.ToUpper(hex.EncodeToString(b[:])), nil
}

// ValidateAndNormalize validates required guest fields and normalizes optional ones.
func ValidateAndNormalize(g Guest) (Guest, error) {
	g.FullName = strings.TrimSpace(g.FullName)
	g.Phone = strings.TrimSpace(g.Phone)
	g.Email = strings.TrimSpace(strings.ToLower(g.Email))
	g.Address = strings.TrimSpace(g.Address)
	g.Nationality = strings.TrimSpace(g.Nationality)
	g.IDDocType = strings.TrimSpace(g.IDDocType)
	g.IDDocMasked = MaskIDDocument(g.IDDocMasked)
	g.Notes = strings.TrimSpace(g.Notes)

	if g.FullName == "" || len(g.Phone) < 7 {
		return Guest{}, ErrInvalidInput
	}
	if g.Email != "" {
		addr, err := mail.ParseAddress(g.Email)
		if err != nil || addr.Address != g.Email {
			return Guest{}, ErrInvalidInput
		}
	}
	return g, nil
}

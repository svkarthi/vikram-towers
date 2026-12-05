package domain

import (
	"slices"
	"strings"
	"time"
)

// OperationalStatus represents the physical/operational state of a room.
// It is distinct from future reservation availability.
type OperationalStatus string

const (
	StatusAvailable    OperationalStatus = "available"
	StatusOccupied     OperationalStatus = "occupied"
	StatusDirty        OperationalStatus = "dirty"
	StatusCleaning     OperationalStatus = "cleaning"
	StatusMaintenance  OperationalStatus = "maintenance"
	StatusOutOfService OperationalStatus = "out_of_service"
)

var allStatuses = []OperationalStatus{
	StatusAvailable,
	StatusOccupied,
	StatusDirty,
	StatusCleaning,
	StatusMaintenance,
	StatusOutOfService,
}

// IsValid reports whether s is a supported operational status.
func (s OperationalStatus) IsValid() bool {
	return slices.Contains(allStatuses, s)
}

// IsAllocatable reports whether a room in this operational status can be allocated for check-in/booking.
func (s OperationalStatus) IsAllocatable() bool {
	return s != StatusMaintenance && s != StatusOutOfService
}

// RoomType defines a category of rooms with capacity and standard tariff in minor units (paise).
type RoomType struct {
	ID              string
	Name            string
	Description     string
	MaxAdults       int
	MaxChildren     int
	BaseTariffPaise int64
	CurrencyCode    string
	IsActive        bool
	Version         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Room represents an individual physical room in the hotel.
type Room struct {
	ID                string
	RoomNumber        string
	Floor             string
	RoomTypeID        string
	RoomTypeName      string
	BaseTariffPaise   int64
	CurrencyCode      string
	MaxAdults         int
	MaxChildren       int
	OperationalStatus OperationalStatus
	Notes             string
	IsActive          bool
	Version           int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ValidateRoomTypeInput checks business invariants for creating or updating a room type.
func ValidateRoomTypeInput(name string, maxAdults, maxChildren int, baseTariffPaise int64, currency string) (string, string, error) {
	cleanName := strings.TrimSpace(name)
	cleanCurrency := strings.ToUpper(strings.TrimSpace(currency))
	if cleanCurrency == "" {
		cleanCurrency = "INR"
	}
	if cleanName == "" || maxAdults < 1 || maxChildren < 0 || baseTariffPaise < 0 || len(cleanCurrency) != 3 {
		return "", "", ErrInvalidInput
	}
	return cleanName, cleanCurrency, nil
}

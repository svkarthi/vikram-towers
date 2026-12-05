package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusConfirmed  Status = "confirmed"
	StatusCheckedIn  Status = "checked_in"
	StatusCheckedOut Status = "checked_out"
	StatusCancelled  Status = "cancelled"
	StatusNoShow     Status = "no_show"
)

type BookingSource string

const (
	SourceWalkIn  BookingSource = "walk_in"
	SourcePhone   BookingSource = "phone"
	SourceWebsite BookingSource = "website"
	SourceOther   BookingSource = "other"
)

var validStatuses = []Status{
	StatusPending, StatusConfirmed, StatusCheckedIn, StatusCheckedOut, StatusCancelled, StatusNoShow,
}

var validSources = []BookingSource{
	SourceWalkIn, SourcePhone, SourceWebsite, SourceOther,
}

func (s Status) IsValid() bool        { return slices.Contains(validStatuses, s) }
func (s BookingSource) IsValid() bool { return slices.Contains(validSources, s) }

// BlocksAvailability reports whether a reservation in this status holds room inventory.
func (s Status) BlocksAvailability() bool {
	return s == StatusPending || s == StatusConfirmed || s == StatusCheckedIn
}

// CanCancel reports whether a reservation in this status may be cancelled.
func (s Status) CanCancel() bool {
	return s == StatusPending || s == StatusConfirmed
}

// CanModify reports whether a reservation in this status may be modified.
func (s Status) CanModify() bool {
	return s == StatusPending || s == StatusConfirmed
}

// AvailableRoom represents a physical room available for a queried date interval.
type AvailableRoom struct {
	ID                string
	RoomNumber        string
	Floor             string
	RoomTypeID        string
	RoomTypeName      string
	BaseTariffPaise   int64
	CurrencyCode      string
	MaxAdults         int
	MaxChildren       int
	OperationalStatus string
}

// AllocatedRoom represents a room assigned to a reservation with its snapshotted nightly rate.
type AllocatedRoom struct {
	ID               string
	RoomID           string
	RoomNumber       string
	RoomTypeName     string
	NightlyRatePaise int64
	CurrencyCode     string
	IsActive         bool
}

// StatusHistoryEntry records a reservation status transition.
type StatusHistoryEntry struct {
	ID              string
	PreviousStatus  Status
	NewStatus       Status
	Reason          string
	ChangedByUserID *string
	CreatedAt       time.Time
}

// Reservation represents a single-property hotel booking covering one or more rooms.
type Reservation struct {
	ID                 string
	ConfirmationNo     string
	GuestID            string
	GuestName          string
	GuestPhone         string
	CheckInDate        time.Time
	CheckOutDate       time.Time
	Adults             int
	Children           int
	BookingSource      BookingSource
	Status             Status
	DiscountPaise      int64
	CurrencyCode       string
	Notes              string
	CancellationReason string
	Rooms              []AllocatedRoom
	History            []StatusHistoryEntry
	Version            int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Nights returns the number of nights in the half-open interval [CheckInDate, CheckOutDate).
func (r Reservation) Nights() int {
	return NightsBetween(r.CheckInDate, r.CheckOutDate)
}

// RoomSubtotalPaise returns the total room charges across all allocated rooms before discounts/tax.
func (r Reservation) RoomSubtotalPaise() int64 {
	nights := int64(r.Nights())
	var total int64
	for _, rm := range r.Rooms {
		total += rm.NightlyRatePaise * nights
	}
	return total
}

// ParseDate parses a YYYY-MM-DD calendar date in UTC midnight.
func ParseDate(raw string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidDates
	}
	return t.UTC(), nil
}

// ValidateDateRange enforces the half-open [checkIn, checkOut) invariant.
func ValidateDateRange(checkIn, checkOut time.Time) error {
	if !checkOut.After(checkIn) {
		return ErrInvalidDates
	}
	return nil
}

// NightsBetween returns the positive integer night count between checkIn and checkOut.
func NightsBetween(checkIn, checkOut time.Time) int {
	if !checkOut.After(checkIn) {
		return 0
	}
	return int(checkOut.Sub(checkIn).Hours() / 24)
}

// IntervalsOverlap reports whether half-open intervals [aStart, aEnd) and [bStart, bEnd) intersect.
// Same-day checkout/check-in (aEnd == bStart) returns false.
func IntervalsOverlap(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

// GenerateConfirmationNo creates a human-readable confirmation number (e.g. VT-20261205-A1B2).
func GenerateConfirmationNo(now time.Time) (string, error) {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("VT-%s-%s", now.UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:]))), nil
}

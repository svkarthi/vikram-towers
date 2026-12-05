package domain

import (
	"errors"
	"time"
)

var (
	ErrReservationNotFound = errors.New("reservation not found")
	ErrAlreadyCheckedIn    = errors.New("reservation is already checked in")
	ErrNotCheckedIn        = errors.New("reservation is not currently checked in")
	ErrAlreadyCheckedOut   = errors.New("reservation is already checked out")
	ErrInvalidTransition   = errors.New("reservation cannot perform this stay transition")
	ErrRoomNotReady        = errors.New("one or more allocated rooms are not operationally available for check-in")
	ErrInvalidInput        = errors.New("invalid stay input")
	ErrConflict            = errors.New("concurrent modification conflict")
)

// Stay represents an actual guest occupancy lifecycle tied 1:1 to a reservation.
type Stay struct {
	ID                 string
	ReservationID      string
	ConfirmationNo     string
	GuestName          string
	RoomNumbers        []string
	CheckedInAt        time.Time
	CheckedInByUserID  *string
	CheckedOutAt       *time.Time
	CheckedOutByUserID *string
	CheckInNotes       string
	CheckOutNotes      string
	SettlementOverride bool
	Version            int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

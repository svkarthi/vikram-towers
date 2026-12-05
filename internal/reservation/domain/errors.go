package domain

import "errors"

var (
	ErrReservationNotFound = errors.New("reservation not found")
	ErrRoomUnavailable     = errors.New("one or more selected rooms are unavailable for the requested dates")
	ErrRoomNotAllocatable  = errors.New("room is in maintenance or out of service and cannot be allocated")
	ErrInvalidDates        = errors.New("check-out date must be after check-in date")
	ErrInvalidInput        = errors.New("invalid reservation input")
	ErrInvalidTransition   = errors.New("invalid reservation status transition")
	ErrDiscountForbidden   = errors.New("only administrators or managers may apply discounts")
	ErrConflict            = errors.New("concurrent modification conflict")
)

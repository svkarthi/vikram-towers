package domain

import "errors"

var (
	ErrRoomTypeNotFound = errors.New("room type not found")
	ErrRoomTypeExists   = errors.New("room type name already exists")
	ErrRoomNotFound     = errors.New("room not found")
	ErrRoomExists       = errors.New("room number already exists")
	ErrInvalidStatus    = errors.New("invalid room operational status")
	ErrInvalidInput     = errors.New("invalid room input")
	ErrConflict         = errors.New("concurrent modification conflict")
)

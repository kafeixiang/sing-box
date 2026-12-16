package v2raykcp

import "errors"

var (
	// ErrIOTimeout is returned when I/O operation times out
	ErrIOTimeout = errors.New("i/o timeout")
	// ErrClosedConnection is returned when connection is closed
	ErrClosedConnection = errors.New("connection closed")
	errInvalidAuth      = errors.New("invalid auth")
)

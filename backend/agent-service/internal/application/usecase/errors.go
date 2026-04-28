package usecase

import "errors"

var (
	// ErrInvalidInput is returned when the caller supplies malformed or disallowed input.
	ErrInvalidInput = errors.New("invalid input")

	// ErrNotFound is returned when a requested resource does not exist.
	ErrNotFound = errors.New("not found")
)

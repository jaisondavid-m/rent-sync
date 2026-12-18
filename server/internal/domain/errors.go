package domain

import "errors"

var (
	ErrEmailTaken        = errors.New("email already registered")
	ErrInvalidInvitation = errors.New("invalid or expired invitation")
	ErrForbidden         = errors.New("forbidden")
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
)

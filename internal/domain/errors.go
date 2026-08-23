package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalidState = errors.New("invalid state")
	ErrCapacity     = errors.New("camp capacity exceeded")
	ErrUnauthorized = errors.New("unauthorized")
	ErrIdempotency  = errors.New("idempotency key reused")
)

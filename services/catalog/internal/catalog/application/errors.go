package application

import "errors"

var (
	ErrDuplicateFlowerType = errors.New("flower type already exists")
	ErrFlowerTypeNotFound  = errors.New("flower type not found")
	ErrProviderMismatch    = errors.New("provider mismatch")
	ErrIdempotencyConflict = errors.New("idempotency payload conflict")
)

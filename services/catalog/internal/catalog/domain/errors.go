package domain

import "errors"

var (
	ErrInvalidFlowerType = errors.New("invalid flower type")
	ErrInvalidLot        = errors.New("invalid lot")
)

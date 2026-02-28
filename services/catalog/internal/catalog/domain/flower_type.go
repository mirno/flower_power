package domain

import (
	"fmt"
	"strings"
	"time"
)

// FlowerType is a core catalog aggregate describing a tradable flower kind.
type FlowerType struct {
	ID        string
	Code      string
	Name      string
	Color     string
	Team      string
	CreatedAt time.Time
}

type NewFlowerTypeInput struct {
	ID        string
	Code      string
	Name      string
	Color     string
	Team      string
	CreatedAt time.Time
}

func NewFlowerType(input NewFlowerTypeInput) (FlowerType, error) {
	if strings.TrimSpace(input.ID) == "" {
		return FlowerType{}, fmt.Errorf("%w: id is required", ErrInvalidFlowerType)
	}
	if strings.TrimSpace(input.Code) == "" {
		return FlowerType{}, fmt.Errorf("%w: code is required", ErrInvalidFlowerType)
	}
	if strings.TrimSpace(input.Name) == "" {
		return FlowerType{}, fmt.Errorf("%w: name is required", ErrInvalidFlowerType)
	}
	if strings.TrimSpace(input.Team) == "" {
		return FlowerType{}, fmt.Errorf("%w: team is required", ErrInvalidFlowerType)
	}

	createdAt := input.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	return FlowerType{
		ID:        strings.TrimSpace(input.ID),
		Code:      strings.ToUpper(strings.TrimSpace(input.Code)),
		Name:      strings.TrimSpace(input.Name),
		Color:     strings.TrimSpace(input.Color),
		Team:      strings.TrimSpace(input.Team),
		CreatedAt: createdAt,
	}, nil
}

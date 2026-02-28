package domain

import (
	"fmt"
	"strings"
	"time"
)

// Lot is the unit that providers enqueue for auction.
type Lot struct {
	ID               string
	ProviderID       string
	FlowerTypeID     string
	Amount           int
	StemLengthCmMin  int
	Ripeness         string
	LightingStrategy string
	Country          string
	Location         string
	CreatedAt        time.Time
}

type NewLotInput struct {
	ID               string
	ProviderID       string
	FlowerTypeID     string
	Amount           int
	StemLengthCmMin  int
	Ripeness         string
	LightingStrategy string
	Country          string
	Location         string
	CreatedAt        time.Time
}

func NewLot(input NewLotInput) (Lot, error) {
	if strings.TrimSpace(input.ID) == "" {
		return Lot{}, fmt.Errorf("%w: id is required", ErrInvalidLot)
	}
	if strings.TrimSpace(input.ProviderID) == "" {
		return Lot{}, fmt.Errorf("%w: providerId is required", ErrInvalidLot)
	}
	if strings.TrimSpace(input.FlowerTypeID) == "" {
		return Lot{}, fmt.Errorf("%w: flowerTypeId is required", ErrInvalidLot)
	}
	if input.Amount <= 0 {
		return Lot{}, fmt.Errorf("%w: amount must be > 0", ErrInvalidLot)
	}
	if input.StemLengthCmMin <= 0 {
		return Lot{}, fmt.Errorf("%w: stemLengthCmMin must be > 0", ErrInvalidLot)
	}

	createdAt := input.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	return Lot{
		ID:               strings.TrimSpace(input.ID),
		ProviderID:       strings.TrimSpace(input.ProviderID),
		FlowerTypeID:     strings.TrimSpace(input.FlowerTypeID),
		Amount:           input.Amount,
		StemLengthCmMin:  input.StemLengthCmMin,
		Ripeness:         strings.TrimSpace(input.Ripeness),
		LightingStrategy: strings.TrimSpace(input.LightingStrategy),
		Country:          strings.TrimSpace(input.Country),
		Location:         strings.TrimSpace(input.Location),
		CreatedAt:        createdAt,
	}, nil
}

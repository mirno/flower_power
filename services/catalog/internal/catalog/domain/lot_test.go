package domain_test

import (
	"testing"

	"flower_power/services/catalog/internal/catalog/domain"
)

func TestNewLot_Valid(t *testing.T) {
	lot, err := domain.NewLot(domain.NewLotInput{
		ID:               "lot-1",
		ProviderID:       "provider-1",
		FlowerTypeID:     "ft-1",
		Amount:           120,
		StemLengthCmMin:  40,
		Ripeness:         "Ripe",
		LightingStrategy: "Natural",
		Country:          "NL",
		Location:         "Aalsmeer",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if lot.Amount != 120 {
		t.Fatalf("expected amount 120, got %d", lot.Amount)
	}
}

func TestNewLot_InvalidWhenAmountNotPositive(t *testing.T) {
	_, err := domain.NewLot(domain.NewLotInput{
		ID:               "lot-1",
		ProviderID:       "provider-1",
		FlowerTypeID:     "ft-1",
		Amount:           0,
		StemLengthCmMin:  40,
		Ripeness:         "Ripe",
		LightingStrategy: "Natural",
		Country:          "NL",
		Location:         "Aalsmeer",
	})
	if err == nil {
		t.Fatalf("expected error for non-positive amount")
	}
}

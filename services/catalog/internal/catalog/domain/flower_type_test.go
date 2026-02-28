package domain_test

import (
	"testing"

	"flower_power/services/catalog/internal/catalog/domain"
)

func TestNewFlowerType_Valid(t *testing.T) {
	typeInput := domain.NewFlowerTypeInput{
		ID:    "ft-1",
		Code:  "ROSE_RED",
		Name:  "Red Rose",
		Color: "red",
		Team:  "team-a",
	}

	flowerType, err := domain.NewFlowerType(typeInput)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if flowerType.Code != "ROSE_RED" {
		t.Fatalf("expected code ROSE_RED, got %s", flowerType.Code)
	}
}

func TestNewFlowerType_InvalidWhenMissingCode(t *testing.T) {
	_, err := domain.NewFlowerType(domain.NewFlowerTypeInput{
		ID:    "ft-1",
		Name:  "Red Rose",
		Color: "red",
		Team:  "team-a",
	})
	if err == nil {
		t.Fatalf("expected error for missing code")
	}
}

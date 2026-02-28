package application_test

import (
	"context"
	"errors"
	"testing"

	"flower_power/services/catalog/internal/catalog/application"
	"flower_power/services/catalog/internal/catalog/infrastructure/memory"
)

func TestQueryService_GetLot_NotFound(t *testing.T) {
	repos := memory.NewRepositoryFactory()
	query := application.NewQueryService(repos.Lots(), repos.FlowerTypes())

	_, err := query.GetLot(context.Background(), "missing")
	if !errors.Is(err, application.ErrLotNotFound) {
		t.Fatalf("expected ErrLotNotFound, got %v", err)
	}
}

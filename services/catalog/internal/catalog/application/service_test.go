package application_test

import (
	"context"
	"errors"
	"testing"

	"flower_power/services/catalog/internal/catalog/application"
	"flower_power/services/catalog/internal/catalog/infrastructure/events"
	"flower_power/services/catalog/internal/catalog/infrastructure/memory"
)

func TestCommandService_RegisterFlowerType_DuplicateCodeRejected(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()

	cmd := application.RegisterFlowerTypeCommand{
		Code:  "ROSE_RED",
		Name:  "Red Rose",
		Color: "red",
		Team:  "team-a",
	}

	if _, err := svc.RegisterFlowerType(ctx, cmd); err != nil {
		t.Fatalf("expected first registration to succeed, got %v", err)
	}

	if _, err := svc.RegisterFlowerType(ctx, cmd); err == nil {
		t.Fatalf("expected duplicate code registration to fail")
	}
}

func TestCommandService_InsertLot_RejectsProviderMismatch(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()

	ft, err := svc.RegisterFlowerType(ctx, application.RegisterFlowerTypeCommand{
		Code:  "TULIP_YELLOW",
		Name:  "Yellow Tulip",
		Color: "yellow",
		Team:  "team-a",
	})
	if err != nil {
		t.Fatalf("setup: register flower type failed: %v", err)
	}

	_, err = svc.InsertLot(ctx, application.InsertLotCommand{
		ProviderID:       "provider-1",
		ActorProviderID:  "provider-2",
		FlowerTypeID:     ft.ID,
		Amount:           200,
		StemLengthCmMin:  45,
		Ripeness:         "Ripe",
		LightingStrategy: "Natural",
		Country:          "NL",
		Location:         "Aalsmeer",
		IdempotencyKey:   "idem-1",
	})
	if err == nil {
		t.Fatalf("expected provider mismatch to be rejected")
	}
}

func TestCommandService_InsertLot_IdempotencyReturnsSameLot(t *testing.T) {
	svc, publisher := newService(t)
	ctx := context.Background()

	ft, err := svc.RegisterFlowerType(ctx, application.RegisterFlowerTypeCommand{
		Code:  "LILY_WHITE",
		Name:  "White Lily",
		Color: "white",
		Team:  "team-a",
	})
	if err != nil {
		t.Fatalf("setup: register flower type failed: %v", err)
	}

	cmd := application.InsertLotCommand{
		ProviderID:       "provider-1",
		ActorProviderID:  "provider-1",
		FlowerTypeID:     ft.ID,
		Amount:           300,
		StemLengthCmMin:  50,
		Ripeness:         "Ripe",
		LightingStrategy: "Mixed",
		Country:          "NL",
		Location:         "Rijnsburg",
		IdempotencyKey:   "idem-lot-1",
	}

	first, err := svc.InsertLot(ctx, cmd)
	if err != nil {
		t.Fatalf("first insert failed: %v", err)
	}
	second, err := svc.InsertLot(ctx, cmd)
	if err != nil {
		t.Fatalf("second insert failed: %v", err)
	}

	if first.ID != second.ID {
		t.Fatalf("expected same lot id for idempotent replay, got %s vs %s", first.ID, second.ID)
	}

	lotInserted := 0
	for _, e := range publisher.Events() {
		if e.Name == "lot.inserted" {
			lotInserted++
		}
	}
	if lotInserted != 1 {
		t.Fatalf("expected exactly one lot.inserted event, got %d", lotInserted)
	}
}

func TestCommandService_InsertLot_IdempotencyConflictWhenPayloadChanges(t *testing.T) {
	svc, _ := newService(t)
	ctx := context.Background()

	ft, err := svc.RegisterFlowerType(ctx, application.RegisterFlowerTypeCommand{
		Code:  "CARNATION_PINK",
		Name:  "Pink Carnation",
		Color: "pink",
		Team:  "team-a",
	})
	if err != nil {
		t.Fatalf("setup: register flower type failed: %v", err)
	}

	base := application.InsertLotCommand{
		ProviderID:       "provider-1",
		ActorProviderID:  "provider-1",
		FlowerTypeID:     ft.ID,
		Amount:           90,
		StemLengthCmMin:  35,
		Ripeness:         "Ripe",
		LightingStrategy: "Natural",
		Country:          "NL",
		Location:         "Aalsmeer",
		IdempotencyKey:   "idem-conflict-1",
	}
	if _, err := svc.InsertLot(ctx, base); err != nil {
		t.Fatalf("first insert failed: %v", err)
	}

	changed := base
	changed.Amount = 91
	if _, err := svc.InsertLot(ctx, changed); !errors.Is(err, application.ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
}

func newService(t *testing.T) (application.CommandService, *events.InMemoryPublisher) {
	t.Helper()

	repos := memory.NewRepositoryFactory()
	publisher := events.NewInMemoryPublisher()

	svc, err := application.NewCommandService(
		repos.FlowerTypes(),
		repos.Lots(),
		repos.Idempotency(),
		publisher,
		application.WithIDGenerator(memory.NewIDGenerator("test")),
	)
	if err != nil {
		t.Fatalf("new command service failed: %v", err)
	}
	return svc, publisher
}

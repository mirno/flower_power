package application_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"flower_power/services/catalog/internal/catalog/application"
)

type stubCommandService struct {
	registerCalled bool
	insertCalled   bool
}

func (s *stubCommandService) RegisterFlowerType(_ context.Context, _ application.RegisterFlowerTypeCommand) (application.FlowerTypeView, error) {
	s.registerCalled = true
	return application.FlowerTypeView{ID: "ft-stub"}, nil
}

func (s *stubCommandService) InsertLot(_ context.Context, _ application.InsertLotCommand) (application.LotView, error) {
	s.insertCalled = true
	return application.LotView{ID: "lot-stub"}, nil
}

func TestLoggingDecorator_DelegatesToWrappedService(t *testing.T) {
	base := &stubCommandService{}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	decorated := application.NewLoggingCommandServiceDecorator(base, logger)

	if _, err := decorated.RegisterFlowerType(context.Background(), application.RegisterFlowerTypeCommand{Code: "R"}); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if _, err := decorated.InsertLot(context.Background(), application.InsertLotCommand{ProviderID: "p"}); err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	if !base.registerCalled || !base.insertCalled {
		t.Fatalf("expected wrapped service methods to be called")
	}
	if logs.Len() == 0 {
		t.Fatalf("expected logs to be produced")
	}
}

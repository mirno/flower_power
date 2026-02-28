package application

import (
	"context"
	"log/slog"
)

// LoggingCommandServiceDecorator decorates CommandService with structured logs.
type LoggingCommandServiceDecorator struct {
	next   CommandService
	logger *slog.Logger
}

func NewLoggingCommandServiceDecorator(next CommandService, logger *slog.Logger) CommandService {
	if logger == nil {
		logger = slog.Default()
	}
	return &LoggingCommandServiceDecorator{next: next, logger: logger}
}

func (d *LoggingCommandServiceDecorator) RegisterFlowerType(ctx context.Context, cmd RegisterFlowerTypeCommand) (FlowerTypeView, error) {
	d.logger.Info("register flower type", "code", cmd.Code, "team", cmd.Team)
	result, err := d.next.RegisterFlowerType(ctx, cmd)
	if err != nil {
		d.logger.Error("register flower type failed", "error", err)
		return FlowerTypeView{}, err
	}
	return result, nil
}

func (d *LoggingCommandServiceDecorator) InsertLot(ctx context.Context, cmd InsertLotCommand) (LotView, error) {
	d.logger.Info("insert lot", "providerId", cmd.ProviderID, "flowerTypeId", cmd.FlowerTypeID)
	result, err := d.next.InsertLot(ctx, cmd)
	if err != nil {
		d.logger.Error("insert lot failed", "error", err)
		return LotView{}, err
	}
	return result, nil
}

package application

import (
	"context"

	"flower_power/services/catalog/internal/catalog/domain"
)

type FlowerTypeRepository interface {
	FindByCode(ctx context.Context, code string) (domain.FlowerType, bool, error)
	FindByID(ctx context.Context, id string) (domain.FlowerType, bool, error)
	Save(ctx context.Context, flowerType domain.FlowerType) error
}

type LotRepository interface {
	FindByID(ctx context.Context, id string) (domain.Lot, bool, error)
	Save(ctx context.Context, lot domain.Lot) error
}

type IdempotencyRecord struct {
	Key         string
	CommandKey  string
	ResultLotID string
}

type IdempotencyRepository interface {
	FindByKey(ctx context.Context, key string) (IdempotencyRecord, bool, error)
	Save(ctx context.Context, record IdempotencyRecord) error
}

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

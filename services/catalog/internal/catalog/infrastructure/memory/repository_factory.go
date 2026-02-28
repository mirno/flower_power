package memory

import "flower_power/services/catalog/internal/catalog/application"

// RepositoryFactory is a simple adapter factory used in tests/dev bootstrap.
type RepositoryFactory struct {
	flowerTypes *FlowerTypeRepository
	lots        *LotRepository
	idempotency *IdempotencyRepository
}

func NewRepositoryFactory() *RepositoryFactory {
	return &RepositoryFactory{
		flowerTypes: NewFlowerTypeRepository(),
		lots:        NewLotRepository(),
		idempotency: NewIdempotencyRepository(),
	}
}

func (f *RepositoryFactory) FlowerTypes() application.FlowerTypeRepository {
	return f.flowerTypes
}

func (f *RepositoryFactory) Lots() application.LotRepository {
	return f.lots
}

func (f *RepositoryFactory) Idempotency() application.IdempotencyRepository {
	return f.idempotency
}

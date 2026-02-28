package memory

import (
	"context"
	"strings"
	"sync"

	"flower_power/services/catalog/internal/catalog/domain"
)

type FlowerTypeRepository struct {
	mu     sync.RWMutex
	byID   map[string]domain.FlowerType
	byCode map[string]string
}

func NewFlowerTypeRepository() *FlowerTypeRepository {
	return &FlowerTypeRepository{
		byID:   make(map[string]domain.FlowerType),
		byCode: make(map[string]string),
	}
}

func (r *FlowerTypeRepository) FindByCode(_ context.Context, code string) (domain.FlowerType, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, found := r.byCode[strings.ToUpper(strings.TrimSpace(code))]
	if !found {
		return domain.FlowerType{}, false, nil
	}
	ft, ok := r.byID[id]
	if !ok {
		return domain.FlowerType{}, false, nil
	}
	return ft, true, nil
}

func (r *FlowerTypeRepository) FindByID(_ context.Context, id string) (domain.FlowerType, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ft, found := r.byID[strings.TrimSpace(id)]
	return ft, found, nil
}

func (r *FlowerTypeRepository) Save(_ context.Context, flowerType domain.FlowerType) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[flowerType.ID] = flowerType
	r.byCode[flowerType.Code] = flowerType.ID
	return nil
}

package memory

import (
	"context"
	"strings"
	"sync"

	"flower_power/services/catalog/internal/catalog/domain"
)

type LotRepository struct {
	mu   sync.RWMutex
	byID map[string]domain.Lot
}

func NewLotRepository() *LotRepository {
	return &LotRepository{byID: make(map[string]domain.Lot)}
}

func (r *LotRepository) FindByID(_ context.Context, id string) (domain.Lot, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lot, found := r.byID[strings.TrimSpace(id)]
	return lot, found, nil
}

func (r *LotRepository) Save(_ context.Context, lot domain.Lot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[lot.ID] = lot
	return nil
}

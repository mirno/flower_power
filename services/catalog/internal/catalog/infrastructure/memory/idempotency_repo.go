package memory

import (
	"context"
	"strings"
	"sync"

	"flower_power/services/catalog/internal/catalog/application"
)

type IdempotencyRepository struct {
	mu     sync.RWMutex
	record map[string]application.IdempotencyRecord
}

func NewIdempotencyRepository() *IdempotencyRepository {
	return &IdempotencyRepository{record: make(map[string]application.IdempotencyRecord)}
}

func (r *IdempotencyRepository) FindByKey(_ context.Context, key string) (application.IdempotencyRecord, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, found := r.record[strings.TrimSpace(key)]
	return rec, found, nil
}

func (r *IdempotencyRepository) Save(_ context.Context, record application.IdempotencyRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.record[strings.TrimSpace(record.Key)] = record
	return nil
}

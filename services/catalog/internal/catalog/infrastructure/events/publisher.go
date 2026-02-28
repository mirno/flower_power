package events

import (
	"context"
	"sync"

	"flower_power/services/catalog/internal/catalog/domain"
)

type InMemoryPublisher struct {
	mu     sync.RWMutex
	events []domain.Event
}

func NewInMemoryPublisher() *InMemoryPublisher {
	return &InMemoryPublisher{}
}

func (p *InMemoryPublisher) Publish(_ context.Context, event domain.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

func (p *InMemoryPublisher) Events() []domain.Event {
	p.mu.RLock()
	defer p.mu.RUnlock()
	clone := make([]domain.Event, len(p.events))
	copy(clone, p.events)
	return clone
}

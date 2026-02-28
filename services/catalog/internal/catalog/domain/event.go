package domain

import "time"

// Event is a lightweight domain-event envelope used by adapters.
type Event struct {
	Name       string
	OccurredAt time.Time
	Payload    map[string]any
}

func NewEvent(name string, payload map[string]any, now time.Time) Event {
	eventTime := now
	if eventTime.IsZero() {
		eventTime = time.Now().UTC()
	}
	return Event{
		Name:       name,
		OccurredAt: eventTime,
		Payload:    payload,
	}
}

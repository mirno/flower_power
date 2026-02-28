package application

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

type IDGenerator func(prefix string) string

type options struct {
	now         func() time.Time
	idGenerator IDGenerator
}

type Option func(*options) error

func WithClock(now func() time.Time) Option {
	return func(o *options) error {
		if now == nil {
			return errors.New("clock function must not be nil")
		}
		o.now = now
		return nil
	}
}

func WithIDGenerator(gen IDGenerator) Option {
	return func(o *options) error {
		if gen == nil {
			return errors.New("id generator must not be nil")
		}
		o.idGenerator = gen
		return nil
	}
}

var fallbackSeq uint64

func defaultOptions() options {
	return options{
		now: time.Now().UTC,
		idGenerator: func(prefix string) string {
			n := atomic.AddUint64(&fallbackSeq, 1)
			return fmt.Sprintf("%s-%d", prefix, n)
		},
	}
}

package memory

import (
	"fmt"
	"sync/atomic"

	"flower_power/services/catalog/internal/catalog/application"
)

func NewIDGenerator(seed string) application.IDGenerator {
	var seq uint64
	return func(prefix string) string {
		n := atomic.AddUint64(&seq, 1)
		if seed == "" {
			return fmt.Sprintf("%s-%d", prefix, n)
		}
		return fmt.Sprintf("%s-%s-%d", prefix, seed, n)
	}
}

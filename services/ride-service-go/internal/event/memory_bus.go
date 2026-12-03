package event

import (
	"context"
	"sync"
)

// InMemoryBus delivers events synchronously to subscribers in the same process.
// It is safe for concurrent use. Swap it for a Kafka/NATS/Redis Streams
// implementation of Bus when services are split out.
type InMemoryBus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func NewInMemoryBus() *InMemoryBus {
	return &InMemoryBus{
		handlers: make(map[string][]Handler),
	}
}

func (b *InMemoryBus) Subscribe(
	eventName string,
	handler Handler,
) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventName] = append(
		b.handlers[eventName],
		handler,
	)
}

func (b *InMemoryBus) Publish(
	ctx context.Context,
	event Event,
) error {
	// Copy the handler list so handlers can publish further events
	// without holding the lock.
	b.mu.RLock()
	handlers := append([]Handler(nil), b.handlers[event.Name()]...)
	b.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

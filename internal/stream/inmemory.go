package stream

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// Not for cross-process use — just demos and tests.
type InMemoryBus struct {
	mu     sync.RWMutex
	closed atomic.Bool
	topics map[string]chan Message
	offset atomic.Int64
}

func NewInMemoryBus() *InMemoryBus {
	return &InMemoryBus{
		topics: make(map[string]chan Message),
	}
}

func (b *InMemoryBus) Publish(ctx context.Context, topic, key string, value []byte) error {
	if b.closed.Load() {
		return errors.New("bus closed")
	}
	b.mu.RLock()
	ch, ok := b.topics[topic]
	b.mu.RUnlock()
	if !ok {
		return errors.New("topic not found")
	}
	msg := Message{
		Key:       key,
		Value:     value,
		Offset:    b.offset.Add(1),
		Timestamp: time.Now().UTC(),
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case ch <- msg:
		return nil
	}
}

func (b *InMemoryBus) Subscribe(ctx context.Context, topic string) (<-chan Message, error) {
	if b.closed.Load() {
		return nil, errors.New("bus closed")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.topics[topic]; ok {
		return ch, nil
	}
	ch := make(chan Message, 256)
	b.topics[topic] = ch
	return ch, nil
}

func (b *InMemoryBus) Close() error {
	if b.closed.Swap(true) {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.topics {
		close(ch)
	}
	return nil
}

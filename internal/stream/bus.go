package stream

import (
	"context"
	"time"
)

const TopicTransactions = "solana.transactions.v1"

type Message struct {
	Key       string
	Value     []byte
	Offset    int64
	Timestamp time.Time
}

type Bus interface {
	Publish(ctx context.Context, topic, key string, value []byte) error
	Subscribe(ctx context.Context, topic string) (<-chan Message, error)
	Close() error
}

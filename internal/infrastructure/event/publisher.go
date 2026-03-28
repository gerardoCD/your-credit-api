// Package event provides domain event publishing and consuming via Redis Streams.
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/darient/credit-service/internal/domain"
)

const streamName = "credit-events"

// RedisPublisher implements domain.EventPublisher using Redis Streams.
type RedisPublisher struct {
	client *redis.Client
}

// NewRedisPublisher creates a new Redis Streams event publisher.
func NewRedisPublisher(client *redis.Client) *RedisPublisher {
	return &RedisPublisher{client: client}
}

// Publish sends a domain event to the Redis Stream.
func (p *RedisPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling event: %w", err)
	}

	return p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: streamName,
		Values: map[string]interface{}{
			"type": event.Type,
			"data": string(data),
		},
	}).Err()
}

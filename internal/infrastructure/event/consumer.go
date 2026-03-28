package event

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/darient/credit-service/internal/domain"
)

const (
	consumerGroup = "credit-service-group"
	consumerName  = "credit-service-consumer-1"
)

// EventHandler processes a single domain event.
type EventHandler func(ctx context.Context, event domain.DomainEvent) error

// Consumer reads domain events from a Redis Stream using consumer groups.
type Consumer struct {
	client   *redis.Client
	logger   *slog.Logger
	handlers map[string]EventHandler
}

// NewConsumer creates a new event consumer.
func NewConsumer(client *redis.Client, logger *slog.Logger) *Consumer {
	return &Consumer{
		client:   client,
		logger:   logger,
		handlers: make(map[string]EventHandler),
	}
}

// Register adds a handler for a specific event type.
func (c *Consumer) Register(eventType string, handler EventHandler) {
	c.handlers[eventType] = handler
}

// Start begins consuming events from the stream. It blocks until ctx is cancelled.
func (c *Consumer) Start(ctx context.Context) {
	// Create consumer group if it doesn't exist.
	err := c.client.XGroupCreateMkStream(ctx, streamName, consumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		c.logger.Error("creating consumer group", "error", err)
	}

	c.logger.Info("event consumer started", "stream", streamName, "group", consumerGroup)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("event consumer stopped")
			return
		default:
			c.readAndProcess(ctx)
		}
	}
}

func (c *Consumer) readAndProcess(ctx context.Context) {
	streams, err := c.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    consumerGroup,
		Consumer: consumerName,
		Streams:  []string{streamName, ">"},
		Count:    10,
		Block:    5 * time.Second,
	}).Result()

	if err != nil {
		if err == redis.Nil {
			return
		}
		if ctx.Err() != nil {
			return
		}
		c.logger.Error("reading from stream", "error", err)
		time.Sleep(time.Second)
		return
	}

	for _, stream := range streams {
		for _, msg := range stream.Messages {
			c.processMessage(ctx, msg)
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg redis.XMessage) {
	eventType, _ := msg.Values["type"].(string)
	data, _ := msg.Values["data"].(string)

	var event domain.DomainEvent
	if err := json.Unmarshal([]byte(data), &event); err != nil {
		c.logger.Error("unmarshaling event", "error", err, "message_id", msg.ID)
		c.client.XAck(ctx, streamName, consumerGroup, msg.ID)
		return
	}

	// json.Unmarshal leaves Payload as map[string]interface{} because the
	// field type is interface{}. Re-marshal and decode into the concrete
	// domain type so downstream handlers can use type assertions.
	if err := c.hydratePayload(&event); err != nil {
		c.logger.Error("hydrating event payload", "error", err, "message_id", msg.ID)
		c.client.XAck(ctx, streamName, consumerGroup, msg.ID)
		return
	}

	handler, ok := c.handlers[eventType]
	if !ok {
		c.client.XAck(ctx, streamName, consumerGroup, msg.ID)
		return
	}

	if err := handler(ctx, event); err != nil {
		c.logger.Error("handling event", "type", eventType, "error", err, "message_id", msg.ID)
	}

	c.client.XAck(ctx, streamName, consumerGroup, msg.ID)
}

// hydratePayload re-decodes event.Payload from the raw JSON map into the
// concrete domain struct that matches event.Type.
func (c *Consumer) hydratePayload(event *domain.DomainEvent) error {
	raw, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}

	switch event.Type {
	case domain.EventCreditCreated, domain.EventCreditApproved, domain.EventCreditRejected:
		var credit domain.Credit
		if err := json.Unmarshal(raw, &credit); err != nil {
			return err
		}
		event.Payload = &credit
	}
	return nil
}

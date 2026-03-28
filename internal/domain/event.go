package domain

import (
	"context"
	"time"
)

// Event type constants for domain events.
const (
	EventCreditCreated  = "CreditCreated"
	EventCreditApproved = "CreditApproved"
	EventCreditRejected = "CreditRejected"
)

// DomainEvent represents a significant occurrence in the domain.
type DomainEvent struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Payload    interface{} `json:"payload"`
	OccurredAt time.Time   `json:"occurred_at"`
}

// EventPublisher defines the interface for publishing domain events.
type EventPublisher interface {
	Publish(ctx context.Context, event DomainEvent) error
}

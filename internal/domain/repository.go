package domain

import (
	"context"

	"github.com/google/uuid"
)

// ClientRepository defines the data access interface for clients.
type ClientRepository interface {
	Create(ctx context.Context, client *Client) error
	GetByID(ctx context.Context, id uuid.UUID) (*Client, error)
	List(ctx context.Context, limit, offset int) ([]*Client, int64, error)
	Update(ctx context.Context, client *Client) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// BankRepository defines the data access interface for banks.
type BankRepository interface {
	Create(ctx context.Context, bank *Bank) error
	GetByID(ctx context.Context, id uuid.UUID) (*Bank, error)
	List(ctx context.Context, limit, offset int) ([]*Bank, int64, error)
}

// CreditRepository defines the data access interface for credits.
type CreditRepository interface {
	Create(ctx context.Context, credit *Credit) error
	GetByID(ctx context.Context, id uuid.UUID) (*Credit, error)
	List(ctx context.Context, limit, offset int) ([]*Credit, int64, error)
	ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*Credit, int64, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status CreditStatus) error
	ListByStatus(ctx context.Context, status CreditStatus) ([]*Credit, error)
}

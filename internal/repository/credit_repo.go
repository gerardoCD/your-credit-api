package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
)

// CreditRepoWrapper wraps a database credit repository.
// Credits have no caching, so all methods are direct passthroughs.
type CreditRepoWrapper struct {
	db domain.CreditRepository
}

// NewCreditRepoWrapper creates a new credit repository wrapper.
func NewCreditRepoWrapper(db domain.CreditRepository) *CreditRepoWrapper {
	return &CreditRepoWrapper{db: db}
}

// Create delegates to the database repository.
func (r *CreditRepoWrapper) Create(ctx context.Context, credit *domain.Credit) error {
	return r.db.Create(ctx, credit)
}

// GetByID delegates to the database repository.
func (r *CreditRepoWrapper) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	return r.db.GetByID(ctx, id)
}

// List delegates to the database repository.
func (r *CreditRepoWrapper) List(ctx context.Context, limit, offset int) ([]*domain.Credit, int64, error) {
	return r.db.List(ctx, limit, offset)
}

// ListByClientID delegates to the database repository.
func (r *CreditRepoWrapper) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, int64, error) {
	return r.db.ListByClientID(ctx, clientID, limit, offset)
}

// UpdateStatus delegates to the database repository.
func (r *CreditRepoWrapper) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) error {
	return r.db.UpdateStatus(ctx, id, status)
}

// ListByStatus delegates to the database repository.
func (r *CreditRepoWrapper) ListByStatus(ctx context.Context, status domain.CreditStatus) ([]*domain.Credit, error) {
	return r.db.ListByStatus(ctx, status)
}

package repository

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
	rediscache "github.com/darient/credit-service/internal/infrastructure/redis"
)

const bankListCacheKey = "banks:list"
const bankListCacheTTL = 10 * time.Minute

// CachedBankRepo wraps a database bank repository with cache-aside logic.
type CachedBankRepo struct {
	db    domain.BankRepository
	cache rediscache.Cache
	log   *slog.Logger
}

// NewCachedBankRepo creates a new cached bank repository.
func NewCachedBankRepo(db domain.BankRepository, cache rediscache.Cache, log *slog.Logger) *CachedBankRepo {
	return &CachedBankRepo{db: db, cache: cache, log: log}
}

// Create delegates to the database and invalidates the banks list cache.
func (r *CachedBankRepo) Create(ctx context.Context, bank *domain.Bank) error {
	if err := r.db.Create(ctx, bank); err != nil {
		return err
	}

	if err := r.cache.Delete(ctx, bankListCacheKey); err != nil {
		r.log.Warn("failed to invalidate banks list cache", "error", err)
	}

	return nil
}

// GetByID delegates to the database repository.
func (r *CachedBankRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	return r.db.GetByID(ctx, id)
}

// List checks the cache for the first page, then falls back to the database.
func (r *CachedBankRepo) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	// Only cache the default first page.
	if offset == 0 {
		var cached []*domain.Bank
		if err := r.cache.Get(ctx, bankListCacheKey, &cached); err == nil {
			return cached, int64(len(cached)), nil
		}
	}

	banks, total, err := r.db.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	if offset == 0 {
		if cErr := r.cache.Set(ctx, bankListCacheKey, banks, bankListCacheTTL); cErr != nil {
			r.log.Warn("failed to cache banks list", "error", cErr)
		}
	}

	return banks, total, nil
}

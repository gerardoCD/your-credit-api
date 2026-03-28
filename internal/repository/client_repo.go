// Package repository provides cached repository implementations that orchestrate
// between cache and database storage.
package repository

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
	rediscache "github.com/darient/credit-service/internal/infrastructure/redis"
)

const clientCacheTTL = 5 * time.Minute

// CachedClientRepo wraps a database client repository with cache-aside logic.
type CachedClientRepo struct {
	db    domain.ClientRepository
	cache rediscache.Cache
	log   *slog.Logger
}

// NewCachedClientRepo creates a new cached client repository.
func NewCachedClientRepo(db domain.ClientRepository, cache rediscache.Cache, log *slog.Logger) *CachedClientRepo {
	return &CachedClientRepo{db: db, cache: cache, log: log}
}

// Create delegates to the database repository.
func (r *CachedClientRepo) Create(ctx context.Context, client *domain.Client) error {
	return r.db.Create(ctx, client)
}

// GetByID checks the cache first, then falls back to the database.
func (r *CachedClientRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	cacheKey := fmt.Sprintf("client:%s", id)

	var cached domain.Client
	if err := r.cache.Get(ctx, cacheKey, &cached); err == nil {
		return &cached, nil
	}

	client, err := r.db.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if cErr := r.cache.Set(ctx, cacheKey, client, clientCacheTTL); cErr != nil {
		r.log.Warn("failed to cache client", "client_id", id, "error", cErr)
	}

	return client, nil
}

// List delegates to the database repository.
func (r *CachedClientRepo) List(ctx context.Context, limit, offset int) ([]*domain.Client, int64, error) {
	return r.db.List(ctx, limit, offset)
}

// Update delegates to the database and invalidates the cache.
func (r *CachedClientRepo) Update(ctx context.Context, client *domain.Client) error {
	if err := r.db.Update(ctx, client); err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("client:%s", client.ID)
	if err := r.cache.Delete(ctx, cacheKey); err != nil {
		r.log.Warn("failed to invalidate client cache", "client_id", client.ID, "error", err)
	}

	return nil
}

// Delete delegates to the database and invalidates the cache.
func (r *CachedClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.Delete(ctx, id); err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("client:%s", id)
	if err := r.cache.Delete(ctx, cacheKey); err != nil {
		r.log.Warn("failed to invalidate client cache", "client_id", id, "error", err)
	}

	return nil
}

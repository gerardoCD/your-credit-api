// Package service implements the business logic layer.
package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
)

// ClientService handles business logic for client operations.
type ClientService struct {
	repo      domain.ClientRepository
	publisher domain.EventPublisher
	logger    *slog.Logger
}

// NewClientService creates a new client service with all dependencies.
func NewClientService(
	repo domain.ClientRepository,
	publisher domain.EventPublisher,
	logger *slog.Logger,
) *ClientService {
	return &ClientService{
		repo:      repo,
		publisher: publisher,
		logger:    logger,
	}
}

// Create validates and persists a new client.
func (s *ClientService) Create(ctx context.Context, client *domain.Client) error {
	if err := client.Validate(); err != nil {
		return err
	}

	if err := s.repo.Create(ctx, client); err != nil {
		return fmt.Errorf("creating client: %w", err)
	}

	s.logger.Info("client created", "client_id", client.ID, "email", client.Email)
	return nil
}

// GetByID retrieves a client by ID.
func (s *ClientService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	return s.repo.GetByID(ctx, id)
}

// List retrieves a paginated list of clients.
func (s *ClientService) List(ctx context.Context, limit, offset int) ([]*domain.Client, int64, error) {
	return s.repo.List(ctx, limit, offset)
}

// Update validates and updates an existing client.
func (s *ClientService) Update(ctx context.Context, client *domain.Client) error {
	if err := client.Validate(); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, client); err != nil {
		return fmt.Errorf("updating client: %w", err)
	}

	s.logger.Info("client updated", "client_id", client.ID)
	return nil
}

// Delete removes a client.
func (s *ClientService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting client: %w", err)
	}

	s.logger.Info("client deleted", "client_id", id)
	return nil
}

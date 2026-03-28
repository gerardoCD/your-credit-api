package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
)

// BankService handles business logic for bank operations.
type BankService struct {
	repo   domain.BankRepository
	logger *slog.Logger
}

// NewBankService creates a new bank service with all dependencies.
func NewBankService(
	repo domain.BankRepository,
	logger *slog.Logger,
) *BankService {
	return &BankService{
		repo:   repo,
		logger: logger,
	}
}

// Create validates and persists a new bank.
func (s *BankService) Create(ctx context.Context, bank *domain.Bank) error {
	if err := bank.Validate(); err != nil {
		return err
	}

	if err := s.repo.Create(ctx, bank); err != nil {
		return fmt.Errorf("creating bank: %w", err)
	}

	s.logger.Info("bank created", "bank_id", bank.ID, "name", bank.Name)
	return nil
}

// GetByID retrieves a bank by its UUID.
func (s *BankService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	return s.repo.GetByID(ctx, id)
}

// List retrieves a paginated list of banks.
func (s *BankService) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	return s.repo.List(ctx, limit, offset)
}

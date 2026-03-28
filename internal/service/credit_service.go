package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/darient/credit-service/internal/domain"
	rediscache "github.com/darient/credit-service/internal/infrastructure/redis"
	"github.com/darient/credit-service/pkg/metrics"
)

const (
	creditValidationTimeout = 3 * time.Second
	lockTTL                 = 10 * time.Second
	workerPoolSize          = 5
)

// CreditService handles business logic for credit operations.
type CreditService struct {
	creditRepo domain.CreditRepository
	clientRepo domain.ClientRepository
	bankRepo   domain.BankRepository
	locker     rediscache.DistributedLocker
	publisher  domain.EventPublisher
	metrics    *metrics.Metrics
	logger     *slog.Logger
}

// NewCreditService creates a new credit service with all dependencies.
func NewCreditService(
	creditRepo domain.CreditRepository,
	clientRepo domain.ClientRepository,
	bankRepo domain.BankRepository,
	locker rediscache.DistributedLocker,
	publisher domain.EventPublisher,
	m *metrics.Metrics,
	logger *slog.Logger,
) *CreditService {
	return &CreditService{
		creditRepo: creditRepo,
		clientRepo: clientRepo,
		bankRepo:   bankRepo,
		locker:     locker,
		publisher:  publisher,
		metrics:    m,
		logger:     logger,
	}
}

// Create validates a credit application concurrently and persists it.
// Three validations run in parallel using errgroup:
// 1. Client exists and is eligible (age >= 18)
// 2. Bank exists and accepts the credit type
// 3. Eligibility score calculation (simulated)
func (s *CreditService) Create(ctx context.Context, credit *domain.Credit) error {
	if err := credit.Validate(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, creditValidationTimeout)
	defer cancel()

	g, gCtx := errgroup.WithContext(ctx)

	var client *domain.Client
	var bank *domain.Bank
	var score float64

	// Validate client exists and is eligible.
	g.Go(func() error {
		var err error
		client, err = s.clientRepo.GetByID(gCtx, credit.ClientID)
		if err != nil {
			return fmt.Errorf("validating client: %w", err)
		}
		if client.Age() < 18 {
			return domain.NewValidationError("client must be at least 18 years old", nil)
		}
		return nil
	})

	// Validate bank exists and accepts the credit type.
	g.Go(func() error {
		var err error
		bank, err = s.bankRepo.GetByID(gCtx, credit.BankID)
		if err != nil {
			return fmt.Errorf("validating bank: %w", err)
		}
		if !bank.AcceptsCreditType(credit.CreditType) {
			return domain.NewValidationError(
				fmt.Sprintf("bank %q does not accept credit type %s", bank.Name, credit.CreditType),
				nil,
			)
		}
		return nil
	})

	// Calculate eligibility score (simulated with latency).
	g.Go(func() error {
		delay := time.Duration(50+rand.Intn(51)) * time.Millisecond
		select {
		case <-gCtx.Done():
			return gCtx.Err()
		case <-time.After(delay):
		}
		score = calculateEligibilityScore()
		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}

	s.logger.Info("credit validation passed",
		"client_id", credit.ClientID,
		"bank_id", credit.BankID,
		"eligibility_score", score,
	)

	if err := s.creditRepo.Create(ctx, credit); err != nil {
		return fmt.Errorf("persisting credit: %w", err)
	}

	s.metrics.CreditsCreatedTotal.WithLabelValues(string(credit.CreditType)).Inc()

	// Publish domain event asynchronously (best-effort).
	if pubErr := s.publisher.Publish(ctx, domain.DomainEvent{
		Type:    domain.EventCreditCreated,
		Payload: credit,
	}); pubErr != nil {
		s.logger.Warn("failed to publish CreditCreated event", "error", pubErr)
	}

	return nil
}

// GetByID retrieves a credit by its UUID.
func (s *CreditService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	return s.creditRepo.GetByID(ctx, id)
}

// List retrieves a paginated list of all credits.
func (s *CreditService) List(ctx context.Context, limit, offset int) ([]*domain.Credit, int64, error) {
	return s.creditRepo.List(ctx, limit, offset)
}

// ListByClient retrieves a paginated list of credits for a specific client.
func (s *CreditService) ListByClient(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, int64, error) {
	return s.creditRepo.ListByClientID(ctx, clientID, limit, offset)
}

// UpdateStatus changes a credit's status using a distributed lock to prevent races.
func (s *CreditService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) error {
	if !domain.ValidCreditStatuses[status] {
		return domain.NewValidationError(
			fmt.Sprintf("invalid status %q", status),
			map[string]string{"status": "must be PENDING, APPROVED, or REJECTED"},
		)
	}

	lockKey := fmt.Sprintf("credit:status:%s", id)
	unlock, err := s.locker.Acquire(ctx, lockKey, lockTTL)
	if err != nil {
		return fmt.Errorf("acquiring lock for credit %s: %w", id, err)
	}
	defer func() { _ = unlock() }()

	credit, err := s.creditRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if !credit.CanTransitionTo(status) {
		return domain.NewValidationError(
			fmt.Sprintf("cannot transition from %s to %s", credit.Status, status),
			nil,
		)
	}

	if err := s.creditRepo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("updating credit status: %w", err)
	}

	// Update metrics and publish events based on the new status.
	var eventType string
	switch status {
	case domain.CreditStatusApproved:
		s.metrics.CreditsApprovedTotal.Inc()
		eventType = domain.EventCreditApproved
	case domain.CreditStatusRejected:
		s.metrics.CreditsRejectedTotal.Inc()
		eventType = domain.EventCreditRejected
	}

	if eventType != "" {
		if pubErr := s.publisher.Publish(ctx, domain.DomainEvent{
			Type:    eventType,
			Payload: map[string]interface{}{"credit_id": id, "status": status},
		}); pubErr != nil {
			s.logger.Warn("failed to publish credit status event", "error", pubErr)
		}
	}

	s.logger.Info("credit status updated", "credit_id", id, "new_status", status)
	return nil
}

// BatchProcess fetches all pending credits and processes them concurrently using a worker pool.
func (s *CreditService) BatchProcess(ctx context.Context) BatchResult {
	credits, err := s.creditRepo.ListByStatus(ctx, domain.CreditStatusPending)
	if err != nil {
		return BatchResult{Errors: []string{fmt.Sprintf("listing pending credits: %v", err)}}
	}

	pool := NewWorkerPool(workerPoolSize)

	for _, c := range credits {
		credit := c
		pool.Submit(ctx, func() error {
			// Simulate processing decision.
			score := calculateEligibilityScore()
			var newStatus domain.CreditStatus
			if score >= 0.6 {
				newStatus = domain.CreditStatusApproved
			} else {
				newStatus = domain.CreditStatusRejected
			}

			return s.UpdateStatus(ctx, credit.ID, newStatus)
		})
	}

	return pool.Wait()
}

// calculateEligibilityScore simulates an eligibility score calculation.
func calculateEligibilityScore() float64 {
	return 0.5 + rand.Float64()*0.5 // Returns a score between 0.5 and 1.0
}

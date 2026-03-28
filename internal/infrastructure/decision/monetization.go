package decision

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// BankAllocation represents the current capacity usage for a bank.
type BankAllocation struct {
	BankID    uuid.UUID `json:"bank_id"`
	BankName  string    `json:"bank_name"`
	Capacity  int       `json:"capacity"`
	Used      int       `json:"used"`
	Remaining int       `json:"remaining"`
}

// MonetizationService tracks bank capacity and simulates yield optimization.
type MonetizationService struct {
	rdb      *redis.Client
	capacity int // default daily capacity per bank
}

// NewMonetizationService creates a new monetization service.
func NewMonetizationService(rdb *redis.Client, defaultCapacity int) *MonetizationService {
	return &MonetizationService{rdb: rdb, capacity: defaultCapacity}
}

// GetAllocation returns the current allocation for a bank.
func (s *MonetizationService) GetAllocation(ctx context.Context, bankID uuid.UUID, bankName string) (*BankAllocation, error) {
	key := s.allocationKey(bankID)
	used, err := s.rdb.Get(ctx, key).Int()
	if err == redis.Nil {
		used = 0
	} else if err != nil {
		return nil, fmt.Errorf("getting allocation for bank %s: %w", bankID, err)
	}

	return &BankAllocation{
		BankID:    bankID,
		BankName:  bankName,
		Capacity:  s.capacity,
		Used:      used,
		Remaining: max(0, s.capacity-used),
	}, nil
}

// RecordUsage increments the daily usage counter for a bank.
func (s *MonetizationService) RecordUsage(ctx context.Context, bankID uuid.UUID) error {
	key := s.allocationKey(bankID)
	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 25*time.Hour) // TTL slightly over 24h to cover timezone drift
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("recording usage for bank %s: %w", bankID, err)
	}
	return nil
}

func (s *MonetizationService) allocationKey(bankID uuid.UUID) string {
	today := time.Now().Format("2006-01-02")
	return fmt.Sprintf("bank:allocation:%s:%s", bankID, today)
}

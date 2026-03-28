package repository

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
)

// --- Mocks ---

type MockCache struct {
	mock.Mock
}

func (m *MockCache) Get(ctx context.Context, key string, dest interface{}) error {
	args := m.Called(ctx, key, dest)
	return args.Error(0)
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCache) Delete(ctx context.Context, keys ...string) error {
	args := m.Called(ctx, keys)
	return args.Error(0)
}

type MockBankRepository struct {
	mock.Mock
}

func (m *MockBankRepository) Create(ctx context.Context, bank *domain.Bank) error {
	args := m.Called(ctx, bank)
	return args.Error(0)
}

func (m *MockBankRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Bank), args.Error(1)
}

func (m *MockBankRepository) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	args := m.Called(ctx, limit, offset)
	banks, _ := args.Get(0).([]*domain.Bank)
	total, _ := args.Get(1).(int64)
	return banks, total, args.Error(2)
}

type MockClientRepository struct {
	mock.Mock
}

func (m *MockClientRepository) Create(ctx context.Context, client *domain.Client) error {
	args := m.Called(ctx, client)
	return args.Error(0)
}

func (m *MockClientRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Client), args.Error(1)
}

func (m *MockClientRepository) List(ctx context.Context, limit, offset int) ([]*domain.Client, int64, error) {
	args := m.Called(ctx, limit, offset)
	clients, _ := args.Get(0).([]*domain.Client)
	total, _ := args.Get(1).(int64)
	return clients, total, args.Error(2)
}

func (m *MockClientRepository) Update(ctx context.Context, client *domain.Client) error {
	args := m.Called(ctx, client)
	return args.Error(0)
}

func (m *MockClientRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockCreditRepository struct {
	mock.Mock
}

func (m *MockCreditRepository) Create(ctx context.Context, credit *domain.Credit) error {
	args := m.Called(ctx, credit)
	return args.Error(0)
}

func (m *MockCreditRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Credit), args.Error(1)
}

func (m *MockCreditRepository) List(ctx context.Context, limit, offset int) ([]*domain.Credit, int64, error) {
	args := m.Called(ctx, limit, offset)
	credits, _ := args.Get(0).([]*domain.Credit)
	total, _ := args.Get(1).(int64)
	return credits, total, args.Error(2)
}

func (m *MockCreditRepository) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, int64, error) {
	args := m.Called(ctx, clientID, limit, offset)
	credits, _ := args.Get(0).([]*domain.Credit)
	total, _ := args.Get(1).(int64)
	return credits, total, args.Error(2)
}

func (m *MockCreditRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockCreditRepository) ListByStatus(ctx context.Context, status domain.CreditStatus) ([]*domain.Credit, error) {
	args := m.Called(ctx, status)
	credits, _ := args.Get(0).([]*domain.Credit)
	return credits, args.Error(1)
}

// --- Fixtures ---

func newTestBank() *domain.Bank {
	return &domain.Bank{
		ID:   uuid.New(),
		Name: "Banco Nacional",
		Type: domain.BankTypeGovernment,
	}
}

func newTestClient() *domain.Client {
	return &domain.Client{
		ID:        uuid.New(),
		FullName:  "Juan Perez",
		Email:     "juan@example.com",
		BirthDate: time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
}

func newTestCredit() *domain.Credit {
	return &domain.Credit{
		ID:         uuid.New(),
		ClientID:   uuid.New(),
		BankID:     uuid.New(),
		MinPayment: 1000.0,
		MaxPayment: 5000.0,
		TermMonths: 12,
		CreditType: domain.CreditTypeAuto,
		Status:     domain.CreditStatusPending,
	}
}

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

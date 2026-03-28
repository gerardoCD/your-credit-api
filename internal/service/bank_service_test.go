package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
)

// --- Mocks ---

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
	bank, _ := args.Get(0).(*domain.Bank)
	return bank, args.Error(1)
}

func (m *MockBankRepository) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	args := m.Called(ctx, limit, offset)
	banks, _ := args.Get(0).([]*domain.Bank)
	total, _ := args.Get(1).(int64)
	return banks, total, args.Error(2)
}

// --- Tests ---

func newTestBank() *domain.Bank {
	return &domain.Bank{
		Name: "Banco Nacional",
		Type: domain.BankTypeGovernment,
	}
}

func TestBankService_Create_Success(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	bank := newTestBank()
	repo.On("Create", mock.Anything, bank).Return(nil)

	err := svc.Create(context.Background(), bank)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestBankService_Create_ValidationError(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	bank := &domain.Bank{} // empty, should fail validation

	err := svc.Create(context.Background(), bank)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	repo.AssertNotCalled(t, "Create")
}

func TestBankService_GetByID_Success(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	id := uuid.New()
	expected := newTestBank()
	expected.ID = id

	repo.On("GetByID", mock.Anything, id).Return(expected, nil)

	bank, err := svc.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, expected.Name, bank.Name)
}

func TestBankService_GetByID_NotFound(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	id := uuid.New()
	repo.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("bank", id))

	bank, err := svc.GetByID(context.Background(), id)

	assert.Nil(t, bank)
	assert.True(t, domain.IsNotFound(err))
}

func TestBankService_List_Success(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	expected := []*domain.Bank{newTestBank(), newTestBank()}
	repo.On("List", mock.Anything, 20, 0).Return(expected, int64(2), nil)

	banks, total, err := svc.List(context.Background(), 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, banks, 2)
}

func TestBankService_Create_RepoError(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	bank := newTestBank()
	repo.On("Create", mock.Anything, bank).Return(errors.New("db connection failed"))

	err := svc.Create(context.Background(), bank)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creating bank:")
}

func TestBankService_GetByID_RepoError(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	id := uuid.New()
	repo.On("GetByID", mock.Anything, id).Return(nil, errors.New("db error"))

	bank, err := svc.GetByID(context.Background(), id)

	assert.Nil(t, bank)
	assert.Error(t, err)
}

func TestBankService_List_RepoError(t *testing.T) {
	repo := new(MockBankRepository)
	svc := NewBankService(repo, slog.Default())

	repo.On("List", mock.Anything, 20, 0).Return(nil, int64(0), errors.New("db error"))

	banks, total, err := svc.List(context.Background(), 20, 0)

	assert.Error(t, err)
	assert.Nil(t, banks)
	assert.Equal(t, int64(0), total)
}

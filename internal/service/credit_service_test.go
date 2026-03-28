package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
	rediscache "github.com/darient/credit-service/internal/infrastructure/redis"
	"github.com/darient/credit-service/pkg/metrics"
)

// --- Mocks ---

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
	credit, _ := args.Get(0).(*domain.Credit)
	return credit, args.Error(1)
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

type MockDistributedLocker struct {
	mock.Mock
}

func (m *MockDistributedLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (rediscache.UnlockFunc, error) {
	args := m.Called(ctx, key, ttl)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	fn, _ := args.Get(0).(rediscache.UnlockFunc)
	return fn, args.Error(1)
}

// --- Test fixtures ---

func newTestCredit() *domain.Credit {
	return &domain.Credit{
		ClientID:   uuid.New(),
		BankID:     uuid.New(),
		MinPayment: 1000.0,
		MaxPayment: 5000.0,
		TermMonths: 12,
		CreditType: domain.CreditTypeAuto,
	}
}

func newCreditService(
	creditRepo *MockCreditRepository,
	clientRepo *MockClientRepository,
	bankRepo *MockBankRepository,
	locker *MockDistributedLocker,
	publisher *MockEventPublisher,
) *CreditService {
	return NewCreditService(
		creditRepo, clientRepo, bankRepo, locker, publisher,
		metrics.New(), slog.Default(),
	)
}

// --- Tests ---

func TestCreditService_Create_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	client := &domain.Client{
		ID:        credit.ClientID,
		FullName:  "Test Client",
		Email:     "test@example.com",
		BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	bank := &domain.Bank{
		ID:   credit.BankID,
		Name: "Test Bank",
		Type: domain.BankTypePrivate,
	}

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).Return(client, nil)
	bankRepo.On("GetByID", mock.Anything, credit.BankID).Return(bank, nil)
	creditRepo.On("Create", mock.Anything, credit).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

	err := svc.Create(context.Background(), credit)

	assert.NoError(t, err)
	creditRepo.AssertExpectations(t)
	clientRepo.AssertExpectations(t)
	bankRepo.AssertExpectations(t)
}

func TestCreditService_Create_ValidationError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := &domain.Credit{} // empty, should fail validation

	err := svc.Create(context.Background(), credit)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	creditRepo.AssertNotCalled(t, "Create")
}

func TestCreditService_Create_ClientNotFound(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).
		Return(nil, domain.NewNotFoundError("client", credit.ClientID))
	bankRepo.On("GetByID", mock.Anything, credit.BankID).
		Return(&domain.Bank{ID: credit.BankID, Name: "Bank", Type: domain.BankTypePrivate}, nil)

	err := svc.Create(context.Background(), credit)

	assert.Error(t, err)
	creditRepo.AssertNotCalled(t, "Create")
}

func TestCreditService_UpdateStatus_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	existingCredit := &domain.Credit{
		ID:     creditID,
		Status: domain.CreditStatusPending,
	}

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(existingCredit, nil)
	creditRepo.On("UpdateStatus", mock.Anything, creditID, domain.CreditStatusApproved).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.NoError(t, err)
	creditRepo.AssertExpectations(t)
}

func TestCreditService_UpdateStatus_InvalidTransition(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	existingCredit := &domain.Credit{
		ID:     creditID,
		Status: domain.CreditStatusApproved, // already approved
	}

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(existingCredit, nil)

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	creditRepo.AssertNotCalled(t, "UpdateStatus")
}

func TestCreditService_UpdateStatus_LockFailure(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).
		Return(nil, rediscache.ErrLockNotAcquired)

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.Error(t, err)
	creditRepo.AssertNotCalled(t, "GetByID")
	creditRepo.AssertNotCalled(t, "UpdateStatus")
}

func TestCreditService_GetByID_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	id := uuid.New()
	expected := &domain.Credit{ID: id, Status: domain.CreditStatusPending}
	creditRepo.On("GetByID", mock.Anything, id).Return(expected, nil)

	credit, err := svc.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, id, credit.ID)
}

func TestCreditService_ListByClient_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	clientID := uuid.New()
	expected := []*domain.Credit{{ID: uuid.New(), ClientID: clientID}}
	creditRepo.On("ListByClientID", mock.Anything, clientID, 10, 0).Return(expected, int64(1), nil)

	credits, total, err := svc.ListByClient(context.Background(), clientID, 10, 0)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, credits, 1)
}

func TestCreditService_Create_BankNotFound(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).
		Return(&domain.Client{
			ID:        credit.ClientID,
			FullName:  "Test Client",
			Email:     "test@example.com",
			BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			Country:   "MX",
		}, nil)
	bankRepo.On("GetByID", mock.Anything, credit.BankID).
		Return(nil, domain.NewNotFoundError("bank", credit.BankID))

	err := svc.Create(context.Background(), credit)

	assert.Error(t, err)
	creditRepo.AssertNotCalled(t, "Create")
}

func TestCreditService_Create_RepoCreateError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).
		Return(&domain.Client{
			ID:        credit.ClientID,
			FullName:  "Test Client",
			Email:     "test@example.com",
			BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			Country:   "MX",
		}, nil)
	bankRepo.On("GetByID", mock.Anything, credit.BankID).
		Return(&domain.Bank{ID: credit.BankID, Name: "Bank", Type: domain.BankTypePrivate}, nil)
	creditRepo.On("Create", mock.Anything, credit).Return(errors.New("db failure"))

	err := svc.Create(context.Background(), credit)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "persisting credit:")
}

func TestCreditService_GetByID_NotFound(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	id := uuid.New()
	creditRepo.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("credit", id))

	credit, err := svc.GetByID(context.Background(), id)

	assert.Nil(t, credit)
	assert.True(t, domain.IsNotFound(err))
}

func TestCreditService_List_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	expected := []*domain.Credit{
		{ID: uuid.New(), Status: domain.CreditStatusPending},
		{ID: uuid.New(), Status: domain.CreditStatusApproved},
	}
	creditRepo.On("List", mock.Anything, 20, 0).Return(expected, int64(2), nil)

	credits, total, err := svc.List(context.Background(), 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, credits, 2)
}

func TestCreditService_List_Error(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditRepo.On("List", mock.Anything, 20, 0).Return(nil, int64(0), errors.New("db error"))

	credits, total, err := svc.List(context.Background(), 20, 0)

	assert.Error(t, err)
	assert.Nil(t, credits)
	assert.Equal(t, int64(0), total)
}

func TestCreditService_Create_ClientUnderage(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).
		Return(&domain.Client{
			ID:        credit.ClientID,
			FullName:  "Minor Client",
			Email:     "minor@example.com",
			BirthDate: time.Date(2015, 6, 1, 0, 0, 0, 0, time.UTC), // underage
			Country:   "MX",
		}, nil)
	bankRepo.On("GetByID", mock.Anything, credit.BankID).
		Return(&domain.Bank{ID: credit.BankID, Name: "Bank", Type: domain.BankTypePrivate}, nil)

	err := svc.Create(context.Background(), credit)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	creditRepo.AssertNotCalled(t, "Create")
}

func TestCreditService_Create_PublishError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	credit := newTestCredit()

	clientRepo.On("GetByID", mock.Anything, credit.ClientID).
		Return(&domain.Client{
			ID:        credit.ClientID,
			FullName:  "Test Client",
			Email:     "test@example.com",
			BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			Country:   "MX",
		}, nil)
	bankRepo.On("GetByID", mock.Anything, credit.BankID).
		Return(&domain.Bank{ID: credit.BankID, Name: "Bank", Type: domain.BankTypePrivate}, nil)
	creditRepo.On("Create", mock.Anything, credit).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(errors.New("publish failed"))

	err := svc.Create(context.Background(), credit)

	assert.NoError(t, err) // publish failure is warn-only
	creditRepo.AssertExpectations(t)
}

func TestCreditService_UpdateStatus_InvalidStatus(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	err := svc.UpdateStatus(context.Background(), uuid.New(), domain.CreditStatus("INVALID"))

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	locker.AssertNotCalled(t, "Acquire")
}

func TestCreditService_UpdateStatus_GetByIDError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(nil, domain.NewNotFoundError("credit", creditID))

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
	creditRepo.AssertNotCalled(t, "UpdateStatus")
}

func TestCreditService_UpdateStatus_RepoUpdateError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	existingCredit := &domain.Credit{ID: creditID, Status: domain.CreditStatusPending}

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(existingCredit, nil)
	creditRepo.On("UpdateStatus", mock.Anything, creditID, domain.CreditStatusApproved).Return(errors.New("db error"))

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "updating credit status:")
}

func TestCreditService_UpdateStatus_Rejected(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	existingCredit := &domain.Credit{ID: creditID, Status: domain.CreditStatusPending}

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(existingCredit, nil)
	creditRepo.On("UpdateStatus", mock.Anything, creditID, domain.CreditStatusRejected).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusRejected)

	assert.NoError(t, err)
	creditRepo.AssertExpectations(t)
}

func TestCreditService_UpdateStatus_PublishError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditID := uuid.New()
	existingCredit := &domain.Credit{ID: creditID, Status: domain.CreditStatusPending}

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).Return(rediscache.UnlockFunc(unlock), nil)
	creditRepo.On("GetByID", mock.Anything, creditID).Return(existingCredit, nil)
	creditRepo.On("UpdateStatus", mock.Anything, creditID, domain.CreditStatusApproved).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(errors.New("publish failed"))

	err := svc.UpdateStatus(context.Background(), creditID, domain.CreditStatusApproved)

	assert.NoError(t, err) // publish failure is warn-only
}

func TestCreditService_BatchProcess_ListError(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditRepo.On("ListByStatus", mock.Anything, domain.CreditStatusPending).
		Return(nil, errors.New("db error"))

	result := svc.BatchProcess(context.Background())

	assert.NotEmpty(t, result.Errors)
	assert.Contains(t, result.Errors[0], "listing pending credits:")
}

func TestCreditService_BatchProcess_Empty(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	creditRepo.On("ListByStatus", mock.Anything, domain.CreditStatusPending).
		Return([]*domain.Credit{}, nil)

	result := svc.BatchProcess(context.Background())

	assert.Equal(t, 0, result.Processed)
	assert.Equal(t, 0, result.Failed)
	assert.Empty(t, result.Errors)
}

func TestCreditService_BatchProcess_Success(t *testing.T) {
	creditRepo := new(MockCreditRepository)
	clientRepo := new(MockClientRepository)
	bankRepo := new(MockBankRepository)
	locker := new(MockDistributedLocker)
	publisher := new(MockEventPublisher)
	svc := newCreditService(creditRepo, clientRepo, bankRepo, locker, publisher)

	// Use 30 credits to statistically ensure both APPROVED and REJECTED branches
	// are hit (calculateEligibilityScore returns [0.5, 1.0), threshold is 0.6).
	var credits []*domain.Credit
	for i := 0; i < 30; i++ {
		credits = append(credits, &domain.Credit{
			ID:     uuid.New(),
			Status: domain.CreditStatusPending,
		})
	}

	creditRepo.On("ListByStatus", mock.Anything, domain.CreditStatusPending).
		Return(credits, nil)

	unlock := func() error { return nil }
	locker.On("Acquire", mock.Anything, mock.Anything, mock.Anything).
		Return(rediscache.UnlockFunc(unlock), nil)

	for _, c := range credits {
		creditRepo.On("GetByID", mock.Anything, c.ID).
			Return(&domain.Credit{ID: c.ID, Status: domain.CreditStatusPending}, nil)
		creditRepo.On("UpdateStatus", mock.Anything, c.ID, mock.Anything).Return(nil)
	}
	publisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

	result := svc.BatchProcess(context.Background())

	assert.Equal(t, 30, result.Processed)
	assert.Equal(t, 0, result.Failed)
	assert.Empty(t, result.Errors)
}

// BenchmarkCreditEligibility benchmarks the eligibility score calculation.
func BenchmarkCreditEligibility(b *testing.B) {
	for i := 0; i < b.N; i++ {
		calculateEligibilityScore()
	}
}

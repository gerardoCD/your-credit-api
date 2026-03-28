package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
	rediscache "github.com/darient/credit-service/internal/infrastructure/redis"
	"github.com/darient/credit-service/internal/service"
	"github.com/darient/credit-service/pkg/metrics"
)

// --- Mocks for credit handler tests ---

type mockCreditRepo struct{ mock.Mock }

func (m *mockCreditRepo) Create(ctx context.Context, c *domain.Credit) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}
func (m *mockCreditRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	credit, _ := args.Get(0).(*domain.Credit)
	return credit, args.Error(1)
}
func (m *mockCreditRepo) List(ctx context.Context, limit, offset int) ([]*domain.Credit, int64, error) {
	args := m.Called(ctx, limit, offset)
	credits, _ := args.Get(0).([]*domain.Credit)
	total, _ := args.Get(1).(int64)
	return credits, total, args.Error(2)
}
func (m *mockCreditRepo) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, int64, error) {
	args := m.Called(ctx, clientID, limit, offset)
	credits, _ := args.Get(0).([]*domain.Credit)
	total, _ := args.Get(1).(int64)
	return credits, total, args.Error(2)
}
func (m *mockCreditRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *mockCreditRepo) ListByStatus(ctx context.Context, status domain.CreditStatus) ([]*domain.Credit, error) {
	args := m.Called(ctx, status)
	credits, _ := args.Get(0).([]*domain.Credit)
	return credits, args.Error(1)
}

type mockBankRepo struct{ mock.Mock }

func (m *mockBankRepo) Create(ctx context.Context, b *domain.Bank) error {
	args := m.Called(ctx, b)
	return args.Error(0)
}
func (m *mockBankRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	bank, _ := args.Get(0).(*domain.Bank)
	return bank, args.Error(1)
}
func (m *mockBankRepo) List(ctx context.Context, limit, offset int) ([]*domain.Bank, int64, error) {
	args := m.Called(ctx, limit, offset)
	banks, _ := args.Get(0).([]*domain.Bank)
	total, _ := args.Get(1).(int64)
	return banks, total, args.Error(2)
}

type mockLocker struct{ mock.Mock }

func (m *mockLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (rediscache.UnlockFunc, error) {
	args := m.Called(ctx, key, ttl)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	unlock, _ := args.Get(0).(rediscache.UnlockFunc)
	return unlock, args.Error(1)
}

func setupCreditHandler() (*CreditHandler, *mockCreditRepo, *mockClientRepo, *mockBankRepo, *mockLocker, *mockPublisher) {
	creditRepo := new(mockCreditRepo)
	clientRepo := new(mockClientRepo)
	bankRepo := new(mockBankRepo)
	locker := new(mockLocker)
	publisher := new(mockPublisher)
	svc := service.NewCreditService(creditRepo, clientRepo, bankRepo, locker, publisher, metrics.New(), slog.Default())
	return NewCreditHandler(svc), creditRepo, clientRepo, bankRepo, locker, publisher
}

func TestCreditHandler_Create_Success(t *testing.T) {
	h, creditRepo, clientRepo, bankRepo, _, pub := setupCreditHandler()

	clientID := uuid.New()
	bankID := uuid.New()

	client := &domain.Client{
		ID:        clientID,
		FullName:  "Test",
		Email:     "test@example.com",
		BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	bank := &domain.Bank{ID: bankID, Name: "Bank", Type: domain.BankTypePrivate}

	clientRepo.On("GetByID", mock.Anything, clientID).Return(client, nil)
	bankRepo.On("GetByID", mock.Anything, bankID).Return(bank, nil)
	creditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	pub.On("Publish", mock.Anything, mock.Anything).Return(nil)

	body, _ := json.Marshal(CreateCreditRequest{
		ClientID:   clientID,
		BankID:     bankID,
		MinPayment: 1000,
		MaxPayment: 5000,
		TermMonths: 12,
		CreditType: domain.CreditTypeAuto,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credits", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestCreditHandler_GetByID_Success(t *testing.T) {
	h, creditRepo, _, _, _, _ := setupCreditHandler()

	id := uuid.New()
	expected := &domain.Credit{ID: id, Status: domain.CreditStatusPending}
	creditRepo.On("GetByID", mock.Anything, id).Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/credits/"+id.String(), nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rec := httptest.NewRecorder()
	h.GetByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestCreditHandler_UpdateStatus_InvalidJSON(t *testing.T) {
	h, _, _, _, _, _ := setupCreditHandler()

	id := uuid.New()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/credits/"+id.String()+"/status", bytes.NewBufferString("bad"))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rec := httptest.NewRecorder()
	h.UpdateStatus(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreditHandler_BatchProcess_NoPending(t *testing.T) {
	h, creditRepo, _, _, _, _ := setupCreditHandler()

	creditRepo.On("ListByStatus", mock.Anything, domain.CreditStatusPending).
		Return([]*domain.Credit{}, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credits/batch-process", nil)
	rec := httptest.NewRecorder()

	h.BatchProcess(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestCreditHandler_List_WithClientID(t *testing.T) {
	h, creditRepo, _, _, _, _ := setupCreditHandler()

	clientID := uuid.New()
	credits := []*domain.Credit{{ID: uuid.New(), ClientID: clientID}}
	creditRepo.On("ListByClientID", mock.Anything, clientID, 20, 0).Return(credits, int64(1), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/credits?client_id="+clientID.String(), nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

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
)

// --- Mocks ---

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
	client, _ := args.Get(0).(*domain.Client)
	return client, args.Error(1)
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

type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

// --- Tests ---

func newTestClient() *domain.Client {
	return &domain.Client{
		FullName:  "Juan Perez",
		Email:     "juan@example.com",
		BirthDate: time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
}

func TestClientService_Create_Success(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := newTestClient()
	repo.On("Create", mock.Anything, client).Return(nil)

	err := svc.Create(context.Background(), client)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestClientService_Create_ValidationError(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := &domain.Client{} // empty, should fail validation

	err := svc.Create(context.Background(), client)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	repo.AssertNotCalled(t, "Create")
}

func TestClientService_GetByID_Success(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	id := uuid.New()
	expected := newTestClient()
	expected.ID = id

	repo.On("GetByID", mock.Anything, id).Return(expected, nil)

	client, err := svc.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, expected.ID, client.ID)
	assert.Equal(t, expected.FullName, client.FullName)
	repo.AssertExpectations(t)
}

func TestClientService_GetByID_NotFound(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	id := uuid.New()

	repo.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("client", id))

	client, err := svc.GetByID(context.Background(), id)

	assert.Nil(t, client)
	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
}

func TestClientService_Update_Success(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := newTestClient()
	client.ID = uuid.New()

	repo.On("Update", mock.Anything, client).Return(nil)

	err := svc.Update(context.Background(), client)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestClientService_Delete_Success(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	id := uuid.New()

	repo.On("Delete", mock.Anything, id).Return(nil)

	err := svc.Delete(context.Background(), id)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestClientService_List_Success(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	expected := []*domain.Client{newTestClient(), newTestClient()}
	repo.On("List", mock.Anything, 10, 0).Return(expected, int64(2), nil)

	clients, total, err := svc.List(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, clients, 2)
}

func TestClientService_Create_RepoError(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := newTestClient()
	repo.On("Create", mock.Anything, client).Return(errors.New("db connection failed"))

	err := svc.Create(context.Background(), client)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creating client:")
}

func TestClientService_Update_ValidationError(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := &domain.Client{ID: uuid.New()} // missing required fields

	err := svc.Update(context.Background(), client)

	assert.Error(t, err)
	assert.True(t, domain.IsValidation(err))
	repo.AssertNotCalled(t, "Update")
}

func TestClientService_Update_NotFound(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	client := newTestClient()
	client.ID = uuid.New()
	repo.On("Update", mock.Anything, client).Return(domain.NewNotFoundError("client", client.ID))

	err := svc.Update(context.Background(), client)

	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
}

func TestClientService_Delete_NotFound(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	id := uuid.New()
	repo.On("Delete", mock.Anything, id).Return(domain.NewNotFoundError("client", id))

	err := svc.Delete(context.Background(), id)

	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
}

func TestClientService_List_RepoError(t *testing.T) {
	repo := new(MockClientRepository)
	pub := new(MockEventPublisher)
	svc := NewClientService(repo, pub, slog.Default())

	repo.On("List", mock.Anything, 10, 0).Return(nil, int64(0), errors.New("db error"))

	clients, total, err := svc.List(context.Background(), 10, 0)

	assert.Error(t, err)
	assert.Nil(t, clients)
	assert.Equal(t, int64(0), total)
}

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
	"github.com/darient/credit-service/internal/service"
)

// --- Mocks for handler tests ---

type mockClientRepo struct {
	mock.Mock
}

func (m *mockClientRepo) Create(ctx context.Context, c *domain.Client) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}
func (m *mockClientRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	client, _ := args.Get(0).(*domain.Client)
	return client, args.Error(1)
}
func (m *mockClientRepo) List(ctx context.Context, limit, offset int) ([]*domain.Client, int64, error) {
	args := m.Called(ctx, limit, offset)
	clients, _ := args.Get(0).([]*domain.Client)
	total, _ := args.Get(1).(int64)
	return clients, total, args.Error(2)
}
func (m *mockClientRepo) Update(ctx context.Context, c *domain.Client) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}
func (m *mockClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type mockPublisher struct{ mock.Mock }

func (m *mockPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func setupClientHandler() (*ClientHandler, *mockClientRepo) {
	repo := new(mockClientRepo)
	pub := new(mockPublisher)
	svc := service.NewClientService(repo, pub, slog.Default())
	return NewClientHandler(svc), repo
}

func TestClientHandler_Create_Success(t *testing.T) {
	h, repo := setupClientHandler()

	repo.On("Create", mock.Anything, mock.Anything).Return(nil)

	body := `{"full_name":"Juan Perez","email":"juan@example.com","birth_date":"1990-01-15","country":"MX"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp APIResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	assert.True(t, resp.Success)
}

func TestClientHandler_Create_InvalidJSON(t *testing.T) {
	h, _ := setupClientHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestClientHandler_GetByID_Success(t *testing.T) {
	h, repo := setupClientHandler()

	id := uuid.New()
	expected := &domain.Client{
		ID:        id,
		FullName:  "Test",
		Email:     "test@example.com",
		BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}

	repo.On("GetByID", mock.Anything, id).Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/"+id.String(), nil)

	// Set chi URL params.
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rec := httptest.NewRecorder()
	h.GetByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestClientHandler_GetByID_InvalidID(t *testing.T) {
	h, _ := setupClientHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/not-a-uuid", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-a-uuid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	rec := httptest.NewRecorder()
	h.GetByID(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestClientHandler_List_Success(t *testing.T) {
	h, repo := setupClientHandler()

	clients := []*domain.Client{
		{ID: uuid.New(), FullName: "A", Email: "a@example.com", BirthDate: time.Now(), Country: "MX"},
	}
	repo.On("List", mock.Anything, 20, 0).Return(clients, int64(1), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp APIResponse
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Meta)
}

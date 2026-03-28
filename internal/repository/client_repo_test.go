package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
)

func TestCachedClientRepo_Create_Success(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	client := newTestClient()
	db.On("Create", mock.Anything, client).Return(nil)

	err := repo.Create(context.Background(), client)

	assert.NoError(t, err)
	db.AssertExpectations(t)
}

func TestCachedClientRepo_Create_DBError(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	client := newTestClient()
	db.On("Create", mock.Anything, client).Return(errors.New("db error"))

	err := repo.Create(context.Background(), client)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db error")
}

func TestCachedClientRepo_GetByID_CacheHit(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	expected := domain.Client{
		ID:        id,
		FullName:  "Juan Perez",
		Email:     "juan@example.com",
		BirthDate: time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	cacheKey := fmt.Sprintf("client:%s", id)

	cache.On("Get", mock.Anything, cacheKey, mock.Anything).
		Run(func(args mock.Arguments) {
			dest := args.Get(2).(*domain.Client)
			*dest = expected
		}).
		Return(nil)

	client, err := repo.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, id, client.ID)
	assert.Equal(t, expected.FullName, client.FullName)
	db.AssertNotCalled(t, "GetByID")
}

func TestCachedClientRepo_GetByID_CacheMiss_SetsCache(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	expected := &domain.Client{
		ID:        id,
		FullName:  "Juan Perez",
		Email:     "juan@example.com",
		BirthDate: time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	cacheKey := fmt.Sprintf("client:%s", id)

	cache.On("Get", mock.Anything, cacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("GetByID", mock.Anything, id).Return(expected, nil)
	cache.On("Set", mock.Anything, cacheKey, expected, 5*time.Minute).Return(nil)

	client, err := repo.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, expected, client)
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedClientRepo_GetByID_CacheMiss_SetFails(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	expected := &domain.Client{ID: id, FullName: "Juan Perez", Email: "juan@example.com"}
	cacheKey := fmt.Sprintf("client:%s", id)

	cache.On("Get", mock.Anything, cacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("GetByID", mock.Anything, id).Return(expected, nil)
	cache.On("Set", mock.Anything, cacheKey, expected, 5*time.Minute).Return(errors.New("redis down"))

	client, err := repo.GetByID(context.Background(), id)

	assert.NoError(t, err) // cache set failure is warn-only
	assert.Equal(t, expected, client)
}

func TestCachedClientRepo_GetByID_NotFound(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	cacheKey := fmt.Sprintf("client:%s", id)

	cache.On("Get", mock.Anything, cacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("client", id))

	client, err := repo.GetByID(context.Background(), id)

	assert.Nil(t, client)
	assert.True(t, domain.IsNotFound(err))
	cache.AssertNotCalled(t, "Set")
}

func TestCachedClientRepo_List_Success(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	expected := []*domain.Client{newTestClient(), newTestClient()}
	db.On("List", mock.Anything, 20, 0).Return(expected, int64(2), nil)

	clients, total, err := repo.List(context.Background(), 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, expected, clients)
	assert.Equal(t, int64(2), total)
	db.AssertExpectations(t)
}

func TestCachedClientRepo_List_DBError(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	db.On("List", mock.Anything, 20, 0).Return(nil, int64(0), errors.New("db error"))

	clients, total, err := repo.List(context.Background(), 20, 0)

	assert.Error(t, err)
	assert.Nil(t, clients)
	assert.Equal(t, int64(0), total)
}

func TestCachedClientRepo_Update_Success(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	client := newTestClient()
	cacheKey := fmt.Sprintf("client:%s", client.ID)

	db.On("Update", mock.Anything, client).Return(nil)
	cache.On("Delete", mock.Anything, []string{cacheKey}).Return(nil)

	err := repo.Update(context.Background(), client)

	assert.NoError(t, err)
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedClientRepo_Update_DBError(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	client := newTestClient()
	db.On("Update", mock.Anything, client).Return(domain.NewNotFoundError("client", client.ID))

	err := repo.Update(context.Background(), client)

	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
	cache.AssertNotCalled(t, "Delete")
}

func TestCachedClientRepo_Update_CacheDeleteFails(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	client := newTestClient()
	cacheKey := fmt.Sprintf("client:%s", client.ID)

	db.On("Update", mock.Anything, client).Return(nil)
	cache.On("Delete", mock.Anything, []string{cacheKey}).Return(errors.New("redis down"))

	err := repo.Update(context.Background(), client)

	assert.NoError(t, err) // cache failure is warn-only
}

func TestCachedClientRepo_Delete_Success(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	cacheKey := fmt.Sprintf("client:%s", id)

	db.On("Delete", mock.Anything, id).Return(nil)
	cache.On("Delete", mock.Anything, []string{cacheKey}).Return(nil)

	err := repo.Delete(context.Background(), id)

	assert.NoError(t, err)
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedClientRepo_Delete_DBError(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	db.On("Delete", mock.Anything, id).Return(domain.NewNotFoundError("client", id))

	err := repo.Delete(context.Background(), id)

	assert.Error(t, err)
	assert.True(t, domain.IsNotFound(err))
	cache.AssertNotCalled(t, "Delete")
}

func TestCachedClientRepo_Delete_CacheDeleteFails(t *testing.T) {
	db := new(MockClientRepository)
	cache := new(MockCache)
	repo := NewCachedClientRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	cacheKey := fmt.Sprintf("client:%s", id)

	db.On("Delete", mock.Anything, id).Return(nil)
	cache.On("Delete", mock.Anything, []string{cacheKey}).Return(errors.New("redis down"))

	err := repo.Delete(context.Background(), id)

	assert.NoError(t, err) // cache failure is warn-only
}

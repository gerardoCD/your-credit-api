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

func TestCachedBankRepo_Create_Success(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	bank := newTestBank()
	db.On("Create", mock.Anything, bank).Return(nil)
	cache.On("Delete", mock.Anything, []string{bankListCacheKey}).Return(nil)

	err := repo.Create(context.Background(), bank)

	assert.NoError(t, err)
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedBankRepo_Create_DBError(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	bank := newTestBank()
	db.On("Create", mock.Anything, bank).Return(errors.New("db connection failed"))

	err := repo.Create(context.Background(), bank)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db connection failed")
	cache.AssertNotCalled(t, "Delete")
}

func TestCachedBankRepo_Create_CacheDeleteFails(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	bank := newTestBank()
	db.On("Create", mock.Anything, bank).Return(nil)
	cache.On("Delete", mock.Anything, []string{bankListCacheKey}).Return(errors.New("redis down"))

	err := repo.Create(context.Background(), bank)

	assert.NoError(t, err) // cache failure is warn-only
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedBankRepo_GetByID_Success(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	expected := &domain.Bank{ID: id, Name: "Test Bank", Type: domain.BankTypePrivate}
	db.On("GetByID", mock.Anything, id).Return(expected, nil)

	bank, err := repo.GetByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, expected, bank)
	db.AssertExpectations(t)
}

func TestCachedBankRepo_GetByID_NotFound(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	id := uuid.New()
	db.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("bank", id))

	bank, err := repo.GetByID(context.Background(), id)

	assert.Nil(t, bank)
	assert.True(t, domain.IsNotFound(err))
}

func TestCachedBankRepo_List_CacheHit(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	cachedBanks := []*domain.Bank{newTestBank(), newTestBank()}

	cache.On("Get", mock.Anything, bankListCacheKey, mock.Anything).
		Run(func(args mock.Arguments) {
			dest := args.Get(2).(*[]*domain.Bank)
			*dest = cachedBanks
		}).
		Return(nil)

	banks, total, err := repo.List(context.Background(), 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, cachedBanks, banks)
	assert.Equal(t, int64(len(cachedBanks)), total)
	db.AssertNotCalled(t, "List")
}

func TestCachedBankRepo_List_CacheMiss_SetsCache(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	dbBanks := []*domain.Bank{newTestBank(), newTestBank()}
	cache.On("Get", mock.Anything, bankListCacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("List", mock.Anything, 20, 0).Return(dbBanks, int64(2), nil)
	cache.On("Set", mock.Anything, bankListCacheKey, dbBanks, 10*time.Minute).Return(nil)

	banks, total, err := repo.List(context.Background(), 20, 0)

	assert.NoError(t, err)
	assert.Equal(t, dbBanks, banks)
	assert.Equal(t, int64(2), total)
	db.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestCachedBankRepo_List_CacheMiss_SetFails(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	dbBanks := []*domain.Bank{newTestBank()}
	cache.On("Get", mock.Anything, bankListCacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("List", mock.Anything, 20, 0).Return(dbBanks, int64(1), nil)
	cache.On("Set", mock.Anything, bankListCacheKey, dbBanks, 10*time.Minute).Return(errors.New("redis down"))

	banks, total, err := repo.List(context.Background(), 20, 0)

	assert.NoError(t, err) // cache set failure is warn-only
	assert.Equal(t, dbBanks, banks)
	assert.Equal(t, int64(1), total)
}

func TestCachedBankRepo_List_NonZeroOffset_SkipsCache(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	dbBanks := []*domain.Bank{newTestBank()}
	db.On("List", mock.Anything, 20, 10).Return(dbBanks, int64(11), nil)

	banks, total, err := repo.List(context.Background(), 20, 10)

	assert.NoError(t, err)
	assert.Equal(t, dbBanks, banks)
	assert.Equal(t, int64(11), total)
	cache.AssertNotCalled(t, "Get")
	cache.AssertNotCalled(t, "Set")
}

func TestCachedBankRepo_List_DBError(t *testing.T) {
	db := new(MockBankRepository)
	cache := new(MockCache)
	repo := NewCachedBankRepo(db, cache, newDiscardLogger())

	cache.On("Get", mock.Anything, bankListCacheKey, mock.Anything).Return(errors.New("cache miss"))
	db.On("List", mock.Anything, 20, 0).Return(nil, int64(0), fmt.Errorf("db error"))

	banks, total, err := repo.List(context.Background(), 20, 0)

	assert.Error(t, err)
	assert.Nil(t, banks)
	assert.Equal(t, int64(0), total)
	cache.AssertNotCalled(t, "Set")
}

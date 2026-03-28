package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
)

func TestCreditRepoWrapper_Create(t *testing.T) {
	tests := []struct {
		name    string
		dbErr   error
		wantErr bool
	}{
		{"success", nil, false},
		{"db error", errors.New("db failure"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := new(MockCreditRepository)
			repo := NewCreditRepoWrapper(db)
			credit := newTestCredit()
			db.On("Create", mock.Anything, credit).Return(tt.dbErr)

			err := repo.Create(context.Background(), credit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			db.AssertExpectations(t)
		})
	}
}

func TestCreditRepoWrapper_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		id := uuid.New()
		expected := &domain.Credit{ID: id, Status: domain.CreditStatusPending}
		db.On("GetByID", mock.Anything, id).Return(expected, nil)

		credit, err := repo.GetByID(context.Background(), id)

		assert.NoError(t, err)
		assert.Equal(t, expected, credit)
		db.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		id := uuid.New()
		db.On("GetByID", mock.Anything, id).Return(nil, domain.NewNotFoundError("credit", id))

		credit, err := repo.GetByID(context.Background(), id)

		assert.Nil(t, credit)
		assert.True(t, domain.IsNotFound(err))
	})
}

func TestCreditRepoWrapper_List(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		expected := []*domain.Credit{newTestCredit(), newTestCredit()}
		db.On("List", mock.Anything, 20, 0).Return(expected, int64(2), nil)

		credits, total, err := repo.List(context.Background(), 20, 0)

		assert.NoError(t, err)
		assert.Equal(t, expected, credits)
		assert.Equal(t, int64(2), total)
	})

	t.Run("error", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		db.On("List", mock.Anything, 20, 0).Return(nil, int64(0), errors.New("db error"))

		credits, total, err := repo.List(context.Background(), 20, 0)

		assert.Error(t, err)
		assert.Nil(t, credits)
		assert.Equal(t, int64(0), total)
	})
}

func TestCreditRepoWrapper_ListByClientID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		clientID := uuid.New()
		expected := []*domain.Credit{newTestCredit()}
		db.On("ListByClientID", mock.Anything, clientID, 10, 0).Return(expected, int64(1), nil)

		credits, total, err := repo.ListByClientID(context.Background(), clientID, 10, 0)

		assert.NoError(t, err)
		assert.Equal(t, expected, credits)
		assert.Equal(t, int64(1), total)
	})

	t.Run("error", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		clientID := uuid.New()
		db.On("ListByClientID", mock.Anything, clientID, 10, 0).Return(nil, int64(0), errors.New("db error"))

		credits, total, err := repo.ListByClientID(context.Background(), clientID, 10, 0)

		assert.Error(t, err)
		assert.Nil(t, credits)
		assert.Equal(t, int64(0), total)
	})
}

func TestCreditRepoWrapper_UpdateStatus(t *testing.T) {
	tests := []struct {
		name    string
		dbErr   error
		wantErr bool
	}{
		{"success", nil, false},
		{"db error", errors.New("db failure"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := new(MockCreditRepository)
			repo := NewCreditRepoWrapper(db)
			id := uuid.New()
			db.On("UpdateStatus", mock.Anything, id, domain.CreditStatusApproved).Return(tt.dbErr)

			err := repo.UpdateStatus(context.Background(), id, domain.CreditStatusApproved)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			db.AssertExpectations(t)
		})
	}
}

func TestCreditRepoWrapper_ListByStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		expected := []*domain.Credit{newTestCredit()}
		db.On("ListByStatus", mock.Anything, domain.CreditStatusPending).Return(expected, nil)

		credits, err := repo.ListByStatus(context.Background(), domain.CreditStatusPending)

		assert.NoError(t, err)
		assert.Equal(t, expected, credits)
	})

	t.Run("error", func(t *testing.T) {
		db := new(MockCreditRepository)
		repo := NewCreditRepoWrapper(db)
		db.On("ListByStatus", mock.Anything, domain.CreditStatusPending).Return(nil, errors.New("db error"))

		credits, err := repo.ListByStatus(context.Background(), domain.CreditStatusPending)

		assert.Error(t, err)
		assert.Nil(t, credits)
	})
}

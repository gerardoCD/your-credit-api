package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// --- Client Tests ---

func TestClient_Validate_Success(t *testing.T) {
	c := &Client{
		FullName:  "Juan Perez",
		Email:     "juan@example.com",
		BirthDate: time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	assert.NoError(t, c.Validate())
}

func TestClient_Validate_EmptyFields(t *testing.T) {
	c := &Client{}
	err := c.Validate()
	assert.Error(t, err)
	assert.True(t, IsValidation(err))

	de, ok := AsDomainError(err)
	assert.True(t, ok)
	assert.Contains(t, de.Fields, "full_name")
	assert.Contains(t, de.Fields, "email")
	assert.Contains(t, de.Fields, "birth_date")
	assert.Contains(t, de.Fields, "country")
}

func TestClient_Validate_InvalidEmail(t *testing.T) {
	c := &Client{
		FullName:  "Test",
		Email:     "not-an-email",
		BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Country:   "MX",
	}
	err := c.Validate()
	assert.Error(t, err)
	de, _ := AsDomainError(err)
	assert.Contains(t, de.Fields, "email")
}

func TestClient_Validate_Underage(t *testing.T) {
	c := &Client{
		FullName:  "Test",
		Email:     "test@example.com",
		BirthDate: time.Now().AddDate(-17, 0, 0),
		Country:   "MX",
	}
	err := c.Validate()
	assert.Error(t, err)
	de, _ := AsDomainError(err)
	assert.Contains(t, de.Fields, "birth_date")
}

func TestClient_Age(t *testing.T) {
	// Use a fixed date well in the past to avoid birthday-boundary flakiness.
	c := &Client{BirthDate: time.Date(1994, 1, 1, 0, 0, 0, 0, time.UTC)}
	age := c.Age()
	assert.True(t, age >= 32, "expected age >= 32, got %d", age)
}

// --- Bank Tests ---

func TestBank_Validate_Success(t *testing.T) {
	b := &Bank{Name: "Test Bank", Type: BankTypePrivate}
	assert.NoError(t, b.Validate())
}

func TestBank_Validate_InvalidType(t *testing.T) {
	b := &Bank{Name: "Test", Type: "INVALID"}
	err := b.Validate()
	assert.Error(t, err)
	assert.True(t, IsValidation(err))
}

func TestBank_AcceptsCreditType(t *testing.T) {
	b := &Bank{Name: "Test", Type: BankTypePrivate}
	assert.True(t, b.AcceptsCreditType(CreditTypeAuto))
	assert.True(t, b.AcceptsCreditType(CreditTypeMortgage))
	assert.True(t, b.AcceptsCreditType(CreditTypeCommercial))
	assert.False(t, b.AcceptsCreditType(CreditType("INVALID")))
}

// --- Credit Tests ---

func TestCredit_Validate_Success(t *testing.T) {
	c := &Credit{
		ClientID:   uuid.New(),
		BankID:     uuid.New(),
		MinPayment: 1000,
		MaxPayment: 5000,
		TermMonths: 12,
		CreditType: CreditTypeAuto,
	}
	assert.NoError(t, c.Validate())
}

func TestCredit_Validate_EmptyFields(t *testing.T) {
	c := &Credit{}
	err := c.Validate()
	assert.Error(t, err)
	assert.True(t, IsValidation(err))
}

func TestCredit_Validate_MinGreaterThanMax(t *testing.T) {
	c := &Credit{
		ClientID:   uuid.New(),
		BankID:     uuid.New(),
		MinPayment: 5000,
		MaxPayment: 1000,
		TermMonths: 12,
		CreditType: CreditTypeAuto,
	}
	err := c.Validate()
	assert.Error(t, err)
}

func TestCredit_CanTransitionTo(t *testing.T) {
	tests := []struct {
		name     string
		from     CreditStatus
		to       CreditStatus
		expected bool
	}{
		{"pending to approved", CreditStatusPending, CreditStatusApproved, true},
		{"pending to rejected", CreditStatusPending, CreditStatusRejected, true},
		{"approved to approved", CreditStatusApproved, CreditStatusApproved, false},
		{"approved to pending", CreditStatusApproved, CreditStatusPending, false},
		{"rejected to approved", CreditStatusRejected, CreditStatusApproved, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Credit{Status: tt.from}
			assert.Equal(t, tt.expected, c.CanTransitionTo(tt.to))
		})
	}
}

// --- Error Tests ---

func TestDomainError_Unwrap(t *testing.T) {
	err := NewNotFoundError("client", "123")
	assert.True(t, IsNotFound(err))
	assert.False(t, IsValidation(err))
}

func TestDomainError_Fields(t *testing.T) {
	err := NewValidationError("invalid data", map[string]string{
		"name": "required",
	})
	de, ok := AsDomainError(err)
	assert.True(t, ok)
	assert.Equal(t, "required", de.Fields["name"])
}

func TestConflictError(t *testing.T) {
	err := NewConflictError("duplicate email")
	assert.True(t, IsConflict(err))
	assert.Contains(t, err.Error(), "duplicate email")
}

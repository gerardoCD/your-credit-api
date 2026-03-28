package domain

import (
	"time"

	"github.com/google/uuid"
)

// CreditType represents the type of credit product.
type CreditType string

const (
	CreditTypeAuto       CreditType = "AUTO"
	CreditTypeMortgage   CreditType = "MORTGAGE"
	CreditTypeCommercial CreditType = "COMMERCIAL"
)

// ValidCreditTypes contains all valid credit types.
var ValidCreditTypes = map[CreditType]bool{
	CreditTypeAuto:       true,
	CreditTypeMortgage:   true,
	CreditTypeCommercial: true,
}

// CreditStatus represents the lifecycle status of a credit application.
type CreditStatus string

const (
	CreditStatusPending  CreditStatus = "PENDING"
	CreditStatusApproved CreditStatus = "APPROVED"
	CreditStatusRejected CreditStatus = "REJECTED"
)

// ValidCreditStatuses contains all valid credit statuses.
var ValidCreditStatuses = map[CreditStatus]bool{
	CreditStatusPending:  true,
	CreditStatusApproved: true,
	CreditStatusRejected: true,
}

// validTransitions defines the allowed status state machine.
var validTransitions = map[CreditStatus][]CreditStatus{
	CreditStatusPending: {CreditStatusApproved, CreditStatusRejected},
}

// Credit represents a credit application submitted by a client to a bank.
type Credit struct {
	ID         uuid.UUID    `json:"id"`
	ClientID   uuid.UUID    `json:"client_id"`
	BankID     uuid.UUID    `json:"bank_id"`
	MinPayment float64      `json:"min_payment"`
	MaxPayment float64      `json:"max_payment"`
	TermMonths int          `json:"term_months"`
	CreditType CreditType   `json:"credit_type"`
	Status     CreditStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
}

// Validate checks that all required fields are present and valid.
func (c *Credit) Validate() error {
	fields := make(map[string]string)

	if c.ClientID == uuid.Nil {
		fields["client_id"] = "client_id is required"
	}
	if c.BankID == uuid.Nil {
		fields["bank_id"] = "bank_id is required"
	}
	if c.MinPayment <= 0 {
		fields["min_payment"] = "min_payment must be greater than 0"
	}
	if c.MaxPayment <= 0 {
		fields["max_payment"] = "max_payment must be greater than 0"
	}
	if c.MinPayment > c.MaxPayment {
		fields["min_payment"] = "min_payment must be less than or equal to max_payment"
	}
	if c.TermMonths <= 0 {
		fields["term_months"] = "term_months must be greater than 0"
	}
	if !ValidCreditTypes[c.CreditType] {
		fields["credit_type"] = "credit_type must be AUTO, MORTGAGE, or COMMERCIAL"
	}

	if len(fields) > 0 {
		return NewValidationError("invalid credit data", fields)
	}
	return nil
}

// CanTransitionTo checks whether the credit can move to the given status.
func (c *Credit) CanTransitionTo(newStatus CreditStatus) bool {
	allowed, ok := validTransitions[c.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == newStatus {
			return true
		}
	}
	return false
}

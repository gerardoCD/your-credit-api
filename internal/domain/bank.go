package domain

import (
	"github.com/google/uuid"
)

// BankType represents the type of financial institution.
type BankType string

const (
	BankTypePrivate    BankType = "PRIVATE"
	BankTypeGovernment BankType = "GOVERNMENT"
)

// ValidBankTypes contains all valid bank types.
var ValidBankTypes = map[BankType]bool{
	BankTypePrivate:    true,
	BankTypeGovernment: true,
}

// Bank represents a financial institution that offers credit products.
type Bank struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Type BankType  `json:"type"`
}

// Validate checks that all required fields are present and valid.
func (b *Bank) Validate() error {
	fields := make(map[string]string)

	if b.Name == "" {
		fields["name"] = "name is required"
	}
	if !ValidBankTypes[b.Type] {
		fields["type"] = "type must be PRIVATE or GOVERNMENT"
	}

	if len(fields) > 0 {
		return NewValidationError("invalid bank data", fields)
	}
	return nil
}

// AcceptsCreditType determines if a bank accepts the given credit type.
// Government banks accept all types; private banks accept all types.
// This can be extended with more complex rules.
func (b *Bank) AcceptsCreditType(ct CreditType) bool {
	return ValidCreditTypes[ct]
}

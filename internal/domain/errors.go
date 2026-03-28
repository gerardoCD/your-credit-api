// Package domain contains the core business entities, interfaces, and errors.
package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors for type matching with errors.Is().
var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
	ErrConflict   = errors.New("conflict")
	ErrInternal   = errors.New("internal error")
)

// DomainError wraps sentinel errors with context and optional field-level details.
type DomainError struct {
	Err     error
	Message string
	Fields  map[string]string
}

// Error implements the error interface.
func (e *DomainError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %s", e.Err.Error(), e.Message)
	}
	return e.Err.Error()
}

// Unwrap returns the underlying sentinel error for use with errors.Is().
func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewNotFoundError creates a not-found domain error.
func NewNotFoundError(resource string, id interface{}) *DomainError {
	return &DomainError{
		Err:     ErrNotFound,
		Message: fmt.Sprintf("%s with id %v not found", resource, id),
	}
}

// NewValidationError creates a validation domain error with optional field details.
func NewValidationError(message string, fields map[string]string) *DomainError {
	return &DomainError{
		Err:     ErrValidation,
		Message: message,
		Fields:  fields,
	}
}

// NewConflictError creates a conflict domain error.
func NewConflictError(message string) *DomainError {
	return &DomainError{
		Err:     ErrConflict,
		Message: message,
	}
}

// NewInternalError creates an internal domain error.
func NewInternalError(message string) *DomainError {
	return &DomainError{
		Err:     ErrInternal,
		Message: message,
	}
}

// IsNotFound checks if an error is a not-found error.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsValidation checks if an error is a validation error.
func IsValidation(err error) bool { return errors.Is(err, ErrValidation) }

// IsConflict checks if an error is a conflict error.
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsInternal checks if an error is an internal error.
func IsInternal(err error) bool { return errors.Is(err, ErrInternal) }

// AsDomainError attempts to extract a DomainError from the error chain.
func AsDomainError(err error) (*DomainError, bool) {
	var de *DomainError
	if errors.As(err, &de) {
		return de, true
	}
	return nil, false
}

package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
)

// --- Request DTOs ---

// CreateClientRequest is the payload for creating a new client.
type CreateClientRequest struct {
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	BirthDate string `json:"birth_date"` // format: "2006-01-02"
	Country   string `json:"country"`
}

// ToEntity converts the request into a domain Client.
func (r *CreateClientRequest) ToEntity() (*domain.Client, error) {
	bd, err := time.Parse("2006-01-02", r.BirthDate)
	if err != nil {
		return nil, domain.NewValidationError("invalid birth_date format, expected YYYY-MM-DD", map[string]string{
			"birth_date": "must be in YYYY-MM-DD format",
		})
	}
	return &domain.Client{
		FullName:  r.FullName,
		Email:     r.Email,
		BirthDate: bd,
		Country:   r.Country,
	}, nil
}

// UpdateClientRequest is the payload for updating an existing client.
type UpdateClientRequest struct {
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	BirthDate string `json:"birth_date"`
	Country   string `json:"country"`
}

// CreateBankRequest is the payload for creating a new bank.
type CreateBankRequest struct {
	Name string          `json:"name"`
	Type domain.BankType `json:"type"`
}

// CreateCreditRequest is the payload for creating a new credit application.
type CreateCreditRequest struct {
	ClientID   uuid.UUID         `json:"client_id"`
	BankID     uuid.UUID         `json:"bank_id"`
	MinPayment float64           `json:"min_payment"`
	MaxPayment float64           `json:"max_payment"`
	TermMonths int               `json:"term_months"`
	CreditType domain.CreditType `json:"credit_type"`
}

// UpdateCreditStatusRequest is the payload for changing a credit's status.
type UpdateCreditStatusRequest struct {
	Status string `json:"status"`
}

// --- Response DTOs ---

// APIResponse is the standard envelope for all API responses.
type APIResponse struct {
	Success bool            `json:"success"`
	Data    interface{}     `json:"data,omitempty"`
	Error   *ErrorResponse  `json:"error,omitempty"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
}

// ErrorResponse carries error details in the API response.
type ErrorResponse struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// PaginationMeta carries pagination details in list responses.
type PaginationMeta struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

// --- Response helpers ---

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondSuccess(w http.ResponseWriter, status int, data interface{}) {
	respondJSON(w, status, APIResponse{Success: true, Data: data})
}

func respondList(w http.ResponseWriter, data interface{}, total int64, limit, offset int) {
	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
		Meta:    &PaginationMeta{Limit: limit, Offset: offset, Total: total},
	})
}

func respondError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	respondJSON(w, status, APIResponse{
		Success: false,
		Error:   &ErrorResponse{Code: code, Message: message, Fields: fields},
	})
}

func respondDomainError(w http.ResponseWriter, err error) {
	de, ok := domain.AsDomainError(err)
	if !ok {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", nil)
		return
	}

	var status int
	var code string
	switch {
	case domain.IsNotFound(err):
		status = http.StatusNotFound
		code = "NOT_FOUND"
	case domain.IsValidation(err):
		status = http.StatusUnprocessableEntity
		code = "VALIDATION_ERROR"
	case domain.IsConflict(err):
		status = http.StatusConflict
		code = "CONFLICT"
	default:
		status = http.StatusInternalServerError
		code = "INTERNAL_ERROR"
	}

	respondError(w, status, code, de.Message, de.Fields)
}

// parsePagination extracts limit and offset from query parameters.
func parsePagination(r *http.Request) (limit, offset int) {
	limit = 20
	offset = 0

	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	return
}

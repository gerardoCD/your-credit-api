package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/service"
)

// BankHandler handles HTTP requests for bank operations.
type BankHandler struct {
	svc *service.BankService
}

// NewBankHandler creates a new bank handler.
func NewBankHandler(svc *service.BankService) *BankHandler {
	return &BankHandler{svc: svc}
}

// Create handles POST /api/v1/banks.
func (h *BankHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateBankRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	bank := &domain.Bank{
		Name: req.Name,
		Type: req.Type,
	}

	if err := h.svc.Create(r.Context(), bank); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusCreated, bank)
}

// List handles GET /api/v1/banks.
func (h *BankHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	banks, total, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondList(w, banks, total, limit, offset)
}

// GetByID handles GET /api/v1/banks/{id}.
func (h *BankHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid bank ID", nil)
		return
	}

	bank, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusOK, bank)
}

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/service"
)

// CreditHandler handles HTTP requests for credit operations.
type CreditHandler struct {
	svc *service.CreditService
}

// NewCreditHandler creates a new credit handler.
func NewCreditHandler(svc *service.CreditService) *CreditHandler {
	return &CreditHandler{svc: svc}
}

// Create handles POST /api/v1/credits.
func (h *CreditHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	credit := &domain.Credit{
		ClientID:   req.ClientID,
		BankID:     req.BankID,
		MinPayment: req.MinPayment,
		MaxPayment: req.MaxPayment,
		TermMonths: req.TermMonths,
		CreditType: req.CreditType,
	}

	if err := h.svc.Create(r.Context(), credit); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusCreated, credit)
}

// List handles GET /api/v1/credits and GET /api/v1/credits?client_id={id}.
func (h *CreditHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	// If client_id query param is present, filter by client.
	if clientIDStr := r.URL.Query().Get("client_id"); clientIDStr != "" {
		clientID, err := uuid.Parse(clientIDStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid client_id", nil)
			return
		}

		credits, total, err := h.svc.ListByClient(r.Context(), clientID, limit, offset)
		if err != nil {
			respondDomainError(w, err)
			return
		}

		respondList(w, credits, total, limit, offset)
		return
	}

	credits, total, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondList(w, credits, total, limit, offset)
}

// GetByID handles GET /api/v1/credits/{id}.
func (h *CreditHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid credit ID", nil)
		return
	}

	credit, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusOK, credit)
}

// UpdateStatus handles PATCH /api/v1/credits/{id}/status.
func (h *CreditHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid credit ID", nil)
		return
	}

	var req UpdateCreditStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	status := domain.CreditStatus(req.Status)
	if err := h.svc.UpdateStatus(r.Context(), id, status); err != nil {
		respondDomainError(w, err)
		return
	}

	respondSuccess(w, http.StatusOK, map[string]interface{}{
		"id":     id,
		"status": status,
	})
}

// BatchProcess handles POST /api/v1/credits/batch-process.
func (h *CreditHandler) BatchProcess(w http.ResponseWriter, r *http.Request) {
	result := h.svc.BatchProcess(r.Context())
	respondSuccess(w, http.StatusOK, result)
}

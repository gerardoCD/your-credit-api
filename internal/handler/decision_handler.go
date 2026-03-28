package handler

import (
	"encoding/json"
	"net/http"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/infrastructure/decision"
	"github.com/darient/credit-service/internal/service"
)

// DecisionHandler handles HTTP requests for the decision engine and monetization.
type DecisionHandler struct {
	engine       *decision.Engine
	monetization *decision.MonetizationService
	bankSvc      *service.BankService
}

// NewDecisionHandler creates a new decision handler.
func NewDecisionHandler(
	engine *decision.Engine,
	monetization *decision.MonetizationService,
	bankSvc *service.BankService,
) *DecisionHandler {
	return &DecisionHandler{
		engine:       engine,
		monetization: monetization,
		bankSvc:      bankSvc,
	}
}

// EvaluateRequest is the payload for POST /api/v1/credits/evaluate.
type EvaluateRequest struct {
	CreditType domain.CreditType `json:"credit_type"`
	Amount     float64           `json:"amount"`
	TermMonths int               `json:"term_months"`
}

// Evaluate handles POST /api/v1/credits/evaluate.
func (h *DecisionHandler) Evaluate(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", nil)
		return
	}

	if !domain.ValidCreditTypes[req.CreditType] {
		respondError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "invalid credit_type", nil)
		return
	}

	// Fetch all banks for evaluation.
	banks, _, err := h.bankSvc.List(r.Context(), 1000, 0)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	credit := &domain.Credit{
		CreditType: req.CreditType,
		MaxPayment: req.Amount / float64(max(req.TermMonths, 1)),
		TermMonths: req.TermMonths,
	}

	result, err := h.engine.Evaluate(r.Context(), credit, banks)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "evaluation failed", nil)
		return
	}

	// Record usage for the recommended bank.
	if result.Recommended != nil {
		if err := h.monetization.RecordUsage(r.Context(), result.Recommended.ID); err != nil {
			respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to record usage", nil)
			return
		}
	}

	respondSuccess(w, http.StatusOK, result)
}

// GetAllocations handles GET /api/v1/banks/allocation.
func (h *DecisionHandler) GetAllocations(w http.ResponseWriter, r *http.Request) {
	banks, _, err := h.bankSvc.List(r.Context(), 1000, 0)
	if err != nil {
		respondDomainError(w, err)
		return
	}

	allocations := make([]*decision.BankAllocation, 0, len(banks))
	for _, bank := range banks {
		alloc, err := h.monetization.GetAllocation(r.Context(), bank.ID, bank.Name)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get allocation", nil)
			return
		}
		allocations = append(allocations, alloc)
	}

	respondSuccess(w, http.StatusOK, allocations)
}

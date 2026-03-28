package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/infrastructure/decision"
	"github.com/darient/credit-service/internal/service"
)

func setupDecisionHandler(banks []*domain.Bank) *DecisionHandler {
	bankRepo := new(mockBankRepo)
	bankRepo.On("List", mock.Anything, 1000, 0).Return(banks, int64(len(banks)), nil)
	bankSvc := service.NewBankService(bankRepo, slog.Default())
	engine := decision.NewEngine(decision.DefaultRules(), slog.Default())

	rdb := newTestRedisClient()
	monetization := decision.NewMonetizationService(rdb, 100)

	return NewDecisionHandler(engine, monetization, bankSvc)
}

func TestDecisionHandler_Evaluate_Success(t *testing.T) {
	banks := []*domain.Bank{
		{ID: uuid.New(), Name: "Private Bank", Type: domain.BankTypePrivate},
		{ID: uuid.New(), Name: "Government Bank", Type: domain.BankTypeGovernment},
	}
	h := setupDecisionHandler(banks)

	body, _ := json.Marshal(EvaluateRequest{
		CreditType: domain.CreditTypeMortgage,
		Amount:     500000,
		TermMonths: 120,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credits/evaluate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Evaluate(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp APIResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
}

func TestDecisionHandler_Evaluate_InvalidCreditType(t *testing.T) {
	h := setupDecisionHandler(nil)

	body, _ := json.Marshal(map[string]interface{}{
		"credit_type": "INVALID",
		"amount":      1000,
		"term_months": 12,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credits/evaluate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Evaluate(rec, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestDecisionHandler_Evaluate_InvalidJSON(t *testing.T) {
	h := setupDecisionHandler(nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credits/evaluate", bytes.NewBufferString("bad"))
	rec := httptest.NewRecorder()

	h.Evaluate(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestDecisionHandler_GetAllocations_Success(t *testing.T) {
	banks := []*domain.Bank{
		{ID: uuid.New(), Name: "Bank A", Type: domain.BankTypePrivate},
		{ID: uuid.New(), Name: "Bank B", Type: domain.BankTypeGovernment},
	}
	h := setupDecisionHandler(banks)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/allocation", nil)
	rec := httptest.NewRecorder()

	h.GetAllocations(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp APIResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
}

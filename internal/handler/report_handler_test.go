package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/darient/credit-service/internal/domain"
	"github.com/darient/credit-service/internal/infrastructure/event"
)

func TestReportHandler_GetSummary_Empty(t *testing.T) {
	reporter := event.NewReporter()
	h := NewReportHandler(reporter)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
	rec := httptest.NewRecorder()

	h.GetSummary(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp APIResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
}

func TestReportHandler_GetSummary_WithData(t *testing.T) {
	reporter := event.NewReporter()
	_ = reporter.HandleCreditCreated(context.Background(), domain.DomainEvent{
		Payload: &domain.Credit{CreditType: domain.CreditTypeAuto, TermMonths: 12},
	})
	_ = reporter.HandleCreditApproved(context.Background(), domain.DomainEvent{})

	h := NewReportHandler(reporter)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
	rec := httptest.NewRecorder()

	h.GetSummary(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp APIResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
}

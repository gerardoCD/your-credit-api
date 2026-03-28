package handler

import (
	"net/http"

	"github.com/darient/credit-service/internal/infrastructure/event"
)

// ReportHandler handles HTTP requests for reporting endpoints.
type ReportHandler struct {
	reporter *event.Reporter
}

// NewReportHandler creates a new report handler.
func NewReportHandler(reporter *event.Reporter) *ReportHandler {
	return &ReportHandler{reporter: reporter}
}

// GetSummary handles GET /api/v1/reports/summary.
func (h *ReportHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary := h.reporter.GetSummary()
	respondSuccess(w, http.StatusOK, summary)
}

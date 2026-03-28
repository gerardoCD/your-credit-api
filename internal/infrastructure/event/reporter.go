package event

import (
	"context"
	"sync"

	"github.com/darient/credit-service/internal/domain"
)

// ReportSummary contains aggregated metrics from domain events.
type ReportSummary struct {
	TotalCredits    int            `json:"total_credits"`
	CreditsByType   map[string]int `json:"credits_by_type"`
	ApprovalCount   int            `json:"approval_count"`
	RejectionCount  int            `json:"rejection_count"`
	ApprovalRate    float64        `json:"approval_rate"`
	TotalTermMonths int            `json:"total_term_months"`
	AvgTermMonths   float64        `json:"avg_term_months"`
}

// Reporter aggregates domain events into a summary.
type Reporter struct {
	mu      sync.RWMutex
	summary ReportSummary
}

// NewReporter creates a new event reporter.
func NewReporter() *Reporter {
	return &Reporter{
		summary: ReportSummary{
			CreditsByType: make(map[string]int),
		},
	}
}

// HandleCreditCreated processes a CreditCreated event.
func (r *Reporter) HandleCreditCreated(_ context.Context, event domain.DomainEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.summary.TotalCredits++

	if payload, ok := event.Payload.(*domain.Credit); ok {
		r.summary.CreditsByType[string(payload.CreditType)]++
		r.summary.TotalTermMonths += payload.TermMonths
		if r.summary.TotalCredits > 0 {
			r.summary.AvgTermMonths = float64(r.summary.TotalTermMonths) / float64(r.summary.TotalCredits)
		}
	}

	return nil
}

// HandleCreditApproved processes a CreditApproved event.
func (r *Reporter) HandleCreditApproved(_ context.Context, _ domain.DomainEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.summary.ApprovalCount++
	r.updateApprovalRate()
	return nil
}

// HandleCreditRejected processes a CreditRejected event.
func (r *Reporter) HandleCreditRejected(_ context.Context, _ domain.DomainEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.summary.RejectionCount++
	r.updateApprovalRate()
	return nil
}

func (r *Reporter) updateApprovalRate() {
	total := r.summary.ApprovalCount + r.summary.RejectionCount
	if total > 0 {
		r.summary.ApprovalRate = float64(r.summary.ApprovalCount) / float64(total)
	}
}

// GetSummary returns a snapshot of the current report summary.
func (r *Reporter) GetSummary() ReportSummary {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy so callers can't mutate.
	copyTypes := make(map[string]int, len(r.summary.CreditsByType))
	for k, v := range r.summary.CreditsByType {
		copyTypes[k] = v
	}
	return ReportSummary{
		TotalCredits:    r.summary.TotalCredits,
		CreditsByType:   copyTypes,
		ApprovalCount:   r.summary.ApprovalCount,
		RejectionCount:  r.summary.RejectionCount,
		ApprovalRate:    r.summary.ApprovalRate,
		TotalTermMonths: r.summary.TotalTermMonths,
		AvgTermMonths:   r.summary.AvgTermMonths,
	}
}

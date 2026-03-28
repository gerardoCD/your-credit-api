package event

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/darient/credit-service/internal/domain"
)

func TestReporter_HandleCreditCreated(t *testing.T) {
	r := NewReporter()

	err := r.HandleCreditCreated(context.Background(), domain.DomainEvent{
		Type: domain.EventCreditCreated,
		Payload: &domain.Credit{
			CreditType: domain.CreditTypeAuto,
			TermMonths: 12,
		},
	})

	assert.NoError(t, err)
	s := r.GetSummary()
	assert.Equal(t, 1, s.TotalCredits)
	assert.Equal(t, 1, s.CreditsByType["AUTO"])
	assert.Equal(t, 12.0, s.AvgTermMonths)
}

func TestReporter_HandleCreditApproved(t *testing.T) {
	r := NewReporter()

	_ = r.HandleCreditApproved(context.Background(), domain.DomainEvent{Type: domain.EventCreditApproved})

	s := r.GetSummary()
	assert.Equal(t, 1, s.ApprovalCount)
	assert.Equal(t, 1.0, s.ApprovalRate)
}

func TestReporter_HandleCreditRejected(t *testing.T) {
	r := NewReporter()

	_ = r.HandleCreditRejected(context.Background(), domain.DomainEvent{Type: domain.EventCreditRejected})

	s := r.GetSummary()
	assert.Equal(t, 1, s.RejectionCount)
	assert.Equal(t, 0.0, s.ApprovalRate)
}

func TestReporter_ApprovalRate(t *testing.T) {
	r := NewReporter()

	_ = r.HandleCreditApproved(context.Background(), domain.DomainEvent{})
	_ = r.HandleCreditApproved(context.Background(), domain.DomainEvent{})
	_ = r.HandleCreditRejected(context.Background(), domain.DomainEvent{})

	s := r.GetSummary()
	assert.Equal(t, 2, s.ApprovalCount)
	assert.Equal(t, 1, s.RejectionCount)
	assert.InDelta(t, 0.6667, s.ApprovalRate, 0.001)
}

func TestReporter_GetSummary_ReturnsCopy(t *testing.T) {
	r := NewReporter()
	_ = r.HandleCreditCreated(context.Background(), domain.DomainEvent{
		Payload: &domain.Credit{CreditType: domain.CreditTypeAuto, TermMonths: 6},
	})

	s := r.GetSummary()
	s.CreditsByType["HACKED"] = 999

	s2 := r.GetSummary()
	assert.Equal(t, 0, s2.CreditsByType["HACKED"])
}

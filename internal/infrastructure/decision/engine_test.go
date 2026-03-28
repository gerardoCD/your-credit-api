package decision

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/darient/credit-service/internal/domain"
)

func TestEngine_Evaluate_MatchesPreferredBank(t *testing.T) {
	rules := DefaultRules()
	engine := NewEngine(rules, slog.Default())

	credit := &domain.Credit{
		CreditType: domain.CreditTypeMortgage,
		MaxPayment: 50000,
		TermMonths: 120,
	}
	banks := []*domain.Bank{
		{ID: uuid.New(), Name: "Private Bank", Type: domain.BankTypePrivate},
		{ID: uuid.New(), Name: "Government Bank", Type: domain.BankTypeGovernment},
	}

	result, err := engine.Evaluate(context.Background(), credit, banks)

	assert.NoError(t, err)
	assert.NotNil(t, result.Recommended)
	assert.Equal(t, domain.BankTypeGovernment, result.Recommended.Type)
	assert.Greater(t, result.RulesMatched, 0)
}

func TestEngine_Evaluate_NoMatchingRules(t *testing.T) {
	rules := []DecisionRule{
		{CreditType: domain.CreditTypeAuto, MinAmount: 1000000, MaxAmount: 5000000, PreferredBankType: domain.BankTypePrivate, Priority: 80},
	}
	engine := NewEngine(rules, slog.Default())

	credit := &domain.Credit{
		CreditType: domain.CreditTypeMortgage, // No mortgage rules
		MaxPayment: 5000,
		TermMonths: 12,
	}
	banks := []*domain.Bank{
		{ID: uuid.New(), Name: "Bank A", Type: domain.BankTypePrivate},
	}

	result, err := engine.Evaluate(context.Background(), credit, banks)

	assert.NoError(t, err)
	assert.Nil(t, result.Recommended)
	assert.Equal(t, 0, result.RulesMatched)
}

func TestEngine_Evaluate_FallbackBank(t *testing.T) {
	rules := []DecisionRule{
		{CreditType: domain.CreditTypeAuto, MinAmount: 0, MaxAmount: 1000000, PreferredBankType: domain.BankTypeGovernment, Priority: 80},
	}
	engine := NewEngine(rules, slog.Default())

	credit := &domain.Credit{
		CreditType: domain.CreditTypeAuto,
		MaxPayment: 5000,
		TermMonths: 12,
	}
	// Only private banks available, but rule prefers government
	banks := []*domain.Bank{
		{ID: uuid.New(), Name: "Private Bank", Type: domain.BankTypePrivate},
	}

	result, err := engine.Evaluate(context.Background(), credit, banks)

	assert.NoError(t, err)
	assert.NotNil(t, result.Recommended)
	assert.Equal(t, "Private Bank", result.Recommended.Name)
	assert.Contains(t, result.Reasons[0], "fallback")
}

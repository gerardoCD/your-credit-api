// Package decision implements the credit routing and decision engine (Block D).
package decision

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/darient/credit-service/internal/domain"
)

// DecisionRule defines a rule for routing credits to banks.
type DecisionRule struct {
	CreditType        domain.CreditType `json:"credit_type"`
	MinAmount         float64           `json:"min_amount"`
	MaxAmount         float64           `json:"max_amount"`
	PreferredBankType domain.BankType   `json:"preferred_bank_type"`
	Priority          int               `json:"priority"`
}

// DecisionResult contains the outcome of a credit evaluation.
type DecisionResult struct {
	Recommended  *domain.Bank `json:"recommended_bank,omitempty"`
	Score        float64      `json:"score"`
	Reasons      []string     `json:"reasons"`
	RulesMatched int          `json:"rules_matched"`
}

// Engine evaluates credits against configurable rules to select the best bank.
type Engine struct {
	rules  []DecisionRule
	logger *slog.Logger
}

// NewEngine creates a new decision engine with the given rules.
func NewEngine(rules []DecisionRule, logger *slog.Logger) *Engine {
	// Sort rules by priority (higher priority first).
	sorted := make([]DecisionRule, len(rules))
	copy(sorted, rules)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})
	return &Engine{rules: sorted, logger: logger}
}

// Evaluate runs the credit through the rule engine and returns a decision.
func (e *Engine) Evaluate(ctx context.Context, credit *domain.Credit, banks []*domain.Bank) (*DecisionResult, error) {
	result := &DecisionResult{}

	matchingRules := e.findMatchingRules(credit)
	result.RulesMatched = len(matchingRules)

	if len(matchingRules) == 0 {
		result.Reasons = append(result.Reasons, "no matching rules found for this credit")
		return result, nil
	}

	// Find the best bank based on rule priorities.
	for _, rule := range matchingRules {
		for _, bank := range banks {
			if bank.Type == rule.PreferredBankType {
				result.Recommended = bank
				result.Score = float64(rule.Priority) / 100.0
				result.Reasons = append(result.Reasons,
					fmt.Sprintf("matched rule: credit_type=%s, preferred_bank=%s, priority=%d",
						rule.CreditType, rule.PreferredBankType, rule.Priority),
				)
				return result, nil
			}
		}
	}

	// Fallback: recommend first available bank.
	if len(banks) > 0 {
		result.Recommended = banks[0]
		result.Score = 0.5
		result.Reasons = append(result.Reasons, "fallback: no preferred bank found, using first available")
	}

	return result, nil
}

func (e *Engine) findMatchingRules(credit *domain.Credit) []DecisionRule {
	var matched []DecisionRule
	amount := credit.MaxPayment * float64(credit.TermMonths)

	for _, rule := range e.rules {
		if rule.CreditType != credit.CreditType {
			continue
		}
		if amount < rule.MinAmount || amount > rule.MaxAmount {
			continue
		}
		matched = append(matched, rule)
	}
	return matched
}

// DefaultRules returns a default set of decision rules.
func DefaultRules() []DecisionRule {
	return []DecisionRule{
		{CreditType: domain.CreditTypeAuto, MinAmount: 0, MaxAmount: 500000, PreferredBankType: domain.BankTypePrivate, Priority: 80},
		{CreditType: domain.CreditTypeAuto, MinAmount: 500000, MaxAmount: 10000000, PreferredBankType: domain.BankTypeGovernment, Priority: 70},
		{CreditType: domain.CreditTypeMortgage, MinAmount: 0, MaxAmount: 50000000, PreferredBankType: domain.BankTypeGovernment, Priority: 90},
		{CreditType: domain.CreditTypeCommercial, MinAmount: 0, MaxAmount: 100000000, PreferredBankType: domain.BankTypePrivate, Priority: 85},
	}
}

// Package benefits holds one formula per support. Formulas never hard-code
// numbers: every value comes from domain.Params (see the no-magic-numbers lint).
package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"que-apoios-tenho/domain"
)

// Shared parameter keys.
const (
	keyIAS            = "ias"
	keyEstimateMargin = "model.estimate_margin"
	keyNearMissRatio  = "model.near_miss_ratio"
)

// statusOrder ranks statuses from worst to best, for combining per-person
// outcomes into one household result.
var statusOrder = []domain.Status{
	domain.StatusNotEligible, domain.StatusNeedMoreInfo, domain.StatusLikely, domain.StatusEligible,
}

func better(a, b domain.Status) bool { return rank(a) > rank(b) }

func rank(s domain.Status) int {
	for i, o := range statusOrder {
		if o == s {
			return i
		}
	}
	return 0
}

// personLabel names an adult in PT-PT reasons ("Adulto 1").
func personLabel(i int) string { return fmt.Sprintf("Adulto %d", i+1) }

// adultLabel names an adult by their position in the household.
func adultLabel(h domain.Household, id string) string {
	for i, a := range h.Adults {
		if a.ID == id {
			return personLabel(i)
		}
	}
	return id
}

// widen turns a point estimate pair into a range: the low end is reduced by
// the modelling margin, the high end kept.
func widen(lo, hi decimal.Decimal, p domain.Params) domain.Range {
	margin := p.Dec(keyEstimateMargin)
	low := domain.MinDec(lo, hi).Mul(decimal.NewFromInt(1).Sub(margin))
	return domain.Range{Min: domain.MaxDec(low, decimal.Zero), Max: domain.MaxDec(lo, hi)}
}

func zeroRange() domain.Range { return domain.Range{Min: decimal.Zero, Max: decimal.Zero} }

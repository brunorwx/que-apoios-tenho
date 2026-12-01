// Package benefits holds one formula per support. Formulas never hard-code
// numbers: every value comes from domain.Params (see the no-magic-numbers lint).
package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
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

const (
	keyRMMG          = "rmmg"
	keyMonthsPerYear = "calendar.months_per_year"
	keyCatBGlobal    = "irs.cat_b_coefficient_art151"
)

// personIncome is one adult's annual "rendimento global" proxy: category A
// gross + category B taxable (simplified-regime coefficient) + pensions.
func personIncome(per domain.Person, catBFactor decimal.Decimal) decimal.Decimal {
	return per.IncomeCatA.Add(per.IncomeCatB.Mul(catBFactor)).Add(per.IncomePension)
}

// householdIncome sums personIncome over all adults.
func householdIncome(h domain.Household, catBFactor decimal.Decimal) decimal.Decimal {
	sum := decimal.Zero
	for _, a := range h.Adults {
		sum = sum.Add(personIncome(a, catBFactor))
	}
	return sum
}

// referenceIncome returns the household income for the rule's income
// reference year (evaluation year − lag). It is exact only when lag is one
// year and the user gave last year's income; otherwise the current-year
// income is used as a proxy and proxy is true.
func referenceIncome(h domain.Household, p domain.Params, lag int) (income decimal.Decimal, proxy bool) {
	if lag == 1 && h.PriorYearIncome != nil {
		return *h.PriorYearIncome, false
	}
	return householdIncome(h, p.Dec(keyCatBGlobal)), lag != 0
}

// incomeBand returns the income range to evaluate: the income itself when
// exact, or ± model.estimate_margin around it when it is a proxy.
func incomeBand(income decimal.Decimal, proxy bool, p domain.Params) (low, high decimal.Decimal) {
	if !proxy {
		return income, income
	}
	m := p.Dec(keyEstimateMargin)
	one := decimal.NewFromInt(1)
	return income.Mul(one.Sub(m)), income.Mul(one.Add(m))
}

// annual converts a monthly amount to a yearly one.
func annual(monthly decimal.Decimal, p domain.Params) decimal.Decimal {
	return monthly.Mul(p.Dec(keyMonthsPerYear))
}

// ordered returns a range with min ≤ max.
func ordered(a, b decimal.Decimal) domain.Range {
	return domain.Range{Min: domain.MinDec(a, b), Max: domain.MaxDec(a, b)}
}

// lookupCol reads one value of a lookup row, failing loudly on bad indexes.
func lookupCol(p domain.Params, key, row string, col int) (decimal.Decimal, bool) {
	vals, ok := p.Lookup(key, row)
	if !ok || col < 0 || col >= len(vals) {
		return decimal.Zero, false
	}
	return vals[col], true
}

// columnRange returns the smallest and largest value of one column across all
// rows of a lookup table.
func columnRange(p domain.Params, key string, col int) (lo, hi decimal.Decimal) {
	first := true
	for _, vals := range p.LookupAll(key) {
		if col >= len(vals) {
			continue
		}
		if first || vals[col].LessThan(lo) {
			lo = vals[col]
		}
		if first || vals[col].GreaterThan(hi) {
			hi = vals[col]
		}
		first = false
	}
	return lo, hi
}

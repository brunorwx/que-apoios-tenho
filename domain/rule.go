package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Params gives a rule read access to the parameters of one year. Formulas
// read every number through it; they never hard-code values.
type Params interface {
	Year() int
	// Dec returns a scalar parameter. It panics if the key is missing: missing
	// keys are programming errors caught by the param coverage test.
	Dec(key string) decimal.Decimal
	Int(key string) int
	Brackets(key string) BracketTable
	Steps(key string) StepTable
	// Date returns a date parameter (e.g. a contract cutoff or a deadline).
	Date(key string) time.Time
	// Lookup returns one row of a keyed table (e.g. RMR by municipality, or
	// abono amounts by escalão) and whether the row exists.
	Lookup(key, row string) ([]decimal.Decimal, bool)
	// LookupAll returns every row of a keyed table.
	LookupAll(key string) map[string][]decimal.Decimal
	// Source returns the citation for a parameter or table.
	Source(key string) Source
	// ForYear returns another year's parameters (e.g. prior-year IAS for rules
	// whose income reference year differs from the evaluation year).
	ForYear(year int) (Params, bool)
}

// Rule is one support (benefit, exemption or tax relief).
type Rule interface {
	ID() string
	Agency() Agency
	Mode() Mode
	Evaluate(h Household, p Params) Result
}

// Bracket is one row of a progressive tax table.
type Bracket struct {
	// UpTo is the inclusive upper limit; nil means unbounded.
	UpTo *decimal.Decimal
	// Rate is the marginal rate (taxa normal/marginal) as a fraction.
	Rate decimal.Decimal
	// Average is the published average rate at UpTo (taxa média), as a fraction.
	Average decimal.Decimal
	// Flat means Rate applies to the whole value, not only the excess
	// (CIMT "taxa única").
	Flat bool
}

// BracketTable is a progressive table ordered by UpTo ascending.
type BracketTable []Bracket

// Tax applies the table the way CIRS art. 68.º n.º 2 and CIMT art. 17.º n.º 3
// prescribe: the value is split into the upper limit of the highest bracket it
// fully covers (taxed at that bracket's published average rate) and the excess
// (taxed at the next bracket's marginal rate). Flat brackets tax the whole value.
func (t BracketTable) Tax(v decimal.Decimal) decimal.Decimal {
	if v.Sign() <= 0 {
		return decimal.Zero
	}
	prevLimit := decimal.Zero
	prevAverage := decimal.Zero
	for _, b := range t {
		if b.UpTo == nil || v.LessThanOrEqual(*b.UpTo) {
			if b.Flat {
				return v.Mul(b.Rate)
			}
			return prevLimit.Mul(prevAverage).Add(v.Sub(prevLimit).Mul(b.Rate))
		}
		prevLimit = *b.UpTo
		prevAverage = b.Average
	}
	return decimal.Zero
}

// Step is one row of a stepped lookup (e.g. IRS Jovem exemption by year).
type Step struct {
	From  int
	To    int
	Value decimal.Decimal
}

// StepTable is a stepped lookup over integer keys.
type StepTable []Step

// Lookup returns the value for k and whether a step covers it.
func (t StepTable) Lookup(k int) (decimal.Decimal, bool) {
	for _, s := range t {
		if k >= s.From && k <= s.To {
			return s.Value, true
		}
	}
	return decimal.Zero, false
}

// Min and Max return the smallest and largest step values.
func (t StepTable) Min() decimal.Decimal {
	return t.extreme(func(a, b decimal.Decimal) bool { return a.LessThan(b) })
}
func (t StepTable) Max() decimal.Decimal {
	return t.extreme(func(a, b decimal.Decimal) bool { return a.GreaterThan(b) })
}

func (t StepTable) extreme(better func(a, b decimal.Decimal) bool) decimal.Decimal {
	if len(t) == 0 {
		return decimal.Zero
	}
	out := t[0].Value
	for _, s := range t[1:] {
		if better(s.Value, out) {
			out = s.Value
		}
	}
	return out
}

// FirstLimit is the upper limit of the first bracket (e.g. the full-exemption
// limit of a table whose first rate is zero).
func (t BracketTable) FirstLimit() decimal.Decimal {
	if len(t) == 0 || t[0].UpTo == nil {
		return decimal.Zero
	}
	return *t[0].UpTo
}

// ProgressiveLimit is the upper limit of the last progressive (non-flat)
// bounded bracket: above it a single flat rate applies to the whole value.
func (t BracketTable) ProgressiveLimit() decimal.Decimal {
	out := decimal.Zero
	for _, b := range t {
		if b.UpTo != nil && !b.Flat {
			out = *b.UpTo
		}
	}
	return out
}

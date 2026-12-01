// Package domain holds the core types of the rules engine. It must not depend
// on any framework, transport or storage concern.
package domain

import "github.com/shopspring/decimal"

// Household is everything the questionnaire collects about one "agregado".
type Household struct {
	// Year is the evaluation year (the tax/benefit year the user asks about).
	Year int
	// Municipality is the INE municipality code (needed for Porta 65 RMR tables).
	Municipality string
	Adults       []Person
	Children     []Child
	SingleParent bool
	Housing      Housing
}

// Person is one adult member of the household.
type Person struct {
	ID string
	// AgeOn31Dec is the person's age on 31 December of Household.Year.
	AgeOn31Dec int
	// IsIRSDependent is true when the person is declared as a dependent on
	// their parents' IRS return.
	IsIRSDependent bool
	// Gross annual income for Household.Year, by IRS category.
	IncomeCatA    decimal.Decimal // employment
	IncomeCatB    decimal.Decimal // self-employed, simplified regime
	IncomePension decimal.Decimal // category H
	// PriorYearsWithABIncome counts earlier years in which the person had
	// category A/B income while NOT a dependent (IRS Jovem counting).
	// nil means "unknown".
	PriorYearsWithABIncome *int
}

// Child is a dependent child in the household.
type Child struct {
	Age int
}

// Tenure is the household's housing situation.
type Tenure string

const (
	TenureRenting Tenure = "renting"
	TenureBuying  Tenure = "buying"
	TenureOwner   Tenure = "owner"
	TenureOther   Tenure = "other"
)

// Housing describes the current or planned home.
type Housing struct {
	Tenure   Tenure
	Purchase *Purchase
}

// Purchase describes a planned acquisition of a home.
type Purchase struct {
	Price decimal.Decimal
	// FirstOwnPermanentHome: first acquisition of a home for own permanent
	// residence, and no buyer owned residential property in the lookback period.
	FirstOwnPermanentHome bool
	// BuyerIDs lists the Person.IDs buying. Empty means "all adults".
	BuyerIDs []string
}

// Buyers resolves the persons acquiring the home.
func (h Household) Buyers() []Person {
	if h.Housing.Purchase == nil || len(h.Housing.Purchase.BuyerIDs) == 0 {
		return h.Adults
	}
	ids := make(map[string]bool, len(h.Housing.Purchase.BuyerIDs))
	for _, id := range h.Housing.Purchase.BuyerIDs {
		ids[id] = true
	}
	var out []Person
	for _, p := range h.Adults {
		if ids[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

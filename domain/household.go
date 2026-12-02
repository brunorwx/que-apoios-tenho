// Package domain holds the core types of the rules engine. It must not depend
// on any framework, transport or storage concern.
package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Lang is the language of user-facing text in results.
type Lang string

const (
	LangPT Lang = "pt"
	LangEN Lang = "en"
)

// Household is everything the questionnaire collects about one "agregado".
type Household struct {
	// Lang selects the language of explanations (default PT-PT).
	Lang Lang
	// Year is the evaluation year (the tax/benefit year the user asks about).
	Year int
	// Municipality is the municipality name as in the IHRU RMR table (matching
	// ignores case and accents). Needed for Porta 65.
	Municipality string
	Adults       []Person
	Children     []Child
	SingleParent bool
	Housing      Housing
	Energy       Energy
	// PriorYearIncome is the household's gross annual income in Year-1, when
	// the user knows it. Rules whose income reference year precedes the
	// evaluation year use it instead of the current-year income.
	PriorYearIncome *decimal.Decimal
	// CurrentBenefits lists supports someone in the household already receives.
	CurrentBenefits []Benefit
	// IncomeDrop20 is true when household income fell more than 20 % against
	// the previous 3 months or the same period last year (Porta 65+).
	IncomeDrop20 bool
	// ExpectedBabies is the number of babies expected in a current pregnancy
	// in the household (twins = 2); 0 means no pregnancy (abono pré-natal).
	ExpectedBabies int
}

// DisabledCount counts members with a disability of 60 % or more.
func (h Household) DisabledCount() int {
	n := 0
	for _, a := range h.Adults {
		if a.Disability60 {
			n++
		}
	}
	for _, c := range h.Children {
		if c.Disability60 {
			n++
		}
	}
	return n
}

// Benefit identifies a social benefit the household may already receive.
type Benefit string

const (
	BenefitAbono                 Benefit = "abono"      // abono de família, any escalão
	BenefitAbono1                Benefit = "abono_1"    // abono de família, 1.º escalão
	BenefitRSI                   Benefit = "rsi"        // rendimento social de inserção
	BenefitCSI                   Benefit = "csi"        // complemento solidário para idosos
	BenefitPSI                   Benefit = "psi"        // prestação social para a inclusão (complemento)
	BenefitDesemprego            Benefit = "desemprego" // prestações de desemprego
	BenefitPensaoSocialInvalidez Benefit = "pensao_social_invalidez"
	BenefitPensaoSocialVelhice   Benefit = "pensao_social_velhice"
	BenefitPorta65               Benefit = "porta65"
	BenefitApoioRenda            Benefit = "apoio_renda"
)

// coupleSize is the number of adults in a couple household.
const coupleSize = 2

// IsCouple reports whether the household has exactly two adults.
func (h Household) IsCouple() bool { return len(h.Adults) == coupleSize }

// Receives reports whether the household declared a benefit.
func (h Household) Receives(b Benefit) bool {
	for _, x := range h.CurrentBenefits {
		if x == b {
			return true
		}
	}
	return false
}

// Energy describes the home's energy contracts.
type Energy struct {
	// ContractedPowerKVA is the electricity contracted power; nil if unknown.
	ContractedPowerKVA *decimal.Decimal
	HasNaturalGas      bool
	// Optional average monthly bills, used to estimate discounts.
	MonthlyElectricityBill *decimal.Decimal
	MonthlyGasBill         *decimal.Decimal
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
	// Disability60 is a permanent disability of 60 % or more.
	Disability60 bool
}

// Child is a dependent child in the household.
type Child struct {
	// Age in whole years.
	Age int
	// Disability60 is a permanent disability of 60 % or more.
	Disability60 bool
	// DisabilitySupport: the child has a disability and needs individualised
	// pedagogical or therapeutic support (bonificação por deficiência). This
	// is a different test from Disability60.
	DisabilitySupport bool
	// Creche: the child attends, or will attend, a creche (Creche Feliz).
	Creche bool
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
	Rent     *Rent
}

// RentArea is where the rented home is, for Porta 65 Jovem's location
// increase (DL 308/2007 art. 13.º n.º 1).
type RentArea string

const (
	RentAreaNotAsked RentArea = ""         // question not answered
	RentAreaHistoric RentArea = "historic" // historic/old urban area, ARU or critical recovery area
	RentAreaInterior RentArea = "interior" // area with interior-development incentives
	RentAreaNone     RentArea = "none"
	RentAreaUnknown  RentArea = "unknown" // the user doesn't know
)

// Rent describes a rental contract for the permanent home.
type Rent struct {
	Monthly decimal.Decimal
	// ContractDate is when the contract was signed; nil if unknown.
	ContractDate *time.Time
	// Typology is the number of bedrooms (T0 = 0 … T5 = 5); nil if unknown.
	Typology *int
	// Area is where the home is (Porta 65 Jovem location increase).
	Area RentArea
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

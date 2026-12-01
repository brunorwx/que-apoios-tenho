// Package api is the single entry point shared by the CLI, the WASM build and
// the optional HTTP API: input DTO -> domain -> rules -> response DTO.
package api

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"que-apoios-tenho/domain"
	"que-apoios-tenho/rules"
	"que-apoios-tenho/rules/params"
)

// Disclaimer is shown with every response.
const Disclaimer = "Estimativa, não vinculativa. Serve apenas de orientação: a decisão oficial cabe sempre à entidade responsável."

const (
	maxPlausibleAge = 120
	maxTypology     = 5
)

func knownBenefit(b string) bool {
	for _, k := range KnownBenefits {
		if string(k) == b {
			return true
		}
	}
	return false
}

// HouseholdInput is the wire format (JSON and YAML) of a household.
type HouseholdInput struct {
	Year         int           `json:"year" yaml:"year"`
	Municipality string        `json:"municipality,omitempty" yaml:"municipality,omitempty"`
	Adults       []PersonInput `json:"adults" yaml:"adults"`
	Children     []ChildInput  `json:"children,omitempty" yaml:"children,omitempty"`
	SingleParent bool          `json:"single_parent,omitempty" yaml:"single_parent,omitempty"`
	Housing      HousingInput  `json:"housing" yaml:"housing"`
	Energy       EnergyInput   `json:"energy,omitempty" yaml:"energy,omitempty"`
	// PriorYearIncome is the household's gross income last year (optional).
	PriorYearIncome *decimal.Decimal `json:"prior_year_income,omitempty" yaml:"prior_year_income,omitempty"`
	// CurrentBenefits lists benefits already received (see domain.Benefit).
	CurrentBenefits []string `json:"current_benefits,omitempty" yaml:"current_benefits,omitempty"`
}

// EnergyInput describes energy contracts.
type EnergyInput struct {
	ContractedPowerKVA     *decimal.Decimal `json:"contracted_power_kva,omitempty" yaml:"contracted_power_kva,omitempty"`
	HasNaturalGas          bool             `json:"has_natural_gas,omitempty" yaml:"has_natural_gas,omitempty"`
	MonthlyElectricityBill *decimal.Decimal `json:"monthly_electricity_bill,omitempty" yaml:"monthly_electricity_bill,omitempty"`
	MonthlyGasBill         *decimal.Decimal `json:"monthly_gas_bill,omitempty" yaml:"monthly_gas_bill,omitempty"`
}

// RentInput describes a rental contract.
type RentInput struct {
	Monthly decimal.Decimal `json:"monthly" yaml:"monthly"`
	// ContractDate is YYYY-MM-DD (optional).
	ContractDate string `json:"contract_date,omitempty" yaml:"contract_date,omitempty"`
	// Typology is 0..5 for T0..T5 (optional).
	Typology *int `json:"typology,omitempty" yaml:"typology,omitempty"`
}

// KnownBenefits lists the accepted current_benefits values.
var KnownBenefits = []domain.Benefit{
	domain.BenefitAbono, domain.BenefitAbono1, domain.BenefitRSI, domain.BenefitCSI, domain.BenefitPSI,
	domain.BenefitDesemprego, domain.BenefitPensaoSocialInvalidez, domain.BenefitPensaoSocialVelhice,
	domain.BenefitPorta65, domain.BenefitApoioRenda,
}

// PersonInput is one adult.
type PersonInput struct {
	ID                     string          `json:"id,omitempty" yaml:"id,omitempty"`
	AgeOn31Dec             int             `json:"age_on_31_dec" yaml:"age_on_31_dec"`
	IRSDependent           bool            `json:"irs_dependent,omitempty" yaml:"irs_dependent,omitempty"`
	IncomeCatA             decimal.Decimal `json:"income_cat_a" yaml:"income_cat_a"`
	IncomeCatB             decimal.Decimal `json:"income_cat_b" yaml:"income_cat_b"`
	IncomePension          decimal.Decimal `json:"income_pension" yaml:"income_pension"`
	PriorYearsWithABIncome *int            `json:"prior_years_with_ab_income,omitempty" yaml:"prior_years_with_ab_income,omitempty"`
}

// ChildInput is one child.
type ChildInput struct {
	Age int `json:"age" yaml:"age"`
}

// HousingInput describes the home.
type HousingInput struct {
	Tenure   string         `json:"tenure" yaml:"tenure"`
	Purchase *PurchaseInput `json:"purchase,omitempty" yaml:"purchase,omitempty"`
	Rent     *RentInput     `json:"rent,omitempty" yaml:"rent,omitempty"`
}

// PurchaseInput describes a planned purchase.
type PurchaseInput struct {
	Price                 decimal.Decimal `json:"price" yaml:"price"`
	FirstOwnPermanentHome bool            `json:"first_own_permanent_home" yaml:"first_own_permanent_home"`
	BuyerIDs              []string        `json:"buyer_ids,omitempty" yaml:"buyer_ids,omitempty"`
}

// Response is the evaluation output.
type Response struct {
	Year int `json:"year"`
	// TotalAnnual sums the annual supports that are eligible or likely.
	TotalAnnual domain.Range `json:"total_annual_eur"`
	// TotalOneOff sums one-off savings (e.g. IMT) that are eligible or likely.
	TotalOneOff       domain.Range    `json:"total_one_off_eur"`
	Results           []domain.Result `json:"results"`
	RulesLastVerified string          `json:"rules_last_verified"`
	Disclaimer        string          `json:"disclaimer"`
}

// Validate checks the input for impossible values.
func (in HouseholdInput) Validate() error {
	if len(in.Adults) == 0 {
		return fmt.Errorf("at least one adult is required")
	}
	seen := map[string]bool{}
	for i, a := range in.Adults {
		if a.AgeOn31Dec < 0 || a.AgeOn31Dec > maxPlausibleAge {
			return fmt.Errorf("adults[%d]: implausible age %d", i, a.AgeOn31Dec)
		}
		for _, v := range []decimal.Decimal{a.IncomeCatA, a.IncomeCatB, a.IncomePension} {
			if v.Sign() < 0 {
				return fmt.Errorf("adults[%d]: income cannot be negative", i)
			}
		}
		if a.PriorYearsWithABIncome != nil && *a.PriorYearsWithABIncome < 0 {
			return fmt.Errorf("adults[%d]: prior_years_with_ab_income cannot be negative", i)
		}
		if seen[a.ID] && a.ID != "" {
			return fmt.Errorf("adults[%d]: duplicate id %q", i, a.ID)
		}
		seen[a.ID] = true
	}
	switch domain.Tenure(in.Housing.Tenure) {
	case domain.TenureRenting, domain.TenureBuying, domain.TenureOwner, domain.TenureOther, "":
	default:
		return fmt.Errorf("housing.tenure: unknown value %q", in.Housing.Tenure)
	}
	for i, c := range in.Children {
		if c.Age < 0 || c.Age > maxPlausibleAge {
			return fmt.Errorf("children[%d]: implausible age %d", i, c.Age)
		}
	}
	if r := in.Housing.Rent; r != nil {
		if r.Monthly.Sign() < 0 {
			return fmt.Errorf("housing.rent.monthly cannot be negative")
		}
		if r.ContractDate != "" {
			if _, err := time.Parse(time.DateOnly, r.ContractDate); err != nil {
				return fmt.Errorf("housing.rent.contract_date: want YYYY-MM-DD")
			}
		}
		if r.Typology != nil && (*r.Typology < 0 || *r.Typology > maxTypology) {
			return fmt.Errorf("housing.rent.typology: want 0..%d", maxTypology)
		}
	}
	for _, b := range in.CurrentBenefits {
		if !knownBenefit(b) {
			return fmt.Errorf("current_benefits: unknown value %q", b)
		}
	}
	for _, v := range []*decimal.Decimal{in.PriorYearIncome, in.Energy.ContractedPowerKVA, in.Energy.MonthlyElectricityBill, in.Energy.MonthlyGasBill} {
		if v != nil && v.Sign() < 0 {
			return fmt.Errorf("amounts cannot be negative")
		}
	}
	if p := in.Housing.Purchase; p != nil {
		if p.Price.Sign() < 0 {
			return fmt.Errorf("housing.purchase.price cannot be negative")
		}
		for _, id := range p.BuyerIDs {
			if !seen[id] {
				return fmt.Errorf("housing.purchase.buyer_ids: unknown adult id %q", id)
			}
		}
	}
	return nil
}

// ToDomain maps the input to the domain model.
func (in HouseholdInput) ToDomain() domain.Household {
	h := domain.Household{
		Year:         in.Year,
		Municipality: in.Municipality,
		SingleParent: in.SingleParent,
		Housing:      domain.Housing{Tenure: domain.Tenure(in.Housing.Tenure)},
		Energy: domain.Energy{
			ContractedPowerKVA:     in.Energy.ContractedPowerKVA,
			HasNaturalGas:          in.Energy.HasNaturalGas,
			MonthlyElectricityBill: in.Energy.MonthlyElectricityBill,
			MonthlyGasBill:         in.Energy.MonthlyGasBill,
		},
		PriorYearIncome: in.PriorYearIncome,
	}
	for _, b := range in.CurrentBenefits {
		h.CurrentBenefits = append(h.CurrentBenefits, domain.Benefit(b))
	}
	if r := in.Housing.Rent; r != nil {
		rent := &domain.Rent{Monthly: r.Monthly, Typology: r.Typology}
		if d, err := time.Parse(time.DateOnly, r.ContractDate); err == nil {
			rent.ContractDate = &d
		}
		h.Housing.Rent = rent
	}
	for i, a := range in.Adults {
		id := a.ID
		if id == "" {
			id = fmt.Sprintf("adult%d", i+1)
		}
		h.Adults = append(h.Adults, domain.Person{
			ID:                     id,
			AgeOn31Dec:             a.AgeOn31Dec,
			IsIRSDependent:         a.IRSDependent,
			IncomeCatA:             a.IncomeCatA,
			IncomeCatB:             a.IncomeCatB,
			IncomePension:          a.IncomePension,
			PriorYearsWithABIncome: a.PriorYearsWithABIncome,
		})
	}
	for _, c := range in.Children {
		h.Children = append(h.Children, domain.Child{Age: c.Age})
	}
	if p := in.Housing.Purchase; p != nil {
		h.Housing.Purchase = &domain.Purchase{
			Price:                 p.Price,
			FirstOwnPermanentHome: p.FirstOwnPermanentHome,
			BuyerIDs:              p.BuyerIDs,
		}
	}
	return h
}

// Evaluate validates the input, runs all rules and builds the response. When
// in.Year is zero the latest year with parameters is used.
func Evaluate(in HouseholdInput, set *params.Set) (Response, error) {
	if err := in.Validate(); err != nil {
		return Response{}, err
	}
	if in.Year == 0 {
		years := set.Years()
		in.Year = years[len(years)-1]
	}
	results, err := rules.Evaluate(in.ToDomain(), set)
	if err != nil {
		return Response{}, err
	}
	p, _ := set.ForYear(in.Year)
	resp := Response{
		Year:              in.Year,
		TotalAnnual:       domain.Range{Min: decimal.Zero, Max: decimal.Zero},
		TotalOneOff:       domain.Range{Min: decimal.Zero, Max: decimal.Zero},
		Results:           results,
		RulesLastVerified: p.LastVerified(),
		Disclaimer:        Disclaimer,
	}
	for _, r := range results {
		if r.Status != domain.StatusEligible && r.Status != domain.StatusLikely {
			continue
		}
		if r.Period == domain.PeriodOneOff {
			resp.TotalOneOff = resp.TotalOneOff.Add(r.AnnualEUR)
		} else {
			resp.TotalAnnual = resp.TotalAnnual.Add(r.AnnualEUR)
		}
	}
	return resp, nil
}

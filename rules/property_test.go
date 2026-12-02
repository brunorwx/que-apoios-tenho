package rules_test

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

const propertyRuns = 2000

func randomHousehold(r *rand.Rand, year int) domain.Household {
	n := 1 + r.IntN(3)
	h := domain.Household{Year: year}
	for i := range n {
		var prior *int
		if r.IntN(4) > 0 {
			v := r.IntN(14)
			prior = &v
		}
		h.Adults = append(h.Adults, domain.Person{
			ID:                     string(rune('a' + i)),
			AgeOn31Dec:             18 + r.IntN(50),
			IsIRSDependent:         r.IntN(8) == 0,
			IncomeCatA:             decimal.NewFromInt(int64(r.IntN(4) * r.IntN(40000))),
			IncomeCatB:             decimal.NewFromInt(int64(r.IntN(2) * r.IntN(60000))),
			IncomePension:          decimal.NewFromInt(int64(r.IntN(2) * r.IntN(20000))),
			PriorYearsWithABIncome: prior,
		})
	}
	for range r.IntN(4) {
		h.Children = append(h.Children, domain.Child{Age: r.IntN(25), DisabilitySupport: r.IntN(5) == 0, Creche: r.IntN(3) == 0})
	}
	if r.IntN(4) == 0 {
		h.ExpectedBabies = 1 + r.IntN(3)
	}
	h.SingleParent = len(h.Adults) == 1 && len(h.Children) > 0 && r.IntN(2) == 0
	if r.IntN(2) == 0 {
		v := decimal.NewFromInt(int64(r.IntN(80000)))
		h.PriorYearIncome = &v
	}
	benefits := []domain.Benefit{domain.BenefitRSI, domain.BenefitCSI, domain.BenefitAbono, domain.BenefitAbono1, domain.BenefitDesemprego, domain.BenefitPorta65}
	for _, b := range benefits {
		if r.IntN(8) == 0 {
			h.CurrentBenefits = append(h.CurrentBenefits, b)
		}
	}
	kva := decimal.RequireFromString([]string{"3.45", "4.6", "6.9", "10.35"}[r.IntN(4)])
	h.Energy = domain.Energy{ContractedPowerKVA: &kva, HasNaturalGas: r.IntN(3) == 0}
	h.Municipality = []string{"Lisboa", "Porto", "Vouzela", "Évora", "Funchal", "Ponta Delgada", "Nowhere"}[r.IntN(7)]
	tenures := []domain.Tenure{domain.TenureBuying, domain.TenureRenting, domain.TenureOwner, domain.TenureOther}
	h.Housing.Tenure = tenures[r.IntN(len(tenures))]
	switch h.Housing.Tenure {
	case domain.TenureBuying:
		h.Housing.Purchase = &domain.Purchase{
			Price:                 decimal.NewFromInt(int64(r.IntN(900000))),
			FirstOwnPermanentHome: r.IntN(5) > 0,
		}
	case domain.TenureRenting:
		typ := r.IntN(6)
		date := time.Date(2010+r.IntN(16), time.Month(1+r.IntN(12)), 1, 0, 0, 0, 0, time.UTC)
		areas := []domain.RentArea{domain.RentAreaNotAsked, domain.RentAreaHistoric, domain.RentAreaInterior, domain.RentAreaNone, domain.RentAreaUnknown}
		h.Housing.Rent = &domain.Rent{Monthly: decimal.NewFromInt(int64(r.IntN(2000))), Typology: &typ, ContractDate: &date, Area: areas[r.IntN(len(areas))]}
	}
	return h
}

// Every rule, every year, random households: never panics (all param keys
// exist), estimates are non-negative and min ≤ max, statuses agree with value.
func TestPropertyRanges(t *testing.T) {
	set := params.MustDefault()
	r := rand.New(rand.NewPCG(1, 2))
	for _, year := range set.Years() {
		for range propertyRuns {
			h := randomHousehold(r, year)
			results, err := rules.Evaluate(h, set)
			if err != nil {
				t.Fatal(err)
			}
			for _, res := range results {
				e := res.AnnualEUR
				if e.Min.Sign() < 0 || e.Min.GreaterThan(e.Max) {
					t.Fatalf("%s: bad range %+v for %+v", res.RuleID, e, h)
				}
				if res.Status == domain.StatusNotEligible && !e.IsZero() {
					t.Fatalf("%s: not eligible but estimate %+v", res.RuleID, e)
				}
				if len(res.Reasons) == 0 || len(res.SourceRefs) == 0 {
					t.Fatalf("%s: result without reasons or sources", res.RuleID)
				}
			}
		}
	}
}

// IRS Jovem: the saving never exceeds the IRS due without the exemption.
// (Monotonicity in income does NOT hold under the current art. 70.º mínimo de
// existência approximation — see docs/modelling.md.)
func TestPropertyIRSJovemBounded(t *testing.T) {
	set := params.MustDefault()
	p, _ := set.ForYear(2026)
	rule, _ := rules.ByID("irs_jovem")
	table := p.Brackets("irs.general_rates")
	ded := p.Dec("ias").Mul(p.Dec("irs.cat_a_deduction_ias_factor"))
	zero := 0
	step := decimal.NewFromInt(250)
	for income := decimal.Zero; income.LessThan(decimal.NewFromInt(120000)); income = income.Add(step) {
		h := domain.Household{Year: 2026, Adults: []domain.Person{{ID: "a", AgeOn31Dec: 25, IncomeCatA: income, PriorYearsWithABIncome: &zero}}}
		got := rule.Evaluate(h, p).AnnualEUR.Max
		taxable := domain.MaxDec(income.Sub(ded), decimal.Zero)
		if bound := table.Tax(taxable).Ceil(); got.GreaterThan(bound) {
			t.Fatalf("income %s: saving %s > IRS due %s", income, got, bound)
		}
	}
}

// IMT jovem: the saving never exceeds what a non-young buyer would pay, on the
// mainland or in the autonomous regions.
func TestPropertyIMTSavingBounded(t *testing.T) {
	set := params.MustDefault()
	p, _ := set.ForYear(2026)
	rule, _ := rules.ByID("imt_jovem")
	isRate := p.Dec("is.rate_property_acquisition")
	r := rand.New(rand.NewPCG(3, 4))
	for range propertyRuns {
		price := decimal.NewFromInt(int64(r.IntN(1000000)))
		h := domain.Household{Year: 2026, Adults: []domain.Person{{ID: "a", AgeOn31Dec: 30}},
			Housing: domain.Housing{Tenure: domain.TenureBuying, Purchase: &domain.Purchase{Price: price, FirstOwnPermanentHome: true}}}
		hpp := p.Brackets("imt.hpp")
		if r.IntN(2) == 0 {
			h.Municipality = "Funchal"
			hpp = p.Brackets("imt.hpp_ra")
		}
		got := rule.Evaluate(h, p).AnnualEUR.Max
		bound := domain.RoundCents(hpp.Tax(price)).Add(domain.RoundCents(isRate.Mul(price)))
		if got.GreaterThan(bound) {
			t.Fatalf("price %s: saving %s > tax due %s", price, got, bound)
		}
	}
}

func TestEvaluateUnknownYear(t *testing.T) {
	if _, err := rules.Evaluate(domain.Household{Year: 1990}, params.MustDefault()); err == nil {
		t.Error("expected error")
	}
	if _, ok := rules.ByID("nope"); ok {
		t.Error("ByID(nope)")
	}
}

func TestNoAdultsNeedsMoreInfo(t *testing.T) {
	p, _ := params.MustDefault().ForYear(2026)
	for _, id := range []string{"irs_jovem", "imt_jovem", "garantia_publica_habitacao", "tarifa_social_energia"} {
		r, _ := rules.ByID(id)
		h := domain.Household{Year: 2026, Housing: domain.Housing{Tenure: domain.TenureBuying, Purchase: &domain.Purchase{Price: decimal.NewFromInt(1), FirstOwnPermanentHome: true, BuyerIDs: []string{"ghost"}}}}
		if got := r.Evaluate(h, p).Status; got != domain.StatusNeedMoreInfo {
			t.Errorf("%s: status %s, want need_more_info", r.ID(), got)
		}
	}
}

// Means-tested supports: more income never increases the estimate.
// Porta 65 Jovem is excluded on purpose: its rent ≤ 60 % of income rule is an
// income floor, so very low incomes do not qualify.
func TestPropertyMeansTestedMonotonic(t *testing.T) {
	set := params.MustDefault()
	p, _ := set.ForYear(2026)
	r := rand.New(rand.NewPCG(5, 6))
	step := decimal.NewFromInt(500)
	limit := decimal.NewFromInt(80000)
	for _, id := range []string{"apoio_renda", "abono_familia", "abono_prenatal", "tarifa_social_energia"} {
		rule, _ := rules.ByID(id)
		for range propertyRuns / 10 {
			base := randomHousehold(r, 2026)
			if id == "apoio_renda" {
				typ := 1
				date := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
				base.Housing = domain.Housing{Tenure: domain.TenureRenting, Rent: &domain.Rent{Monthly: decimal.NewFromInt(int64(300 + r.IntN(1200))), Typology: &typ, ContractDate: &date}}
			}
			base.CurrentBenefits = nil
			prevMax := decimal.NewFromInt(1 << 30)
			for income := decimal.Zero; income.LessThan(limit); income = income.Add(step) {
				h := base
				h.Adults = append([]domain.Person(nil), base.Adults...)
				for i := range h.Adults {
					h.Adults[i].IncomeCatA, h.Adults[i].IncomeCatB, h.Adults[i].IncomePension = decimal.Zero, decimal.Zero, decimal.Zero
				}
				h.Adults[0].IncomeCatA = income
				inc := income
				h.PriorYearIncome = &inc
				got := rule.Evaluate(h, p).AnnualEUR.Max
				if got.GreaterThan(prevMax) {
					t.Fatalf("%s: estimate rose from %s to %s at income %s (%+v)", id, prevMax, got, income, h)
				}
				prevMax = got
			}
		}
	}
}

// IRS Jovem: with the exact art. 70.º abatement, the saving never decreases
// as category A income grows (first year, 100 %).
func TestPropertyIRSJovemMonotonic(t *testing.T) {
	p, _ := params.MustDefault().ForYear(2026)
	rule, _ := rules.ByID("irs_jovem")
	zero := 0
	prev := decimal.Zero
	for income := decimal.Zero; income.LessThan(decimal.NewFromInt(120000)); income = income.Add(decimal.NewFromInt(100)) {
		h := domain.Household{Year: 2026, Adults: []domain.Person{{ID: "a", AgeOn31Dec: 25, IncomeCatA: income, PriorYearsWithABIncome: &zero}}}
		got := rule.Evaluate(h, p).AnnualEUR.Max
		if got.LessThan(prev) {
			t.Fatalf("saving fell from %s to %s at income %s", prev, got, income)
		}
		prev = got
	}
}

// English explanations contain no Portuguese: every user-facing string in EN
// mode must come from the catalog.
func TestPropertyEnglishHasNoPortuguese(t *testing.T) {
	set := params.MustDefault()
	r := rand.New(rand.NewPCG(7, 8))
	markers := []string{" não ", " que ", " é ", " rendimento", " renda ", " anos"}
	for range propertyRuns / 4 {
		h := randomHousehold(r, 2026)
		h.Lang = domain.LangEN
		results, err := rules.Evaluate(h, set)
		if err != nil {
			t.Fatal(err)
		}
		for _, res := range results {
			// Names keep the official Portuguese programme name in brackets.
			texts := []string{res.Deadline, res.HowToApply.Label}
			for _, rs := range res.Reasons {
				texts = append(texts, rs.Text)
			}
			if res.NearMiss != nil {
				texts = append(texts, res.NearMiss.Text)
			}
			for _, s := range texts {
				for _, m := range markers {
					if strings.Contains(" "+s+" ", m) {
						t.Fatalf("%s: Portuguese in English text %q", res.RuleID, s)
					}
				}
			}
		}
	}
}

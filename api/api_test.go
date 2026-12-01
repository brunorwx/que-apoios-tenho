package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func TestEvaluateTotalsAndDefaults(t *testing.T) {
	zero := 0
	in := HouseholdInput{
		Adults: []PersonInput{{ID: "a", AgeOn31Dec: 25, IncomeCatA: decimal.NewFromInt(20000), PriorYearsWithABIncome: &zero}},
		Housing: HousingInput{Tenure: "buying", Purchase: &PurchaseInput{
			Price: decimal.NewFromInt(300000), FirstOwnPermanentHome: true,
		}},
	}
	resp, err := Evaluate(in, params.MustDefault())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Year != 2026 {
		t.Errorf("default year = %d", resp.Year)
	}
	if !resp.TotalAnnual.Max.Equal(decimal.NewFromInt(1998)) {
		t.Errorf("annual total %+v", resp.TotalAnnual)
	}
	if !resp.TotalOneOff.Max.Equal(decimal.RequireFromString("12941.96")) {
		t.Errorf("one-off total %+v", resp.TotalOneOff)
	}
	if resp.Disclaimer == "" || resp.RulesLastVerified == "" {
		t.Error("disclaimer / last verified missing")
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"rule_id":"irs_jovem"`) {
		t.Error("json shape")
	}
}

func TestEvaluateErrors(t *testing.T) {
	if _, err := Evaluate(HouseholdInput{Year: 1990, Adults: []PersonInput{{AgeOn31Dec: 30}}}, params.MustDefault()); err == nil {
		t.Error("unknown year should fail")
	}
}

func TestValidate(t *testing.T) {
	neg := -1
	bad := map[string]HouseholdInput{
		"no adults":   {},
		"age":         {Adults: []PersonInput{{AgeOn31Dec: 200}}},
		"neg income":  {Adults: []PersonInput{{IncomeCatA: decimal.NewFromInt(-1)}}},
		"neg years":   {Adults: []PersonInput{{PriorYearsWithABIncome: &neg}}},
		"dup id":      {Adults: []PersonInput{{ID: "x"}, {ID: "x"}}},
		"tenure":      {Adults: []PersonInput{{}}, Housing: HousingInput{Tenure: "castle"}},
		"neg price":   {Adults: []PersonInput{{}}, Housing: HousingInput{Purchase: &PurchaseInput{Price: decimal.NewFromInt(-1)}}},
		"ghost buyer": {Adults: []PersonInput{{ID: "a"}}, Housing: HousingInput{Purchase: &PurchaseInput{BuyerIDs: []string{"b"}}}},
		"neg babies":  {Adults: []PersonInput{{}}, ExpectedBabies: -1},
		"rent area":   {Adults: []PersonInput{{}}, Housing: HousingInput{Rent: &RentInput{Area: "beach"}}},
		"many babies": {Adults: []PersonInput{{}}, ExpectedBabies: 10},
	}
	for name, in := range bad {
		if err := in.Validate(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestToDomain(t *testing.T) {
	in := HouseholdInput{Year: 2026, Adults: []PersonInput{{}, {ID: "x"}}, Children: []ChildInput{{Age: 3}}}
	h := in.ToDomain()
	if h.Adults[0].ID != "adult1" || h.Adults[1].ID != "x" || h.Children[0].Age != 3 {
		t.Errorf("%+v", h)
	}
	if h.Housing.Purchase != nil || h.Housing.Tenure != domain.Tenure("") {
		t.Error("housing")
	}
}

func TestEvaluateJSON(t *testing.T) {
	set := params.MustDefault()
	out := EvaluateJSON([]byte(`{"adults":[{"age_on_31_dec":30,"income_cat_a":"20000"}],"housing":{"tenure":"renting","rent":{"monthly":"600","contract_date":"2020-01-01","typology":1}}}`), set)
	if !strings.Contains(out, `"rule_id":"apoio_renda"`) {
		t.Fatalf("unexpected: %s", out)
	}
	for _, bad := range []string{`{`, `{"nope":1}`, `{"adults":[]}`} {
		if out := EvaluateJSON([]byte(bad), set); !strings.Contains(out, `"error"`) {
			t.Errorf("%s: expected error, got %s", bad, out)
		}
	}
	m := Meta(set)
	if len(m.Municipalities) == 0 || len(m.Benefits) == 0 || m.RulesLastVerified == "" {
		t.Errorf("meta incomplete: %+v", m)
	}
}

func TestTotalsDeductPorta65FromApoioRenda(t *testing.T) {
	typ := 1
	in := HouseholdInput{
		Municipality: "Lisboa",
		Adults:       []PersonInput{{AgeOn31Dec: 28, IncomeCatA: decimal.NewFromInt(24000)}},
		Housing: HousingInput{Tenure: "renting", Rent: &RentInput{
			Monthly: decimal.NewFromInt(900), ContractDate: "2021-06-01", Typology: &typ,
		}},
	}
	resp, err := Evaluate(in, params.MustDefault())
	if err != nil {
		t.Fatal(err)
	}
	// apoio_renda 2 400 (capped), porta65 3 240–5 400: the apoio is fully
	// absorbed, so the annual total is Porta 65 (+ IRS Jovem range).
	var ar, p65, irs domain.Range
	for _, r := range resp.Results {
		switch r.RuleID {
		case "apoio_renda":
			ar = r.AnnualEUR
		case "porta65_jovem":
			p65 = r.AnnualEUR
		case "irs_jovem":
			irs = r.AnnualEUR
		}
	}
	if ar.Max.IsZero() || p65.Max.IsZero() {
		t.Fatalf("expected both supports: %+v %+v", ar, p65)
	}
	want := p65.Add(irs)
	if !resp.TotalAnnual.Min.Equal(want.Min) || !resp.TotalAnnual.Max.Equal(want.Max) {
		t.Errorf("total %+v, want %+v", resp.TotalAnnual, want)
	}
}

func TestTotalsPorta65JovemAndMaisNotCumulative(t *testing.T) {
	typ := 2
	in := HouseholdInput{
		Municipality: "Lisboa",
		SingleParent: true,
		Adults:       []PersonInput{{AgeOn31Dec: 30, IncomeCatA: decimal.NewFromInt(18000)}},
		Children:     []ChildInput{{Age: 9}},
		Housing: HousingInput{Tenure: "renting", Rent: &RentInput{
			Monthly: decimal.NewFromInt(900), ContractDate: "2024-01-01", Typology: &typ,
		}},
	}
	resp, err := Evaluate(in, params.MustDefault())
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]domain.Range{}
	for _, r := range resp.Results {
		byID[r.RuleID] = r.AnnualEUR
	}
	j, m := byID["porta65_jovem"], byID["porta65_mais"]
	if j.Max.IsZero() || m.Max.IsZero() {
		t.Fatalf("expected both Porta 65 results: %+v %+v", j, m)
	}
	// Sum of every positive annual result, minus the smaller Porta 65.
	want := domain.Range{Min: decimal.Zero, Max: decimal.Zero}
	for _, r := range resp.Results {
		if (r.Status == domain.StatusEligible || r.Status == domain.StatusLikely) && r.Period == domain.PeriodAnnual {
			want = want.Add(r.AnnualEUR)
		}
	}
	smaller := m
	if m.Max.GreaterThan(j.Max) {
		smaller = j
	}
	want = domain.Range{Min: want.Min.Sub(smaller.Min), Max: want.Max.Sub(smaller.Max)}
	if !resp.TotalAnnual.Max.Equal(want.Max) {
		t.Errorf("total max %s, want %s (j %+v, m %+v)", resp.TotalAnnual.Max, want.Max, j, m)
	}
	if len(resp.TotalNotes) == 0 {
		t.Error("expected a note about non-cumulative supports")
	}
}

// The abono pré-natal is paid during one pregnancy, so it counts with the
// one-off totals, not the yearly ones.
func TestPrenatalCountsAsOneOff(t *testing.T) {
	prior := decimal.NewFromInt(10000)
	in := HouseholdInput{
		Year:            2026,
		Adults:          []PersonInput{{ID: "a", AgeOn31Dec: 40}, {ID: "b", AgeOn31Dec: 41}},
		ExpectedBabies:  1,
		PriorYearIncome: &prior,
		Housing:         HousingInput{Tenure: "other"},
	}
	resp, err := Evaluate(in, params.MustDefault())
	if err != nil {
		t.Fatal(err)
	}
	var prenatal domain.Result
	for _, r := range resp.Results {
		if r.RuleID == "abono_prenatal" {
			prenatal = r
		}
	}
	if prenatal.Period != domain.PeriodPregnancy || prenatal.Status != domain.StatusEligible {
		t.Fatalf("pré-natal: %+v", prenatal)
	}
	if !resp.TotalOneOff.Min.Equal(prenatal.AnnualEUR.Min) || !resp.TotalOneOff.Max.Equal(prenatal.AnnualEUR.Max) {
		t.Errorf("one-off total %+v, want the pré-natal %+v", resp.TotalOneOff, prenatal.AnnualEUR)
	}
	if resp.TotalAnnual.Max.GreaterThanOrEqual(prenatal.AnnualEUR.Min) && resp.TotalAnnual.Max.Sign() != 0 {
		t.Errorf("annual total %+v should not include the pré-natal", resp.TotalAnnual)
	}
}

package benefits_test

import (
	"testing"

	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/benefits"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

// Birth-date cut-off (Portaria 198/2022 art. 2.º: born on or after
// 1/9/2021), checked with an evaluation year in which it still bites.
//   - Year 2024, age 3: born in 2020 or 2021 → maybe after the cut-off: 0 to 6 618.
//   - Year 2023, age 3: born in 2019 or 2020 → before the cut-off: not counted.
func TestCrecheFelizBornFrom(t *testing.T) {
	p, _ := params.MustDefault().ForYear(2026)
	child := []domain.Child{{Age: 3, Creche: true}}
	adults := []domain.Person{{ID: "a", AgeOn31Dec: 35}}

	res := benefits.CrecheFeliz{}.Evaluate(domain.Household{Year: 2024, Adults: adults, Children: child}, p)
	if res.Status != domain.StatusLikely || !res.AnnualEUR.Min.IsZero() || res.AnnualEUR.Max.String() != "6618" {
		t.Errorf("2024: %s %+v", res.Status, res.AnnualEUR)
	}
	found := false
	for _, r := range res.Reasons {
		found = found || r.Code == "born_before_cutoff"
	}
	if !found {
		t.Errorf("2024: missing born_before_cutoff in %+v", res.Reasons)
	}

	res = benefits.CrecheFeliz{}.Evaluate(domain.Household{Year: 2023, Adults: adults, Children: child}, p)
	if res.Status != domain.StatusNotEligible {
		t.Errorf("2023: %s %+v", res.Status, res.AnnualEUR)
	}
}

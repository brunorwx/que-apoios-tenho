package benefits_test

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/benefits"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

// Renewal amounts, by hand (DL 308/2007 art. 16.º-E n.º 3 and 4):
//   - RM 1 500, rent 900: 40 % → 900 − 600 = 300 → 200 (cap); 45 % → 225 → 200.
//   - RM 1 666,67, rent 700: 40 % → 33,33 → 50 (floor); 45 % → 700 − 750 < 0 → none.
func TestPorta65MaisRenewal(t *testing.T) {
	p, _ := params.MustDefault().ForYear(2026)
	typ := 2
	cases := []struct {
		name   string
		h      domain.Household
		phrase string
	}{
		{
			name: "capped both years",
			h: domain.Household{Year: 2026, Municipality: "Lisboa", SingleParent: true,
				Adults:   []domain.Person{{ID: "a", AgeOn31Dec: 40, IncomeCatA: decimal.NewFromInt(18000)}},
				Children: []domain.Child{{Age: 9}},
				Housing:  domain.Housing{Tenure: domain.TenureRenting, Rent: &domain.Rent{Monthly: decimal.NewFromInt(900), Typology: &typ}}},
			phrase: "200 € por mês do 13.º ao 36.º mês (taxa de esforço 40 %) e 200 € por mês do 37.º ao 60.º (45 %)",
		},
		{
			name: "floor, then nothing",
			h: domain.Household{Year: 2026, Municipality: "Porto", IncomeDrop20: true,
				Adults:  []domain.Person{{ID: "a", AgeOn31Dec: 45, IncomeCatA: decimal.NewFromInt(12000)}, {ID: "b", AgeOn31Dec: 44, IncomeCatA: decimal.NewFromInt(8000)}},
				Housing: domain.Housing{Tenure: domain.TenureRenting, Rent: &domain.Rent{Monthly: decimal.NewFromInt(700), Typology: &typ}}},
			phrase: "50 € por mês do 13.º ao 36.º mês (taxa de esforço 40 %) e sem apoio do 37.º ao 60.º (45 %)",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := benefits.Porta65Mais{}.Evaluate(c.h, p)
			var text string
			for _, r := range res.Reasons {
				if r.Code == "renewal" {
					text = strings.NewReplacer(" ", " ", " ", " ").Replace(r.Text)
				}
			}
			if !strings.Contains(text, c.phrase) {
				t.Errorf("renewal reason %q does not contain %q", text, c.phrase)
			}
		})
	}
}

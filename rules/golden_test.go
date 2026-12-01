package rules_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/shopspring/decimal"
	"gopkg.in/yaml.v3"

	"github.com/brunorwx/que-apoios-tenho/api"
	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

type goldenFile struct {
	Rule  string       `yaml:"rule"`
	Year  int          `yaml:"year"`
	Cases []goldenCase `yaml:"cases"`
}

type goldenCase struct {
	Name      string             `yaml:"name"`
	Household api.HouseholdInput `yaml:"household"`
	Expect    struct {
		Status   domain.Status `yaml:"status"`
		Min      string        `yaml:"min"`
		Max      string        `yaml:"max"`
		Reasons  []string      `yaml:"reasons"`
		NearMiss string        `yaml:"near_miss"`
	} `yaml:"expect"`
}

func TestGolden(t *testing.T) {
	set := params.MustDefault()
	files, err := filepath.Glob("testdata/golden/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no golden files: %v", err)
	}
	covered := map[string]bool{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var g goldenFile
		dec := yaml.NewDecoder(bytesReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&g); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		rule, ok := rules.ByID(g.Rule)
		if !ok {
			t.Fatalf("%s: unknown rule %q", f, g.Rule)
		}
		p, ok := set.ForYear(g.Year)
		if !ok {
			t.Fatalf("%s: no params for %d", f, g.Year)
		}
		covered[g.Rule] = true
		const minCases = 10
		if len(g.Cases) < minCases {
			t.Errorf("%s: %d cases, want ≥ %d", f, len(g.Cases), minCases)
		}
		for _, c := range g.Cases {
			t.Run(g.Rule+"/"+c.Name, func(t *testing.T) {
				c.Household.Year = g.Year
				if err := c.Household.Validate(); err != nil {
					t.Fatalf("invalid household: %v", err)
				}
				res := rule.Evaluate(c.Household.ToDomain(), p)
				if res.Status != c.Expect.Status {
					t.Errorf("status = %s, want %s; reasons: %+v", res.Status, c.Expect.Status, res.Reasons)
				}
				assertDec(t, "min", res.AnnualEUR.Min, c.Expect.Min)
				assertDec(t, "max", res.AnnualEUR.Max, c.Expect.Max)
				codes := make([]string, 0, len(res.Reasons))
				for _, r := range res.Reasons {
					codes = append(codes, r.Code)
				}
				for _, want := range c.Expect.Reasons {
					if !slices.Contains(codes, want) {
						t.Errorf("missing reason %q in %v", want, codes)
					}
				}
				got := ""
				if res.NearMiss != nil {
					got = res.NearMiss.Code
				}
				if got != c.Expect.NearMiss {
					t.Errorf("near_miss = %q, want %q", got, c.Expect.NearMiss)
				}
			})
		}
	}
	for _, r := range rules.All() {
		if !covered[r.ID()] {
			t.Errorf("rule %s has no golden file", r.ID())
		}
	}
}

func assertDec(t *testing.T, field string, got decimal.Decimal, want string) {
	t.Helper()
	w, err := decimal.NewFromString(want)
	if err != nil {
		t.Fatalf("bad expected %s %q", field, want)
	}
	if !got.Equal(w) {
		t.Errorf("%s = %s, want %s", field, got, w)
	}
}

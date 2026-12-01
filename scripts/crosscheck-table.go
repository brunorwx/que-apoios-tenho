//go:build ignore

// Prints the cross-check table (our engine's results for each household in
// testdata/crosscheck/households.yaml) as Markdown, with an empty "official"
// column to fill in by hand.
//
//	go run scripts/crosscheck-table.go > testdata/crosscheck/table.md
package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/brunorwx/que-apoios-tenho/api"
	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

type entry struct {
	ID        string             `yaml:"id"`
	Simulator string             `yaml:"simulator"`
	What      string             `yaml:"what"`
	Household api.HouseholdInput `yaml:"household"`
}

var ruleFor = map[string]string{"SS": "abono_familia", "AT-IRS": "irs_jovem", "AT-IMT": "imt_jovem"}

func main() {
	raw, err := os.ReadFile("testdata/crosscheck/households.yaml")
	if err != nil {
		panic(err)
	}
	var entries []entry
	if err := yaml.Unmarshal(raw, &entries); err != nil {
		panic(err)
	}
	set := params.MustDefault()
	fmt.Println("| id | simulator | case | ours (status, €) | official | match |")
	fmt.Println("|---|---|---|---|---|---|")
	for _, e := range entries {
		resp, err := api.Evaluate(e.Household, set)
		if err != nil {
			panic(fmt.Errorf("%s: %w", e.ID, err))
		}
		var r domain.Result
		for _, x := range resp.Results {
			if x.RuleID == ruleFor[e.Simulator] {
				r = x
			}
		}
		amount := r.AnnualEUR.Min.String()
		if !r.AnnualEUR.Min.Equal(r.AnnualEUR.Max) {
			amount += "–" + r.AnnualEUR.Max.String()
		}
		per := "/year"
		if r.Period == domain.PeriodOneOff {
			per = " one-off"
		}
		fmt.Printf("| %s | %s | %s | %s, %s%s |  |  |\n", e.ID, e.Simulator, strings.ReplaceAll(e.What, "|", "/"), r.Status, amount, per)
	}
}

// Package rules wires the benefit formulas to the parameter files.
package rules

import (
	"fmt"

	"github.com/brunorwx/que-apoios-tenho/domain"
	"github.com/brunorwx/que-apoios-tenho/rules/benefits"
	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

// All returns every implemented rule, in display order.
func All() []domain.Rule {
	return []domain.Rule{
		benefits.ApoioRenda{},
		benefits.TarifaSocial{},
		benefits.Abono{}, benefits.AbonoPreNatal{}, benefits.BonificacaoDeficiencia{}, benefits.CrecheFeliz{},
		benefits.Porta65Jovem{},
		benefits.Porta65Mais{},
		benefits.IRSJovem{},
		benefits.IMTJovem{},
		benefits.GarantiaPublica{},
	}
}

// ByID returns a rule by its ID.
func ByID(id string) (domain.Rule, bool) {
	for _, r := range All() {
		if r.ID() == id {
			return r, true
		}
	}
	return nil, false
}

// Evaluate runs every rule for the household's year.
func Evaluate(h domain.Household, set *params.Set) ([]domain.Result, error) {
	p, ok := set.ForYear(h.Year)
	if !ok {
		return nil, fmt.Errorf("no parameters for year %d (available: %v)", h.Year, set.Years())
	}
	out := make([]domain.Result, 0, len(All()))
	for _, r := range All() {
		out = append(out, r.Evaluate(h, p))
	}
	return out, nil
}

package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// IRS Jovem — Código do IRS, art. 12.º-B.
//
// Partial exemption of category A and B income for taxpayers aged ≤35 on
// 31 Dec of the income year who are not dependents, during their first 10
// years of income. Income reference year = evaluation year.
//
// Estimate: tax saved = IRS(taxable) − IRS(taxable − exempt), computed with the
// art. 68.º table, as a range between two scenarios (with and without the art.
// 70.º mínimo de existência), the low end reduced by model.estimate_margin to
// cover deductions à coleta and joint filing that we do not collect.
type IRSJovem struct{}

const (
	keyIRSRates          = "irs.general_rates"
	keyIRSCatADedFactor  = "irs.cat_a_deduction_ias_factor"
	keyIRSCatBCoef       = "irs.cat_b_coefficient_art151"
	keyIRSMinimoFloor    = "irs.minimo_existencia_floor"
	keyIRSMinimoFactor   = "irs.minimo_existencia_ias_factor"
	keyIRSJovemMaxAge    = "irs_jovem.max_age"
	keyIRSJovemMaxYears  = "irs_jovem.max_years"
	keyIRSJovemCapFactor = "irs_jovem.cap_ias_factor"
	keyIRSJovemSteps     = "irs_jovem.exemption_by_year"
)

func (IRSJovem) ID() string            { return "irs_jovem" }
func (IRSJovem) Agency() domain.Agency { return domain.AgencyAT }
func (IRSJovem) Mode() domain.Mode     { return domain.ModeApply }

type personOutcome struct {
	status   domain.Status
	estimate domain.Range
	reasons  []domain.Reason
	nearMiss *domain.NearMiss
}

func (r IRSJovem) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      "IRS Jovem",
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  "Na declaração de IRS do ano seguinte (pode pedir já à entidade patronal para reter menos IRS).",
		HowToApply: domain.Link{
			Label: "Assinalar o IRS Jovem na declaração de IRS (Portal das Finanças)",
			URL:   "https://www.portaldasfinancas.gov.pt/",
		},
		SourceRefs: []domain.Source{
			p.Source(keyIRSJovemSteps),
			p.Source(keyIRSRates),
			p.Source(keyIAS),
		},
	}
	if len(h.Adults) == 0 {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "no_adults", Text: "Indique os adultos do agregado."}}
		return res
	}
	for i, person := range h.Adults {
		o := r.evaluatePerson(person, p)
		label := personLabel(i)
		for _, reason := range o.reasons {
			reason.Text = label + ": " + reason.Text
			res.Reasons = append(res.Reasons, reason)
		}
		if o.status == domain.StatusEligible || o.status == domain.StatusLikely {
			res.AnnualEUR = res.AnnualEUR.Add(o.estimate)
		}
		if better(o.status, res.Status) {
			res.Status = o.status
		}
		if res.NearMiss == nil && o.nearMiss != nil {
			nm := *o.nearMiss
			nm.Text = label + ": " + nm.Text
			res.NearMiss = &nm
		}
	}
	res.AnnualEUR = res.AnnualEUR.Whole()
	return res
}

func (r IRSJovem) evaluatePerson(person domain.Person, p domain.Params) personOutcome {
	maxAge := p.Int(keyIRSJovemMaxAge)
	maxYears := p.Int(keyIRSJovemMaxYears)
	steps := p.Steps(keyIRSJovemSteps)

	if person.IncomeCatA.Add(person.IncomeCatB).Sign() <= 0 {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{{
			Code: "no_ab_income",
			Text: "Só se aplica a rendimentos de trabalho por conta de outrem (categoria A) ou independente (categoria B).",
			Ref:  "CIRS art. 12.º-B n.º 1",
		}}}
	}
	if person.AgeOn31Dec > maxAge {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{{
			Code: "age_above_max",
			Text: fmt.Sprintf("Tem %d anos a 31 de dezembro; o IRS Jovem aplica-se até aos %d anos.", person.AgeOn31Dec, maxAge),
			Ref:  keyIRSJovemMaxAge,
		}}}
	}
	if person.IsIRSDependent {
		return personOutcome{
			status: domain.StatusNotEligible,
			reasons: []domain.Reason{{
				Code: "is_dependent",
				Text: "Quem é dependente na declaração dos pais não pode usar o IRS Jovem.",
				Ref:  "CIRS art. 12.º-B n.º 1",
			}},
			nearMiss: &domain.NearMiss{
				Code: "file_independently",
				Text: "Se entregar a declaração de IRS em nome próprio (deixando de ser dependente), pode beneficiar do IRS Jovem. Compare as duas opções no simulador das Finanças.",
			},
		}
	}

	ageReason := domain.Reason{
		Code: "age_ok",
		Text: fmt.Sprintf("Tem %d anos a 31 de dezembro (limite: %d) e não é dependente.", person.AgeOn31Dec, maxAge),
		Ref:  keyIRSJovemMaxAge,
	}

	if person.PriorYearsWithABIncome == nil {
		lo, _ := r.estimate(person, steps.Min(), p)
		hi, _ := r.estimate(person, steps.Max(), p)
		return personOutcome{
			status:   domain.StatusLikely,
			estimate: domain.Range{Min: lo.Min, Max: hi.Max},
			reasons: []domain.Reason{ageReason, {
				Code: "years_unknown",
				Text: fmt.Sprintf("Não sabemos há quantos anos declara rendimentos; a isenção varia entre %s e %s consoante o ano.", domain.FormatPct(steps.Min()), domain.FormatPct(steps.Max())),
				Ref:  keyIRSJovemSteps,
			}},
		}
	}

	yearIndex := *person.PriorYearsWithABIncome + 1
	if yearIndex > maxYears {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{ageReason, {
			Code: "years_exhausted",
			Text: fmt.Sprintf("Já declarou rendimentos em %d anos; o IRS Jovem aplica-se nos primeiros %d.", *person.PriorYearsWithABIncome, maxYears),
			Ref:  keyIRSJovemMaxYears,
		}}}
	}
	rate, _ := steps.Lookup(yearIndex)
	est, minimoMatters := r.estimate(person, rate, p)

	reasons := []domain.Reason{ageReason, {
		Code: "exemption_rate",
		Text: fmt.Sprintf("Este é o seu %d.º ano de rendimentos: %s do rendimento fica isento de IRS.", yearIndex, domain.FormatPct(rate)),
		Ref:  keyIRSJovemSteps,
	}}
	capEUR := p.Dec(keyIAS).Mul(p.Dec(keyIRSJovemCapFactor))
	if r.exemptBase(person, p).Mul(rate).GreaterThan(capEUR) {
		reasons = append(reasons, domain.Reason{
			Code: "cap_reached",
			Text: fmt.Sprintf("A isenção está limitada a %s por ano (%s × IAS).", domain.FormatEUR(capEUR), p.Dec(keyIRSJovemCapFactor)),
			Ref:  keyIRSJovemCapFactor,
		})
	}
	if est.Max.IsZero() {
		reasons = append(reasons, domain.Reason{
			Code: "no_tax_due",
			Text: "Com este rendimento provavelmente já não pagaria IRS (mínimo de existência), por isso a poupança é pequena ou nula.",
			Ref:  keyIRSMinimoFloor,
		})
	} else if minimoMatters {
		reasons = append(reasons, domain.Reason{
			Code: "minimo_existencia_may_apply",
			Text: "Com este rendimento o mínimo de existência pode reduzir o seu IRS, com ou sem IRS Jovem, por isso a poupança real pode ser diferente.",
			Ref:  keyIRSMinimoFloor,
		})
	}
	return personOutcome{status: domain.StatusEligible, estimate: est, reasons: reasons}
}

// exemptBase is the income the exemption percentage applies to: category A
// gross plus category B taxable under the simplified regime.
// SOURCE: modelling choice — assumes art. 151.º professional services (0,75).
func (IRSJovem) exemptBase(person domain.Person, p domain.Params) decimal.Decimal {
	return person.IncomeCatA.Add(person.IncomeCatB.Mul(p.Dec(keyIRSCatBCoef)))
}

// estimate returns the tax saved for one person at a given exemption rate, and
// whether the mínimo de existência changes the result.
func (r IRSJovem) estimate(person domain.Person, rate decimal.Decimal, p domain.Params) (domain.Range, bool) {
	ias := p.Dec(keyIAS)
	table := p.Brackets(keyIRSRates)

	capEUR := ias.Mul(p.Dec(keyIRSJovemCapFactor))
	exempt := domain.MinDec(r.exemptBase(person, p).Mul(rate), capEUR)

	dedA := domain.MinDec(person.IncomeCatA, ias.Mul(p.Dec(keyIRSCatADedFactor)))
	taxable := person.IncomeCatA.Sub(dedA).Add(person.IncomeCatB.Mul(p.Dec(keyIRSCatBCoef)))
	taxableAfter := domain.MaxDec(taxable.Sub(exempt), decimal.Zero)

	taxFull := table.Tax(taxable)
	taxAfter := table.Tax(taxableAfter)
	plain := taxFull.Sub(taxAfter)

	// Mínimo de existência (CIRS art. 70.º), approximated as "net income after
	// IRS cannot fall below the reference value". Applies when income is
	// predominantly category A (or pensions).
	withMinimo := plain
	if person.IncomeCatA.Add(person.IncomePension).GreaterThanOrEqual(person.IncomeCatB) {
		minimo := domain.MaxDec(p.Dec(keyIRSMinimoFloor), ias.Mul(p.Dec(keyIRSMinimoFactor)))
		gross := person.IncomeCatA.Add(person.IncomeCatB)
		withMinimo = capByMinimo(taxFull, gross, minimo).Sub(capByMinimo(taxAfter, gross.Sub(exempt), minimo))
	}
	return widen(plain, withMinimo, p), !withMinimo.Equal(plain)
}

func capByMinimo(tax, gross, minimo decimal.Decimal) decimal.Decimal {
	return domain.MaxDec(decimal.Zero, domain.MinDec(tax, gross.Sub(minimo)))
}

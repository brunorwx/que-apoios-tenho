package benefits

import (
	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// IRS Jovem — Código do IRS, art. 12.º-B.
//
// Partial exemption of category A and B income for taxpayers aged ≤35 on
// 31 Dec of the income year who are not dependents, during their first 10
// years of income. Income reference year = evaluation year.
//
// Estimate: tax saved = IRS(taxable − abatement) − IRS(taxable − exempt −
// abatement), with the art. 68.º table, the art. 70.º mínimo de existência
// abatement and the art. 78.º-B general expenses deduction. The low end is
// reduced by model.estimate_margin to cover other deductions à coleta and
// joint filing, which we do not collect.
type IRSJovem struct{}

const (
	keyIRSRates           = "irs.general_rates"
	keyIRSCatADedFactor   = "irs.cat_a_deduction_ias_factor"
	keyIRSCatASSRate      = "irs.cat_a_social_security_rate"
	keyIRSCatBCoef        = "irs.cat_b_coefficient_art151"
	keyIRSMinimoFloor     = "irs.minimo_existencia_floor"
	keyIRSMinimoFactor    = "irs.minimo_existencia_ias_factor"
	keyIRSMinimoLFactor   = "irs.minimo_existencia_l_factor"
	keyIRSMinimoSlopeIn   = "irs.minimo_existencia_slope_in"
	keyIRSMinimoSlopeOut  = "irs.minimo_existencia_slope_out"
	keyIRSMinimoExclusion = "irs.minimo_existencia_exclusion_ias_factor"
	keyIRSDespesasGerais  = "irs.despesas_gerais_limit"
	keyIRSJovemMaxAge     = "irs_jovem.max_age"
	keyIRSJovemMaxYears   = "irs_jovem.max_years"
	keyIRSJovemCapFactor  = "irs_jovem.cap_ias_factor"
	keyIRSJovemSteps      = "irs_jovem.exemption_by_year"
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
		Name:      tr(h, "IRS Jovem"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Na declaração de IRS do ano seguinte (pode pedir já à entidade patronal para reter menos IRS)."),
		HowToApply: domain.Link{
			Label: tr(h, "Assinalar o IRS Jovem na declaração de IRS (Portal das Finanças)"),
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
		res.Reasons = []domain.Reason{{Code: "no_adults", Text: tr(h, "Indique os adultos do agregado.")}}
		return res
	}
	for i, person := range h.Adults {
		o := r.evaluatePerson(h, person, p)
		label := personLabel(h, i)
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

func (r IRSJovem) evaluatePerson(h domain.Household, person domain.Person, p domain.Params) personOutcome {
	maxAge := p.Int(keyIRSJovemMaxAge)
	maxYears := p.Int(keyIRSJovemMaxYears)
	steps := p.Steps(keyIRSJovemSteps)

	if person.IncomeCatA.Add(person.IncomeCatB).Sign() <= 0 {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{{
			Code: "no_ab_income",
			Text: tr(h, "Só se aplica a rendimentos de trabalho por conta de outrem (categoria A) ou independente (categoria B)."),
			Ref:  "CIRS art. 12.º-B n.º 1",
		}}}
	}
	if person.AgeOn31Dec > maxAge {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{{
			Code: "age_above_max",
			Text: tr(h, "Tem %d anos a 31 de dezembro; o IRS Jovem aplica-se até aos %d anos.", person.AgeOn31Dec, maxAge),
			Ref:  keyIRSJovemMaxAge,
		}}}
	}
	if person.IsIRSDependent {
		return personOutcome{
			status: domain.StatusNotEligible,
			reasons: []domain.Reason{{
				Code: "is_dependent",
				Text: tr(h, "Quem é dependente na declaração dos pais não pode usar o IRS Jovem."),
				Ref:  "CIRS art. 12.º-B n.º 1",
			}},
			nearMiss: &domain.NearMiss{
				Code: "file_independently",
				Text: tr(h, "Se entregar a declaração de IRS em nome próprio (deixando de ser dependente), pode beneficiar do IRS Jovem. Compare as duas opções no simulador das Finanças."),
			},
		}
	}

	ageReason := domain.Reason{
		Code: "age_ok",
		Text: tr(h, "Tem %d anos a 31 de dezembro (limite: %d) e não é dependente.", person.AgeOn31Dec, maxAge),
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
				Text: tr(h, "Não sabemos há quantos anos declara rendimentos; a isenção varia entre %s e %s consoante o ano.", domain.FormatPct(steps.Min()), domain.FormatPct(steps.Max())),
				Ref:  keyIRSJovemSteps,
			}},
		}
	}

	yearIndex := *person.PriorYearsWithABIncome + 1
	if yearIndex > maxYears {
		return personOutcome{status: domain.StatusNotEligible, reasons: []domain.Reason{ageReason, {
			Code: "years_exhausted",
			Text: tr(h, "Já declarou rendimentos em %d anos; o IRS Jovem aplica-se nos primeiros %d.", *person.PriorYearsWithABIncome, maxYears),
			Ref:  keyIRSJovemMaxYears,
		}}}
	}
	rate, _ := steps.Lookup(yearIndex)
	est, minimoMatters := r.estimate(person, rate, p)

	reasons := []domain.Reason{ageReason, {
		Code: "exemption_rate",
		Text: tr(h, "Este é o seu %d.º ano de rendimentos: %s do rendimento fica isento de IRS.", yearIndex, domain.FormatPct(rate)),
		Ref:  keyIRSJovemSteps,
	}}
	capEUR := p.Dec(keyIAS).Mul(p.Dec(keyIRSJovemCapFactor))
	if r.exemptBase(person, p).Mul(rate).GreaterThan(capEUR) {
		reasons = append(reasons, domain.Reason{
			Code: "cap_reached",
			Text: tr(h, "A isenção está limitada a %s por ano (%s × IAS).", domain.FormatEUR(capEUR), p.Dec(keyIRSJovemCapFactor)),
			Ref:  keyIRSJovemCapFactor,
		})
	}
	if est.Max.IsZero() {
		reasons = append(reasons, domain.Reason{
			Code: "no_tax_due",
			Text: tr(h, "Com este rendimento provavelmente já não pagaria IRS (mínimo de existência), por isso a poupança é pequena ou nula."),
			Ref:  keyIRSMinimoFloor,
		})
	} else if minimoMatters {
		reasons = append(reasons, domain.Reason{
			Code: "minimo_existencia_applies",
			Text: tr(h, "O mínimo de existência já reduz o seu rendimento coletável, por isso a poupança com o IRS Jovem é menor."),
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
	capEUR := ias.Mul(p.Dec(keyIRSJovemCapFactor))
	exempt := domain.MinDec(r.exemptBase(person, p).Mul(rate), capEUR)

	dedA := catADeduction(person.IncomeCatA, p)
	taxable := person.IncomeCatA.Sub(dedA).Add(person.IncomeCatB.Mul(p.Dec(keyIRSCatBCoef)))
	taxableAfter := domain.MaxDec(taxable.Sub(exempt), decimal.Zero)

	// The mínimo de existência abatement depends on gross income, which
	// includes exempt income (art. 70.º n.º 5 a)), so it is the same with and
	// without IRS Jovem.
	abat := minimoAbatement(person, dedA, p)
	saving := r.netIRS(taxable.Sub(abat), p).Sub(r.netIRS(taxableAfter.Sub(abat), p))
	saving = domain.MaxDec(saving, decimal.Zero)
	margin := p.Dec(keyEstimateMargin)
	return domain.Range{Min: saving.Mul(decimal.NewFromInt(1).Sub(margin)), Max: saving}, abat.Sign() > 0
}

// catADeduction is the art. 25.º specific deduction: 8,54 × IAS up to the
// gross income, or the employee's social-security contributions when higher
// (n.º 2).
func catADeduction(gross decimal.Decimal, p domain.Params) decimal.Decimal {
	standard := domain.MinDec(gross, p.Dec(keyIAS).Mul(p.Dec(keyIRSCatADedFactor)))
	return domain.MaxDec(standard, gross.Mul(p.Dec(keyIRSCatASSRate)))
}

// netIRS is the art. 68.º tax on a rendimento coletável, minus the general
// family expenses deduction à coleta (art. 78.º-B), assumed fully used.
func (IRSJovem) netIRS(coletavel decimal.Decimal, p domain.Params) decimal.Decimal {
	tax := p.Brackets(keyIRSRates).Tax(domain.MaxDec(coletavel, decimal.Zero))
	return domain.MaxDec(tax.Sub(p.Dec(keyIRSDespesasGerais)), decimal.Zero)
}

// minimoAbatement is the CIRS art. 70.º n.os 2–4 abatement for one taxpayer
// filing alone, with income predominantly from employment or pensions.
//
//	VR = max(floor, 1,5 × 14 × IAS); k = despesas gerais limit / 1.º escalão rate
//	L  = VR − k / 3,60 + 1.º escalão limit / 3,60
//	G ≤ VR:      VR − (ded + k)
//	VR < G ≤ L:  VR − 2,60 × (G − VR) − (ded + k)
//	G > L:       L − 1.º escalão limit − 1,35 × (G − L) − ded
//
// clamped to [0, G − ded]; zero when G > 2,2 × 14 × IAS.
func minimoAbatement(person domain.Person, ded decimal.Decimal, p domain.Params) decimal.Decimal {
	if person.IncomeCatA.Add(person.IncomePension).LessThan(person.IncomeCatB) {
		return decimal.Zero
	}
	ias := p.Dec(keyIAS)
	gross := person.IncomeCatA.Add(person.IncomeCatB).Add(person.IncomePension)
	if gross.GreaterThan(ias.Mul(p.Dec(keyIRSMinimoExclusion))) {
		return decimal.Zero
	}
	table := p.Brackets(keyIRSRates)
	vr := domain.MaxDec(p.Dec(keyIRSMinimoFloor), ias.Mul(p.Dec(keyIRSMinimoFactor)))
	k := p.Dec(keyIRSDespesasGerais).Div(table[0].Rate)
	lFactor := p.Dec(keyIRSMinimoLFactor)
	lim1 := table.FirstLimit()
	l := vr.Sub(k.Div(lFactor)).Add(lim1.Div(lFactor))

	var abat decimal.Decimal
	switch {
	case gross.LessThanOrEqual(vr):
		abat = vr.Sub(ded.Add(k))
	case gross.LessThanOrEqual(l):
		abat = vr.Sub(p.Dec(keyIRSMinimoSlopeIn).Mul(gross.Sub(vr))).Sub(ded.Add(k))
	default:
		abat = l.Sub(lim1).Sub(p.Dec(keyIRSMinimoSlopeOut).Mul(gross.Sub(l))).Sub(ded)
	}
	return domain.MaxDec(decimal.Zero, domain.MinDec(abat, gross.Sub(ded)))
}

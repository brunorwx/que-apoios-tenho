package benefits

import (
	"strconv"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Abono de família para crianças e jovens + Garantia para a Infância — DL
// 176/2003 (Segurança Social, apply).
//
// Reference income = household annual income ÷ (entitled children + 1),
// compared with escalão limits in × IAS × 14, where the IAS and the income
// are those of the income reference year (requests in 2026: 2025 income and
// IAS 2025). Monthly amount by escalão and age band, plus the bonus for 2+
// children ≤ 36 months and +50 % for single-parent families. Garantia para a
// Infância tops the 1.º escalão up to a guaranteed amount when the reference
// income is below 0,35 × IAS × 14.
type Abono struct{}

const (
	keyAbRefIAS        = "abono.reference_ias"
	keyAbIncomeLag     = "abono.income_reference_lag_years"
	keyAbIASMonths     = "abono.ias_months"
	keyAbMonoIncrease  = "abono.monoparental_increase"
	keyAbYoungMax      = "abono.age_band_young_max_years"
	keyAbMidMax        = "abono.age_band_mid_max_years"
	keyAbMaxAge        = "abono.max_age_unconditional"
	keyAbMaxAgeStudy   = "abono.max_age_studying"
	keyAbSeptMin       = "abono.september_min_age"
	keyAbSeptMax       = "abono.september_max_age"
	keyAbFactors       = "abono.escalao_ias_factors"
	keyAbAmounts       = "abono.monthly_amounts"
	keyAbSiblingsBonus = "abono.young_siblings_bonus"
	keyGIIncomeFactor  = "garantia_infancia.income_ias_factor"
	keyGIMonthly       = "garantia_infancia.monthly_guaranteed"
	keyGIMaxAge        = "garantia_infancia.max_age"

	keyAbSiblingsMin = "abono.young_siblings_threshold"

	abonoFactorsRow = "limits"
)

// Age bands, in the column order of abono.monthly_amounts.
const (
	bandUpTo36Months = iota
	band36To72Months
	bandOver72Months
)

// Columns of abono.young_siblings_bonus.
const (
	colTwoChildren = iota
	colMoreThanTwo
)

func (Abono) ID() string            { return "abono_familia" }
func (Abono) Agency() domain.Agency { return domain.AgencySS }
func (Abono) Mode() domain.Mode     { return domain.ModeApply }

// abonoOutcome is the computation at one income level.
type abonoOutcome struct {
	escalao   int
	refIncome decimal.Decimal
	yearly    decimal.Decimal
	garantia  bool
}

func (r Abono) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Abono de família (e Garantia para a Infância)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Peça nos 6 meses seguintes ao nascimento (ou ao facto que dá direito) para receber desde o início."),
		HowToApply: domain.Link{
			Label: tr(h, "Pedir na Segurança Social Direta (Família > Abono de família)"),
			URL:   "https://www.seg-social.pt/ptss/pssd/menu/momento-filhos/momento-durante-crescimento/abono-familia-criancas-jovens",
		},
		SourceRefs: []domain.Source{p.Source(keyAbAmounts), p.Source(keyAbFactors), p.Source(keyAbRefIAS), p.Source(keyGIMonthly)},
	}
	entitled, studying := r.entitledChildren(h, p)
	if len(entitled) == 0 {
		res.Reasons = []domain.Reason{{Code: "no_children", Text: tr(h, "Só se aplica a agregados com crianças ou jovens a cargo."), Ref: keyAbMaxAgeStudy}}
		return res
	}

	income, proxy := referenceIncome(h, p, p.Int(keyAbIncomeLag))
	low, high := incomeBand(income, proxy, p)
	best := r.compute(h, entitled, low, p)
	worst := r.compute(h, entitled, high, p)
	res.AnnualEUR = ordered(worst.yearly, best.yearly).Cents()

	limits := r.limits(p)
	refYear := h.Year - p.Int(keyAbIncomeLag)
	if best.escalao > len(limits) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_above_4th_escalao",
			Text: tr(h, "O rendimento de referência (cerca de %s por pessoa contada) está acima do 4.º escalão (%s), por isso não há abono.", domain.FormatEUR(best.refIncome), domain.FormatEUR(limits[len(limits)-1])),
			Ref:  keyAbFactors,
		})
		threshold := limits[len(limits)-1].Mul(decimal.NewFromInt(int64(len(entitled) + 1)))
		if withinNearMiss(income, threshold, p) {
			res.NearMiss = &domain.NearMiss{
				Code:      "income_near_4th_escalao",
				Text:      tr(h, "Se o rendimento anual do agregado em %d fosse até %s, teria direito ao abono (4.º escalão).", refYear, domain.FormatEUR(threshold)),
				Threshold: &threshold,
			}
		}
		return res
	}

	if best.yearly.IsZero() {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "no_amount_for_age",
			Text: tr(h, "No %d.º escalão o abono só é pago até aos 72 meses (6 anos) da criança.", best.escalao),
			Ref:  keyAbAmounts,
		})
		return res
	}
	if proxy || len(studying) > 0 || best.escalao != worst.escalao {
		res.Status = domain.StatusLikely
	} else {
		res.Status = domain.StatusEligible
	}
	escalaoText := tr(h, "%d.º escalão", best.escalao)
	if best.escalao != worst.escalao {
		escalaoText = tr(h, "entre o %d.º e o %d.º escalão", best.escalao, worst.escalao)
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "escalao",
			Text: tr(h, "Rendimento de referência ≈ %s (rendimento do agregado ÷ %d): %s.", domain.FormatEUR(r.refIncome(income, len(entitled))), len(entitled)+1, escalaoText),
			Ref:  keyAbFactors,
		},
		domain.Reason{
			Code: "income_reference_year",
			Text: tr(h, "Para pedidos feitos em %d conta o rendimento de %d (IAS de %s).", h.Year, refYear, domain.FormatEUR(p.Dec(keyAbRefIAS))),
			Ref:  keyAbIncomeLag,
		},
	)
	if proxy {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_proxy",
			Text: tr(h, "Não indicou o rendimento de %d; usámos o rendimento atual como aproximação.", refYear),
		})
	}
	if h.SingleParent {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "monoparental",
			Text: tr(h, "Família monoparental: o abono é majorado em %s.", domain.FormatPct(p.Dec(keyAbMonoIncrease))),
			Ref:  keyAbMonoIncrease,
		})
	}
	if best.garantia {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "garantia_infancia",
			Text: tr(h, "Rendimento de referência abaixo de %s: inclui a Garantia para a Infância (pelo menos %s por mês por criança até aos 18 anos).", domain.FormatEUR(r.garantiaLimit(p)), domain.FormatEUR(p.Dec(keyGIMonthly))),
			Ref:  keyGIIncomeFactor,
		})
	}
	if len(studying) > 0 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "requires_studying",
			Text: tr(h, "Jovens com mais de %d anos só têm direito se estiverem a estudar (prova escolar em julho).", p.Int(keyAbMaxAge)),
			Ref:  keyAbMaxAge,
		})
	}
	if h.Receives(domain.BenefitAbono) || h.Receives(domain.BenefitAbono1) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "already_receiving",
			Text: tr(h, "Indicou que já recebe abono: confirme que o escalão está atualizado (é reavaliado todos os anos)."),
		})
	}
	return res
}

// entitledChildren returns the children counted for the abono and, among
// them, those whose entitlement depends on studying.
func (Abono) entitledChildren(h domain.Household, p domain.Params) (entitled, studying []domain.Child) {
	for _, c := range h.Children {
		switch {
		case c.Age < 0:
		case c.Age <= p.Int(keyAbMaxAge):
			entitled = append(entitled, c)
		case c.Age <= p.Int(keyAbMaxAgeStudy):
			entitled = append(entitled, c)
			studying = append(studying, c)
		}
	}
	return entitled, studying
}

func (Abono) refIncome(income decimal.Decimal, entitled int) decimal.Decimal {
	return income.Div(decimal.NewFromInt(int64(entitled + 1)))
}

// limits returns the escalão upper limits in euros.
func (Abono) limits(p domain.Params) []decimal.Decimal {
	factors, _ := p.Lookup(keyAbFactors, abonoFactorsRow)
	base := p.Dec(keyAbRefIAS).Mul(p.Dec(keyAbIASMonths))
	out := make([]decimal.Decimal, len(factors))
	for i, f := range factors {
		out[i] = domain.RoundCents(f.Mul(base))
	}
	return out
}

// garantiaLimit is 0,35 × IAS × 14 with the reference-year IAS.
func (Abono) garantiaLimit(p domain.Params) decimal.Decimal {
	return domain.RoundCents(p.Dec(keyGIIncomeFactor).Mul(p.Dec(keyAbRefIAS)).Mul(p.Dec(keyAbIASMonths)))
}

// escalao returns 1..len(limits)+1 for a reference income.
func (r Abono) escalao(ref decimal.Decimal, p domain.Params) int {
	limits := r.limits(p)
	for i, l := range limits {
		if ref.LessThanOrEqual(l) {
			return i + 1
		}
	}
	return len(limits) + 1
}

func (Abono) ageBand(age int, p domain.Params) int {
	switch {
	case age <= p.Int(keyAbYoungMax):
		return bandUpTo36Months
	case age <= p.Int(keyAbMidMax):
		return band36To72Months
	default:
		return bandOver72Months
	}
}

func (r Abono) compute(h domain.Household, entitled []domain.Child, income decimal.Decimal, p domain.Params) abonoOutcome {
	ref := r.refIncome(income, len(entitled))
	out := abonoOutcome{escalao: r.escalao(ref, p), refIncome: ref, yearly: decimal.Zero}
	row := strconv.Itoa(out.escalao)
	if _, ok := p.Lookup(keyAbAmounts, row); !ok {
		return out // escalão 5: no abono
	}
	young := 0
	for _, c := range entitled {
		if r.ageBand(c.Age, p) == bandUpTo36Months {
			young++
		}
	}
	one := decimal.NewFromInt(1)
	mono := one
	if h.SingleParent {
		mono = one.Add(p.Dec(keyAbMonoIncrease))
	}
	out.garantia = out.escalao == 1 && ref.LessThan(r.garantiaLimit(p))
	for _, c := range entitled {
		band := r.ageBand(c.Age, p)
		amount, _ := lookupCol(p, keyAbAmounts, row, band)
		if amount.IsZero() {
			continue
		}
		if threshold := p.Int(keyAbSiblingsMin); band == bandUpTo36Months && young >= threshold {
			col := colTwoChildren
			if young > threshold {
				col = colMoreThanTwo
			}
			bonus, _ := lookupCol(p, keyAbSiblingsBonus, row, col)
			amount = amount.Add(bonus)
		}
		amount = domain.RoundCents(amount.Mul(mono)) // SS pays whole cents per child
		monthly := amount
		if out.garantia && c.Age <= p.Int(keyGIMaxAge) {
			monthly = domain.MaxDec(monthly, p.Dec(keyGIMonthly))
		}
		year := annual(monthly, p)
		if out.escalao == 1 && c.Age >= p.Int(keyAbSeptMin) && c.Age <= p.Int(keyAbSeptMax) {
			year = year.Add(amount) // September paid twice (1.º escalão, 6–16, studying)
		}
		out.yearly = out.yearly.Add(year)
	}
	return out
}

// AbonoEscalao exposes the estimated escalão range for other rules (e.g. the
// tarifa social counts "who is or could be" an abono beneficiary). ok is false
// when there are no entitled children.
func AbonoEscalao(h domain.Household, p domain.Params) (best, worst int, ok bool) {
	r := Abono{}
	entitled, _ := r.entitledChildren(h, p)
	if len(entitled) == 0 {
		return 0, 0, false
	}
	income, proxy := referenceIncome(h, p, p.Int(keyAbIncomeLag))
	low, high := incomeBand(income, proxy, p)
	return r.escalao(r.refIncome(low, len(entitled)), p), r.escalao(r.refIncome(high, len(entitled)), p), true
}

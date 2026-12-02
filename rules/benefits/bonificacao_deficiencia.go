package benefits

import (
	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Bonificação por deficiência — DL 133-B/97 (Segurança Social, apply).
//
// A monthly increase of the abono for children with a disability who need
// individualised pedagogical or therapeutic support. It does not depend on the
// abono escalão. Since 1 October 2019 new requests are accepted up to age 10
// (paid until the month before the 11th birthday); children who already
// received it on 30 September 2019 keep it until 24. +50 % for single-parent
// households. The person responsible must have a contribution record in 12 of
// the last 14 months, or the household must be in need (non-contributory
// regime); neither is collected, hence "likely".
type BonificacaoDeficiencia struct{}

const (
	keyBDAmounts   = "bonificacao_deficiencia.monthly_amounts"
	keyBDMaxNew    = "bonificacao_deficiencia.max_age_new_requests"
	keyBDMaxLegacy = "bonificacao_deficiencia.max_age_legacy"
	keyBDMono      = "bonificacao_deficiencia.monoparental_increase"

	bdRowMaxAge = "max_age"
	bdRowAmount = "amount"
)

func (BonificacaoDeficiencia) ID() string            { return "bonificacao_deficiencia" }
func (BonificacaoDeficiencia) Agency() domain.Agency { return domain.AgencySS }
func (BonificacaoDeficiencia) Mode() domain.Mode     { return domain.ModeApply }

func (r BonificacaoDeficiencia) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Bonificação por deficiência (abono de família)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Peça nos 6 meses seguintes ao mês em que a deficiência foi reconhecida para receber desde o mês seguinte; depois disso, recebe só a partir do mês a seguir ao pedido."),
		HowToApply: domain.Link{
			Label: tr(h, "Pedir na Segurança Social Direta (Família > Desenvolvimento de crianças e jovens > Bonificação por deficiência)"),
			URL:   "https://www.seg-social.pt/ptss/pssd/menu/momento-filhos/momento-criancas-jovens-deficiencia/bonificacao-abono-familia",
		},
		SourceRefs: []domain.Source{p.Source(keyBDAmounts), p.Source(keyBDMaxNew), p.Source(keyBDMono)},
	}
	maxNew, maxLegacy := p.Int(keyBDMaxNew), p.Int(keyBDMaxLegacy)
	var young, older []domain.Child
	for _, c := range h.Children {
		switch {
		case !c.DisabilitySupport || c.Age < 0:
		case c.Age <= maxNew:
			young = append(young, c)
		case c.Age <= maxLegacy:
			older = append(older, c)
		}
	}
	if len(young) == 0 && len(older) == 0 {
		res.Reasons = []domain.Reason{{
			Code: "no_child_needing_support",
			Text: tr(h, "Só se aplica a crianças e jovens com deficiência que precisam de apoio pedagógico ou terapêutico."),
			Ref:  keyBDMaxNew,
		}}
		return res
	}

	mono := decimal.NewFromInt(1)
	if h.SingleParent {
		mono = mono.Add(p.Dec(keyBDMono))
	}
	months := p.Dec(keyMonthsPerYear)
	total := zeroRange()
	lastYear := false
	for _, c := range young {
		monthly := domain.RoundCents(r.amount(c.Age, p).Mul(mono))
		year := monthly.Mul(months)
		if c.Age == maxNew {
			// Paid until the month before the next birthday: 1 to 12 months.
			total = total.Add(domain.Range{Min: monthly, Max: year})
			lastYear = true
			continue
		}
		total = total.Add(domain.Range{Min: year, Max: year})
	}

	if len(young) == 0 {
		c := older[0]
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "age_new_requests",
			Text: tr(h, "Pedidos novos só até aos %d anos. Se já recebia a bonificação antes de 1 de outubro de 2019, mantém-na até aos %d anos (%s por mês nesta idade); se não, veja a Prestação Social para a Inclusão (PSI).", maxNew, maxLegacy+1, domain.FormatEUR(domain.RoundCents(r.amount(c.Age, p).Mul(mono)))),
			Ref:  keyBDMaxNew,
		})
		return res
	}

	res.AnnualEUR = total.Cents()
	res.Status = domain.StatusLikely
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "amount",
			Text: tr(h, "%s por mês por criança até aos %d anos, além do abono de família e independentemente do escalão.", domain.FormatEUR(domain.RoundCents(r.amount(young[0].Age, p).Mul(mono))), maxNew),
			Ref:  keyBDAmounts,
		},
		domain.Reason{
			Code: "conditions",
			Text: tr(h, "A criança tem de precisar de apoio individualizado (pedagógico ou terapêutico). Quem pede tem de ter descontos em 12 dos últimos 14 meses ou estar em situação de carência."),
			Ref:  keyBDMaxNew,
		},
	)
	if h.SingleParent {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "monoparental",
			Text: tr(h, "Família monoparental: a bonificação é majorada em %s.", domain.FormatPct(p.Dec(keyBDMono))),
			Ref:  keyBDMono,
		})
	}
	if lastYear {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "last_year",
			Text: tr(h, "Para pedidos novos é paga até ao mês anterior aos %d anos, por isso pode faltar menos de um ano.", maxNew+1),
			Ref:  keyBDMaxNew,
		})
	}
	return res
}

// amount is the monthly bonificação for a child's age band.
func (BonificacaoDeficiencia) amount(age int, p domain.Params) decimal.Decimal {
	maxAges, _ := p.Lookup(keyBDAmounts, bdRowMaxAge)
	amounts, _ := p.Lookup(keyBDAmounts, bdRowAmount)
	for i, m := range maxAges {
		if decimal.NewFromInt(int64(age)).LessThanOrEqual(m) {
			return amounts[i]
		}
	}
	return decimal.Zero
}

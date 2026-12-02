package benefits

import (
	"strconv"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Abono de família pré-natal — DL 176/2003 (Segurança Social, apply).
//
// Paid to a pregnant woman from the month after the 13th week of pregnancy
// until the birth month (6 months for a premature birth). Same escalões as
// the abono for children (1.º–4.º; none in the 5.º), but the reference income
// divides the household income by (children entitled to abono + babies
// expected + 1). The monthly amount per baby is multiplied by the number of
// babies and increased by 35 % when the pregnant woman lives alone or only
// with children entitled to abono.
type AbonoPreNatal struct{}

const (
	keyPNAmounts  = "abono_prenatal.monthly_amounts"
	keyPNMinWeek  = "abono_prenatal.min_week"
	keyPNMono     = "abono_prenatal.monoparental_increase"
	keyPNMinMonth = "abono_prenatal.min_months"
	keyPNMaxMonth = "abono_prenatal.max_months"
)

// Column of abono_prenatal.monthly_amounts.
const colPerBaby = 0

func (AbonoPreNatal) ID() string            { return "abono_prenatal" }
func (AbonoPreNatal) Agency() domain.Agency { return domain.AgencySS }
func (AbonoPreNatal) Mode() domain.Mode     { return domain.ModeApply }

func (r AbonoPreNatal) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Abono de família pré-natal"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodPregnancy,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Pode pedir a partir da %d.ª semana de gravidez. Se não pedir durante a gravidez, ainda pode pedir até 6 meses depois do nascimento, junto com o abono da criança.", p.Int(keyPNMinWeek)),
		HowToApply: domain.Link{
			Label: tr(h, "Pedir na Segurança Social Direta (Família > Gravidez > Abono de Família Pré-Natal)"),
			URL:   "https://www.seg-social.pt/ptss/pssd/menu/momento-filhos/momento-durante-gravidez/abono-pre-natal",
		},
		SourceRefs: []domain.Source{p.Source(keyPNAmounts), p.Source(keyAbFactors), p.Source(keyAbRefIAS), p.Source(keyPNMinMonth)},
	}
	babies := h.ExpectedBabies
	if babies <= 0 {
		res.Reasons = []domain.Reason{{Code: "no_pregnancy", Text: tr(h, "Só se aplica durante uma gravidez, a partir da %d.ª semana.", p.Int(keyPNMinWeek)), Ref: keyPNMinWeek}}
		return res
	}

	ab := Abono{}
	entitled, _ := ab.entitledChildren(h, p)
	divisor := len(entitled) + babies + 1
	income, proxy := referenceIncome(h, p, p.Int(keyAbIncomeLag))
	low, high := incomeBand(income, proxy, p)
	best := ab.escalao(r.refIncome(low, divisor), p)
	worst := ab.escalao(r.refIncome(high, divisor), p)
	limits := ab.limits(p)
	refYear := h.Year - p.Int(keyAbIncomeLag)

	bestMonthly, ok := r.monthly(h, best, babies, p)
	if !ok {
		res.Reasons = []domain.Reason{{
			Code: "income_above_4th_escalao",
			Text: tr(h, "O rendimento de referência (cerca de %s por pessoa contada, incluindo os bebés que vão nascer) está acima do 4.º escalão (%s), por isso não há abono pré-natal.", domain.FormatEUR(r.refIncome(low, divisor)), domain.FormatEUR(limits[len(limits)-1])),
			Ref:  keyAbFactors,
		}}
		threshold := limits[len(limits)-1].Mul(decimal.NewFromInt(int64(divisor)))
		if withinNearMiss(income, threshold, p) {
			res.NearMiss = &domain.NearMiss{
				Code:      "income_near_4th_escalao",
				Text:      tr(h, "Se o rendimento anual do agregado em %d fosse até %s, teria direito ao abono pré-natal (4.º escalão).", refYear, domain.FormatEUR(threshold)),
				Threshold: &threshold,
			}
		}
		return res
	}
	worstMonthly, _ := r.monthly(h, worst, babies, p)
	res.AnnualEUR = domain.Range{
		Min: worstMonthly.Mul(p.Dec(keyPNMinMonth)),
		Max: bestMonthly.Mul(p.Dec(keyPNMaxMonth)),
	}.Cents()
	if proxy || best != worst {
		res.Status = domain.StatusLikely
	} else {
		res.Status = domain.StatusEligible
	}

	escalaoText := tr(h, "%d.º escalão", best)
	if best != worst {
		escalaoText = tr(h, "entre o %d.º e o %d.º escalão", best, worst)
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "escalao",
			Text: tr(h, "Rendimento de referência ≈ %s (rendimento do agregado ÷ %d, contando os bebés que vão nascer): %s.", domain.FormatEUR(r.refIncome(income, divisor)), divisor, escalaoText),
			Ref:  keyAbFactors,
		},
		domain.Reason{
			Code: "income_reference_year",
			Text: tr(h, "Para pedidos feitos em %d conta o rendimento de %d (IAS de %s).", h.Year, refYear, domain.FormatEUR(p.Dec(keyAbRefIAS))),
			Ref:  keyAbIncomeLag,
		},
		domain.Reason{
			Code: "duration",
			Text: tr(h, "Cerca de %s por mês, pago desde o mês a seguir à %d.ª semana até ao mês do nascimento: %s a %s meses.", domain.FormatEUR(bestMonthly), p.Int(keyPNMinWeek), p.Dec(keyPNMinMonth), p.Dec(keyPNMaxMonth)),
			Ref:  keyPNMinMonth,
		},
	)
	if babies > 1 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "multiple_babies",
			Text: tr(h, "O valor é multiplicado pelo número de bebés (%d).", babies),
			Ref:  keyPNAmounts,
		})
	}
	if r.monoparental(h) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "monoparental",
			Text: tr(h, "A grávida vive sozinha ou só com as crianças: o abono pré-natal é majorado em %s.", domain.FormatPct(p.Dec(keyPNMono))),
			Ref:  keyPNMono,
		})
	}
	if proxy {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_proxy",
			Text: tr(h, "Não indicou o rendimento de %d; usámos o rendimento atual como aproximação.", refYear),
		})
	}
	res.Reasons = append(res.Reasons, domain.Reason{
		Code: "automatic_proposal",
		Text: tr(h, "Se autorizar no SNS 24 a partilha do certificado de gravidez, a Segurança Social pode enviar-lhe uma proposta de atribuição; basta aceitá-la."),
	})
	return res
}

func (AbonoPreNatal) refIncome(income decimal.Decimal, divisor int) decimal.Decimal {
	return income.Div(decimal.NewFromInt(int64(divisor)))
}

// monoparental: the pregnant woman lives alone or only with children
// (Guia Prático Majorações, B). In this model that is a one-adult household.
func (AbonoPreNatal) monoparental(h domain.Household) bool { return len(h.Adults) == 1 }

// monthly returns the monthly amount for all babies in an escalão; ok is
// false in the 5.º escalão, which has no pré-natal.
func (r AbonoPreNatal) monthly(h domain.Household, escalao, babies int, p domain.Params) (decimal.Decimal, bool) {
	perBaby, ok := lookupCol(p, keyPNAmounts, strconv.Itoa(escalao), colPerBaby)
	if !ok {
		return decimal.Zero, false
	}
	amount := perBaby.Mul(decimal.NewFromInt(int64(babies)))
	if r.monoparental(h) {
		amount = amount.Mul(decimal.NewFromInt(1).Add(p.Dec(keyPNMono)))
	}
	return domain.RoundCents(amount), true
}

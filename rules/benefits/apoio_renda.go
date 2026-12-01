package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Apoio extraordinário à renda — DL 20-B/2023 (IHRU, paid by SS, automatic).
//
// Rental contract for the permanent home signed until the cutoff date, rent
// effort rate ≥ 35 % of the average monthly income (gross annual / 14) and
// household income ≤ the 6.º escalão limit of the income year. Monthly amount
// = rent − 35 % × monthly income, capped. Income reference year = evaluation
// year − 2 (2026 uses 2024 income from the IRS return filed in 2025), so the
// current income is a proxy and the result is at most "likely".
type ApoioRenda struct{}

const (
	keyARIncomeLimit = "apoio_renda.income_limit"
	keyARIncomeLag   = "apoio_renda.income_reference_lag_years"
	keyARIncomeMonth = "apoio_renda.income_months"
	keyAREffortRate  = "apoio_renda.effort_rate"
	keyARMaxMonthly  = "apoio_renda.max_monthly"
	keyARCutoff      = "apoio_renda.contract_cutoff"
	keyAREnd         = "apoio_renda.end"
)

func (ApoioRenda) ID() string            { return "apoio_renda" }
func (ApoioRenda) Agency() domain.Agency { return domain.AgencyIHRU }
func (ApoioRenda) Mode() domain.Mode     { return domain.ModeAutomatic }

func (r ApoioRenda) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      "Apoio extraordinário à renda",
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  fmt.Sprintf("Automático até %s. Se a AT lhe pedir validação prévia, valide os dados até 31 de março.", p.Date(keyAREnd).Format("02/01/2006")),
		HowToApply: domain.Link{
			Label: "É automático: confirme no Portal Consulta Cidadão (Portal da Habitação)",
			URL:   "https://paer.portaldahabitacao.pt/PortalConsultaCidadao/",
		},
		SourceRefs: []domain.Source{p.Source(keyARCutoff), p.Source(keyARIncomeLimit), p.Source(keyAREffortRate)},
	}
	if h.Year > p.Date(keyAREnd).Year() {
		res.Reasons = []domain.Reason{{Code: "programme_ended", Text: "O apoio terminou.", Ref: keyAREnd}}
		return res
	}
	rent := h.Housing.Rent
	if h.Housing.Tenure != domain.TenureRenting || rent == nil || rent.Monthly.Sign() <= 0 {
		res.Reasons = []domain.Reason{{Code: "not_renting", Text: "Só se aplica a quem arrenda a casa onde vive (habitação permanente).", Ref: "DL 20-B/2023"}}
		return res
	}
	cutoff := p.Date(keyARCutoff)
	dateKnown := rent.ContractDate != nil
	if dateKnown && rent.ContractDate.After(cutoff) {
		res.Reasons = []domain.Reason{{
			Code: "contract_after_cutoff",
			Text: fmt.Sprintf("O contrato foi celebrado depois de %s; o apoio só abrange contratos até essa data.", cutoff.Format("02/01/2006")),
			Ref:  keyARCutoff,
		}}
		return res
	}

	income, proxy := referenceIncome(h, p, p.Int(keyARIncomeLag))
	low, high := incomeBand(income, proxy, p)
	best := r.monthly(rent.Monthly, low, p)   // lower income → more support
	worst := r.monthly(rent.Monthly, high, p) // higher income → less support
	res.AnnualEUR = ordered(annual(worst, p), annual(best, p)).Cents()

	limit := p.Dec(keyARIncomeLimit)
	effortLimit := r.effortRent(income, p)
	refYear := h.Year - p.Int(keyARIncomeLag)

	if best.IsZero() {
		switch {
		case low.GreaterThan(limit):
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "income_above_limit",
				Text: fmt.Sprintf("O rendimento anual do agregado (cerca de %s) é superior ao limite de %s.", domain.FormatEUR(income), domain.FormatEUR(limit)),
				Ref:  keyARIncomeLimit,
			})
			if withinNearMiss(income, limit, p) {
				res.NearMiss = &domain.NearMiss{
					Code:      "income_near_limit",
					Text:      fmt.Sprintf("Se o rendimento anual do agregado em %d tiver sido até %s, pode ter direito.", refYear, domain.FormatEUR(limit)),
					Threshold: &limit,
				}
			}
		default:
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "effort_below_threshold",
				Text: fmt.Sprintf("A renda (%s) é inferior a %s do rendimento médio mensal (cerca de %s), por isso não há apoio.", domain.FormatEUR(rent.Monthly), domain.FormatPct(p.Dec(keyAREffortRate)), domain.FormatEUR(effortLimit)),
				Ref:  keyAREffortRate,
			})
		}
		return res
	}

	res.Status = domain.StatusLikely
	if !dateKnown {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "contract_date_unknown",
			Text: fmt.Sprintf("Confirme que o contrato foi celebrado até %s (ou é renovação desse contrato).", cutoff.Format("02/01/2006")),
			Ref:  keyARCutoff,
		})
	} else {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "contract_before_cutoff",
			Text: fmt.Sprintf("Contrato celebrado até %s.", cutoff.Format("02/01/2006")),
			Ref:  keyARCutoff,
		})
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "effort_above_threshold",
			Text: fmt.Sprintf("A renda é superior a %s do rendimento médio mensal; o apoio cobre a diferença, até %s por mês.", domain.FormatPct(p.Dec(keyAREffortRate)), domain.FormatEUR(p.Dec(keyARMaxMonthly))),
			Ref:  keyAREffortRate,
		},
		domain.Reason{
			Code: "income_reference_year",
			Text: fmt.Sprintf("O cálculo oficial usa os rendimentos de %d (declaração de IRS entregue em %d) e a renda comunicada pelo senhorio; estimámos com o rendimento que indicou.", refYear, refYear+1),
			Ref:  keyARIncomeLag,
		},
		domain.Reason{
			Code: "automatic_check",
			Text: "É pago automaticamente pela Segurança Social. Se tem direito e não está a receber, consulte o Portal Consulta Cidadão e, se necessário, apresente reclamação.",
		},
	)
	if h.Receives(domain.BenefitPorta65) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "ihru_support_deducted",
			Text: "Outros apoios à renda do IHRU (como o Porta 65) são descontados a este valor.",
		})
	}
	return res
}

// effortRent is the rent at which the effort rate equals the threshold.
func (ApoioRenda) effortRent(income decimal.Decimal, p domain.Params) decimal.Decimal {
	return income.Div(p.Dec(keyARIncomeMonth)).Mul(p.Dec(keyAREffortRate))
}

// monthly is the support for a given annual income.
func (r ApoioRenda) monthly(rent, income decimal.Decimal, p domain.Params) decimal.Decimal {
	if income.GreaterThan(p.Dec(keyARIncomeLimit)) {
		return decimal.Zero
	}
	gap := rent.Sub(r.effortRent(income, p))
	if gap.Sign() <= 0 {
		return decimal.Zero
	}
	return domain.MinDec(gap, p.Dec(keyARMaxMonthly))
}

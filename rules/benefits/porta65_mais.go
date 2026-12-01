package benefits

import (
	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Porta 65+ — DL 308/2007 art. 16.º-A to 16.º-F (added by DL 38/2023), IHRU,
// apply. Any age.
//
// Households with an income drop above 20 % (against the previous 3 months or
// the same period last year) or single-parent households, renting their
// permanent home. Requirements: income ≤ 4 × renda máxima admitida (RMR table)
// and ≤ the 6.º IRS escalão limit. Monthly support = rent − effort rate ×
// gross monthly income (35 % in the first 12 months), between 50 € and 200 €.
// Approved in order of entry up to the yearly budget, hence "likely".
type Porta65Mais struct{}

const (
	keyP65MIncomeLimit = "porta65_mais.income_limit"
	keyP65MEffort      = "porta65_mais.effort_rate_first_year"
	keyP65MMin         = "porta65_mais.min_monthly"
	keyP65MMax         = "porta65_mais.max_monthly"
	keyP65MRMRFactor   = "porta65_mais.income_rmr_factor"
)

func (Porta65Mais) ID() string            { return "porta65_mais" }
func (Porta65Mais) Agency() domain.Agency { return domain.AgencyIHRU }
func (Porta65Mais) Mode() domain.Mode     { return domain.ModeApply }

func (r Porta65Mais) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Porta 65+ (apoio à renda por quebra de rendimentos ou monoparentalidade)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Candidatura no Portal da Habitação; apoio por 12 meses, renovável até 60 meses (a taxa de esforço sobe para 40 % e 45 %)."),
		HowToApply: domain.Link{
			Label: tr(h, "Candidatar-se no Portal da Habitação (Porta 65+)"),
			URL:   "https://www.portaldahabitacao.pt/web/guest/porta-65mais",
		},
		SourceRefs: []domain.Source{p.Source(keyP65MEffort), p.Source(keyP65MIncomeLimit), p.Source(keyP65RMR)},
	}
	rent := h.Housing.Rent
	if h.Housing.Tenure != domain.TenureRenting || rent == nil || rent.Monthly.Sign() <= 0 {
		res.Reasons = []domain.Reason{{Code: "not_renting", Text: tr(h, "Só se aplica a quem arrenda a casa onde vive."), Ref: "DL 308/2007 art. 16.º-D"}}
		return res
	}
	if !h.IncomeDrop20 && !h.SingleParent {
		res.Reasons = []domain.Reason{{
			Code: "no_qualifying_situation",
			Text: tr(h, "O Porta 65+ é para famílias monoparentais ou com uma quebra de rendimentos superior a 20 % nos últimos meses."),
			Ref:  "DL 308/2007 art. 16.º-A",
		}}
		return res
	}
	if rent.Typology == nil || h.Municipality == "" {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_location", Text: tr(h, "Indique o concelho e a tipologia (T0–T5) da casa para verificar o limite de rendimento.")}}
		return res
	}
	rmr, ok := lookupCol(p, keyP65RMR, h.Municipality, *rent.Typology)
	if !ok {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "unknown_municipality", Text: tr(h, "Não encontrámos a renda máxima admitida para %q, T%d.", h.Municipality, *rent.Typology), Ref: keyP65RMR}}
		return res
	}

	income := householdIncome(h, decimal.NewFromInt(1)) // gross (art. 16.º-B)
	months := p.Dec(keyMonthsPerYear)
	rm := income.Div(months)
	annualLimit := p.Dec(keyP65MIncomeLimit)
	rmrLimit := rmr.Mul(p.Dec(keyP65MRMRFactor))
	switch {
	case income.GreaterThan(annualLimit):
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_above_limit",
			Text: tr(h, "O rendimento anual do agregado (cerca de %s) é superior ao limite do 6.º escalão do IRS (%s).", domain.FormatEUR(income), domain.FormatEUR(annualLimit)),
			Ref:  keyP65MIncomeLimit,
		})
		return res
	case rm.GreaterThan(rmrLimit):
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_above_rmr_limit",
			Text: tr(h, "O rendimento mensal (cerca de %s) é superior a %s × a renda máxima admitida (%s).", domain.FormatEUR(rm), p.Dec(keyP65MRMRFactor), domain.FormatEUR(rmrLimit)),
			Ref:  keyP65MRMRFactor,
		})
		return res
	}

	gap := rent.Monthly.Sub(rm.Mul(p.Dec(keyP65MEffort)))
	if gap.Sign() <= 0 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "effort_below_threshold",
			Text: tr(h, "A renda é inferior a %s do rendimento mensal, por isso não há apoio.", domain.FormatPct(p.Dec(keyP65MEffort))),
			Ref:  keyP65MEffort,
		})
		return res
	}
	monthly := domain.MinDec(domain.MaxDec(gap, p.Dec(keyP65MMin)), p.Dec(keyP65MMax))
	res.AnnualEUR = domain.Range{Min: annual(monthly, p), Max: annual(monthly, p)}.Cents()
	res.Status = domain.StatusLikely

	why := tr(h, "família monoparental")
	if h.IncomeDrop20 {
		why = tr(h, "quebra de rendimentos superior a 20 %")
		if h.SingleParent {
			why = tr(h, "família monoparental e quebra de rendimentos")
		}
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{Code: "qualifying_situation", Text: tr(h, "Pode candidatar-se por: %s.", why), Ref: "DL 308/2007 art. 16.º-A"},
		domain.Reason{
			Code: "support_formula",
			Text: tr(h, "No 1.º ano o apoio cobre a renda acima de %s do rendimento mensal (cerca de %s), entre %s e %s por mês.", domain.FormatPct(p.Dec(keyP65MEffort)), domain.FormatEUR(rm), domain.FormatEUR(p.Dec(keyP65MMin)), domain.FormatEUR(p.Dec(keyP65MMax))),
			Ref:  keyP65MEffort,
		},
		domain.Reason{
			Code: "not_with_porta65_jovem",
			Text: tr(h, "Não se acumula com o Porta 65 Jovem; as candidaturas são aprovadas por ordem de entrada até ao limite do orçamento."),
		},
	)
	return res
}

package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Porta 65 Jovem — DL 308/2007 and Portaria 277-A/2010 (IHRU, apply).
//
// Young people aged 18–35 (in a couple, one may be up to 37) renting their
// permanent home. Monthly subsidy = percentage (by points escalão and support
// year) × min(rent, RMR for the municipality and typology). Limits: corrected
// monthly income ≤ 4 × RMMG and ≤ 4 × RMR; rent ≤ 60 % of gross monthly income.
// The escalão comes from a points table not published as text, so the
// estimate spans the 3.º–1.º escalão for the first year; approval is also
// subject to the yearly budget, hence "likely".
type Porta65Jovem struct{}

const (
	keyP65MinAge        = "porta65.min_age"
	keyP65MaxAge        = "porta65.max_age"
	keyP65CoupleMaxAge  = "porta65.couple_max_age"
	keyP65RMMGFactor    = "porta65.income_rmmg_factor"
	keyP65RMRFactor     = "porta65.income_rmr_factor"
	keyP65MaxEffort     = "porta65.max_effort_rate"
	keyP65CatBFactor    = "porta65.cat_b_factor"
	keyP65IncomeMonths  = "porta65.income_months"
	keyP65MaxTypologyND = "porta65.max_typology_no_dependents"
	keyP65RMR           = "porta65.rmr"
	keyP65Rates         = "porta65.support_rates"
)

// p65FirstYearCol is the porta65.support_rates column for months 1–12.
const p65FirstYearCol = 0

func (Porta65Jovem) ID() string            { return "porta65_jovem" }
func (Porta65Jovem) Agency() domain.Agency { return domain.AgencyIHRU }
func (Porta65Jovem) Mode() domain.Mode     { return domain.ModeApply }

func (r Porta65Jovem) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      "Porta 65 Jovem (apoio à renda)",
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  "Candidatura no Portal da Habitação; o apoio dura 12 meses e renova-se por candidatura anual (máximo 5 anos).",
		HowToApply: domain.Link{
			Label: "Candidatar-se no Portal da Habitação (Porta 65 Jovem)",
			URL:   "https://www.portaldahabitacao.pt/web/guest/porta-65-jovem",
		},
		SourceRefs: []domain.Source{p.Source(keyP65Rates), p.Source(keyP65RMR), p.Source(keyP65MaxAge), p.Source(keyP65RMMGFactor)},
	}
	rent := h.Housing.Rent
	if h.Housing.Tenure != domain.TenureRenting || rent == nil || rent.Monthly.Sign() <= 0 {
		res.Reasons = []domain.Reason{{Code: "not_renting", Text: "Só se aplica a quem arrenda (ou vai arrendar) a casa onde vive.", Ref: "DL 308/2007"}}
		return res
	}
	if reason, ok := r.agesOK(h, p); !ok {
		res.Reasons = []domain.Reason{reason}
		return res
	}
	if rent.Typology == nil || h.Municipality == "" {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_location", Text: "Indique o concelho e a tipologia (T0–T5) da casa para calcular a renda máxima de referência."}}
		return res
	}
	rmr, ok := lookupCol(p, keyP65RMR, h.Municipality, *rent.Typology)
	if !ok {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "unknown_municipality", Text: fmt.Sprintf("Não encontrámos a renda máxima de referência para %q, T%d.", h.Municipality, *rent.Typology), Ref: keyP65RMR}}
		return res
	}

	monthlyIncome := r.monthlyIncome(h, p)
	incomeLimit := domain.MinDec(p.Dec(keyRMMG).Mul(p.Dec(keyP65RMMGFactor)), rmr.Mul(p.Dec(keyP65RMRFactor)))
	maxRent := monthlyIncome.Mul(p.Dec(keyP65MaxEffort))

	if monthlyIncome.GreaterThan(incomeLimit) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "income_above_limit",
			Text: fmt.Sprintf("O rendimento mensal do agregado (cerca de %s) é superior ao limite de %s (o menor entre %s × salário mínimo e %s × a renda máxima de referência).", domain.FormatEUR(monthlyIncome), domain.FormatEUR(incomeLimit), p.Dec(keyP65RMMGFactor), p.Dec(keyP65RMRFactor)),
			Ref:  keyP65RMMGFactor,
		})
		if len(h.Children) > 0 {
			res.Status = domain.StatusNeedMoreInfo
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "corrected_income_may_be_lower",
				Text: "O limite aplica-se ao rendimento mensal corrigido, que desconta dependentes; confirme no simulador do Portal da Habitação.",
			})
		}
		if withinNearMiss(monthlyIncome, incomeLimit, p) {
			res.NearMiss = &domain.NearMiss{
				Code:      "income_near_limit",
				Text:      fmt.Sprintf("Com um rendimento mensal até %s teria acesso ao Porta 65 Jovem.", domain.FormatEUR(incomeLimit)),
				Threshold: &incomeLimit,
			}
		}
		return res
	}
	if rent.Monthly.GreaterThan(maxRent) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "rent_above_effort_limit",
			Text: fmt.Sprintf("A renda (%s) é superior a %s do rendimento mensal bruto (%s).", domain.FormatEUR(rent.Monthly), domain.FormatPct(p.Dec(keyP65MaxEffort)), domain.FormatEUR(maxRent)),
			Ref:  keyP65MaxEffort,
		})
		return res
	}
	if maxT := p.Int(keyP65MaxTypologyND); len(h.Children) == 0 && *rent.Typology > maxT {
		if rmrMax, ok := lookupCol(p, keyP65RMR, h.Municipality, maxT); ok && rent.Monthly.GreaterThan(rmrMax) {
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "typology_too_large",
				Text: fmt.Sprintf("Sem dependentes, a tipologia adequada vai até T%d; uma casa maior só é aceite se a renda não passar %s.", maxT, domain.FormatEUR(rmrMax)),
				Ref:  keyP65MaxTypologyND,
			})
			return res
		}
	}

	base := domain.MinDec(rent.Monthly, rmr)
	worst, best := columnRange(p, keyP65Rates, p65FirstYearCol)
	res.AnnualEUR = domain.Range{Min: annual(base.Mul(worst), p), Max: annual(base.Mul(best), p)}.Cents()
	res.Status = domain.StatusLikely
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "rmr",
			Text: fmt.Sprintf("Renda máxima de referência para T%d em %s: %s; o apoio incide sobre %s.", *rent.Typology, h.Municipality, domain.FormatEUR(rmr), domain.FormatEUR(base)),
			Ref:  keyP65RMR,
		},
		domain.Reason{
			Code: "support_rate_range",
			Text: fmt.Sprintf("No 1.º ano o apoio é de %s a %s da renda, conforme a pontuação da candidatura; desce nos anos seguintes.", domain.FormatPct(worst), domain.FormatPct(best)),
			Ref:  keyP65Rates,
		},
		domain.Reason{
			Code: "competitive",
			Text: "As candidaturas são pontuadas e aprovadas até ao limite do orçamento; pode haver majorações (dependentes, monoparentalidade, zonas históricas ou do interior).",
		},
	)
	if h.Receives(domain.BenefitApoioRenda) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "not_cumulative",
			Text: "O Porta 65 não se acumula com outros apoios públicos à habitação; o apoio extraordinário à renda é reduzido pelo valor do Porta 65.",
		})
	}
	return res
}

// agesOK checks the age rule: every adult 18–35, or a couple where one is up
// to 37 and the other up to 35.
func (Porta65Jovem) agesOK(h domain.Household, p domain.Params) (domain.Reason, bool) {
	if len(h.Adults) == 0 {
		return domain.Reason{Code: "no_adults", Text: "Indique os adultos do agregado."}, false
	}
	minAge, maxAge, coupleMax := p.Int(keyP65MinAge), p.Int(keyP65MaxAge), p.Int(keyP65CoupleMaxAge)
	over := 0
	for _, a := range h.Adults {
		switch {
		case a.AgeOn31Dec < minAge:
			return domain.Reason{Code: "age_below_min", Text: fmt.Sprintf("Os candidatos têm de ter pelo menos %d anos.", minAge), Ref: keyP65MinAge}, false
		case a.AgeOn31Dec > coupleMax:
			return domain.Reason{Code: "age_above_max", Text: fmt.Sprintf("O Porta 65 Jovem é para jovens até aos %d anos (num casal, um pode ter até %d).", maxAge, coupleMax), Ref: keyP65MaxAge}, false
		case a.AgeOn31Dec > maxAge:
			over++
		}
	}
	if over > 0 && !(h.IsCouple() && over == 1) {
		return domain.Reason{Code: "age_above_max", Text: fmt.Sprintf("O Porta 65 Jovem é para jovens até aos %d anos (num casal, um pode ter até %d).", maxAge, coupleMax), Ref: keyP65MaxAge}, false
	}
	return domain.Reason{}, true
}

// monthlyIncome is the household gross monthly income as Porta 65 counts it:
// category A + 70 % of category B (services) + pensions, over 12 months.
func (Porta65Jovem) monthlyIncome(h domain.Household, p domain.Params) decimal.Decimal {
	return householdIncome(h, p.Dec(keyP65CatBFactor)).Div(p.Dec(keyP65IncomeMonths))
}

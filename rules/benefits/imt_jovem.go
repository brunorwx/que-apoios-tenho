package benefits

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// IMT + Imposto do Selo jovem — Código do IMT art. 9.º n.os 2 a 5 and art. 17.º
// n.º 1 b); Código do IS art. 7.º-A.
//
// First acquisition of a home for own permanent residence by buyers aged ≤35 at
// the deed who are not IRS dependents and owned no residential property in the
// previous 3 years. Full exemption up to the 1.º escalão of table b); above it
// and up to the last progressive limit, IMT only on the excess; nothing above.
// IS (verba 1.1) gets a deduction of the rate × the full-exemption limit.
//
// Couples / co-buyers: conditions are checked per buyer and the tax is split in
// equal parts (CIMT art. 9.º n.º 4, DL 48-A/2024). The rates and limits follow
// the whole property value and apply to each buyer's share (CIMT art. 17.º
// n.º 6 b)); the IS deduction limit is reduced proportionally to the share
// (CIS art. 7.º-A n.º 2).
//
// Estimate (one-off): IMT under table a) − IMT under table b) + IS deduction,
// times the share of eligible buyers. Assumes the price is ≥ the VPT.
type IMTJovem struct{}

const (
	keyIMTHPP            = "imt.hpp"
	keyIMTHPPYoung       = "imt.hpp_young"
	keyIMTJovemMaxAge    = "imt_jovem.max_age"
	keyIMTJovemLookback  = "imt_jovem.ownership_lookback_years"
	keyISRateAcquisition = "is.rate_property_acquisition"
)

func (IMTJovem) ID() string            { return "imt_jovem" }
func (IMTJovem) Agency() domain.Agency { return domain.AgencyAT }
func (IMTJovem) Mode() domain.Mode     { return domain.ModeApply }

func (r IMTJovem) Evaluate(h domain.Household, p domain.Params) domain.Result {
	young := p.Brackets(keyIMTHPPYoung)
	exemptLimit := young.FirstLimit()
	partialLimit := young.ProgressiveLimit()

	res := domain.Result{
		RuleID:    r.ID(),
		Name:      "Isenção de IMT e Imposto do Selo para jovens (compra de casa)",
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodOneOff,
		AnnualEUR: zeroRange(),
		Deadline:  "Peça a isenção antes da escritura, na declaração de IMT.",
		HowToApply: domain.Link{
			Label: "Pedir isenção de IMT e IS (gov.pt)",
			URL:   "https://www.gov.pt/servicos/pedir-isencao-imt-e-is",
		},
		SourceRefs: []domain.Source{
			p.Source(keyIMTJovemMaxAge),
			p.Source(keyIMTHPPYoung),
			p.Source(keyIMTHPP),
			p.Source(keyISRateAcquisition),
		},
	}

	purchase := h.Housing.Purchase
	if h.Housing.Tenure != domain.TenureBuying || purchase == nil {
		res.Reasons = []domain.Reason{{
			Code: "not_buying",
			Text: "Só se aplica a quem vai comprar casa para habitação própria e permanente.",
			Ref:  "CIMT art. 9.º n.º 2",
		}}
		return res
	}
	if !purchase.FirstOwnPermanentHome {
		res.Reasons = []domain.Reason{{
			Code: "not_first_home",
			Text: fmt.Sprintf("Só se aplica à primeira compra de habitação própria e permanente, sem ter tido casa própria nos últimos %d anos.", p.Int(keyIMTJovemLookback)),
			Ref:  keyIMTJovemLookback,
		}}
		return res
	}
	buyers := h.Buyers()
	if len(buyers) == 0 || purchase.Price.Sign() <= 0 {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_purchase_data", Text: "Indique o preço da casa e quem a vai comprar."}}
		return res
	}

	// Per-buyer conditions.
	maxAge := p.Int(keyIMTJovemMaxAge)
	var eligible, likely int
	for _, b := range buyers {
		label := adultLabel(h, b.ID)
		switch {
		case b.IsIRSDependent:
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_dependent",
				Text: label + ": quem é dependente para efeitos de IRS no ano da compra não tem direito à isenção.",
				Ref:  "CIMT art. 9.º n.º 2",
			})
		case b.AgeOn31Dec <= maxAge:
			eligible++
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_ok",
				Text: fmt.Sprintf("%s: tem %d anos a 31 de dezembro (limite: %d anos à data da escritura).", label, b.AgeOn31Dec, maxAge),
				Ref:  keyIMTJovemMaxAge,
			})
		case b.AgeOn31Dec == maxAge+1:
			likely++
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_borderline",
				Text: fmt.Sprintf("%s: faz %d anos este ano; só tem direito se a escritura for feita antes do seu aniversário.", label, b.AgeOn31Dec),
				Ref:  keyIMTJovemMaxAge,
			})
		default:
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_above_max",
				Text: fmt.Sprintf("%s: tem %d anos; a isenção aplica-se até aos %d anos.", label, b.AgeOn31Dec, maxAge),
				Ref:  keyIMTJovemMaxAge,
			})
		}
	}
	n := decimal.NewFromInt(int64(len(buyers)))
	eligibleShare := decimal.NewFromInt(int64(eligible)).Div(n)
	possibleShare := decimal.NewFromInt(int64(eligible + likely)).Div(n)

	price := purchase.Price
	if price.GreaterThan(partialLimit) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "price_above_limit",
			Text: fmt.Sprintf("O valor de aquisição (%s) é superior a %s, acima do qual não há isenção.", domain.FormatEUR(price), domain.FormatEUR(partialLimit)),
			Ref:  keyIMTHPPYoung,
		})
		if possibleShare.Sign() > 0 && withinNearMiss(price, partialLimit, p) {
			saving := r.saving(partialLimit, p).Mul(possibleShare)
			res.NearMiss = &domain.NearMiss{
				Code:      "price_near_partial_limit",
				Text:      fmt.Sprintf("Se o valor de aquisição fosse até %s, pouparia cerca de %s em IMT e Imposto do Selo.", domain.FormatEUR(partialLimit), domain.FormatEUR(saving)),
				Threshold: &partialLimit,
			}
		}
		return res
	}
	if possibleShare.IsZero() {
		return res
	}

	saving := r.saving(price, p)
	res.AnnualEUR = domain.Range{Min: saving.Mul(eligibleShare), Max: saving.Mul(possibleShare)}.Cents()
	if eligible > 0 {
		res.Status = domain.StatusEligible
	} else {
		res.Status = domain.StatusLikely
	}

	isRate := p.Dec(keyISRateAcquisition)
	hpp := p.Brackets(keyIMTHPP)
	switch {
	case hpp.Tax(price).IsZero():
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "imt_exempt_anyway",
			Text: fmt.Sprintf("Até %s qualquer comprador já está isento de IMT; o benefício jovem poupa-lhe o Imposto do Selo (%s).", domain.FormatEUR(hpp.FirstLimit()), domain.FormatPct(isRate)),
			Ref:  keyIMTHPP,
		})
	case price.LessThanOrEqual(exemptLimit):
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "full_exemption",
			Text: fmt.Sprintf("Valor até %s: isenção total de IMT e de Imposto do Selo.", domain.FormatEUR(exemptLimit)),
			Ref:  keyIMTHPPYoung,
		})
	default:
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "partial_exemption",
			Text: fmt.Sprintf("Valor entre %s e %s: paga IMT e Imposto do Selo só sobre a parte acima de %s.", domain.FormatEUR(exemptLimit), domain.FormatEUR(partialLimit), domain.FormatEUR(exemptLimit)),
			Ref:  keyIMTHPPYoung,
		})
		if withinNearMiss(price, exemptLimit, p) {
			stillDue := r.dueYoung(price, p).Mul(possibleShare)
			res.NearMiss = &domain.NearMiss{
				Code:      "price_near_full_exemption",
				Text:      fmt.Sprintf("Se o valor de aquisição fosse até %s, a isenção seria total. Com este valor, a parte abrangida pela isenção jovem ainda paga cerca de %s de IMT e Imposto do Selo.", domain.FormatEUR(exemptLimit), domain.FormatEUR(stillDue)),
				Threshold: &exemptLimit,
			}
		}
	}
	if len(buyers) > 1 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "split_between_buyers",
			Text: "Com mais de um comprador, as condições são verificadas para cada um e o imposto é dividido em partes iguais.",
			Ref:  "CIMT art. 9.º n.º 4",
		})
	}
	res.Reasons = append(res.Reasons, domain.Reason{
		Code: "assumes_price_ge_vpt",
		Text: "Estimativa feita com o preço de compra; se o valor patrimonial tributário (VPT) for maior, é esse que conta.",
		Ref:  "CIMT art. 12.º",
	})
	return res
}

// saving is the IMT + IS a single young buyer saves on a property of value v.
func (IMTJovem) saving(v decimal.Decimal, p domain.Params) decimal.Decimal {
	young := p.Brackets(keyIMTHPPYoung)
	if v.GreaterThan(young.ProgressiveLimit()) {
		return decimal.Zero
	}
	imtSaved := domain.RoundCents(p.Brackets(keyIMTHPP).Tax(v)).Sub(domain.RoundCents(young.Tax(v)))
	isSaved := domain.RoundCents(p.Dec(keyISRateAcquisition).Mul(domain.MinDec(v, young.FirstLimit())))
	return imtSaved.Add(isSaved)
}

// dueYoung is the IMT + IS a single young buyer still pays on value v.
func (IMTJovem) dueYoung(v decimal.Decimal, p domain.Params) decimal.Decimal {
	young := p.Brackets(keyIMTHPPYoung)
	excess := domain.MaxDec(v.Sub(young.FirstLimit()), decimal.Zero)
	return domain.RoundCents(young.Tax(v)).Add(domain.RoundCents(p.Dec(keyISRateAcquisition).Mul(excess)))
}

// withinNearMiss reports whether v exceeds threshold by no more than the
// near-miss ratio.
func withinNearMiss(v, threshold decimal.Decimal, p domain.Params) bool {
	ceiling := threshold.Mul(decimal.NewFromInt(1).Add(p.Dec(keyNearMissRatio)))
	return v.GreaterThan(threshold) && v.LessThanOrEqual(ceiling)
}

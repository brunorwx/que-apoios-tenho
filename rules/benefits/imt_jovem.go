package benefits

import (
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
//
// Azores and Madeira: Lei n.º 21/90 raises the IMT escalões by 25 % (AT
// Ofício-Circulado 40129/2026, Tabelas IV and V). No official source says
// whether the IS deduction limit (CIS art. 7.º-A) follows, so the IS part is a
// range between the mainland and the regional limit.
type IMTJovem struct{}

const (
	keyIMTHPP            = "imt.hpp"
	keyIMTHPPYoung       = "imt.hpp_young"
	keyIMTHPPRA          = "imt.hpp_ra"
	keyIMTHPPYoungRA     = "imt.hpp_young_ra"
	keyRegionsRA         = "regions.autonomous_municipalities"
	keyIMTJovemMaxAge    = "imt_jovem.max_age"
	keyIMTJovemLookback  = "imt_jovem.ownership_lookback_years"
	keyISRateAcquisition = "is.rate_property_acquisition"
)

func (IMTJovem) ID() string            { return "imt_jovem" }
func (IMTJovem) Agency() domain.Agency { return domain.AgencyAT }
func (IMTJovem) Mode() domain.Mode     { return domain.ModeApply }

// imtTables are the IMT tables for where the home is, and the range of the IS
// deduction limit (equal unless the home is in an autonomous region).
type imtTables struct {
	hpp, young              domain.BracketTable
	hppKey, youngKey        string
	isLimitLow, isLimitHigh decimal.Decimal
	autonomous              bool
}

func (IMTJovem) tables(h domain.Household, p domain.Params) imtTables {
	t := imtTables{hpp: p.Brackets(keyIMTHPP), young: p.Brackets(keyIMTHPPYoung), hppKey: keyIMTHPP, youngKey: keyIMTHPPYoung}
	t.isLimitLow = t.young.FirstLimit()
	t.isLimitHigh = t.isLimitLow
	if _, ok := p.Lookup(keyRegionsRA, h.Municipality); ok && h.Municipality != "" {
		t.hpp, t.young = p.Brackets(keyIMTHPPRA), p.Brackets(keyIMTHPPYoungRA)
		t.hppKey, t.youngKey = keyIMTHPPRA, keyIMTHPPYoungRA
		t.isLimitHigh = t.young.FirstLimit()
		t.autonomous = true
	}
	return t
}

func (r IMTJovem) Evaluate(h domain.Household, p domain.Params) domain.Result {
	t := r.tables(h, p)
	young := t.young
	exemptLimit := young.FirstLimit()
	partialLimit := young.ProgressiveLimit()

	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Isenção de IMT e Imposto do Selo para jovens (compra de casa)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodOneOff,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Peça a isenção antes da escritura, na declaração de IMT."),
		HowToApply: domain.Link{
			Label: tr(h, "Pedir isenção de IMT e IS (gov.pt)"),
			URL:   "https://www.gov.pt/servicos/pedir-isencao-imt-e-is",
		},
		SourceRefs: []domain.Source{
			p.Source(keyIMTJovemMaxAge),
			p.Source(t.youngKey),
			p.Source(t.hppKey),
			p.Source(keyISRateAcquisition),
		},
	}

	purchase := h.Housing.Purchase
	if h.Housing.Tenure != domain.TenureBuying || purchase == nil {
		res.Reasons = []domain.Reason{{
			Code: "not_buying",
			Text: tr(h, "Só se aplica a quem vai comprar casa para habitação própria e permanente."),
			Ref:  "CIMT art. 9.º n.º 2",
		}}
		return res
	}
	if !purchase.FirstOwnPermanentHome {
		res.Reasons = []domain.Reason{{
			Code: "not_first_home",
			Text: tr(h, "Só se aplica à primeira compra de habitação própria e permanente, sem ter tido casa própria nos últimos %d anos.", p.Int(keyIMTJovemLookback)),
			Ref:  keyIMTJovemLookback,
		}}
		return res
	}
	buyers := h.Buyers()
	if len(buyers) == 0 || purchase.Price.Sign() <= 0 {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_purchase_data", Text: tr(h, "Indique o preço da casa e quem a vai comprar.")}}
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
				Text: tr(h, "%s: quem é dependente para efeitos de IRS no ano da compra não tem direito à isenção.", label),
				Ref:  "CIMT art. 9.º n.º 2",
			})
		case b.AgeOn31Dec <= maxAge:
			eligible++
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_ok",
				Text: tr(h, "%s: tem %d anos a 31 de dezembro (limite: %d anos à data da escritura).", label, b.AgeOn31Dec, maxAge),
				Ref:  keyIMTJovemMaxAge,
			})
		case b.AgeOn31Dec == maxAge+1:
			likely++
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_borderline",
				Text: tr(h, "%s: faz %d anos este ano; só tem direito se a escritura for feita antes do seu aniversário.", label, b.AgeOn31Dec),
				Ref:  keyIMTJovemMaxAge,
			})
		default:
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "buyer_age_above_max",
				Text: tr(h, "%s: tem %d anos; a isenção aplica-se até aos %d anos.", label, b.AgeOn31Dec, maxAge),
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
			Text: tr(h, "O valor de aquisição (%s) é superior a %s, acima do qual não há isenção.", domain.FormatEUR(price), domain.FormatEUR(partialLimit)),
			Ref:  t.youngKey,
		})
		if possibleShare.Sign() > 0 && withinNearMiss(price, partialLimit, p) {
			saving := r.saving(partialLimit, t, t.isLimitHigh, p).Mul(possibleShare)
			res.NearMiss = &domain.NearMiss{
				Code:      "price_near_partial_limit",
				Text:      tr(h, "Se o valor de aquisição fosse até %s, pouparia cerca de %s em IMT e Imposto do Selo.", domain.FormatEUR(partialLimit), domain.FormatEUR(saving)),
				Threshold: &partialLimit,
			}
		}
		return res
	}
	if possibleShare.IsZero() {
		return res
	}

	res.AnnualEUR = domain.Range{
		Min: r.saving(price, t, t.isLimitLow, p).Mul(eligibleShare),
		Max: r.saving(price, t, t.isLimitHigh, p).Mul(possibleShare),
	}.Cents()
	if eligible > 0 {
		res.Status = domain.StatusEligible
	} else {
		res.Status = domain.StatusLikely
	}

	isRate := p.Dec(keyISRateAcquisition)
	hpp := t.hpp
	if t.autonomous {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "autonomous_region",
			Text: tr(h, "Casa nos Açores ou na Madeira: os escalões de IMT são 25 %% mais altos (isenção total até %s).", domain.FormatEUR(exemptLimit)),
			Ref:  t.youngKey,
		})
		if price.GreaterThan(t.isLimitLow) {
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "is_limit_unconfirmed",
				Text: tr(h, "Não encontrámos fonte oficial que diga se o limite do Imposto do Selo também sobe nas Regiões Autónomas; o intervalo cobre o limite do continente (%s) e o regional (%s).", domain.FormatEUR(t.isLimitLow), domain.FormatEUR(t.isLimitHigh)),
				Ref:  "CIS art. 7.º-A",
			})
		}
	}
	switch {
	case hpp.Tax(price).IsZero():
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "imt_exempt_anyway",
			Text: tr(h, "Até %s qualquer comprador já está isento de IMT; o benefício jovem poupa-lhe o Imposto do Selo (%s).", domain.FormatEUR(hpp.FirstLimit()), domain.FormatPct(isRate)),
			Ref:  t.hppKey,
		})
	case price.LessThanOrEqual(exemptLimit):
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "full_exemption",
			Text: tr(h, "Valor até %s: isenção total de IMT e de Imposto do Selo.", domain.FormatEUR(exemptLimit)),
			Ref:  t.youngKey,
		})
	default:
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "partial_exemption",
			Text: tr(h, "Valor entre %s e %s: paga IMT e Imposto do Selo só sobre a parte acima de %s.", domain.FormatEUR(exemptLimit), domain.FormatEUR(partialLimit), domain.FormatEUR(exemptLimit)),
			Ref:  t.youngKey,
		})
		if withinNearMiss(price, exemptLimit, p) {
			stillDue := r.dueYoung(price, t, p).Mul(possibleShare)
			res.NearMiss = &domain.NearMiss{
				Code:      "price_near_full_exemption",
				Text:      tr(h, "Se o valor de aquisição fosse até %s, a isenção seria total. Com este valor, a parte abrangida pela isenção jovem ainda paga cerca de %s de IMT e Imposto do Selo.", domain.FormatEUR(exemptLimit), domain.FormatEUR(stillDue)),
				Threshold: &exemptLimit,
			}
		}
	}
	if len(buyers) > 1 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "split_between_buyers",
			Text: tr(h, "Com mais de um comprador, as condições são verificadas para cada um e o imposto é dividido em partes iguais."),
			Ref:  "CIMT art. 9.º n.º 4",
		})
	}
	res.Reasons = append(res.Reasons, domain.Reason{
		Code: "assumes_price_ge_vpt",
		Text: tr(h, "Estimativa feita com o preço de compra; se o valor patrimonial tributário (VPT) for maior, é esse que conta."),
		Ref:  "CIMT art. 12.º",
	})
	return res
}

// saving is the IMT + IS a single young buyer saves on a property of value v,
// with isLimit as the IS deduction limit.
func (IMTJovem) saving(v decimal.Decimal, t imtTables, isLimit decimal.Decimal, p domain.Params) decimal.Decimal {
	if v.GreaterThan(t.young.ProgressiveLimit()) {
		return decimal.Zero
	}
	imtSaved := domain.RoundCents(t.hpp.Tax(v)).Sub(domain.RoundCents(t.young.Tax(v)))
	isSaved := domain.RoundCents(p.Dec(keyISRateAcquisition).Mul(domain.MinDec(v, isLimit)))
	return imtSaved.Add(isSaved)
}

// dueYoung is the IMT + IS a single young buyer still pays on value v (IS on
// the part above the exemption limit of the young table).
func (IMTJovem) dueYoung(v decimal.Decimal, t imtTables, p domain.Params) decimal.Decimal {
	excess := domain.MaxDec(v.Sub(t.young.FirstLimit()), decimal.Zero)
	return domain.RoundCents(t.young.Tax(v)).Add(domain.RoundCents(p.Dec(keyISRateAcquisition).Mul(excess)))
}

// withinNearMiss reports whether v exceeds threshold by no more than the
// near-miss ratio.
func withinNearMiss(v, threshold decimal.Decimal, p domain.Params) bool {
	ceiling := threshold.Mul(decimal.NewFromInt(1).Add(p.Dec(keyNearMissRatio)))
	return v.GreaterThan(threshold) && v.LessThanOrEqual(ceiling)
}

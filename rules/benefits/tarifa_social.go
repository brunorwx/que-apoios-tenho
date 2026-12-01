package benefits

import (
	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Tarifa social de energia — DL 138-A/2010 (electricity) and DL 101/2011
// (natural gas); attributed automatically by DGEG with AT/SS data.
//
// Electricity: whoever "is or could be" a beneficiary of a qualifying benefit,
// or has household income ≤ base limit + 50 % per member without income
// (incl. the holder, up to 10), with contracted power ≤ 6,9 kVA. Natural gas:
// qualifying benefits only (abono restricted to the 1.º escalão), low
// pressure, ≤ 500 m³/year. Discount = average % of the bill before taxes.
type TarifaSocial struct{}

const (
	keyTSIncomeLimit  = "tarifa_social.income_limit"
	keyTSNoIncomeInc  = "tarifa_social.no_income_member_increase"
	keyTSMaxMembers   = "tarifa_social.max_members"
	keyTSMaxKVA       = "tarifa_social.max_kva"
	keyTSElecDiscount = "tarifa_social.electricity_discount"
	keyTSGasDiscount  = "tarifa_social.gas_discount"
	keyTSTypicalElec  = "tarifa_social.typical_electricity_monthly_discount"
	keyTSTypicalGas   = "tarifa_social.typical_gas_monthly_discount"
	keyTSGasMaxM3     = "tarifa_social.gas_max_m3"
)

// Benefits that qualify for electricity and for gas (DGEG conditions page).
var (
	tsElectricityBenefits = []domain.Benefit{
		domain.BenefitCSI, domain.BenefitRSI, domain.BenefitDesemprego, domain.BenefitAbono, domain.BenefitAbono1,
		domain.BenefitPensaoSocialInvalidez, domain.BenefitPSI, domain.BenefitPensaoSocialVelhice,
	}
	tsGasBenefits = []domain.Benefit{
		domain.BenefitCSI, domain.BenefitRSI, domain.BenefitDesemprego, domain.BenefitAbono1,
		domain.BenefitPensaoSocialInvalidez, domain.BenefitPSI,
	}
)

func (TarifaSocial) ID() string            { return "tarifa_social_energia" }
func (TarifaSocial) Agency() domain.Agency { return domain.AgencyDGEG }
func (TarifaSocial) Mode() domain.Mode     { return domain.ModeAutomatic }

// tsQualification says how a household qualifies.
type tsQualification struct {
	declared bool   // via a benefit the household declared
	computed bool   // via our own abono estimate ("could be a beneficiary")
	income   bool   // via the income route (electricity only)
	reason   string // PT-PT explanation of the route
}

func (q tsQualification) ok() bool { return q.declared || q.computed || q.income }

func (r TarifaSocial) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Tarifa social de energia (eletricidade e gás natural)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Automático: o desconto deve aparecer identificado na fatura."),
		HowToApply: domain.Link{
			Label: tr(h, "É automático: em caso de dúvida contacte a DGEG — Tarifa Social"),
			URL:   "https://www.dgeg.gov.pt/pt/areas-transversais/politicas-de-protecao-ao-consumidor-de-energia/tarifa-social-de-energia/",
		},
		SourceRefs: []domain.Source{p.Source(keyTSIncomeLimit), p.Source(keyTSElecDiscount), p.Source(keyTSGasDiscount)},
	}
	if len(h.Adults) == 0 {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "no_adults", Text: tr(h, "Indique os adultos do agregado.")}}
		return res
	}

	elecQ := r.qualifyElectricity(h, p)
	gasQ := r.qualifyGas(h, p)
	total := zeroRange()
	certain := true

	// Electricity.
	kva := h.Energy.ContractedPowerKVA
	maxKVA := p.Dec(keyTSMaxKVA)
	switch {
	case !elecQ.ok():
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "electricity_not_qualified",
			Text: tr(h, "Eletricidade: não recebe nenhuma das prestações que dão acesso e o rendimento anual (cerca de %s) é superior ao limite de %s para o seu agregado.", domain.FormatEUR(householdIncome(h, p.Dec(keyCatBGlobal))), domain.FormatEUR(r.incomeLimit(h, p))),
			Ref:  keyTSIncomeLimit,
		})
		if limit := r.incomeLimit(h, p); withinNearMiss(householdIncome(h, p.Dec(keyCatBGlobal)), limit, p) {
			res.NearMiss = &domain.NearMiss{
				Code:      "income_near_limit",
				Text:      tr(h, "Com um rendimento anual do agregado até %s teria direito à tarifa social de eletricidade.", domain.FormatEUR(limit)),
				Threshold: &limit,
			}
		}
	case kva != nil && kva.GreaterThan(maxKVA):
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "power_above_limit",
			Text: tr(h, "Eletricidade: a potência contratada (%s kVA) é superior a %s kVA.", kva.String(), maxKVA.String()),
			Ref:  keyTSMaxKVA,
		})
		res.NearMiss = &domain.NearMiss{
			Code:      "reduce_power",
			Text:      tr(h, "Se reduzir a potência contratada para %s kVA ou menos, passa a ter direito à tarifa social de eletricidade.", maxKVA.String()),
			Threshold: &maxKVA,
		}
	default:
		total = total.Add(r.estimate(h.Energy.MonthlyElectricityBill, keyTSElecDiscount, keyTSTypicalElec, p))
		certain = certain && elecQ.declared && kva != nil
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "electricity_eligible",
			Text: tr(h, "Eletricidade: %s; desconto médio de %s na fatura (sem taxas e impostos), mais isenção do IEC.", elecQ.reason, domain.FormatPct(p.Dec(keyTSElecDiscount))),
			Ref:  keyTSElecDiscount,
		})
		if kva == nil {
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "power_unknown",
				Text: tr(h, "Confirme na fatura que a potência contratada é até %s kVA.", maxKVA.String()),
				Ref:  keyTSMaxKVA,
			})
		}
	}

	// Natural gas.
	if h.Energy.HasNaturalGas {
		if gasQ.ok() {
			total = total.Add(r.estimate(h.Energy.MonthlyGasBill, keyTSGasDiscount, keyTSTypicalGas, p))
			certain = certain && gasQ.declared
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "gas_eligible",
				Text: tr(h, "Gás natural: %s; desconto médio de %s (baixa pressão, consumo até %s m³ por ano).", gasQ.reason, domain.FormatPct(p.Dec(keyTSGasDiscount)), p.Dec(keyTSGasMaxM3).String()),
				Ref:  keyTSGasDiscount,
			})
		} else {
			res.Reasons = append(res.Reasons, domain.Reason{
				Code: "gas_not_qualified",
				Text: tr(h, "Gás natural: só tem direito quem recebe CSI, RSI, prestações de desemprego, abono de família do 1.º escalão ou pensão social de invalidez / complemento da PSI."),
			})
		}
	}

	if total.IsZero() {
		return res
	}
	res.AnnualEUR = total.Whole()
	if certain {
		res.Status = domain.StatusEligible
	} else {
		res.Status = domain.StatusLikely
	}
	res.Reasons = append(res.Reasons, domain.Reason{
		Code: "automatic_check",
		Text: tr(h, "É automático. Se não vê o desconto na fatura, peça um comprovativo à Segurança Social ou às Finanças e entregue-o ao seu comercializador; em caso de dúvida, contacte a DGEG."),
	})
	return res
}

// incomeLimit is the household's income limit for the electricity route.
func (TarifaSocial) incomeLimit(h domain.Household, p domain.Params) decimal.Decimal {
	noIncome := 0
	for _, a := range h.Adults {
		if personIncome(a, p.Dec(keyCatBGlobal)).Sign() <= 0 {
			noIncome++
		}
	}
	noIncome += len(h.Children)
	if maxMembers := p.Int(keyTSMaxMembers); noIncome > maxMembers {
		noIncome = maxMembers
	}
	inc := p.Dec(keyTSNoIncomeInc).Mul(decimal.NewFromInt(int64(noIncome)))
	return p.Dec(keyTSIncomeLimit).Mul(decimal.NewFromInt(1).Add(inc))
}

func (r TarifaSocial) qualifyElectricity(h domain.Household, p domain.Params) tsQualification {
	for _, b := range tsElectricityBenefits {
		if h.Receives(b) {
			return tsQualification{declared: true, reason: tr(h, "recebe uma prestação que dá acesso")}
		}
	}
	if best, _, ok := AbonoEscalao(h, p); ok && best <= len(Abono{}.limits(p)) {
		return tsQualification{computed: true, reason: tr(h, "pode ter direito a abono de família, que dá acesso")}
	}
	if householdIncome(h, p.Dec(keyCatBGlobal)).LessThanOrEqual(r.incomeLimit(h, p)) {
		return tsQualification{income: true, reason: tr(h, "o rendimento anual do agregado está abaixo do limite de %s", domain.FormatEUR(r.incomeLimit(h, p)))}
	}
	return tsQualification{}
}

func (TarifaSocial) qualifyGas(h domain.Household, p domain.Params) tsQualification {
	for _, b := range tsGasBenefits {
		if h.Receives(b) {
			return tsQualification{declared: true, reason: tr(h, "recebe uma prestação que dá acesso")}
		}
	}
	if best, _, ok := AbonoEscalao(h, p); ok && best == 1 {
		return tsQualification{computed: true, reason: tr(h, "pode ter direito a abono de família do 1.º escalão, que dá acesso")}
	}
	return tsQualification{}
}

// estimate is the yearly discount: from the user's bill when given, otherwise
// from ERSE's typical example; widened by the model margin.
func (TarifaSocial) estimate(bill *decimal.Decimal, discountKey, typicalKey string, p domain.Params) domain.Range {
	monthly := p.Dec(typicalKey)
	if bill != nil && bill.Sign() > 0 {
		monthly = bill.Mul(p.Dec(discountKey))
	}
	low, high := incomeBand(annual(monthly, p), bill == nil, p)
	if bill != nil {
		low = annual(monthly, p).Mul(decimal.NewFromInt(1).Sub(p.Dec(keyEstimateMargin)))
	}
	return domain.Range{Min: low, Max: high}
}

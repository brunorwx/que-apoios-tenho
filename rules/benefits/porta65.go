package benefits

import (
	"strconv"

	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Porta 65 Jovem — DL 308/2007 and Portaria 277-A/2010 as amended by Portaria
// 238/2024/1 (IHRU, apply).
//
// Young people aged 18–35 (in a couple, one may be up to 37) renting their
// permanent home. Requirements (art. 7.º): gross monthly income (RM) ≤ 4 × RMR;
// rent ≤ 60 % of RM; RM corrected by the adult-equivalent scale (art. 5.º
// n.º 3) ≤ 4 × RMMG; typology adequate to the household (Quadro III) unless the
// rent fits the adequate typology's RMR.
//
// Monthly subsidy = Quadro I percentage × min(rent, RMR). The percentage comes
// from the escalão given by the Quadro V points (A household + B effort + C
// income + D rent proportionality). Art. 13.º majorações for dependents or
// disability (and single parents) are applied both multiplicatively (low end)
// and additively (high end) because the text is ambiguous. The art. 13.º n.º 1
// location increase (historic area/ARU 20 %, interior 10 %) is added when the
// user says where the home is; "unknown" ranges from none to the largest. RM
// uses last year's income, so the current income ± margin is a proxy.
type Porta65Jovem struct{}

const (
	keyP65MinAge       = "porta65.min_age"
	keyP65MaxAge       = "porta65.max_age"
	keyP65CoupleMaxAge = "porta65.couple_max_age"
	keyP65RMMGFactor   = "porta65.income_rmmg_factor"
	keyP65RMRFactor    = "porta65.income_rmr_factor"
	keyP65MaxEffort    = "porta65.max_effort_rate"
	keyP65CatBFactor   = "porta65.cat_b_factor"
	keyP65IncomeMonths = "porta65.income_months"
	keyP65RMR          = "porta65.rmr"
	keyP65Rates        = "porta65.support_rates"
	keyP65Equivalence  = "porta65.equivalence_scale"
	keyP65Points       = "porta65.points"
	keyP65Majoracoes   = "porta65.majoracoes"
	keyP65LocationMaj  = "porta65.location_majoracoes"
	keyP65Typology     = "porta65.typology_by_persons"

	p65EquivRow  = "weights"
	p65TypRow    = "max"
	p65MajOneRow = "one_dependent_or_disability"
	p65MajTwoRow = "two_or_more_dependents"
)

// Column indexes of the Porta 65 lookups.
const (
	eqFirstAdult = iota
	eqOtherAdult
	eqDependent
	eqDisability
	eqMonoDependent
)

const (
	ptCap = iota
	ptMax
	ptPerUnit
)

const (
	dHalf = iota
	dMax
	dSlope
)

const (
	majIncrease = iota
	majMonoExtra
)

const p65FirstYearCol = 0

func (Porta65Jovem) ID() string            { return "porta65_jovem" }
func (Porta65Jovem) Agency() domain.Agency { return domain.AgencyIHRU }
func (Porta65Jovem) Mode() domain.Mode     { return domain.ModeApply }

// p65Outcome is the evaluation at one income level.
type p65Outcome struct {
	ok              bool
	reason          domain.Reason
	nearMiss        *domain.NearMiss
	points          decimal.Decimal
	escalao         int
	pct             decimal.Decimal // base Quadro I percentage
	pctLow, pctHigh decimal.Decimal // with majorações (×, +)
	base            decimal.Decimal // min(rent, RMR)
}

func (r Porta65Jovem) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Porta 65 Jovem (apoio à renda)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Candidatura no Portal da Habitação; o apoio dura 12 meses e renova-se por candidatura anual (máximo 5 anos)."),
		HowToApply: domain.Link{
			Label: tr(h, "Candidatar-se no Portal da Habitação (Porta 65 Jovem)"),
			URL:   "https://www.portaldahabitacao.pt/web/guest/porta-65-jovem",
		},
		SourceRefs: []domain.Source{p.Source(keyP65Points), p.Source(keyP65Rates), p.Source(keyP65RMR), p.Source(keyP65Equivalence)},
	}
	rent := h.Housing.Rent
	if h.Housing.Tenure != domain.TenureRenting || rent == nil || rent.Monthly.Sign() <= 0 {
		res.Reasons = []domain.Reason{{Code: "not_renting", Text: tr(h, "Só se aplica a quem arrenda (ou vai arrendar) a casa onde vive."), Ref: "DL 308/2007"}}
		return res
	}
	if reason, ok := r.agesOK(h, p); !ok {
		res.Reasons = []domain.Reason{reason}
		return res
	}
	if rent.Typology == nil || h.Municipality == "" {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_location", Text: tr(h, "Indique o concelho e a tipologia (T0–T5) da casa para calcular a renda máxima de referência.")}}
		return res
	}
	rmr, ok := lookupCol(p, keyP65RMR, h.Municipality, *rent.Typology)
	if !ok {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "unknown_municipality", Text: tr(h, "Não encontrámos a renda máxima de referência para %q, T%d.", h.Municipality, *rent.Typology), Ref: keyP65RMR}}
		return res
	}
	if reason, ok := r.typologyOK(h, rent, p); !ok {
		res.Reasons = []domain.Reason{reason}
		return res
	}

	income := householdIncome(h, p.Dec(keyP65CatBFactor))
	low, high := incomeBand(income, true, p) // RM uses last year's income
	outcomes := []p65Outcome{
		r.evaluateAt(h, rent.Monthly, rmr, low, p),
		r.evaluateAt(h, rent.Monthly, rmr, high, p),
	}
	mid := r.evaluateAt(h, rent.Monthly, rmr, income, p)

	if !outcomes[0].ok && !outcomes[1].ok {
		res.Reasons = []domain.Reason{mid.reason}
		res.NearMiss = mid.nearMiss
		return res
	}

	lo, hi := decimal.Zero, decimal.Zero
	anyFail := false
	for i, o := range outcomes {
		if !o.ok {
			anyFail = true
			continue
		}
		vLo, vHi := annual(o.base.Mul(o.pctLow), p), annual(o.base.Mul(o.pctHigh), p)
		if i == 0 || lo.IsZero() || vLo.LessThan(lo) {
			lo = vLo
		}
		if vHi.GreaterThan(hi) {
			hi = vHi
		}
	}
	if anyFail {
		lo = decimal.Zero
	}
	res.AnnualEUR = domain.Range{Min: lo, Max: hi}.Cents()
	res.Status = domain.StatusLikely

	shown := mid
	if !shown.ok {
		shown = outcomes[0]
		if !shown.ok {
			shown = outcomes[1]
		}
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "rmr",
			Text: tr(h, "Renda máxima de referência para T%d em %s: %s; o apoio incide sobre %s.", *rent.Typology, h.Municipality, domain.FormatEUR(rmr), domain.FormatEUR(shown.base)),
			Ref:  keyP65RMR,
		},
		domain.Reason{
			Code: "points",
			Text: tr(h, "Pontuação estimada da candidatura: %s pontos → %d.º escalão, %s da renda no 1.º ano (desce nos anos seguintes).", shown.points.Round(0).String(), shown.escalao, domain.FormatPct(shown.pct)),
			Ref:  keyP65Points,
		},
	)
	if r.majoracao(h, p).Sign() > 0 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "majoracao",
			Text: tr(h, "Tem majoração por dependentes ou deficiência (e monoparentalidade, se for o caso) sobre a percentagem do apoio."),
			Ref:  keyP65Majoracoes,
		})
	}
	res.Reasons = append(res.Reasons, r.locationReason(h, rent, p))
	res.Reasons = append(res.Reasons, domain.Reason{
		Code: "competitive",
		Text: tr(h, "As candidaturas são aprovadas por pontuação até ao limite do orçamento."),
	})
	if h.Receives(domain.BenefitApoioRenda) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "not_cumulative",
			Text: tr(h, "O Porta 65 não se acumula com outros apoios públicos à habitação; o apoio extraordinário à renda é reduzido pelo valor do Porta 65."),
		})
	}
	return res
}

// evaluateAt checks the income-dependent requirements and scores the
// candidacy for one annual household income.
func (r Porta65Jovem) evaluateAt(h domain.Household, rent, rmr, annualIncome decimal.Decimal, p domain.Params) p65Outcome {
	rm := annualIncome.Div(p.Dec(keyP65IncomeMonths))
	equiv := r.equivalence(h, p)
	rmc := rm.Div(equiv)
	rmmgLimit := p.Dec(keyRMMG).Mul(p.Dec(keyP65RMMGFactor))
	rmrLimit := rmr.Mul(p.Dec(keyP65RMRFactor))
	maxEffort := p.Dec(keyP65MaxEffort)

	switch {
	case rm.GreaterThan(rmrLimit):
		o := p65Outcome{reason: domain.Reason{
			Code: "income_above_rmr_limit",
			Text: tr(h, "O rendimento mensal do agregado (cerca de %s) é superior a %s × a renda máxima de referência (%s).", domain.FormatEUR(rm), p.Dec(keyP65RMRFactor), domain.FormatEUR(rmrLimit)),
			Ref:  keyP65RMRFactor,
		}}
		if withinNearMiss(rm, rmrLimit, p) {
			o.nearMiss = &domain.NearMiss{Code: "income_near_limit", Text: tr(h, "Com um rendimento mensal até %s teria acesso ao Porta 65 Jovem.", domain.FormatEUR(rmrLimit)), Threshold: &rmrLimit}
		}
		return o
	case rmc.GreaterThan(rmmgLimit):
		o := p65Outcome{reason: domain.Reason{
			Code: "income_above_limit",
			Text: tr(h, "O rendimento mensal corrigido (cerca de %s, a dividir por %s pessoas-equivalentes) é superior a %s × o salário mínimo (%s).", domain.FormatEUR(rmc), equiv.String(), p.Dec(keyP65RMMGFactor), domain.FormatEUR(rmmgLimit)),
			Ref:  keyP65RMMGFactor,
		}}
		if withinNearMiss(rmc, rmmgLimit, p) {
			t := rmmgLimit.Mul(equiv)
			o.nearMiss = &domain.NearMiss{Code: "income_near_limit", Text: tr(h, "Com um rendimento mensal do agregado até %s teria acesso ao Porta 65 Jovem.", domain.FormatEUR(t)), Threshold: &t}
		}
		return o
	case rm.IsZero() || rent.Div(rm).GreaterThan(maxEffort):
		return p65Outcome{reason: domain.Reason{
			Code: "rent_above_effort_limit",
			Text: tr(h, "A renda (%s) é superior a %s do rendimento mensal bruto (%s).", domain.FormatEUR(rent), domain.FormatPct(maxEffort), domain.FormatEUR(rm.Mul(maxEffort))),
			Ref:  keyP65MaxEffort,
		}}
	}

	points := r.points(h, rent, rmr, rm, p)
	escalao := r.escalao(points, p)
	pct, _ := lookupCol(p, keyP65Rates, strconv.Itoa(escalao), p65FirstYearCol)
	inc := r.majoracao(h, p)
	locLow, locHigh := r.locationIncrease(h.Housing.Rent, p)
	return p65Outcome{
		ok:      true,
		points:  points,
		escalao: escalao,
		pct:     pct,
		pctLow:  pct.Mul(decimal.NewFromInt(1).Add(inc).Add(locLow)),
		pctHigh: pct.Add(inc).Add(locHigh),
		base:    domain.MinDec(rent, rmr),
	}
}

func (Porta65Jovem) equivalence(h domain.Household, p domain.Params) decimal.Decimal {
	w, _ := p.Lookup(keyP65Equivalence, p65EquivRow)
	e := w[eqFirstAdult]
	e = e.Add(w[eqOtherAdult].Mul(decimal.NewFromInt(int64(len(h.Adults) - 1))))
	e = e.Add(w[eqDependent].Mul(decimal.NewFromInt(int64(len(h.Children)))))
	e = e.Add(w[eqDisability].Mul(decimal.NewFromInt(int64(h.DisabledCount()))))
	return e
}

// points implements Quadro V (A + B + C + D).
func (r Porta65Jovem) points(h domain.Household, rent, rmr, rm decimal.Decimal, p domain.Params) decimal.Decimal {
	w, _ := p.Lookup(keyP65Equivalence, p65EquivRow)
	pts := p.LookupAll(keyP65Points)

	// A — household size and composition.
	aVal := r.equivalence(h, p)
	if h.SingleParent {
		aVal = aVal.Add(w[eqMonoDependent].Mul(decimal.NewFromInt(int64(len(h.Children)))))
	}
	a := pts["A"]
	pa := a[ptMax]
	if aVal.LessThan(a[ptCap]) {
		pa = aVal.Mul(a[ptPerUnit])
	}

	// B — effort rate proportionality (TER / TEM), capped.
	bMax := pts["B"][0]
	// One division only, so exact ratios (e.g. 50 points) stay exact.
	pb := domain.MinDec(bMax, rent.Mul(bMax).Div(rm.Mul(p.Dec(keyP65MaxEffort))))

	// C — monthly income bands in multiples of the RMA (= RMR).
	pc := decimal.Zero
	limits, cpts := pts["C_LIMITS"], pts["C_POINTS"]
	for i, l := range limits {
		lim := rmr.Mul(l)
		last := i == len(limits)-1
		if rm.LessThan(lim) || (last && rm.LessThanOrEqual(lim)) {
			pc = cpts[i]
			break
		}
	}

	// D — rent proportionality.
	d := pts["D"]
	pd := d[dMax]
	if rent.GreaterThan(rmr.Mul(d[dHalf])) {
		// (1 − rent/RMR) × max × slope, with a single division.
		pd = domain.MaxDec(decimal.Zero, rmr.Sub(rent).Mul(d[dMax]).Mul(d[dSlope]).Div(rmr))
	}
	return pa.Add(pb).Add(pc).Add(pd)
}

// escalao maps points to Quadro I escalões (1-based).
func (Porta65Jovem) escalao(points decimal.Decimal, p domain.Params) int {
	thresholds := p.LookupAll(keyP65Points)["ESCALOES"]
	for i, t := range thresholds {
		if points.GreaterThanOrEqual(t) {
			return i + 1
		}
	}
	return len(thresholds) + 1
}

// majoracao returns the art. 13.º n.º 2 increase (0 if none).
func (Porta65Jovem) majoracao(h domain.Household, p domain.Params) decimal.Decimal {
	var row string
	switch {
	case len(h.Children) > 1:
		row = p65MajTwoRow
	case len(h.Children) == 1 || h.DisabledCount() > 0:
		row = p65MajOneRow
	default:
		return decimal.Zero
	}
	m, _ := p.Lookup(keyP65Majoracoes, row)
	inc := m[majIncrease]
	if h.SingleParent && len(h.Children) > 0 {
		inc = inc.Add(m[majMonoExtra])
	}
	return inc
}

// locationIncrease returns the art. 13.º n.º 1 increase range for where the
// home is: none if not in a covered area or not answered, the area's increase
// when known, and none to the largest when the user doesn't know.
func (Porta65Jovem) locationIncrease(rent *domain.Rent, p domain.Params) (low, high decimal.Decimal) {
	if rent == nil {
		return decimal.Zero, decimal.Zero
	}
	switch rent.Area {
	case domain.RentAreaHistoric, domain.RentAreaInterior:
		v, _ := lookupCol(p, keyP65LocationMaj, string(rent.Area), majIncrease)
		return v, v
	case domain.RentAreaUnknown:
		highest := decimal.Zero
		for _, row := range p.LookupAll(keyP65LocationMaj) {
			highest = domain.MaxDec(highest, row[majIncrease])
		}
		return decimal.Zero, highest
	default:
		return decimal.Zero, decimal.Zero
	}
}

// locationReason explains the location increase, or how to get it.
func (r Porta65Jovem) locationReason(h domain.Household, rent *domain.Rent, p domain.Params) domain.Reason {
	historic, _ := lookupCol(p, keyP65LocationMaj, string(domain.RentAreaHistoric), majIncrease)
	interior, _ := lookupCol(p, keyP65LocationMaj, string(domain.RentAreaInterior), majIncrease)
	switch rent.Area {
	case domain.RentAreaHistoric:
		return domain.Reason{Code: "location_historic", Text: tr(h, "Casa em zona histórica, ARU ou área crítica de recuperação: a percentagem do apoio sobe %s.", domain.FormatPct(historic)), Ref: keyP65LocationMaj}
	case domain.RentAreaInterior:
		return domain.Reason{Code: "location_interior", Text: tr(h, "Casa numa zona do interior com apoio à interioridade: a percentagem do apoio sobe %s.", domain.FormatPct(interior)), Ref: keyP65LocationMaj}
	case domain.RentAreaUnknown:
		return domain.Reason{Code: "location_unknown", Text: tr(h, "Se a casa ficar numa zona histórica ou ARU (+%s) ou numa zona do interior (+%s), o apoio sobe; o intervalo inclui essa possibilidade. A câmara municipal sabe dizer-lhe.", domain.FormatPct(historic), domain.FormatPct(interior)), Ref: keyP65LocationMaj}
	case domain.RentAreaNone:
		return domain.Reason{Code: "location_none", Text: tr(h, "Indicou que a casa não fica numa zona com acréscimo por localização."), Ref: keyP65LocationMaj}
	default:
		return domain.Reason{Code: "location_not_asked", Text: tr(h, "Casas em zonas históricas, ARU (+%s) ou no interior (+%s) têm um acréscimo que aqui não contamos.", domain.FormatPct(historic), domain.FormatPct(interior)), Ref: keyP65LocationMaj}
	}
}

// typologyOK applies Quadro III: the typology must be adequate to the number
// of persons (one more with a disability ≥ 60 %), or the rent must fit the
// adequate typology's RMR (DL 308/2007 art. 7.º n.º 5).
func (Porta65Jovem) typologyOK(h domain.Household, rent *domain.Rent, p domain.Params) (domain.Reason, bool) {
	table, _ := p.Lookup(keyP65Typology, p65TypRow)
	persons := len(h.Adults) + len(h.Children)
	idx := min(max(persons, 1), len(table)) - 1
	adequate := int(table[idx].IntPart())
	if h.DisabledCount() > 0 {
		adequate++
	}
	if *rent.Typology <= adequate {
		return domain.Reason{}, true
	}
	if rmrAdequate, ok := lookupCol(p, keyP65RMR, h.Municipality, adequate); ok && rent.Monthly.LessThanOrEqual(rmrAdequate) {
		return domain.Reason{}, true
	}
	return domain.Reason{
		Code: "typology_too_large",
		Text: tr(h, "Para %d pessoa(s) a tipologia adequada vai até T%d; uma casa maior só é aceite se a renda couber na renda máxima dessa tipologia.", persons, adequate),
		Ref:  keyP65Typology,
	}, false
}

// agesOK checks the age rule: every adult 18–35, or a couple where one is up
// to 37 and the other up to 35.
func (Porta65Jovem) agesOK(h domain.Household, p domain.Params) (domain.Reason, bool) {
	if len(h.Adults) == 0 {
		return domain.Reason{Code: "no_adults", Text: tr(h, "Indique os adultos do agregado.")}, false
	}
	minAge, maxAge, coupleMax := p.Int(keyP65MinAge), p.Int(keyP65MaxAge), p.Int(keyP65CoupleMaxAge)
	over := 0
	for _, a := range h.Adults {
		switch {
		case a.AgeOn31Dec < minAge:
			return domain.Reason{Code: "age_below_min", Text: tr(h, "Os candidatos têm de ter pelo menos %d anos.", minAge), Ref: keyP65MinAge}, false
		case a.AgeOn31Dec > coupleMax:
			return domain.Reason{Code: "age_above_max", Text: tr(h, "O Porta 65 Jovem é para jovens até aos %d anos (num casal, um pode ter até %d).", maxAge, coupleMax), Ref: keyP65MaxAge}, false
		case a.AgeOn31Dec > maxAge:
			over++
		}
	}
	if over > 0 && (!h.IsCouple() || over != 1) {
		return domain.Reason{Code: "age_above_max", Text: tr(h, "O Porta 65 Jovem é para jovens até aos %d anos (num casal, um pode ter até %d).", maxAge, coupleMax), Ref: keyP65MaxAge}, false
	}
	return domain.Reason{}, true
}

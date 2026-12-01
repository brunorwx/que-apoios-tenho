package benefits

import (
	"fmt"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Garantia pública — crédito habitação jovem. Decreto-Lei n.º 44/2024 (State
// guarantee to banks; apply through a participating bank).
//
// First acquisition of a permanent own home; every borrower aged 18–35 with
// income not above the 8.º IRS escalão and owning no residential property;
// transaction value ≤ 450 000 €; the State guarantees up to 15 % of the value
// so the bank can lend 100 %. Contracts only until the deadline date. It is a
// guarantee, not a payment: the estimate is 0 € and the reasons state the
// guaranteed amount.
type GarantiaPublica struct{}

const (
	keyGPMinAge   = "garantia_publica.min_age"
	keyGPMaxAge   = "garantia_publica.max_age"
	keyGPMaxPrice = "garantia_publica.max_price"
	keyGPMaxShare = "garantia_publica.max_share"
	keyGPIncome   = "garantia_publica.income_limit"
	keyGPDeadline = "garantia_publica.contract_deadline"
)

func (GarantiaPublica) ID() string            { return "garantia_publica_habitacao" }
func (GarantiaPublica) Agency() domain.Agency { return domain.AgencyBanks }
func (GarantiaPublica) Mode() domain.Mode     { return domain.ModeApply }

func (r GarantiaPublica) Evaluate(h domain.Household, p domain.Params) domain.Result {
	deadline := p.Date(keyGPDeadline)
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      "Garantia pública no crédito à habitação para jovens",
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodOneOff,
		AnnualEUR: zeroRange(),
		Deadline:  fmt.Sprintf("Só para contratos de crédito celebrados até %s. O Orçamento do Estado para 2027 prevê prolongar, mas ainda não está publicado.", deadline.Format("02/01/2006")),
		HowToApply: domain.Link{
			Label: "Pedir no banco ao contratar o crédito (bancos aderentes: Despacho n.º 14916/2024)",
			URL:   "https://www.portugal.gov.pt/pt/gc24/comunicacao/noticia?i=garantia-publica-o-que-e-e-como-funciona",
		},
		SourceRefs: []domain.Source{p.Source(keyGPMaxPrice), p.Source(keyGPDeadline), p.Source(keyGPIncome)},
	}
	if h.Year > deadline.Year() {
		res.Reasons = []domain.Reason{{Code: "deadline_passed", Text: fmt.Sprintf("A medida abrangia contratos até %s.", deadline.Format("02/01/2006")), Ref: keyGPDeadline}}
		return res
	}
	purchase := h.Housing.Purchase
	if h.Housing.Tenure != domain.TenureBuying || purchase == nil {
		res.Reasons = []domain.Reason{{Code: "not_buying", Text: "Só se aplica a quem vai comprar casa para habitação própria e permanente com crédito.", Ref: "DL 44/2024 art. 2.º"}}
		return res
	}
	if !purchase.FirstOwnPermanentHome {
		res.Reasons = []domain.Reason{{Code: "not_first_home", Text: "Só para a primeira compra de habitação própria e permanente, sem ser proprietário de outra casa.", Ref: "DL 44/2024 art. 2.º c)"}}
		return res
	}
	buyers := h.Buyers()
	if len(buyers) == 0 || purchase.Price.Sign() <= 0 {
		res.Status = domain.StatusNeedMoreInfo
		res.Reasons = []domain.Reason{{Code: "missing_purchase_data", Text: "Indique o preço da casa e quem a vai comprar."}}
		return res
	}

	maxPrice := p.Dec(keyGPMaxPrice)
	if purchase.Price.GreaterThan(maxPrice) {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "price_above_limit",
			Text: fmt.Sprintf("O valor da casa (%s) é superior ao limite de %s.", domain.FormatEUR(purchase.Price), domain.FormatEUR(maxPrice)),
			Ref:  keyGPMaxPrice,
		})
		if withinNearMiss(purchase.Price, maxPrice, p) {
			res.NearMiss = &domain.NearMiss{
				Code:      "price_near_limit",
				Text:      fmt.Sprintf("Com uma casa até %s poderia pedir a garantia pública (financiamento até 100 %%).", domain.FormatEUR(maxPrice)),
				Threshold: &maxPrice,
			}
		}
		return res
	}

	// Every borrower must meet the conditions.
	minAge, maxAge := p.Int(keyGPMinAge), p.Int(keyGPMaxAge)
	incomeLimit := p.Dec(keyGPIncome)
	likely := false
	for _, b := range buyers {
		label := adultLabel(h, b.ID)
		income := personIncome(b, p.Dec(keyCatBGlobal))
		switch {
		case b.AgeOn31Dec < minAge:
			res.Reasons = append(res.Reasons, domain.Reason{Code: "buyer_age_below_min", Text: fmt.Sprintf("%s: os mutuários têm de ter pelo menos %d anos.", label, minAge), Ref: keyGPMinAge})
			return res
		case b.AgeOn31Dec > maxAge+1:
			res.Reasons = append(res.Reasons, domain.Reason{Code: "buyer_age_above_max", Text: fmt.Sprintf("%s: tem %d anos; todos os mutuários têm de ter até %d anos.", label, b.AgeOn31Dec, maxAge), Ref: keyGPMaxAge})
			return res
		case b.AgeOn31Dec == maxAge+1:
			likely = true
			res.Reasons = append(res.Reasons, domain.Reason{Code: "buyer_age_borderline", Text: fmt.Sprintf("%s: faz %d anos este ano; só conta se assinar o crédito antes do aniversário.", label, b.AgeOn31Dec), Ref: keyGPMaxAge})
		case income.GreaterThan(incomeLimit):
			res.Reasons = append(res.Reasons, domain.Reason{Code: "buyer_income_above_limit", Text: fmt.Sprintf("%s: o rendimento (cerca de %s) ultrapassa o 8.º escalão do IRS (%s).", label, domain.FormatEUR(income), domain.FormatEUR(incomeLimit)), Ref: keyGPIncome})
			return res
		default:
			res.Reasons = append(res.Reasons, domain.Reason{Code: "buyer_ok", Text: fmt.Sprintf("%s: %d anos e rendimento dentro do limite.", label, b.AgeOn31Dec), Ref: keyGPMaxAge})
		}
	}

	guaranteed := domain.RoundCents(purchase.Price.Mul(p.Dec(keyGPMaxShare)))
	res.Status = domain.StatusEligible
	if likely {
		res.Status = domain.StatusLikely
	}
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "guarantee_amount",
			Text: fmt.Sprintf("O Estado pode garantir até %s (%s do valor), para o banco financiar até 100 %% — não é dinheiro recebido, é a entrada que deixa de precisar.", domain.FormatEUR(guaranteed), domain.FormatPct(p.Dec(keyGPMaxShare))),
			Ref:  keyGPMaxShare,
		},
		domain.Reason{
			Code: "bank_decides",
			Text: "O banco continua a avaliar o risco e a taxa de esforço; ter direito à garantia não obriga o banco a emprestar.",
		},
	)
	return res
}

package benefits

import (
	"github.com/shopspring/decimal"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// Creche Feliz (gratuitidade das creches) — Lei n.º 2/2022; Portaria n.º
// 198/2022 (Segurança Social).
//
// Free creche for every child born on or after 1 September 2021 who attends a
// creche in the cooperation network, or a private creche that joined the
// measure when there is no free place nearby. Creche is for children up to 3
// (Portaria 262/2011 art. 3.º). Everything is covered (meals, enrolment,
// extended hours). Segurança Social pays the creche a value per child/month
// that fully replaces the family's fee (Portaria 198/2022 art. 5.º); that
// value is the estimate. Not income-tested. A place depends on availability,
// hence "likely".
type CrecheFeliz struct{}

const (
	keyCFMonthly  = "creche_feliz.monthly_value"
	keyCFMaxAge   = "creche_feliz.max_age"
	keyCFBornFrom = "creche_feliz.born_from"
)

func (CrecheFeliz) ID() string            { return "creche_feliz" }
func (CrecheFeliz) Agency() domain.Agency { return domain.AgencySS }
func (CrecheFeliz) Mode() domain.Mode     { return domain.ModeApply }

func (r CrecheFeliz) Evaluate(h domain.Household, p domain.Params) domain.Result {
	res := domain.Result{
		RuleID:    r.ID(),
		Name:      tr(h, "Creche Feliz (creche gratuita)"),
		Agency:    r.Agency(),
		Mode:      r.Mode(),
		Status:    domain.StatusNotEligible,
		Period:    domain.PeriodAnnual,
		AnnualEUR: zeroRange(),
		Deadline:  tr(h, "Os pedidos de vaga são feitos só online, no Portal da Segurança Social. Peça cedo: as vagas dependem da disponibilidade e há prioridades."),
		HowToApply: domain.Link{
			Label: tr(h, "Pesquisar vagas e pedir creche no Portal da Segurança Social (Creche Feliz)"),
			URL:   "https://www.seg-social.pt/ptss/pssd/menu/momento-filhos/momento-durante-crescimento/creche-feliz",
		},
		SourceRefs: []domain.Source{p.Source(keyCFBornFrom), p.Source(keyCFMonthly), p.Source(keyCFMaxAge)},
	}
	maxAge := p.Int(keyCFMaxAge)
	bornFromDate := p.Date(keyCFBornFrom)
	bornFrom := bornFromDate.Year()
	bornFromText := domain.FormatDate(bornFromDate)
	monthly := p.Dec(keyCFMonthly)
	year := annual(monthly, p)

	total := zeroRange()
	var counted, lastYear, maybeTooOld int
	for _, c := range h.Children {
		if !c.Creche || c.Age < 0 || c.Age > maxAge {
			continue
		}
		// A child aged a on 31 Dec was born in Year − a, or Year − a − 1 if the
		// birthday is still to come; the earliest possible birth year decides.
		earliest := h.Year - c.Age - 1
		switch {
		case earliest < bornFrom && h.Year-c.Age < bornFrom:
			continue // born before the cut-off for sure
		case earliest < bornFrom:
			maybeTooOld++
			total = total.Add(domain.Range{Min: decimal.Zero, Max: year})
		case c.Age == maxAge:
			// Creche until 3: from 1 month to the whole year left.
			lastYear++
			total = total.Add(domain.Range{Min: monthly, Max: year})
		default:
			total = total.Add(domain.Range{Min: year, Max: year})
		}
		counted++
	}
	if counted == 0 {
		res.Reasons = []domain.Reason{{
			Code: "no_child_in_creche",
			Text: tr(h, "Só se aplica a crianças até aos %d anos que frequentam (ou vão frequentar) uma creche.", maxAge),
			Ref:  keyCFMaxAge,
		}}
		return res
	}

	res.AnnualEUR = total.Cents()
	res.Status = domain.StatusLikely
	res.Reasons = append(res.Reasons,
		domain.Reason{
			Code: "free_creche",
			Text: tr(h, "Creche gratuita para crianças nascidas a partir de %s: a Segurança Social paga à creche %s por mês por criança, em vez da mensalidade. Inclui alimentação, inscrição e prolongamento de horário.", bornFromText, domain.FormatEUR(monthly)),
			Ref:  keyCFMonthly,
		},
		domain.Reason{
			Code: "which_creches",
			Text: tr(h, "Vale nas creches da rede solidária e pública, nas amas da Segurança Social e nas creches privadas da bolsa de creches aderentes. Não depende do rendimento."),
			Ref:  keyCFBornFrom,
		},
	)
	if lastYear > 0 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "last_year",
			Text: tr(h, "A creche é até aos %d anos; depois a criança segue para o pré-escolar (só fica na creche se não tiver colocação), por isso pode faltar menos de um ano.", maxAge),
			Ref:  keyCFMaxAge,
		})
	}
	if maybeTooOld > 0 {
		res.Reasons = append(res.Reasons, domain.Reason{
			Code: "born_before_cutoff",
			Text: tr(h, "Só conta se a criança nasceu a partir de %s.", bornFromText),
			Ref:  keyCFBornFrom,
		})
	}
	return res
}

package domain

import "github.com/shopspring/decimal"

// Agency is the public body that grants or administers a support.
type Agency string

const (
	AgencyAT    Agency = "AT"    // Autoridade Tributária e Aduaneira
	AgencySS    Agency = "SS"    // Segurança Social
	AgencyIHRU  Agency = "IHRU"  // Instituto da Habitação e da Reabilitação Urbana
	AgencyDGEG  Agency = "DGEG"  // Direção-Geral de Energia e Geologia / ERSE
	AgencyBanks Agency = "BANKS" // granted through commercial banks
)

// Mode says whether the user must act to receive a support.
type Mode string

const (
	ModeAutomatic Mode = "automatic"
	ModeApply     Mode = "apply"
	ModeOptional  Mode = "optional"
)

// Status is the eligibility verdict.
type Status string

const (
	StatusEligible     Status = "eligible"
	StatusLikely       Status = "likely"
	StatusNotEligible  Status = "not_eligible"
	StatusNeedMoreInfo Status = "need_more_info"
)

// Period says how the estimated value accrues.
type Period string

const (
	PeriodAnnual Period = "annual"
	PeriodOneOff Period = "one_off"
	// PeriodPregnancy is paid during one pregnancy (abono pré-natal); it is
	// not a yearly amount, so it counts with the one-off totals.
	PeriodPregnancy Period = "pregnancy"
)

// Range is a min/max estimate in euros. Never a single fake-precise number
// unless the computation is genuinely exact.
type Range struct {
	Min decimal.Decimal `json:"min"`
	Max decimal.Decimal `json:"max"`
}

// Add returns the element-wise sum of two ranges.
func (r Range) Add(o Range) Range {
	return Range{Min: r.Min.Add(o.Min), Max: r.Max.Add(o.Max)}
}

// Reason explains one step of the decision. Code is stable (for i18n and
// tests); Text is the PT-PT user-facing sentence; Ref cites the parameter key
// or legal article that decided it.
type Reason struct {
	Code string `json:"code"`
	Text string `json:"text"`
	Ref  string `json:"ref,omitempty"`
}

// NearMiss describes what would need to change to qualify (or to get more).
type NearMiss struct {
	Code string `json:"code"`
	Text string `json:"text"`
	// Threshold is the value the user would need to reach, when numeric.
	Threshold *decimal.Decimal `json:"threshold,omitempty"`
}

// Link is an official page.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Source is a legal or official reference with its last verification date.
type Source struct {
	Label      string `json:"label"`
	URL        string `json:"url"`
	VerifiedOn string `json:"verified_on"`
}

// Result is the outcome of evaluating one Rule for one Household.
type Result struct {
	RuleID     string    `json:"rule_id"`
	Name       string    `json:"name"`
	Agency     Agency    `json:"agency"`
	Mode       Mode      `json:"mode"`
	Status     Status    `json:"status"`
	Period     Period    `json:"period"`
	AnnualEUR  Range     `json:"estimate_eur"`
	Reasons    []Reason  `json:"reasons"`
	NearMiss   *NearMiss `json:"near_miss,omitempty"`
	Deadline   string    `json:"deadline,omitempty"`
	HowToApply Link      `json:"how_to_apply"`
	SourceRefs []Source  `json:"sources"`
}

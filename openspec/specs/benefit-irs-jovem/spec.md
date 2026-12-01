# benefit-irs-jovem Specification

## Purpose
Determines whether each adult can use IRS Jovem (CIRS art. 12.º-B) and
estimates the yearly IRS saved.

## Requirements

### Requirement: IRS Jovem eligibility
An adult SHALL be eligible when they meet all of the following:
- category A or B income
- age on 31 Dec of the income year ≤ `irs_jovem.max_age`
- not an IRS dependent
- the current year of income is within `irs_jovem.max_years`

When the number of prior years is unknown, the result SHALL be likely.

#### Scenario: Age boundary
- **WHEN** an adult is 35 on 31 Dec 2026 with category A income in their first year
- **THEN** the result is eligible
- **AND WHEN** the adult is 36
- **THEN** the result is not eligible with reason `age_above_max`

#### Scenario: Dependent near miss
- **WHEN** an eligible-age adult is an IRS dependent
- **THEN** the result is not eligible with near miss `file_independently`

### Requirement: IRS Jovem estimate
The exempt amount SHALL be the year's exemption fraction (`irs_jovem.exemption_by_year`) × eligible income, capped at `irs_jovem.cap_ias_factor` × IAS.

The saving SHALL be net IRS before the exemption minus net IRS after it.

Net IRS SHALL be computed as follows:
- Apply the CIRS art. 68.º tax to taxable income minus the art. 70.º mínimo de existência abatement.
- Compute the abatement from gross income, which includes the exempt income.
- Subtract `irs.despesas_gerais_limit`.

The estimate SHALL be a whole-euro range from saving × (1 − `model.estimate_margin`) to saving.

The household estimate SHALL be the sum over eligible adults.

#### Scenario: First year, 20 000 € category A (2026)
- **WHEN** a 25-year-old non-dependent earns 20 000 € in category A in their first year
- **THEN** the estimate is 1 798–1 998 € per year

#### Scenario: Low income already exempt by the mínimo de existência
- **WHEN** a 24-year-old earns 12 000 € in category A in their first year
- **THEN** the estimate is 0 € with reason `no_tax_due`

### Requirement: Category A contributions deduction
The category A deduction SHALL be the larger of min(gross, `irs.cat_a_deduction_ias_factor` × IAS) and `irs.cat_a_social_security_rate` × gross (CIRS art. 25.º n.º 2).

#### Scenario: High salary
- **WHEN** a person aged 27 in their first year of income earns 60 000 € of category A
- **THEN** the deduction is 6 600 € and the saving is 9 880 € to 10 979 €

#### Scenario: Below the crossover
- **WHEN** a person earns 40 000 € of category A
- **THEN** the deduction is 4 587,09 € (8,54 × IAS), as before

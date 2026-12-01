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

The saving SHALL be the difference between the CIRS art. 68.º tax before and after the exemption.

The estimate SHALL be a whole-euro range:
- It spans the scenarios with and without the mínimo de existência.
- The low end is reduced by `model.estimate_margin`.

The household estimate SHALL be the sum over eligible adults.

#### Scenario: First year, 20 000 € category A (2026)
- **WHEN** a 25-year-old non-dependent earns 20 000 € in category A in their first year
- **THEN** the estimate is 2 023–2 248 € per year

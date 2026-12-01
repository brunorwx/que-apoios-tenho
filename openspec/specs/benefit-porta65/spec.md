# benefit-porta65 Specification

## Purpose
Determines whether young tenants can apply for Porta 65 Jovem and estimates the first-year subsidy range.

## Requirements

### Requirement: Porta 65 Jovem eligibility
All adults SHALL be between `porta65.min_age` and `porta65.max_age`.

In a couple, one adult MAY be up to `porta65.couple_max_age`.

Monthly income SHALL be ≤ min(`porta65.income_rmmg_factor` × RMMG, `porta65.income_rmr_factor` × RMR).

Rent SHALL be ≤ `porta65.max_effort_rate` × monthly income.

Without dependants, a typology above `porta65.max_typology_no_dependents` SHALL be accepted only if the rent fits that typology's RMR.

#### Scenario: Couple with one member aged 36
- **WHEN** a couple aged 36 and 30 rents a T2 in Lisboa for 1 000 €, earning 40 000 €
- **THEN** the result is likely, with 3 600–6 000 € per year

#### Scenario: Income just above the limit
- **WHEN** a single person earns 4 000 €/month
- **THEN** the result is not eligible with near miss `income_near_limit`

### Requirement: Porta 65 Jovem estimate
The estimate SHALL be 12 × min(rent, RMR) × the first-year rate, spanning the lowest to highest escalão.

The status SHALL be "likely", because approval depends on points and budget.

#### Scenario: Rent above the RMR
- **WHEN** rent is 1 100 € for a T1 in Lisboa (RMR 1 006 €)
- **THEN** the estimate is 3 621,60–6 036 € per year

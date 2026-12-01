# benefit-porta65-mais Specification

## Purpose
Determines whether a household of any age can apply for Porta 65+ (income drop or single parent) and estimates the first-year support.

## Requirements

### Requirement: Porta 65+ eligibility
A renting household SHALL qualify if it declares an income drop above 20 % or is a single-parent family.

Its annual gross income SHALL be ≤ `porta65_mais.income_limit`.

Its monthly income SHALL be ≤ `porta65_mais.income_rmr_factor` × RMR.

#### Scenario: Neither situation
- **WHEN** a non-single-parent household without an income drop rents a home
- **THEN** the result is not eligible with reason `no_qualifying_situation`

### Requirement: Porta 65+ estimate
The monthly support SHALL be rent − `porta65_mais.effort_rate_first_year` × gross monthly income.

When positive, it SHALL be clamped to [`porta65_mais.min_monthly`, `porta65_mais.max_monthly`].

The annual estimate SHALL be 12 × that amount.

The status SHALL be "likely".

#### Scenario: Minimum support
- **WHEN** a single parent earning 18 000 € pays 550 € rent (gap 25 €)
- **THEN** the estimate is 50 × 12 = 600 € per year

### Requirement: Not cumulative with Porta 65 Jovem
When both Porta 65 Jovem and Porta 65+ are positive, the annual total SHALL count only the larger.

The response SHALL include a note explaining this.

#### Scenario: Both available
- **WHEN** a young single parent qualifies for both
- **THEN** the total counts the larger Porta 65 and `total_notes` explains why

### Requirement: Renewal years
An eligible Porta 65+ result SHALL explain the monthly support if renewed with the same income and rent: rent − `porta65_mais.effort_rate_months_13_36` × RM for months 13–36, and rent − `porta65_mais.effort_rate_months_37_60` × RM for months 37–60. Each SHALL be clamped to 50–200 € when positive, or shown as no support otherwise. The estimate SHALL remain the first year.

#### Scenario: Floor, then no support
- **WHEN** a couple in Porto with RM 1 666,67 € pays 700 € after an income drop
- **THEN** the renewal reason shows 50 € a month for months 13–36 and no support for months 37–60

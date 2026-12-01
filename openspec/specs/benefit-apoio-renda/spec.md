# benefit-apoio-renda Specification

## Purpose
Determines whether a renting household should be receiving the automatic apoio extraordinário à renda, and how much.

## Requirements

### Requirement: Apoio à renda eligibility
A renting household SHALL qualify only when all of the following hold:
- its contract was signed on or before `apoio_renda.contract_cutoff`;
- rent ≥ `apoio_renda.effort_rate` × income ÷ `apoio_renda.income_months`;
- income ≤ `apoio_renda.income_limit`.

The income SHALL be from the reference year, which is the evaluation year − `apoio_renda.income_reference_lag_years`.

#### Scenario: Income above the limit
- **WHEN** household income is 50 000 €
- **THEN** the result is not eligible with reason `income_above_limit`

### Requirement: Apoio à renda is automatic and estimated
The result SHALL be shown as automatic.

The result SHALL be at most "likely", because the reference-year income is estimated.

#### Scenario: Contract after the cutoff
- **WHEN** the contract was signed on 16 March 2023
- **THEN** the result is not eligible with reason `contract_after_cutoff`

#### Scenario: Effort below 35 %
- **WHEN** the rent is 300 € and income is 21 000 €
- **THEN** the result is not eligible with reason `effort_below_threshold`

### Requirement: Apoio à renda estimate
The monthly amount SHALL be min(`apoio_renda.max_monthly`, rent − effort rate × monthly income).

The annual estimate SHALL be a range, evaluated at income × (1 ± `model.estimate_margin`).

#### Scenario: IHRU guide example
- **WHEN** income is 21 000 € and rent is 600 € (contract 2020)
- **THEN** the estimate is 270–1 530 € per year, which includes the guide's 75 €/month

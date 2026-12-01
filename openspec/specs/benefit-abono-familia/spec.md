# benefit-abono-familia Specification

## Purpose
Estimates the abono de família escalão and yearly amount for a household's children, including the Garantia para a Infância top-up.

## Requirements

### Requirement: Abono escalão
The reference income SHALL be household income ÷ (entitled children + 1).

The reference income SHALL use the income of the evaluation year − `abono.income_reference_lag_years`.

The escalão limits SHALL be `abono.escalao_ias_factors` × `abono.reference_ias` × `abono.ias_months`, each limit inclusive.

#### Scenario: Exactly on the 1.º escalão limit
- **WHEN** a single adult's 2025 income was 7 315 € with one child aged 1
- **THEN** the escalão is 1.º and the estimate is 2 291,76 €

### Requirement: Abono amount
Each child SHALL receive the 2026 amount for their escalão and age band.

When the household has at least `abono.young_siblings_threshold` children aged ≤ 36 months, each of them SHALL add the sibling bonus.

Single-parent households SHALL add `abono.monoparental_increase`.

Amounts SHALL be rounded to the cent per child.

In the 1.º escalão, children aged 6–16 SHALL be paid twice in September.

#### Scenario: Single parent, two children
- **WHEN** a single parent with 2025 income of 13 500 € has children aged 2 and 7
- **THEN** the estimate is (242,48 + 112,70) × 12 = 4 262,16 €

### Requirement: Garantia para a Infância
In the 1.º escalão with reference income < `garantia_infancia.income_ias_factor` × `abono.reference_ias` × `abono.ias_months`, each child aged ≤ `garantia_infancia.max_age` SHALL receive at least `garantia_infancia.monthly_guaranteed` per month in total (abono + garantia).

#### Scenario: Extreme poverty top-up
- **WHEN** 2025 income was 4 000 € with one child aged 8
- **THEN** the estimate is 127,33 × 12 + 75,13 (September) = 1 603,09 €

#### Scenario: Just above the limit
- **WHEN** a single adult's 2025 income was 5 122 € with one child aged 8 (reference 2 561 €)
- **THEN** there is no Garantia para a Infância and the estimate is 976,69 €

### Requirement: Pré-natal escalão
For a household that expects babies, the reference income SHALL be household income ÷ (children entitled to abono + babies expected + 1), with the abono's escalão limits and reference year. There SHALL be no pré-natal in the 5.º escalão.

#### Scenario: Twins in the 2.º escalão
- **WHEN** a couple with 2025 income of 15 000 € expects twins
- **THEN** the reference income is 5 000 € and the escalão is 2.º

#### Scenario: Just above the 4.º escalão
- **WHEN** a couple with 2025 income of 40 000 € expects one baby
- **THEN** there is no pré-natal and a near miss names the 36 575 € threshold

### Requirement: Pré-natal amount
The monthly amount SHALL be the escalão's `abono_prenatal.monthly_amounts` × babies, plus `abono_prenatal.monoparental_increase` for a one-adult household, rounded to the cent. The estimate SHALL cover `abono_prenatal.min_months` to `abono_prenatal.max_months` months and count in the one-off total.

#### Scenario: Twins
- **WHEN** a couple with 2025 income of 15 000 € expects twins
- **THEN** the estimate is 1 939,80 € to 2 263,10 €

#### Scenario: Living alone
- **WHEN** a single adult with 2025 income of 5 000 € expects one baby
- **THEN** the monthly amount is 257,82 € and the estimate is 1 546,92 € to 1 804,74 €

### Requirement: Bonificação eligibility
The bonificação SHALL apply to children with a disability who need pedagogical or therapeutic support, whatever the income. New requests SHALL be estimated up to `bonificacao_deficiencia.max_age_new_requests`; older children SHALL be explained, not estimated.

#### Scenario: Child aged 11
- **WHEN** a child aged 11 needs therapy support
- **THEN** there is no estimate, and the reason explains the age limit and points to the PSI

### Requirement: Bonificação amount
Each eligible child SHALL add the age band's monthly amount × 12, plus `bonificacao_deficiencia.monoparental_increase` for single-parent households. A child at the age limit SHALL get one to twelve months. The result SHALL be "likely".

#### Scenario: Child aged 5
- **WHEN** a child aged 5 needs therapy support
- **THEN** the estimate is 890,28 € a year, as "likely"

#### Scenario: Child aged 10
- **WHEN** a child aged 10 needs therapy support
- **THEN** the estimate is 74,19 € to 890,28 €

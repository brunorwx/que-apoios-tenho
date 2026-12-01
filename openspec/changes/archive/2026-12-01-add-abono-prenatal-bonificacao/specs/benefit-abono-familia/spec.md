## ADDED Requirements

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

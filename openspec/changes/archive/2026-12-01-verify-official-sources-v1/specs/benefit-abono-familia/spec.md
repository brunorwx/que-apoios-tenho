# Spec Delta

## MODIFIED Requirements

### Requirement: Garantia para a Infância
In the 1.º escalão with reference income < `garantia_infancia.income_ias_factor` × `abono.reference_ias` × `abono.ias_months`, each child aged ≤ `garantia_infancia.max_age` SHALL receive at least `garantia_infancia.monthly_guaranteed` per month in total (abono + garantia).

#### Scenario: Extreme poverty top-up
- **WHEN** 2025 income was 4 000 € with one child aged 8
- **THEN** the estimate is 127,33 × 12 + 75,13 (September) = 1 603,09 €

#### Scenario: Just above the limit
- **WHEN** a single adult's 2025 income was 5 122 € with one child aged 8 (reference 2 561 €)
- **THEN** there is no Garantia para a Infância and the estimate is 976,69 €

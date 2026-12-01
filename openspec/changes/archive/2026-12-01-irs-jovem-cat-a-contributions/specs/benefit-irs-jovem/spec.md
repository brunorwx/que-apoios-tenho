## ADDED Requirements

### Requirement: Category A contributions deduction
The category A deduction SHALL be the larger of min(gross, `irs.cat_a_deduction_ias_factor` × IAS) and `irs.cat_a_social_security_rate` × gross (CIRS art. 25.º n.º 2).

#### Scenario: High salary
- **WHEN** a person aged 27 in their first year of income earns 60 000 € of category A
- **THEN** the deduction is 6 600 € and the saving is 9 880 € to 10 979 €

#### Scenario: Below the crossover
- **WHEN** a person earns 40 000 € of category A
- **THEN** the deduction is 4 587,09 € (8,54 × IAS), as before

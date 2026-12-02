# benefit-creche-feliz Specification

## Purpose
TBD - created by archiving change add-creche-feliz. Update Purpose after archive.

## Requirements

### Requirement: Creche Feliz estimate
For each child up to `creche_feliz.max_age` who attends or will attend creche, and who may have been born on or after `creche_feliz.born_from`, the engine SHALL estimate `creche_feliz.monthly_value` × 12 a year, whatever the income. A child at the age limit SHALL get one to twelve months. The result SHALL be "likely".

#### Scenario: Child aged 1
- **WHEN** a child aged 1 attends creche
- **THEN** the estimate is 6 618 € a year, as "likely"

#### Scenario: Child aged 3
- **WHEN** a child aged 3 attends creche
- **THEN** the estimate is 551,50 € to 6 618 €

#### Scenario: Born before the cut-off
- **WHEN** in 2023 a child aged 3 attends creche
- **THEN** the child is not counted

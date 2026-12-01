# benefit-porta65 Specification

## Purpose
Determines whether young tenants can apply for Porta 65 Jovem and estimates the first-year subsidy range.

## Requirements

### Requirement: Porta 65 Jovem eligibility
All adults SHALL be between `porta65.min_age` and `porta65.max_age`.

In a couple, one adult MAY be up to `porta65.couple_max_age`.

The income tests SHALL be:
- gross monthly income (RM) ≤ `porta65.income_rmr_factor` × RMR;
- rent ≤ `porta65.max_effort_rate` × RM;
- RM ÷ the `porta65.equivalence_scale` household weight ≤ `porta65.income_rmmg_factor` × RMMG.

The typology SHALL be at most the `porta65.typology_by_persons` entry for the household size (one more with a disability ≥ 60 %).

A larger typology SHALL be accepted only if the rent fits that typology's RMR.

#### Scenario: Couple with one member aged 36
- **WHEN** a couple aged 36 and 30 rents a T2 in Lisboa for 1 000 €, earning 40 000 €
- **THEN** the result is likely, with 6 000 € per year (1.º escalão)

#### Scenario: Income just above the limit
- **WHEN** a single person's RM is above 4 × RMR at both ends of the income range
- **THEN** the result is not eligible; with the ± margin a near miss cannot co-occur, so none is shown

#### Scenario: Corrected income above the limit
- **WHEN** one person earns 54 000 € and rents a T2 in Lisboa for 1 200 €
- **THEN** the result is not eligible with reason `income_above_limit`

### Requirement: Porta 65 Jovem estimate
The escalão SHALL come from the Quadro V points in `porta65.points`.

The first-year percentage SHALL be taken from `porta65.support_rates`.

With `porta65.majoracoes`, the percentage range SHALL run from multiplicative (low) to additive (high).

The estimate SHALL be 12 × percentage × min(rent, RMR), evaluated at income ± `model.estimate_margin`.

The status SHALL be "likely".

#### Scenario: Rent above the RMR
- **WHEN** rent is 1 100 € for a T1 in Lisboa (RMR 1 006 €) and income is 30 000 €
- **THEN** the support is computed on 1 006 € and the estimate is 4 828,80–6 036 € per year

#### Scenario: Escalão depends on income
- **WHEN** a 30-year-old earning 48 000 € rents a T1 in Lisboa for 1 200 €
- **THEN** the low end scores exactly 90 points (2.º escalão) and the estimate is 0–4 828,80 € per year

#### Scenario: Single parent majoração
- **WHEN** a single parent with two children earning 24 000 € rents a T3 in Porto for 700 €
- **THEN** the estimate is 5 250–6 300 € per year

### Requirement: Location increase
When the user says the home is in a historic area, ARU or critical recovery area, or in an interior area, the support percentage SHALL add that area's `porta65.location_majoracoes` increase, together with any art. 13.º n.º 2 increase. When the user doesn't know, the range SHALL go from no increase to the largest one.

#### Scenario: Historic area
- **WHEN** a single tenant aged 28 in Lisboa pays 900 € for a T1 in a historic area, at 50 % support
- **THEN** the estimate is 6 480 € to 7 560 €

#### Scenario: Location unknown
- **WHEN** the same tenant doesn't know whether the home is in a covered area
- **THEN** the estimate is 5 400 € to 7 560 €

# benefit-tarifa-social Specification

## Purpose
Determines whether the household should have the electricity and gas social tariff discount, and estimates its yearly value.

## Requirements

### Requirement: Electricity social tariff
The household SHALL qualify for electricity when either:
- it receives, or could receive, a qualifying benefit (including the abono, by our own estimate); or
- its annual income is ≤ `tarifa_social.income_limit` × (1 + `tarifa_social.no_income_member_increase` × members without income, capped at `tarifa_social.max_members`).

Contracted power SHALL also be ≤ `tarifa_social.max_kva`.

#### Scenario: Power above the limit
- **WHEN** an RSI beneficiary has 10,35 kVA
- **THEN** electricity is not eligible, with near miss `reduce_power`

#### Scenario: Member without income
- **WHEN** a couple earns 9 000 € and one member has no income
- **THEN** the limit is 9 408,96 € and the result is likely

### Requirement: Natural gas social tariff
Gas SHALL qualify only through the gas benefit list.

The abono SHALL count only in the 1.º escalão.

#### Scenario: Abono above the 1.º escalão
- **WHEN** the household declares abono (not 1.º escalão) and has gas
- **THEN** gas is not eligible with reason `gas_not_qualified`

### Requirement: Social tariff estimate
The estimate SHALL be the average discount × the user's monthly bill × 12, minus `model.estimate_margin` at the low end.

Without a bill, it SHALL be ERSE's typical monthly discount × 12 ± the margin.

#### Scenario: Typical consumer
- **WHEN** an RSI beneficiary with 3,45 kVA gives no bill
- **THEN** the estimate is 145–178 € per year

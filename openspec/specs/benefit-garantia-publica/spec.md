# benefit-garantia-publica Specification

## Purpose
Tells young home buyers whether a participating bank can lend them 100 % with the State guarantee, and by when they must sign.

## Requirements

### Requirement: Garantia pública eligibility
The purchase SHALL be a first permanent own home with value ≤ `garantia_publica.max_price`.

Every borrower SHALL be aged `garantia_publica.min_age`–`garantia_publica.max_age`, with income ≤ `garantia_publica.income_limit`.

The evaluation year SHALL NOT be after `garantia_publica.contract_deadline`.

The result SHALL show the deadline.

#### Scenario: One borrower too old
- **WHEN** a couple aged 30 and 40 both borrow
- **THEN** the result is not eligible with reason `buyer_age_above_max`

#### Scenario: Price just above the limit
- **WHEN** the price is 450 001 €
- **THEN** the result is not eligible with near miss `price_near_limit`

### Requirement: Guarantee is not money
The estimate SHALL be 0 €.

The reasons SHALL state the guaranteed amount (price × `garantia_publica.max_share`).

The reasons SHALL state that the bank still decides.

#### Scenario: 300 000 € purchase
- **WHEN** a 30-year-old buys for 300 000 €
- **THEN** the result is eligible, with 0 € estimated and reason `guarantee_amount`

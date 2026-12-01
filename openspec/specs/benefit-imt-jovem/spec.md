# benefit-imt-jovem Specification

## Purpose
Determines whether buyers of a first permanent home qualify for the young-buyer IMT and Imposto do Selo exemption, and estimates the one-off saving.

## Requirements

### Requirement: IMT jovem eligibility
The purchase SHALL qualify only when it is the first acquisition of a home for own permanent residence.

The value SHALL be at most the last progressive limit of table `imt.hpp_young`.

A buyer SHALL qualify when aged ≤ `imt_jovem.max_age` and not an IRS dependent.

A buyer aged exactly `imt_jovem.max_age` + 1 on 31 Dec SHALL be likely: they qualify only if the deed happens before their birthday.

#### Scenario: Above the partial limit
- **WHEN** the price is 660 983 € in 2026
- **THEN** the result is not eligible with near miss `price_near_partial_limit`

### Requirement: IMT jovem estimate
The one-off saving SHALL be IMT under `imt.hpp` minus IMT under `imt.hpp_young`, plus the IS deduction.

The IS deduction SHALL be `is.rate_property_acquisition` × min(value, the full-exemption limit).

The saving SHALL be multiplied by the share of qualifying buyers (equal parts).

#### Scenario: 300 000 €, one buyer aged 30 (2026)
- **WHEN** a 30-year-old buys a first permanent home for 300 000 €
- **THEN** the one-off saving is 12 941,96 €

#### Scenario: Couple with one older buyer
- **WHEN** buyers aged 30 and 40 buy for 300 000 €
- **THEN** the saving is 6 470,98 €

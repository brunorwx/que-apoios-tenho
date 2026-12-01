## ADDED Requirements

### Requirement: Autonomous regions
When the municipality is in the Azores or Madeira (`regions.autonomous_municipalities`), the IMT saving SHALL use `imt.hpp_ra` and `imt.hpp_young_ra` instead of the mainland tables. The IS deduction SHALL be a range, from the mainland exemption limit to the regional one, and a reason SHALL say why.

#### Scenario: Funchal, 400 000 €
- **WHEN** a buyer aged 30 buys a first home in Funchal for 400 000 €
- **THEN** the IMT exemption is total and the saving is 17 571,74 € to 18 127,43 €

#### Scenario: Lagoa (Algarve) stays on the mainland tables
- **WHEN** a buyer aged 30 buys a first home in Lagoa (Algarve) for 400 000 €
- **THEN** the exemption is partial and the saving is 15 324,12 €

## ADDED Requirements

### Requirement: Location increase
When the user says the home is in a historic area, ARU or critical recovery area, or in an interior area, the support percentage SHALL add that area's `porta65.location_majoracoes` increase, together with any art. 13.º n.º 2 increase. When the user doesn't know, the range SHALL go from no increase to the largest one.

#### Scenario: Historic area
- **WHEN** a single tenant aged 28 in Lisboa pays 900 € for a T1 in a historic area, at 50 % support
- **THEN** the estimate is 6 480 € to 7 560 €

#### Scenario: Location unknown
- **WHEN** the same tenant doesn't know whether the home is in a covered area
- **THEN** the estimate is 5 400 € to 7 560 €

# cli Specification

## Purpose
Lets developers and maintainers evaluate a household file and inspect parameter provenance from the command line.

## Requirements

### Requirement: Evaluate a household file
`apoios eval <file>` SHALL read a YAML or JSON household and reject unknown fields.

By default it SHALL print the results in PT-PT, grouped as "Já deve estar a receber", "Pode pedir", "Quase lá", "Precisamos de mais informação" and "Não se aplica".

With `-json` it SHALL print the API response instead.

#### Scenario: JSON output
- **WHEN** `apoios eval -json examples/young-couple-buying.yaml` runs
- **THEN** it prints valid JSON with the year and one result per rule

### Requirement: List parameters
`apoios params [year]` SHALL list every parameter key with its verification level, verification date and source.

#### Scenario: Params listing
- **WHEN** `apoios params 2026` runs
- **THEN** the output includes `irs_jovem.cap_ias_factor`

# Spec Delta

## ADDED Requirements

### Requirement: Generated tables record their source
Parameter tables generated from official files SHALL be produced by an importer command, never by hand.

They SHALL record the source URL and the sha256 of the downloaded file.

#### Scenario: RMR import
- **WHEN** `go run ./cmd/import-rmr -year 2026 -url <IHRU PDF>` runs
- **THEN** `rules/params/2026.rmr.yaml` lists 308 municipalities and the file's sha256

### Requirement: Keyed table lookup
Lookups by name SHALL ignore case, accents and extra spaces.

#### Scenario: Accented municipality
- **WHEN** a rule looks up "Évora" in a table keyed "EVORA"
- **THEN** the row is found

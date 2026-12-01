# rules-engine Specification

## Purpose
Defines how parameters, rules and results work for every support, so results
are explainable, reproducible per year, and private.

## Requirements

### Requirement: Parameters carry provenance
Every numeric value used by a rule SHALL come from the parameter file of the
evaluation year. Each value SHALL declare value, unit, valid_from, valid_to,
source, source_url, verified_on and a verification level (official, secondary
or model). The engine SHALL refuse to load a parameter file with missing or
malformed provenance.

#### Scenario: Missing source rejected
- **WHEN** a parameter has no source_url
- **THEN** loading the parameter set fails with an error naming the key

#### Scenario: Year selects the file
- **WHEN** a household is evaluated for 2026
- **THEN** only values from the 2026 parameter file are used, unless a rule explicitly asks for another year's parameters

### Requirement: No hard-coded numbers in formulas
Rule formulas SHALL NOT contain numeric literals other than 0 and 1, including
numbers written as strings. The test suite SHALL fail when one is found.

#### Scenario: Literal detected
- **WHEN** a formula contains the literal 0.75
- **THEN** the test suite fails and names the file and line

### Requirement: Explainable results
Each rule evaluation SHALL return:
- a status: eligible, likely, not eligible, or need more info
- a non-negative € range with min ≤ max
- a period: annual or one-off
- at least one reason with a stable code and PT-PT text
- an optional near miss
- an official how-to-apply link
- the dated sources used

#### Scenario: Not eligible has zero estimate
- **WHEN** a rule returns not eligible
- **THEN** its estimate range is 0–0 and it lists the reason that decided it

### Requirement: Golden tests per rule and year
Every rule SHALL have a golden file per year with at least 10 households and
hand-computed expected status, range, reason codes and near miss.

#### Scenario: Rule without golden file
- **WHEN** a rule is registered without a golden file
- **THEN** the test suite fails

### Requirement: Totals separate annual and one-off values
The evaluation response SHALL sum eligible and likely results into an annual
total and a one-off total. It SHALL include a disclaimer and the date the
rules were last verified.

#### Scenario: Mixed periods
- **WHEN** IRS Jovem (annual) and IMT jovem (one-off) are both eligible
- **THEN** IRS Jovem counts only in the annual total and IMT jovem only in the one-off total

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

### Requirement: Source drift detection
Every monitored official document SHALL be recorded with its URL, sha256 and the parameter keys it backs.

Every recorded parameter key SHALL exist.

A scheduled job SHALL re-download the documents monthly.

When any hash differs, the job SHALL open a pull request listing the parameters to re-verify.

#### Scenario: Document republished
- **WHEN** IHRU republishes the RMR PDF with different bytes
- **THEN** the monthly job opens a "Rule drift alert" PR with the regenerated table and the list of parameters to re-verify

#### Scenario: Unchanged sources
- **WHEN** all hashes match
- **THEN** the check exits 0 and no PR is opened

### Requirement: Explanations in PT-PT and English
Every user-facing string a rule produces SHALL be available in PT-PT (default) and English, selected by the request's `lang`.

This covers names, reasons, near misses, deadlines and how-to-apply labels.

The test suite SHALL fail when a message has no English translation.

#### Scenario: English request
- **WHEN** a household is evaluated with `lang: en`
- **THEN** reasons, near misses, deadlines and how-to-apply labels are in English, and amounts and statuses are identical to the PT-PT evaluation

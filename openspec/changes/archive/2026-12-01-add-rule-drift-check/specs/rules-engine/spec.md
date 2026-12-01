# Spec Delta

## ADDED Requirements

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

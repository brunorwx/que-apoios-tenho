## ADDED Requirements

### Requirement: Renewal years
An eligible Porta 65+ result SHALL explain the monthly support if renewed with the same income and rent: rent − `porta65_mais.effort_rate_months_13_36` × RM for months 13–36, and rent − `porta65_mais.effort_rate_months_37_60` × RM for months 37–60. Each SHALL be clamped to 50–200 € when positive, or shown as no support otherwise. The estimate SHALL remain the first year.

#### Scenario: Floor, then no support
- **WHEN** a couple in Porto with RM 1 666,67 € pays 700 € after an income drop
- **THEN** the renewal reason shows 50 € a month for months 13–36 and no support for months 37–60

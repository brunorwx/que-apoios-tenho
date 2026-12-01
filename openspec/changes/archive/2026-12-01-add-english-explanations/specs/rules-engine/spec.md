# Spec Delta

## ADDED Requirements

### Requirement: Explanations in PT-PT and English
Every user-facing string a rule produces SHALL be available in PT-PT (default) and English, selected by the request's `lang`.

This covers names, reasons, near misses, deadlines and how-to-apply labels.

The test suite SHALL fail when a message has no English translation.

#### Scenario: English request
- **WHEN** a household is evaluated with `lang: en`
- **THEN** reasons, near misses, deadlines and how-to-apply labels are in English, and amounts and statuses are identical to the PT-PT evaluation

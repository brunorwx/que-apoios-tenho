# Spec Delta

## ADDED Requirements

### Requirement: English interface
The site SHALL offer a visible language switch between PT-PT (default) and English.

The switch SHALL translate all interface text and set the document language.

When English is selected, the site SHALL state that rule explanations are shown in Portuguese.

The choice SHALL NOT be persisted.

#### Scenario: English flow
- **WHEN** the user switches to English and completes the questionnaire
- **THEN** headings, buttons and group titles are in English, `<html lang>` is `en`, and axe reports no WCAG 2.2 AA violations

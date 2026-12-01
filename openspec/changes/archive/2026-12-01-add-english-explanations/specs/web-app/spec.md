# Spec Delta

## MODIFIED Requirements

### Requirement: English interface
The site SHALL offer a visible language switch between PT-PT (default) and English.

The switch SHALL translate all interface text and set the document language.

The switch SHALL request rule explanations in the selected language, re-evaluating the results when the language changes.

The choice SHALL NOT be persisted.

#### Scenario: English flow
- **WHEN** the user switches to English and completes the questionnaire
- **THEN** headings, buttons, group titles and rule explanations are in English, `<html lang>` is `en`, and axe reports no WCAG 2.2 AA violations

#### Scenario: Switching on the results page
- **WHEN** the user switches back to PT-PT on the results page
- **THEN** the explanations are shown in PT-PT without re-entering answers

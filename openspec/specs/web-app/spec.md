# web-app Specification

## Purpose
The public website: collects answers in PT-PT, evaluates them locally with the WASM engine, and presents grouped, explained results without sending personal data anywhere.

## Requirements

### Requirement: Answers never leave the device
The site SHALL evaluate answers only in the browser.

The site SHALL NOT send any request carrying answers.

The site SHALL make no requests to other origins.

The site SHALL NOT store answers in cookies, localStorage or sessionStorage.

#### Scenario: Request inspection
- **WHEN** a user completes the questionnaire and sees results
- **THEN** every request was a same-origin GET without a body, and none contains an answer value

### Requirement: Delete everything
A "Apagar tudo" control SHALL be visible on every screen.

The control SHALL reset all answers and results.

#### Scenario: Clearing
- **WHEN** the user presses "Apagar tudo" on the results page
- **THEN** the intro screen is shown and the questionnaire is empty

### Requirement: Grouped, explained results
Results SHALL be grouped as follows:
- automatic and eligible or likely → "Já deve estar a receber";
- apply and eligible or likely → "Pode pedir";
- not eligible with a near miss → "Quase lá";
- need more info → its own group;
- other not eligible → collapsed "Não se aplica".

Each card SHALL show the estimate, status, reasons, how to apply and dated legal sources.

The page SHALL show the totals and the disclaimer.

#### Scenario: Young tenant
- **WHEN** a 28-year-old in Lisboa rents a T1 for 900 € (contract 2021) earning 24 000 €
- **THEN** the apoio à renda appears under "Já deve estar a receber", and Porta 65 Jovem and IRS Jovem under "Pode pedir"

### Requirement: Accessibility
Every page and questionnaire state SHALL have no axe violations for WCAG 2.2 AA, on both mobile and desktop viewports.

#### Scenario: axe on results
- **WHEN** axe runs on the results page with "Não se aplica" expanded
- **THEN** there are no violations

# web-app Specification

## Purpose
The public website: collects answers in PT-PT, evaluates them locally with the WASM engine, and presents grouped, explained results without sending personal data anywhere.

## Requirements

### Requirement: Answers never leave the device
The site SHALL evaluate answers only in the browser.

The site SHALL NOT send any request carrying answers.

The site SHALL make no requests to other origins.

The site SHALL NOT store answers in cookies or sessionStorage.

The site SHALL store answers in localStorage only when the user opts in to "continuar mais tarde". The stored copy SHALL be encrypted with a key derived from the user's passphrase.

#### Scenario: Request inspection
- **WHEN** a user completes the questionnaire and sees results
- **THEN** every request was a same-origin GET without a body, and none contains an answer value

#### Scenario: Encrypted at rest
- **WHEN** the user saves for later with a passphrase
- **THEN** localStorage holds only ciphertext (no answer value in clear), and resuming requires the same passphrase

### Requirement: Delete everything
A "Apagar tudo" control SHALL be visible on every screen.

The control SHALL reset all answers and results, and delete any encrypted saved answers.

#### Scenario: Clearing
- **WHEN** the user presses "Apagar tudo" on the results page
- **THEN** the intro screen is shown and the questionnaire is empty

#### Scenario: Clearing a saved copy
- **WHEN** the user had saved answers for later and presses "Apagar tudo"
- **THEN** localStorage is empty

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

### Requirement: Light and dark themes without third-party assets
The site SHALL follow the system colour scheme, with a light and a dark theme built from shared design tokens. It SHALL use system fonts and inline SVG icons only, so no font, icon or style file is fetched from another origin.

#### Scenario: Dark system setting
- **WHEN** the browser prefers a dark colour scheme
- **THEN** every page renders with the dark theme and passes axe WCAG 2.2 AA colour contrast

#### Scenario: No third-party visual assets
- **WHEN** any page loads
- **THEN** every requested font, icon and stylesheet comes from the site's own origin

### Requirement: Motion never reduces legibility
Entrance animations SHALL NOT change text opacity, and all animations and transitions SHALL be disabled when the user prefers reduced motion.

#### Scenario: Results appear
- **WHEN** the results view is shown
- **THEN** its text has full contrast from the first frame, so an accessibility check run immediately passes

#### Scenario: Reduced motion
- **WHEN** the user prefers reduced motion
- **THEN** no animation or transition runs

### Requirement: Readable amounts
Euro amounts SHALL always be written with a thousands separator, and the word joining the two ends of a range SHALL be in the interface language.

#### Scenario: Four-digit amount
- **WHEN** a support is worth 2400 euros a year
- **THEN** it is shown as "2 400 €"

#### Scenario: Range in English
- **WHEN** the interface is in English and the total is a range
- **THEN** it is shown as "7 984 € to 8 272 €"

### Requirement: Pregnancy and support questions
The household step SHALL ask whether there is a pregnancy (none, one baby, twins, triplets) and, for each child, whether the child has a disability and needs pedagogical or therapy support. Results paid per pregnancy SHALL be labelled "por gravidez" and counted in the one-off total.

#### Scenario: Expecting twins with a child in therapy
- **WHEN** the user answers twins and ticks support for a child aged 4
- **THEN** the results show the abono pré-natal "por gravidez" and the bonificação por deficiência

### Requirement: Rented home location question
For tenants, the housing step SHALL ask, optionally, whether the home is in a historic area or ARU, in an interior area, in neither, or the user doesn't know.

#### Scenario: Tenant answers "Não sei"
- **WHEN** a tenant picks "Não sei"
- **THEN** the Porta 65 Jovem estimate includes the possible location increase as a range

### Requirement: Creche question
The household step SHALL ask, for each child up to 3 (or whose age is not yet given), whether the child attends or will attend creche.

#### Scenario: Child aged 1 in creche
- **WHEN** the user adds a child aged 1 and ticks creche
- **THEN** the results show Creche Feliz with 6 618 €

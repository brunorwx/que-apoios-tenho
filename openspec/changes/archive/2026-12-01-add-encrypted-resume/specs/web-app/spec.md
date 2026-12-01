# Spec Delta

## MODIFIED Requirements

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

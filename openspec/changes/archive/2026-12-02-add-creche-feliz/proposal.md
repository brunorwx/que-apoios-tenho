## Why

The brief's questionnaire asks about children in creche, but no rule used the answer. Creche Feliz makes creche free for every child born on or after 1 September 2021, and families often don't know it applies to them. The maintainer asked to add it, which extends the MVP list.

## What Changes

- **New rule `creche_feliz`:**
  - Lei 2/2022 and Portaria 198/2022; up to age 3 (Portaria 262/2011).
  - The estimate is 551,50 € a month per child, the value Segurança Social pays the creche in 2026.
  - Always "likely", because a place depends on availability.
- **New input** `children[].creche`; the questionnaire asks it for children up to 3.
- **Official links:** the pré-natal, bonificação and abono "how to apply" links now point to the official Segurança Social pages. The previous ones redirected to the home page.
- **Footer:** the "last verified" date is now checked against the parameters by a test.

## Impact

New `rules/benefits/creche_feliz.go`, its goldens (12) and a cut-off test; domain/API input; questionnaire; methodology page; README.

# Proposal

## Why

The product is the website: a PT-PT questionnaire that takes about 3 minutes
on mobile, results grouped by what to do next, and no personal data leaving
the device.

## What Changes

- SvelteKit 3 static site (`web/`):
  - a progressive questionnaire of at most 9 screens (the IRS Jovem step is
    skipped when irrelevant);
  - results grouped as Já deve estar a receber / Pode pedir / Quase lá /
    Precisamos de mais informação / Não se aplica;
  - cards with range, status, reasons, deadline, how to apply, and legal
    source with its verification date.
- Privacy:
  - answers only in memory;
  - an "Apagar tudo" button is always visible;
  - a strict CSP (same origin only), no cookies, no analytics;
  - a privacy page.
- Print / PDF export via print CSS. A glossary explains IAS, agregado, taxa de
  esforço, RMR, kVA and categorias A/B.
- Totals account for the apoio à renda being reduced by Porta 65.
- Playwright tests (mobile and desktop):
  - the full flow and "Apagar tudo";
  - validation;
  - axe at WCAG 2.2 AA on every page and state;
  - a request-inspection test proving no answers leave the device and nothing
    is persisted.
- Out of scope:
  - the optional encrypted "resume later";
  - the creche question (no v1 rule uses it);
  - the EN translation;
  - Lighthouse runs.

## Capabilities

### New Capabilities
- `web-app`: questionnaire, results presentation, privacy guarantees and accessibility of the website.

### Modified Capabilities

## Impact

New `web/` package (pinned npm versions at least 2 weeks old), a CI job, and `api.Response.total_notes`.

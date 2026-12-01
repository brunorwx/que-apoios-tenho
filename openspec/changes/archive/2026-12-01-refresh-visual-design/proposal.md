## Why

The site worked and was accessible, but it looked plain, and the intro did not show what you get. A clearer, more modern design makes the tool more inviting and easier to scan, without weakening privacy, accessibility or performance.

## What Changes

- Design tokens for light and dark themes that follow the system setting. System fonts only, so there are no font downloads or third-party requests.
- A sticky, translucent header with a brand mark. The language and delete buttons carry icons; on narrow phones, delete shows only its icon but keeps its accessible name.
- The intro becomes a hero: an eyebrow line, the main action, and a decorative example result card (hidden from assistive technology). Four feature cards each get a separate title and text.
- The questionnaire sits in a card:
  - a segmented progress bar;
  - selectable answer cards and a number picker for the adult count;
  - icon buttons for back and next;
  - a review table.
- Results:
  - a gradient summary with the total and the number of likely supports;
  - group headings with icons;
  - cards with status pills, the amount aligned right, callouts for deadlines and near misses, and an apply button.
- Euro amounts always use a thousands separator ("7 984 €"); range connectors are translated ("a" / "to").
- Entrance motion is a short slide with no fade, so text keeps full contrast, and it is disabled under `prefers-reduced-motion`.
- Icons are drawn for the project as inline SVG (no icon library). The favicon now matches the brand mark.

## Impact

- `web/src/app.css`, `web/src/routes/*`, `web/src/lib/components/*`, `web/src/lib/format.ts`, `web/src/lib/i18n.svelte.ts`.
- No engine, rule or data changes. The e2e, axe (light and dark) and Lighthouse checks are unchanged and pass.

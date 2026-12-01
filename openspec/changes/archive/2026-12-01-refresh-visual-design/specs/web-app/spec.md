## ADDED Requirements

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

# Modelling assumptions

Parameters marked `verification: model` in `rules/params/<year>.yaml` are choices
made by this project, not legal values. Each one is listed here with its reason.

## `model.estimate_margin` (10 %)

Tax-saving estimates (IRS Jovem) are shown as a range. The low end is reduced
by this margin to cover what the questionnaire does not collect: deductions à
coleta (health, education, rent, e-fatura), joint filing by married couples,
and withholding differences.

## `model.near_miss_ratio` (10 %)

A value that exceeds a threshold by at most this fraction is shown as a near
miss ("Quase lá"), e.g. a house price up to 10 % above an IMT exemption limit.

## IRS Jovem estimate

- `saving = IRS(taxable) − IRS(taxable − exempt)` with the CIRS art. 68.º table,
  using the published average rate for the split (art. 68.º n.º 2).
- Category A taxable income = gross − min(gross, 8,54 × IAS). Higher
  social-security contributions (art. 25.º n.º 2) are not modelled.
- Category B: simplified regime, coefficient 0,75 (art. 151.º professions);
  the exemption percentage is applied to the taxable category B income.
- Pension income is ignored in the IRS Jovem calculation.
- **Mínimo de existência (art. 70.º)** is approximated with the pre-2025 rule
  "net income after IRS cannot fall below max(12 880 €, 1,5 × 14 × IAS)". The
  range spans the scenarios with and without it. ⚠ VERIFY: art. 70.º was
  redesigned in 2025. Under this approximation the saving is not monotonic in
  income near the phase-out (about 42–45 k€ gross in year 1). Replace with the
  exact current mechanism and add a monotonicity property test.

## IMT + IS jovem estimate

- The taxable value is the purchase price; if the VPT is higher, AT uses the VPT.
- Co-buyers: conditions are checked per buyer and the tax is split in equal
  parts (CIMT art. 9.º n.º 4). The limits are compared with the whole property
  value. ⚠ VERIFY against the AT ofício-circulado: only secondary sources
  confirm this so far.
- A buyer whose age on 31 Dec is exactly max_age + 1 is "likely": they qualify
  only if the deed happens before their birthday.
- At exactly 330 539 € the art. 17.º n.º 3 split uses the 198 347 € limit, while
  one euro above it uses the published 3,8361 % average. Because the official
  average rates are rounded, the IMT differs by about 0,12 €. This is expected.

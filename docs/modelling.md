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
- Category A deduction (art. 25.º): min(gross, 8,54 × IAS), or the
  employee's social-security contributions when higher (n.º 2). We assume
  the general regime's 11 % (Lei 110/2009 art. 53.º), so this matters above
  about 41 700 € of gross salary. Other regimes (CGA, ADSE) are covered by
  the margin.
- Category B (simplified regime) has no contributions deduction: the 0,75
  coefficient already stands in for expenses.
- Category B: simplified regime, coefficient 0,75 (art. 151.º professions);
  the exemption percentage is applied to the taxable category B income.
- Pension income is ignored in the IRS Jovem calculation.
- **Mínimo de existência (art. 70.º)** is modelled exactly as an abatement to
  the rendimento coletável, with three bands (≤ VR, VR–L, > L) and no
  abatement above 2,2 × 14 × IAS. Each person is modelled filing alone.
  Gross income includes the exempt IRS Jovem income, so the abatement is the
  same with and without the exemption.
- Net IRS subtracts the 250 € general-expenses deduction (art. 78.º-B),
  assumed fully used; other deductions à coleta are covered by the margin.
  A property test checks the saving never falls as income rises.

## IMT + IS jovem estimate

- The taxable value is the purchase price; if the VPT is higher, AT uses the VPT.
- Co-buyers: conditions are checked per buyer and the tax is split in equal
  parts (CIMT art. 9.º n.º 4). Rates follow the whole value and apply to each
  share (art. 17.º n.º 6 b)); the IS deduction is reduced proportionally (CIS
  art. 7.º-A n.º 2). All verified in the DL 48-A/2024 text.
- Azores and Madeira: Lei n.º 21/90 raises the IMT escalões by 25 %. We use
  AT's Ofício-Circulado 40129/2026 (Tabelas IV and V: full exemption up to
  413 174 €, partial up to 826 228 €). The averages derived from its "parcela a
  abater" match the mainland ones. The region comes from the municipality the
  user lives in or will live in (DGT CAOP list).
- In the autonomous regions, no official source says whether the IS deduction
  limit (CIS art. 7.º-A) is also raised. Above 330 539 € the IS part is a range
  from the mainland limit to the regional one, and the result says so.
- A buyer whose age on 31 Dec is exactly max_age + 1 is "likely": they qualify
  only if the deed happens before their birthday.
- At exactly 330 539 € the art. 17.º n.º 3 split uses the 198 347 € limit, while
  one euro above it uses the published 3,8361 % average. Because the official
  average rates are rounded, the IMT differs by about 0,12 €. This is expected.

## Shared: income

- `personIncome` = category A gross + category B × 0,75 + pensions. This is a
  proxy for the IRS "rendimento global"; Porta 65 counts category B at 70 %
  instead (its FAQ 14).
- When a rule's income reference year is before the evaluation year and the
  user did not give that year's income, the current income is a proxy. The
  rule is then evaluated at income × (1 ± `model.estimate_margin`), and the
  result is at most "likely".

## Apoio extraordinário à renda

- Income reference year = evaluation year − 2 (IHRU guide: support in 2026 uses
  2024 income). The limit is the 6.º escalão of that income year (39 791 €).
- Uses the user's current rent. The official calculation uses the rent the
  landlord reported (Modelo 2) the year before.
- The 2024-only 1,0494 rent coefficient (DL 103-B/2023) is not applied. The
  IHRU guide updated in December 2025 doesn't apply it either.
- IHRU rent supports (Porta 65) are deducted officially. We only flag this in
  the reasons.

## Abono de família + Garantia para a Infância

- New requests in 2026: 2025 income, IAS 2025 (SS guide). Existing awards are
  reassessed with 2024 income and IAS 2024; we model new requests.
- Age bands use whole years (≤ 2 ↔ ≤ 36 months, ≤ 5 ↔ ≤ 72 months). A child
  aged exactly 36 or 72 months is placed in the older band.
- Children aged 16–23 count only if they are studying, so the result is
  "likely".
- Garantia para a Infância: tops the abono up to 127,33 €/month in total per
  child under 18. Applies when the reference income is < 0,35 × IAS × 14,
  using the same reference-year IAS as the escalão (2025 → 2 560,25 €).
  Both points are from the Guia Prático Garantia para a Infância.
- The 4.º escalão bonus for 2 children uses 39,28 € (Majorações guide, matching
  its totals). The main guide prints 9,28 €.

### Abono pré-natal

- Same escalões and reference year as the abono, but the reference income
  divides by (entitled children + babies expected + 1), as the pré-natal guide
  says. The children's abono divides by (entitled children + 1); unborn babies
  don't count there.
- Per baby: 190,98 / 161,65 / 132,07 / 88,43 € a month (1.º–4.º), times the
  number of babies; +35 % when the pregnant woman is the only adult.
- Paid from the month after week 13 until the birth month (6 months for a
  premature birth). We show 6 to 7 months: 6 is the guide's minimum, 7 is a
  modelling assumption for a full-term pregnancy. Because it is paid per
  pregnancy, it counts in the one-off total.
- "Is pregnant" is one questionnaire answer; we do not check the week.

### Bonificação por deficiência

- Not income-tested. It uses its own question ("needs pedagogical or therapy
  support"), not the 60 % disability flag, because the legal tests differ.
- New requests: up to age 10, paid until the month before the 11th birthday,
  so age 10 shows 1 to 12 months. Ages 11–23 qualify only if the bonificação
  was already paid on 30/09/2019, which we can't know: we say so and point to
  the PSI instead of estimating.
- +50 % for single-parent households (Majorações guide).
- Always "likely": the contribution record (12 of the last 14 months) or need
  (non-contributory regime) is not collected.

## Creche Feliz

- Added at the maintainer's request (outside the brief's MVP list). Lei
  2/2022 and Portaria 198/2022: free creche for children born on or after
  1/9/2021 in the cooperation network, Segurança Social childminders and
  private creches in the bolsa de creches aderentes. Not income-tested.
- The estimate is the value Segurança Social pays the creche per child per
  month (Portaria 198/2022 art. 5.º), which fully replaces the family's fee:
  551,50 € in 2026. The 2025-2026 cooperation addendum's Annex I is an image,
  so the number comes from the Government's announcement of that addendum.
  What a family actually saves depends on the fee it would otherwise pay. The
  result says so.
- Creche is up to age 3 (Portaria 262/2011 art. 3.º). At age 3 the result is 1
  to 12 months, because the child moves to pre-school unless there is no
  place. The questionnaire asks per child "attends or will attend creche".
- Always "likely": a place depends on availability and priorities.

## Tarifa social de energia

- Uses the average discount (33,8 % electricity, 31,2 % gas) on the user's
  bill before taxes. With no bill, it uses ERSE's typical-consumer example
  ± margin. The IEC/ISPGN exemptions and the CAV reduction are not
  quantified.
- "Is or could be a beneficiary": our own abono estimate counts (escalões 1–4
  for electricity, 1.º for gas), and the result is then "likely".
- The income route uses current household income. The DGEG pages don't say
  which year AT uses.

## Porta 65 Jovem

- Subsidy = Quadro I % × min(rent, RMR) × 12. The escalão comes from the
  Quadro V points (Portaria 238/2024/1):
  - A: household equivalence (+0,25 per dependant of a single parent) × 30,
    up to 90;
  - B: rent × 90 / (RM × 60 %), up to 90;
  - C: 30, 20 or 10 for RM below 2,5, below 3,5, or up to 4 × RMR;
  - D: 30 if the rent is at most half the RMR, otherwise (1 − rent/RMR) × 60.
- Quadro V uses "RMA" in criterion D. DL 308/2007 art. 3.º defines RMA and RMR
  identically, so D uses the RMR.
- RM uses last year's income, so the rule is evaluated at the current income
  ± margin.
- Income tests:
  - RM ≤ 4 × RMR;
  - rent ≤ 60 % of RM;
  - RM corrected by the equivalence scale (1 / 0,7 / 0,25 / +0,25 for a
    disability) ≤ 4 × RMMG.
- Typology: Quadro III by household size, one more with a disability; a
  larger typology is accepted if the rent fits the adequate typology's RMR.
- Art. 13.º majorações (dependants, disability, single parent): the low end
  applies them as ×(1 + m), the high end as + m points.
- Art. 13.º n.º 1 location increase: historic or old urban area, ARU or
  critical recovery area +20 %; interior areas (Portaria 1467-A/2001) +10 %.
  It is combined with the n.º 2 increase (n.º 3: one of each), the same × / +
  way. It can't be derived from the municipality (ARUs follow street
  boundaries, and the interior list mixes whole municipalities with
  parishes), so the questionnaire asks. "Não sei" ranges from none to +20 %;
  unanswered adds nothing, and a reason says what could be added.
- Quadro I prints "2" for the 3.º escalão in months 13–24; it is kept as
  published. Only the first-year column is used.

## Porta 65+

- Any age. Eligible with an income drop above 20 % (declared by the user)
  or as a single-parent family.
- Annual gross income ≤ the 6.º escalão (43 090 €), and RM ≤ 4 × RMR.
- First year: rent − 35 % × gross monthly income, clamped to 50–200 €. The
  estimate (and the totals) are this first year, which is what one applies
  for now.
- Renewals (art. 16.º-E n.º 3 b) and c)): 40 % in months 13–36 and 45 % in
  months 37–60, with the same clamp. Shown as a reason, assuming the same
  income and rent; renewals depend on meeting the conditions again.
- Art. 16.º-F applies art. 13.º (majorações) to Porta 65+ "com as necessárias
  adaptações", but its support is not a percentage of the rent, so we don't
  apply them.
- Not cumulative with Porta 65 Jovem: the total counts the larger.

## Garantia pública

- A guarantee, not money: the estimate is 0 €, and the reasons state 15 % of
  the price.
- The income limit (8.º escalão) is checked per borrower against
  `personIncome`, a gross proxy and therefore conservative.
- Contracts until 31/12/2026. An extension is planned in the OE 2027 proposal
  but is not published. Update `garantia_publica.contract_deadline` when it
  is.

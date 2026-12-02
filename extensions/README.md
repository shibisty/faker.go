# faker.go extensions

faker.go is a port of **faker.js 10.6.0**: `localedata/`, `locales/` and
`testdata/fixtures/` come from that release (`scripts/locales/export.sh`,
`scripts/fixtures/export.sh`), and every method faker.js 10.6.0 has returns, for the same
seed, what faker.js 10.6.0 returns — except for the fixes listed below.

What faker.go has on top of the release lives here, apart from the exported data, so that
exporting faker.js again does not lose it.

## Data

- `data/<code>.json` — definitions a faker.js 10.6.0 locale lacks: whole categories or
  single entries. `faker.ExtendLocale` merges them into the locale when its package (or
  `en`, built in) registers it; they never replace faker.js data (a clash is an error).
- `locales/<code>.json` with `locales.json` — whole locales faker.js 10.6.0 does not have.
  `scripts/locales/export.sh` generates their `faker/locales/<code>` packages.

| Extension | Where |
|---|---|
| the `medical` module's data | `en`, `az` |
| locale `is_IS` (Icelandic) | `locales/is_IS.json` |
| more `az` data: airline, animal, book, database, finance, food, hacker, music, science, vehicle, word, company and location entries, person sex and zodiac signs | `data/az.json` |
| `ko` food and vehicle; `tr` dates and job titles; `en_GB` last names; `pt_BR` street addresses and job title patterns; `uz_UZ_latin` phone numbers | `data/*.json` |

## Methods

- `Medical` (allergen, bloodType, condition, department, drugName, procedure, specialty,
  symptom), `Finance.VatNumber` (`finance_vat_data.go`), `Helpers.ArraySamples`, IPv6
  subnets and network presets in `Internet.IPv6`, the `fakerCore` forwarding options of
  `Helpers.Multiple` and `Helpers.UniqueArray`.

## Fixes kept from faker.js after 10.6.0

`internet.jwt` (nbf between iat and exp, #4232), `system.cron` (no `?` in both day fields,
#4227), `number.bigInt` (uniform offsets in small ranges, #4165), `number.int` (no
rounding past the upper bound, #4145), `number.float` (exact decimal `multipleOf`, #4162),
`date` (leap days, #4215 and #4208; no fractional years or days, #4230),
`helpers.fromRegExp` (all negated characters excluded, #4129), `git.branch` (all spaces
replaced, #4080), `finance.currencySymbol` (no endless loop without symbols, #4088).

## Source and checks

Everything above comes from faker.js 8d7e0f2e (MIT, see `SOURCE`), the faker.js state
faker.go 0.2.0 was ported from. `scripts/extensions/record.sh` builds that faker.js with
the locale data files of 10.6.0 (10.6.0 wins where both have a file), exports it, keeps
here what 10.6.0 lacks and records in `testdata/extensions/` the seeded calls and locale
picks that differ from 10.6.0's. The tests check faker.go against both: a call recorded in
`testdata/extensions/fixtures` replaces the same call of `testdata/fixtures`.

Further faker.go changes are made here, the same way: as additions on top of the release.

## Other differences from faker.js 10.6.0

Where faker.js crashes with a JavaScript TypeError on arguments it does not check (for
example `date.between` without a `from` date: "Cannot read properties of undefined
(reading 'toString')"), faker.go panics with a `*faker.Error` that says what is wrong
("Invalid from date: undefined").

# Changelog

## 0.3.0 — 2026-12-02

faker.go is now exactly a port of faker.js **10.6.0**. 0.2.0 was ported from a later
faker.js (8d7e0f2e, unreleased): its locale data now come from the 10.6.0 release, and what
faker.go has beyond the release moved to [extensions](extensions/README.md).

### Changed
- Locale data are faker.js 10.6.0's: for example en last names (473 instead of 534) and
  currencies, ro, nl, hu, id_ID, ko, zh_CN, sv, tr, ... postcodes, states and phone
  formats as in 10.6.0. **Seeded values that use these data differ from 0.2.0.**
- `cell_phone` and `team` definitions of faker.js 10.6.0 are back in the locale data.

### Added
- `extensions/`: faker.go's own data on top of faker.js 10.6.0, merged when a locale is
  registered (`faker.ExtendLocale`); never replaces faker.js data. It keeps everything
  0.2.0 had that 10.6.0 lacks: the `medical` data (en, az), the `is_IS` locale, more az,
  ko, tr, en_GB, pt_BR and uz_UZ_latin data.
- `scripts/extensions/record.sh` regenerates the extensions and their fixtures
  (`testdata/extensions/`), which the tests check next to the 10.6.0 fixtures.

### Kept
- The methods 10.6.0 does not have (`Medical`, `Finance.VatNumber`,
  `Helpers.ArraySamples`, IPv6 subnets) and the faker.js fixes made after 10.6.0
  (`jwt`, `cron`, `bigInt`, `int`, `float`, dates, `fromRegExp`, `git.branch`,
  `currencySymbol`), listed in extensions/README.md.

## 0.2.0 — 2026-12-01

faker.go is now a port of [faker.js](https://fakerjs.dev) (v10.6): all 28 modules, all 78
locales and — for the same seed — the same values. Every seeded call of faker.js' test suite
(2013 calls) and every plain locale list of every locale (8384 picks) match; only
`helpers.enumValue` is not ported (Go has no TypeScript enums).

### Changed (breaking)
- The random source is the MT19937 Mersenne Twister of faker.js instead of `math/rand`.
  `faker.New(42)` produces the same sequence as `faker.seed(42)` in faker.js, and
  **every seed now produces different values than before**. Only the low 32 bits of a
  seed are used, as in faker.js.
- `Bool`, `IntRange`, `FloatRange`, `UUID` and `PickOne` draw randomness the faker.js
  way (`datatype.boolean`, `number.int`, `number.float`, `string.uuid`,
  `helpers.arrayElement`).
- `PickOne` on an empty slice panics with `*faker.Error` ("Cannot get value from empty
  dataset.") instead of a string.
- `f.Person` is the faker.js person module (`*PersonModule`) and uses the faker.js data
  of the locale: names, cities and streets differ from earlier versions, and locales
  other than `en` must be imported (`import _ "faker/locales/ru"`). `ru`, `ua`/`uk`,
  `de`, `fr`, `es` and `pl` data now come from faker.js; for example Polish last names
  are no longer gendered, as in faker.js. `Person.Username` and `Person.Phone` remain
  (deprecated).
- `f.Address` is deprecated and forwards to `f.Location`: `Street()` is
  `Location.StreetAddress()`, the other methods keep their names.
- `f.Internet`, `f.Company`, `f.Lorem` and `f.Date` are the faker.js modules:
  - `Internet.Email`/`Username` follow faker.js (NFKD, faker.js transliteration table,
    base-36 codes for other characters) instead of the old transliteration;
    `Internet.Password(PasswordOptions{...})` replaces `Password(length)` and defaults
    to 15 `\w` characters; `IPv4(IPOptions{...})` accepts networks and CIDR blocks.
  - `Lorem.Words`, `Sentences`, `Paragraphs` take `faker.Length` / options structs
    instead of ints (`Words(faker.Exactly(5))`); `Sentence` has 3-10 words.
  - `Date.Past`/`Future` take `YearRangeOptions` instead of an int; `Date.Between`
    includes `to` and panics when `from` is after `to`, as in faker.js. `Birthday` is
    deprecated in favor of `Birthdate`.
  - `Company.Name` uses the faker.js patterns; `Company.JobTitle` is deprecated.
  - `Person.Phone` (deprecated) and the `phone` tag use the faker.js phone formats of
    the locale; `Person.Username` (deprecated) calls `Internet.Username`.
- The built-in data (`data_*.go`) and `transliterate.go` are removed: all data come from
  faker.js. `Locales()` is deprecated (see `AvailableLocales`).
- Tag generators panicking with `*faker.Error` (invalid arguments) now return the error
  from `Generate`/`FillStruct`.

### Added
- Modules ported from faker.js, checked against faker.js fixtures:
  - `f.Number`: `Int`, `IntMax`, `IntBetween`, `Float`, `FloatMax`, `FloatBetween`,
    `Binary`, `Octal`, `Hex`, `RomanNumeral`, `BigInt` (`multipleOf`, `fractionDigits`,
    distributors).
  - `f.Datatype.Boolean(probability)`.
  - `f.String`: `Alpha`, `Alphanumeric`, `Numeric`, `Binary`, `Octal`, `Hexadecimal`,
    `FromCharacters`, `Sample`, `Symbol`, `Nanoid`, `UUID` (v4 and v7), `ULID`.
  - `f.Helpers`: `Fake` (faker.js `{{module.method(args)}}` templates), `FromRegExp`,
    `ReplaceSymbols`, `ReplaceCreditCardSymbols`, `Slugify`, `Mustache`, `RangeToNumber`;
    generic `ArrayElement`, `ArrayElements`, `ArraySamples`, `WeightedArrayElement`,
    `Shuffle`, `UniqueArray`, `Maybe`, `Multiple`, `ObjectKey`, `ObjectValue`.
- Modules `f.Location` (19 methods: `City`, `StreetAddress`, `ZipCode`, `State`,
  `CountryCode`, `Latitude`, `NearbyGPSCoordinate`, `TimeZone`, …), `f.Person` (`FirstName`,
  `LastName`, `MiddleName`, `FullName`, `Prefix`, `Suffix`, `Sex`, `SexType`, `Gender`,
  `Bio`, `JobTitle`, `JobArea`, `JobType`, `JobDescriptor`, `ZodiacSign`), `f.Finance`
  (`Amount`, `IBAN`, `BIC`, `CreditCardNumber`/`CVV`/`Issuer`, `Currency…`,
  `BitcoinAddress`, `EthereumAddress`, `LitecoinAddress`, `RoutingNumber`, `VATNumber`,
  `PIN`, …) and `f.Commerce` (`ProductName`, `Price`, `ISBN`, `UPC`, `Department`, …),
  checked against faker.js. `faker.IBANValid` checks IBAN checksums.
- Modules `f.Word` (`Noun`, `Verb`, `Adjective`, … with length strategies, `Sample`,
  `Words`), `f.Lorem` (`Lines`, `Slug`, `Text` added), `f.Company` (`CatchPhrase`,
  `BuzzPhrase`, …), `f.Phone` (`Number` with styles, `IMEI`), `f.Internet` (22 methods,
  including `IPv6`, `MAC`, `Port`, `HTTPStatusCode`, `Emoji`, `JWT`, `DisplayName`,
  `DomainName`), `f.Date` (`Anytime`, `Past`, `Future`, `Between`, `Betweens`, `Recent`,
  `Soon`, `Birthdate`, `Month`, `Weekday`, `TimeZone`) and `System.Semver`, checked
  against faker.js.
- Modules `f.Airline`, `f.Animal`, `f.Book`, `f.Color` (numbers as `[]float64`, formatted
  with `faker.ColorCSS` / `faker.ColorBinary`), `f.Database`, `f.Food`, `f.Git`, `f.Hacker`,
  `f.Image`, `f.Medical`, `f.Music`, `f.Science`, `f.System` and `f.Vehicle`.
- Struct tags accept every faker.js method by name with arguments
  (`fake:"finance.iban:countryCode=DE"`, `fake:"number.int:min=1,max=6"`,
  `fake:"helpers.arrayElement:[a,b,c]"`) and `{{...}}` templates. Values are converted to the
  field: numbers into string fields, numeric strings into numeric fields, dates into ISO 8601
  strings, `*big.Int` into integer fields, list results into slices and arrays; integer
  overflow is an error. `Register` refuses names containing a dot (reserved for faker.js
  methods).
- Custom generators: `faker.Register(name, fn)` for all fakers and `(*Faker).Register` for
  one; tags call them with arguments (`fake:"sku:AB,6"`). `(*Faker).Generate(tag)` evaluates
  a tag expression directly. Built-in names cannot be overridden.
- `FillStruct` fills nested structs and `*struct` fields tagged `fake:"fill"` (pointers are
  allocated, recursion stops after `MaxFillDepth` levels), pointer fields of any supported
  type (`*string`, `*int`, `*time.Time`, …), slices and arrays (`[]string`, `[]Struct`,
  `[]*Struct`) with the length from `fakesize:"N"` or `fakesize:"min,max"`
  (default `DefaultSliceSize` = 3), unsigned integers, and named types of the same kind
  (`type Status string`).
- All 78 faker.js locales as data: `en` and `base` are built in, every other locale is a
  package registered by a blank import (`import _ "faker/locales/ru"`, or
  `faker/locales/all`). A locale falls back along its faker.js chain
  (`de_AT` → `de` → `en` → `base`); `ua` is an alias of `uk`. `f.Definitions()` returns
  the merged data, `{{category.entry}}` in `Fake` reads it, `faker.RegisterLocale`
  adds custom locales, `faker.AvailableLocales()` and `faker.LocaleInfo(code)` describe
  them. Regenerated with `scripts/locales/export.sh`; `testdata/locales.jsonl` checks the
  merged data of every locale against faker.js.
  Locale objects keep their JSON key order, as JavaScript does (`creditCardIssuer`
  picks a key).
- `Randomizer` interface, `NewWithRandomizer`, `NewMersenne53Randomizer` (default),
  `NewMersenne32Randomizer`, `(*Faker).Seed`; `Distributor`, `ExponentialDistributor`.
- `faker.Error` (invalid options panic with it, as faker.js throws `FakerError`),
  `faker.Ptr`, `faker.Length` (`Exactly`, `Between`), `faker.Methods()`, `faker.LuhnCheck`.
- Full NFKD normalization (generated from Node with `scripts/unicode/gen_nfkd.mjs`) for
  `Slugify` and usernames.
- `internal/jsmath`: V8's `Math.pow`, `Math.sin`, `Math.cos` and `Math.log10` (fdlibm as
  built into Node 22), so that computed floats are bit-identical to JavaScript; Go's
  `math` package differs in the last bit for many inputs. JavaScript's `toFixed` and
  `toLocaleString` (en-US) are ported for money amounts. Products are kept out of fused
  multiply-add instructions (which JavaScript never uses); a test compiles the packages
  for arm64 and amd64 v3 and fails if the compiler fuses one.
- `testdata/fixtures`: every seeded call of faker.js' own test suite (2025 calls, all
  28 modules), regenerated with `scripts/fixtures/export.sh`, replayed by a Go test.
  Runnable godoc examples (`example_test.go`), including a seeder.
- `NOTICE` with the faker.js license (MIT).

## 0.1.0 — 2026-10-09

### Added
- `Faker.RefDate`: the reference "now" for date generators. With a fixed seed and
  `RefDate`, dates are reproducible too (they used to depend on the current time).
- `faker.Locales()`.
- Tests for every generator, locale, struct tag and type conversion; a fuzz test for tag
  parsing; coverage 98.6%.
- GitHub Actions CI: Linux, Windows, macOS × Go 1.22 and stable, `-race`, coverage gate
  85%, staticcheck, short fuzzing.

### Fixed
- Locale `ua` now applies to people, not only addresses: Ukrainian first and last
  names, `+380` phone numbers, `буд.` in streets and 5-digit zip codes
  (it used to return English names and 6-digit codes).
- Transliteration handles Ukrainian letters `і ї є ґ` and the apostrophe, so emails
  and usernames stay ASCII for every locale.
- `FillStruct` no longer panics on an embedded `*Struct` (filled when not nil) or an
  embedded non-struct type (skipped without a tag, filled with one).
- `FillSlice` supports `[]*T` instead of panicking, and returns an error for slices of
  non-structs; a negative `n` yields an empty slice.
- `PickOne` panics with a clear message on an empty slice instead of an index error.
- Removed a stray `func main()` from the library package.

### Changed
- The package is installed with gtr: `gtr.json` replaces `go.mod` (generated by gtr, not
  committed), and packages of the family are imported by their gtr names (`import "orm"`,
  `"orm/schema"`, `"orm-postgres"`, `"passport"`, …) instead of `github.com/shibisty/...`
  paths (ADR-0001, ADR-0002). Packages that plug into a core list it as a peer dependency.
  CI builds gtr-manager from source and runs `gtr install`.
- Minimum Go version is 1.22 (was 1.26.5 in go.mod, 1.18 in README).
- Locale data lives in one table (`locale.go`); `"uk"` is accepted as an alias of `"ua"`.
  Output for `en` and `ru` with the same seed is unchanged.
- Documentation: methods are safe for concurrent use (they always were); README lists
  only the API that exists and the full set of struct tags.

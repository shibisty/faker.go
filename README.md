# faker.go

[![Patreon](https://c5.patreon.com/external/logo/become_a_patron_button.png)](https://www.patreon.com/cw/shibisty)

> Lightweight fake data generator for Go with zero dependencies.
>
> Generate realistic fake data for tests, database seeders, demos and mock APIs.

[![CI](https://github.com/shibisty/faker.go/actions/workflows/ci.workflow.yml/badge.svg)](https://github.com/shibisty/faker.go/actions/workflows/ci.workflow.yml)
[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Unlike most faker libraries, **faker.go** provides both a familiar API (`faker.js` style) and automatic struct population using tags, making it ideal for database seeding and testing.

> **faker.go is a Go port of [faker.js](https://fakerjs.dev) 10.6.0**: all 27 modules and
> all 77 locales. For the same seed it produces the same values as faker.js 10.6.0; every
> seeded call of faker.js' own test suite is replayed against it (`helpers.enumValue` is
> the only method left out: Go has no TypeScript enums). On top of the release faker.go
> has its own [extensions](extensions/README.md): the `medical` module,
> `finance.vatNumber`, the `is_IS` locale, more locale data, and a few faker.js fixes made
> after 10.6.0.

---

## Features

- ✅ Zero external dependencies
- ✅ The faker.js API in Go: 27 modules (+ `medical`), 269 methods (`faker.person.firstName()` → `f.Person.FirstName()`)
- ✅ Deterministic output for a given seed — the same values as faker.js
- ✅ 77 locales from faker.js (+ `is_IS`), imported only when used (`import _ "faker/locales/uk"`)
- ✅ Automatic struct population with `fake:"..."` tags, including every faker.js method
- ✅ faker.js templates: `f.Helpers.Fake("{{person.firstName}} {{location.city}}")`
- ✅ Custom generators for struct tags (`faker.Register`)
- ✅ Nested structs, pointers and slices in `FillStruct`
- ✅ Valid check digits: IBAN, credit cards (Luhn), ISBN, UPC, VIN, IMEI, ABA routing numbers
- ✅ Unique value generation
- ✅ Generic helpers
- ✅ Perfect for database seeders

---

# Installation

With [gtr](https://github.com/shibisty/gtr):

```bash
gtr add github:shibisty/faker.go
```

Then `import "faker"`.

Requires Go 1.22 or newer.

---

# Quick Start

```go
package main

import (
    "fmt"

    "faker"
)

func main() {
    f := faker.New(42)

    fmt.Println(f.Person.FullName())
    fmt.Println(f.Internet.Email())
    fmt.Println(f.Address.City())
    fmt.Println(f.Company.Name())
}
```

Example output:

```
Nikita Crist
Moises.Sipes-Effertz18@gmail.com
Lolaville
Schaden - Medhurst
```

---

# Deterministic Seeds

Using the same seed always produces the same sequence.

```go
f := faker.New(42)

fmt.Println(f.Person.FullName())
fmt.Println(f.Person.FullName())
```

Perfect for reproducible tests. Determinism holds when one `Faker` is used from a single goroutine.

The random source is faker.js' MT19937 Mersenne Twister, so ported modules return exactly
what faker.js returns for the same seed:

```go
f := faker.New(42)               // faker.seed(42)
f.Number.IntBetween(1, 100)      // 38          faker.number.int({ min: 1, max: 100 })
f.String.AlphaN(8)               // "XMFiidTF"  faker.string.alpha(8)
```

`f.Seed(n)` restarts the sequence; `faker.NewWithRandomizer` plugs in another `faker.Randomizer`.
`Date` generators count from the current time; set `f.RefDate` to a fixed moment to make dates reproducible too:

```go
f := faker.New(42)
f.RefDate = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
```

---

# Locales

All 78 faker.js locales are available. `en` is built in; import any other locale for its
side effect (or `faker/locales/all` for every one) and set `Locale`:

```go
import (
    "faker"
    _ "faker/locales/uk"
    _ "faker/locales/de_AT" // also registers de, its fallback
)

f := faker.New(42)
f.Locale = "uk"            // "ua" works too
f.Person.FullName()        // Ukrainian names from faker.js
f.Locale = "de_AT"
f.Location.City()          // data of de_AT, then de, en, base
```

A locale falls back along its faker.js chain (`de_AT` → `de` → `en` → `base`), and entries a
locale marks as not applicable (for example `person.prefix` in `ru`) panic as in faker.js.
Using a locale that is not imported panics with a hint about the missing import.
`faker.AvailableLocales()` lists the registered codes, `faker.LocaleInfo("uk")` returns
title, endonym and script, and `faker.RegisterLocale` adds your own locale data (faker.js
JSON layout) with a fallback chain. `f.Definitions()` returns the merged data, and
`f.Helpers.Fake("{{location.city_name}}")` reads any entry.

Every ported module uses the locale data.

Usernames and emails are ASCII, made the way faker.js makes them: names are NFKD-normalized
without accents (`Müller` → `Muller`), Cyrillic, Greek, Arabic, Armenian, Hebrew and Farsi
letters are transliterated (`Андрій` → `Andruui`), and other characters become base-36 codes.

---

# Person

```go
f.Person.FirstName()                    // or FirstName(faker.SexFemale)
f.Person.LastName()
f.Person.MiddleName()
f.Person.FullName()                     // may include a prefix or suffix
f.Person.FullName(faker.FullNameOptions{Sex: faker.SexMale})
f.Person.Prefix()                       // "Dr."
f.Person.Sex()                          // "female"
f.Person.Gender()                       // "Agender"
f.Person.JobTitle()                     // "Global Accounts Engineer"
f.Person.ZodiacSign()
```

`Person.Username()` and `Person.Phone()` are kept from earlier versions (deprecated): they
call `Internet.Username()` and `Phone.Number()`.

---

# Internet

```go
f.Internet.Email()                      // "Moises.Sipes-Effertz18@gmail.com"
f.Internet.Email(faker.EmailOptions{FirstName: "Jane", LastName: "Doe", Provider: "acme.dev"})
f.Internet.ExampleEmail()               // @example.com/.net/.org
f.Internet.Username()                   // ASCII, transliterated like faker.js
f.Internet.DisplayName()
f.Internet.URL()                        // "https://pretty-mantel.biz/"
f.Internet.DomainName()
f.Internet.IPv4()                       // IPv4(faker.IPOptions{Network: "private-a"}) or {CIDRBlock: "10.0.0.0/8"}
f.Internet.IPv6()
f.Internet.MAC()
f.Internet.Port()
f.Internet.Password()                   // 15 characters, faker.js rules
f.Internet.Password(faker.PasswordOptions{Length: 20, Memorable: true})
f.Internet.UserAgent()
f.Internet.HTTPMethod()
f.Internet.HTTPStatusCode()             // HTTPStatusCode("clientError")
f.Internet.Emoji()
f.Internet.JWT()
```

---

# Location

```go
f.Location.City()
f.Location.StreetAddress()              // StreetAddress(true) adds the apartment
f.Location.Street()                     // without a building number
f.Location.ZipCode()                    // locale format
f.Location.ZipCode(faker.ZipCodeOptions{State: "CA"}) // en_US
f.Location.State()                      // State(faker.StateOptions{Abbreviated: true})
f.Location.Country()
f.Location.CountryCode()                // CountryCode(faker.Alpha3)
f.Location.Latitude()                   // 4 fraction digits
f.Location.NearbyGPSCoordinate(faker.NearbyOptions{Origin: &[2]float64{50.45, 30.52}, Radius: 5, IsMetric: true})
f.Location.TimeZone()                   // "Europe/Kyiv"
```

`f.Address` (`City`, `Street`, `ZipCode`, `Country`, `FullAddress`) still works and
forwards to `f.Location` (deprecated).

---

# Finance

```go
f.Finance.Amount()                      // "617.87"
f.Finance.Amount(faker.AmountOptions{Min: faker.Ptr(1000.0), Max: faker.Ptr(5000.0), Symbol: "$", AutoFormat: true}) // "$2,431.12"
f.Finance.IBAN(faker.IBANOptions{CountryCode: "DE", Formatted: true}) // valid checksum
f.Finance.BIC()
f.Finance.CreditCardNumber("visa")      // Luhn-valid
f.Finance.CreditCardCVV()
f.Finance.Currency()                    // faker.Currency{Code: "UAH", Name: ..., Symbol: "₴"}
f.Finance.BitcoinAddress()
f.Finance.EthereumAddress()
f.Finance.RoutingNumber()               // ABA check digit
f.Finance.VATNumber("DE")
f.Finance.PIN()

faker.IBANValid("DE89 3704 0044 0532 0130 00") // true
faker.LuhnCheck("4111 1111 1111 1111")         // true
```

---

# Commerce

```go
f.Commerce.ProductName()                // "Ergonomic Wooden Chair"
f.Commerce.Price()                      // "828.99" (last digit tends to 9, 5, 0)
f.Commerce.Price(faker.PriceOptions{Min: faker.Ptr(5.0), Max: faker.Ptr(50.0), Symbol: "€"})
f.Commerce.Department()
f.Commerce.ISBN()                       // ISBN(faker.ISBNOptions{Variant: 10})
f.Commerce.UPC()
```

---

# Company and Phone

```go
f.Company.Name()                        // "Schaden - Medhurst"
f.Company.CatchPhrase()                 // "Upgradable systematic flexibility"
f.Company.BuzzPhrase()                  // "cultivate synergistic e-markets"

f.Phone.Number()                        // "650-610-9983 x06414", locale formats
f.Phone.Number(faker.PhoneOptions{Style: faker.PhoneInternational}) // "+16506109983"
f.Phone.IMEI()                          // Luhn-valid
```

`Company.JobTitle()` is deprecated in favor of `Person.JobTitle()`.

---

# Lorem and Word

```go
f.Lorem.Word()
f.Lorem.Words()                         // 3 words; Words(faker.Exactly(5)) or Words(faker.Between(2, 6))
f.Lorem.Sentence()                      // 3-10 words
f.Lorem.Sentences(faker.SentencesOptions{Count: faker.Exactly(3)})
f.Lorem.Paragraph()                     // 3 sentences
f.Lorem.Paragraphs(faker.ParagraphsOptions{Count: faker.Exactly(2), Separator: faker.Ptr("\n\n")})
f.Lorem.Lines()
f.Lorem.Slug()
f.Lorem.Text()

f.Word.Noun()                           // also Adjective, Adverb, Verb, Conjunction, Interjection, Preposition
f.Word.Noun(faker.WordOptions{Length: faker.Exactly(5)})
f.Word.Sample()
f.Word.Words()
```

---

# Date & Time

Dates are UTC with millisecond precision, relative to `f.RefDate` (now when unset) or the
`RefDate` option.

```go
f.Date.Past()                           // within the last year
f.Date.Past(faker.YearRangeOptions{Years: faker.Exactly(2)})      // within 2 years
f.Date.Future(faker.YearRangeOptions{Years: faker.Between(1, 3)}) // 1 to 3 years ahead
f.Date.Recent()                         // within the last day; Soon() for the next
f.Date.Between(start, end)              // in [start, end]
f.Date.Betweens(start, end)             // 3 sorted dates
f.Date.Anytime()
f.Date.Birthdate()                      // age 18-80
f.Date.Birthdate(faker.BirthdateOptions{Mode: faker.BirthdateAge, Min: 18, Max: 65})
f.Date.Month()                          // Month(faker.CalendarOptions{Abbreviated: true})
f.Date.Weekday()
f.Date.TimeZone()
```

`Date.Birthday(minAge, maxAge)` is kept from earlier versions (deprecated).

---

# More modules

Every faker.js module is available on `Faker`:

```go
f.Airline.Airline()          // faker.Airline{Name: "Aegean Airlines", IATACode: "A3"}
f.Airline.Seat()             // "24D"
f.Animal.Dog()               // also Cat, Bird, Horse, PetName, Type, ...
f.Book.Title()               // also Author, Genre, Publisher, Series, Format
f.Color.Human()              // "lavender"
f.Color.RGB()                // "#5ff3bb"; RGB(faker.RGBOptions{Format: "css"}) gives "rgb(95, 243, 187)"
f.Color.HSL()                // []float64{135, 0.96, 0.73}; faker.ColorCSS(values, "hsl") formats it
f.Database.Column()          // also Type, Collation, Engine, MongodbObjectID
f.Food.Dish()                // also Description, Fruit, Ingredient, Spice, ...
f.Git.CommitEntry()          // also Branch, CommitMessage, CommitSha, CommitDate
f.Hacker.Phrase()
f.Image.URL()                // also Avatar, PersonPortrait, DataURI, URLPicsumPhotos
f.Medical.Condition()        // also BloodType, DrugName, Symptom, ...
f.Music.SongName()           // also Album, Artist, Genre
f.Science.ChemicalElement()  // faker.ChemicalElement{Symbol: "H", Name: "Hydrogen", AtomicNumber: 1}
f.System.FileName()          // also MimeType, FilePath, Cron, NetworkInterface, Semver, ...
f.Vehicle.VIN()              // valid check digit; also Vehicle, Manufacturer, Model, VRM, ...
```

`faker.Methods()` lists all 260+ methods by their faker.js names (`"vehicle.vin"`), which
`f.Helpers.Fake("{{vehicle.vin}}")` can call.

---

# Number, String, Datatype (faker.js)

```go
f.Number.Int()                       // 0 … 2^53-1
f.Number.IntMax(10)                  // 0 … 10
f.Number.IntBetween(1, 6)            // 1 … 6
f.Number.Int(faker.IntOptions{Max: faker.Ptr[int64](100), MultipleOf: 5})
f.Number.Float(faker.FloatOptions{Max: faker.Ptr(100.0), FractionDigits: faker.Ptr(2)})
f.Number.Hex(faker.MinMax{Max: faker.Ptr[int64](255)}) // "a3"
f.Number.RomanNumeral()              // "MCMXCIV"
f.Number.BigInt()                    // *big.Int

f.Datatype.Boolean()                 // or Boolean(0.9) for 90% true

f.String.AlphaN(5)                   // "tXMFi"
f.String.Alphanumeric(faker.AlphaOptions{Length: faker.Between(8, 12), Casing: faker.CasingUpper})
f.String.Numeric(faker.NumericOptions{Length: faker.Exactly(6), NoLeadingZeros: true})
f.String.Hexadecimal(faker.PrefixedOptions{Length: faker.Exactly(6), Prefix: faker.Ptr("#")})
f.String.UUID()                      // v4; UUID(faker.UUIDOptions{Version: 7}) for v7
f.String.ULID()
f.String.Nanoid()
```

Options follow faker.js. Fields whose zero value is a valid choice (such as `Max`) are
pointers — use `faker.Ptr`. Lengths are `faker.Exactly(n)` or `faker.Between(min, max)`.
Invalid options panic with `*faker.Error`, the way faker.js throws `FakerError`.

# Helpers (faker.js)

```go
f.Helpers.Fake("Order #{{string.numeric(6)}}: {{number.int({\"min\": 1, \"max\": 9})}} items")
                                      // "Order #397511: 1 items"
f.Helpers.FromRegExp("[A-Z]{3}-[0-9]{4}") // "HNL-2612"
f.Helpers.ReplaceSymbols("##-??")    // "48-QX"
f.Helpers.ReplaceCreditCardSymbols() // Luhn-valid "6453-…"
f.Helpers.Slugify("Héllo Wörld")     // "Hello-World"

faker.ArrayElement(f, items)
faker.ArrayElements(f, items, faker.Between(1, 3))
faker.WeightedArrayElement(f, []faker.Weighted[string]{{Weight: 9, Value: "ok"}, {Weight: 1, Value: "error"}})
faker.Shuffle(f, items)
faker.Multiple(f, func(i int) string { return f.String.AlphaN(4) }, faker.Exactly(5))
```

`faker.Methods()` lists every method name usable in `Fake` templates.

---

# Utility Functions

```go
f.Bool()
f.IntRange(10, 50)       // inclusive
f.FloatRange(1.5, 10.0)  // [min, max)
f.UUID()                 // valid UUID v4

statuses := []string{"pending", "paid", "cancelled"}
status := faker.PickOne(f, statuses) // any slice type; panics on an empty slice
```

---

# Unique Values

Useful for tables with UNIQUE constraints.

```go
email := f.Unique().Email()
username := f.Unique().Username()
phone := f.Unique().Phone()
```

The generator keeps track of previously generated values and avoids duplicates. If the data set is exhausted, it returns a repeated value after 50 attempts instead of looping forever.

---

# Struct Population

Annotate your struct instead of assigning every field:

```go
type User struct {
    ID    int64     `db:"id"`                 // no tag — left untouched
    Name  string    `db:"name"  fake:"full_name"`
    Email string    `db:"email" fake:"email"`
    Age   int       `db:"age"   fake:"int:18,65"`
    Born  time.Time `db:"born"  fake:"birthday:18,65"`
}

var user User
err := f.FillStruct(&user)

var users []User   // or []*User
err = f.FillSlice(&users, 100)
```

Embedded structs are filled recursively. An embedded `*Base` is filled only if it is not nil.

| Tag | Result |
|---|---|
| `first_name`, `last_name`, `full_name`, `username`, `phone` | Person |
| `email`, `url`, `ipv4`, `password[:length]` | Internet |
| `city`, `street`, `country`, `zip_code`, `address` | Location |
| `company`, `job_title` | Company |
| `word`, `words[:n]`, `sentence`, `sentences[:n]`, `paragraph`, `paragraphs[:n]` | Lorem |
| `bool`, `uuid` | Utility |
| `int[:min,max]`, `float[:min,max]` | Numbers (default 0..100) |
| `date_past[:years]`, `date_future[:years]`, `birthday[:minAge,maxAge]` | `time.Time` |
| `fill` | Fill a nested struct / `*struct` / slice of them recursively |
| `-` | Skip the field |
| `module.method[:args]`, `{{...}}` | Any faker.js method or template (see below) |
| any registered name | Custom generator (see below) |

Numeric values are converted to the field type (`int8`…`int64`, `uint8`…`uint64`, `float32`, `float64`),
and values are converted to named types of the same kind (`type Status string`).
An unknown tag or an incompatible field type returns an error that names the field.

## faker.js methods in tags

Every faker.js method works as a tag under its faker.js name (`faker.Methods()` lists them):

```go
type Order struct {
    ID       string    `fake:"string.uuid"`
    Customer string    `fake:"{{person.firstName}} {{person.lastName}}"`   // a Fake template
    Status   string    `fake:"helpers.arrayElement:[new,paid,shipped]"`
    Items    int       `fake:"number.int:min=1,max=5"`
    Total    float64   `fake:"commerce.price:min=5,max=500"`              // "217.99" → 217.99
    IBAN     string    `fake:"finance.iban:countryCode=DE,formatted=true"`
    Code     string    `fake:"string.alpha:length.min=4,length.max=6,casing=upper"`
    Plate    string    `fake:"helpers.fromRegExp:[A-Z]{3}-[0-9]{3}"`
    Color    []float64 `fake:"color.hsl"`                                // a list fills the slice
    Created  time.Time `fake:"date.past:years=2"`
    Shipped  string    `fake:"date.soon"`                                // ISO 8601 string
}
```

- Arguments follow faker.js: positional values (`number.int:100`) and `key=value` options, which form
  one options object (`length.min=4` nests). Values are JSON literals when they parse
  (`10`, `true`, `"text"`), otherwise strings; `[a,b]` is a list. Commas inside `()`, `[]`, `{}` or quotes
  do not split arguments, and `\,` is a literal comma.
- A tag containing `{{` is evaluated with `f.Helpers.Fake`.
- Results are converted: numbers into any numeric or string field, numeric strings
  (`finance.amount`, `commerce.price`) into numeric fields, dates into `time.Time` or an ISO 8601 string,
  `*big.Int` into integer, string or `*big.Int` fields, and list results into slices or arrays.
- Invalid arguments return an error (faker.js would throw), for example `number.int:min=9,max=1`.

## Nested structs, pointers and slices

```go
type Address struct {
    City   string `fake:"city"`
    Street string `fake:"street"`
}

type Customer struct {
    Name     string     `fake:"full_name"`
    Home     Address    `fake:"fill"`                    // nested struct
    Billing  *Address   `fake:"fill"`                    // allocated when nil
    Previous []Address  `fake:"fill" fakesize:"0,3"`     // 0–3 addresses
    Tags     []string   `fake:"word" fakesize:"5"`       // 5 words
    Scores   []int      `fake:"int:1,10"`                // 3 numbers (default size)
    Nickname *string    `fake:"username"`                // pointers to any supported type
    Born     *time.Time `fake:"birthday:18,65"`
}
```

- `fakesize:"N"` or `fakesize:"min,max"` sets a slice length; without it the length is `faker.DefaultSliceSize` (3). Arrays are filled element by element.
- Only fields tagged `fill` are recursed into, so untagged nested structs and nil pointers stay as they are.
- Self-referencing types stop after `faker.MaxFillDepth` (5) levels.

## Custom generators

```go
faker.Register("sku", func(f *faker.Faker, args []string) (any, error) {
    prefix := "SKU"
    if len(args) > 0 {
        prefix = args[0]
    }
    return fmt.Sprintf("%s-%06d", prefix, f.IntRange(0, 999999)), nil
})

type Product struct {
    SKU  string `fake:"sku"`        // SKU-042137
    Code string `fake:"sku:AB"`     // AB-918273
}
```

- `faker.Register` adds a generator for every `Faker`; `f.Register` adds it to one `Faker` and wins over a package-level one of the same name.
- Built-in names (and `fill`, `-`) cannot be overridden; names may not contain `:`, `,` or spaces.
- Draw randomness from `f` (`f.IntRange`, `faker.PickOne`, …) so seeded output stays reproducible.
- `f.Generate("sku:AB")` evaluates any tag expression directly.

---

# Example Seeder

```go
type Order struct {
    ID     string    `fake:"string.uuid"`
    Status string    `fake:"helpers.arrayElement:[new,paid,shipped]"`
    Total  float64   `fake:"commerce.price:min=5,max=500"`
    Placed time.Time `fake:"date.past:years=1"`
}

type User struct {
    ID     int64     // left to the database
    Name   string    `fake:"person.fullName"`
    Email  string    `fake:"-"`                     // set below, unique
    Age    int       `fake:"number.int:min=18,max=80"`
    City   string    `fake:"location.city"`
    Orders []Order   `fake:"fill" fakesize:"1,3"`
}

f := faker.New(7)
f.RefDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) // dates relative to a fixed day

var users []User
if err := f.FillSlice(&users, 1000); err != nil {
    return err
}
for i := range users {
    users[i].Email = f.Unique().Email()
}
```

With a seed and a fixed `RefDate` the data are the same on every run, so a seeded database
is reproducible. `example_test.go` holds this seeder as a runnable example.

---

# Thread Safety

All methods are safe to call from several goroutines: access to the random source is synchronized.
The sequence is deterministic only within a single goroutine, and `Locale` must not be changed while other goroutines use the same `Faker`.
For reproducible parallel seeding, create one `Faker` per goroutine with its own seed.

---

# Development

In a checkout, run `gtr install` once (it generates `go.mod`), then:

```bash
gtr run test -- -race -cover
```

`testdata/fixtures` holds every seeded call of faker.js' own test suite and `TestFakerJSFixtures`
replays them against the port; `testdata/locales.jsonl` checks the data of every locale.
`internal/jsmath` ports V8's `Math.pow`, `sin`, `cos` and `log10` so that floats are bit-identical,
and `TestNoFusedMultiplyAdd` checks that no product is fused into an FMA instruction on arm64 or
amd64 v3 (JavaScript never fuses). In float code, wrap a product that feeds an addition in
`float64(...)`.

Generated files come from a faker.js checkout (Node, pnpm, bash and python3 required) and are
committed, so users of the package need none of these tools:

```bash
scripts/fixtures/export.sh /path/to/faker-js   # testdata/fixtures (after `pnpm install` there)
scripts/locales/export.sh  /path/to/faker-js   # localedata/, locales/, *_data.go, nfkd_table.go,
                                               # testdata/locales.jsonl
```

To follow a new faker.js release: run both scripts, then `go test ./...` shows every method whose
output changed.

faker.go is a port of faker.js; see [NOTICE](NOTICE) for its license.

With the `go` shim (`gtr self shims`), plain go commands work too:

```bash
go vet ./...
go test -run '^$' -fuzz=FuzzGenerate -fuzztime=30s .
```

---

# Why another faker library?

- No dependencies
- faker.js compatible: the same methods, data and — for a seed — the same values
- Small footprint: only `en` data are built in (about 400 KB); other locales are opt-in packages
- Deterministic output
- Generic helpers
- Struct tag support
- Database seeding focused

---

# License

MIT

[![Patreon](https://c5.patreon.com/external/logo/become_a_patron_button.png)](https://www.patreon.com/cw/shibisty)

If this project helps you, consider supporting its development on Patreon ❤️

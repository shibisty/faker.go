// Package faker generates realistic fake data for database seeders and tests.
// It is a Go port of faker.js (https://fakerjs.dev) v10.6 with zero external
// dependencies: the same 28 modules, the same locale data and, for the same
// seed, the same values.
//
// There are three ways to use it.
//
// Direct API calls, as in faker.js (faker.person.firstName() → f.Person.FirstName()):
//
//	f := faker.New(42)      // faker.seed(42)
//	f.Person.FullName()     // "Nikita Cormier"
//	f.Internet.Email()
//	f.Location.City()
//	f.Finance.IBAN(faker.IBANOptions{CountryCode: "DE"})
//
// faker.js templates:
//
//	f.Helpers.Fake("{{person.firstName}} from {{location.city}}")
//
// Tag-based struct population, useful for seeders: the model already has
// `db:"..."` tags for the ORM, and `fake:"..."` tags can sit next to them.
// Any faker.js method can be a tag:
//
//	type User struct {
//		Name  string `db:"name"  fake:"person.fullName"`
//		Email string `db:"email" fake:"internet.email"`
//		Age   int    `db:"age"   fake:"number.int:min=18,max=65"`
//	}
//
//	var u User
//	f.FillStruct(&u)
//
// English is built in; other locales are registered by importing their
// package (import _ "faker/locales/uk") and selected with Faker.Locale.
package faker

import (
	"sync"
	"time"
)

// Faker generates fake data.
//
// Methods are safe to call from several goroutines: access to the random
// source is synchronized. The generated sequence is deterministic for a
// given seed only when the Faker is used from a single goroutine, and the
// Locale field must not be changed while other goroutines use the Faker.
type Faker struct {
	rnd Randomizer
	mu  sync.Mutex

	gensMu sync.RWMutex
	gens   map[string]Generator

	// Locale is the faker.js locale code ("en" by default, "ru", "uk",
	// "de_AT", ...). Locales other than en must be registered by importing
	// their package (import _ "faker/locales/ru"); "ua" is an alias of "uk".
	// See AvailableLocales.
	Locale string

	// RefDate is the "now" that Date.Past, Date.Future, Date.Birthday and the
	// date_past/date_future/birthday tags count from. Zero (default) means
	// time.Now(). Set it together with a seed to make dates reproducible:
	//
	//	f := faker.New(42)
	//	f.RefDate = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	RefDate time.Time

	// Modules ported from faker.js. With the same seed they produce the same
	// values as faker.js (faker.seed(42) in JS == faker.New(42) in Go).
	Number   *NumberModule
	Datatype *DatatypeModule
	String   *StringModule
	Helpers  *HelpersModule
	Location *LocationModule
	Finance  *FinanceModule
	Commerce *CommerceModule
	Word     *WordModule
	Phone    *PhoneModule
	System   *SystemModule
	Airline  *AirlineModule
	Animal   *AnimalModule
	Book     *BookModule
	Color    *ColorModule
	Database *DatabaseModule
	Food     *FoodModule
	Git      *GitModule
	Hacker   *HackerModule
	Image    *ImageModule
	Medical  *MedicalModule
	Music    *MusicModule
	Science  *ScienceModule
	Vehicle  *VehicleModule

	Person   *PersonModule
	Internet *InternetModule
	Address  *AddressGen
	Company  *CompanyModule
	Lorem    *LoremModule
	Date     *DateModule

	uniqueMu   sync.Mutex
	uniqueSeen map[string]map[string]struct{}
}

// New creates a new Faker instance.
//
//	faker.New()      // non-deterministic (seeded with the current time)
//	faker.New(42)    // deterministic: the same seed always produces the same
//	                 // sequence, which is useful for reproducible tests and seed data
//
// The random source is the MT19937 Mersenne Twister of faker.js, so a seed
// gives the same sequence as faker.seed(seed) in faker.js. Only the low 32
// bits of the seed are used, as in faker.js.
func New(seed ...int64) *Faker {
	s := time.Now().UnixNano()
	if len(seed) > 0 {
		s = seed[0]
	}
	return NewWithRandomizer(NewMersenne53Randomizer(s))
}

// NewWithRandomizer creates a Faker that draws randomness from r.
func NewWithRandomizer(r Randomizer) *Faker {
	f := &Faker{
		rnd:        r,
		Locale:     "en",
		uniqueSeen: map[string]map[string]struct{}{},
	}

	f.Number = &NumberModule{f: f}
	f.Datatype = &DatatypeModule{f: f}
	f.String = &StringModule{f: f}
	f.Helpers = &HelpersModule{f: f}
	f.Location = &LocationModule{f: f}
	f.Finance = &FinanceModule{f: f}
	f.Commerce = &CommerceModule{f: f}
	f.Word = &WordModule{f: f}
	f.Phone = &PhoneModule{f: f}
	f.System = &SystemModule{f: f}
	f.Airline = &AirlineModule{f: f}
	f.Animal = &AnimalModule{f: f}
	f.Book = &BookModule{f: f}
	f.Color = &ColorModule{f: f}
	f.Database = &DatabaseModule{f: f}
	f.Food = &FoodModule{f: f}
	f.Git = &GitModule{f: f}
	f.Hacker = &HackerModule{f: f}
	f.Image = &ImageModule{f: f}
	f.Medical = &MedicalModule{f: f}
	f.Music = &MusicModule{f: f}
	f.Science = &ScienceModule{f: f}
	f.Vehicle = &VehicleModule{f: f}

	f.Person = &PersonModule{f: f}
	f.Internet = &InternetModule{f: f}
	f.Address = &AddressGen{f: f}
	f.Company = &CompanyModule{f: f}
	f.Lorem = &LoremModule{f: f}
	f.Date = &DateModule{f: f}

	return f
}

// Seed resets the random source, the counterpart of faker.seed(seed).
func (f *Faker) Seed(seed int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rnd.Seed(seed)
}

// next returns the next value of the randomizer in [0, 1).
func (f *Faker) next() float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.rnd.Next()
}

// intn returns a value in [0, n), consuming randomness exactly like
// faker.js number.int({ max: n - 1 }).
func (f *Faker) intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(f.Number.intRaw(0, float64(n-1), 1, nil))
}

func (f *Faker) float01() float64 { return f.next() }

// PickOne returns a random element from a non-empty slice of any type, the
// same way as faker.js helpers.arrayElement. It panics if items is empty.
// Useful for custom value lists (for example, order statuses) directly
// inside your seeder code.
func PickOne[T any](f *Faker, items []T) T { return ArrayElement(f, items) }

// Bool returns a random boolean value (faker.js datatype.boolean()).
func (f *Faker) Bool() bool { return f.Datatype.Boolean() }

// IntRange returns a random integer in the inclusive range [min, max]
// (faker.js number.int({ min, max })). It returns min when max <= min.
func (f *Faker) IntRange(min, max int) int {
	if max <= min {
		return min
	}
	return int(f.Number.intRaw(float64(min), float64(max), 1, nil))
}

// FloatRange returns a random floating-point number in the range [min, max).
func (f *Faker) FloatRange(min, max float64) float64 {
	if max <= min {
		return min
	}
	return min + float64(f.float01()*(max-min)) // float64(): no FMA, as in JS
}

// UUID generates a random UUID v4 (faker.js string.uuid()).
func (f *Faker) UUID() string { return f.String.UUID() }

// unique wraps a generator function and guarantees that values generated
// under the given name (for example, "email") will not repeat within this
// Faker instance. After a limited number of attempts, it returns the last
// generated value anyway to avoid an infinite loop when the source dataset
// is too small.
func (f *Faker) unique(name string, gen func() string) string {
	const maxAttempts = 50

	f.uniqueMu.Lock()
	defer f.uniqueMu.Unlock()

	seen, ok := f.uniqueSeen[name]
	if !ok {
		seen = map[string]struct{}{}
		f.uniqueSeen[name] = seen
	}

	var value string
	for i := 0; i < maxAttempts; i++ {
		value = gen()
		if _, exists := seen[value]; !exists {
			seen[value] = struct{}{}
			return value
		}
	}

	seen[value] = struct{}{}
	return value
}

// UniqueFaker wraps Faker and guarantees that generators for unique fields
// (email, username, phone) never produce duplicates within the same Faker
// instance. This is especially useful when seeding tables with UNIQUE
// constraints.
type UniqueFaker struct{ f *Faker }

// Unique returns a UniqueFaker wrapper for this Faker.
func (f *Faker) Unique() *UniqueFaker { return &UniqueFaker{f: f} }

// Email returns an email that has not been returned by Unique().Email() before.
func (u *UniqueFaker) Email() string {
	return u.f.unique("email", func() string { return u.f.Internet.Email() })
}

// Username returns a username that has not been returned by Unique().Username() before.
func (u *UniqueFaker) Username() string {
	return u.f.unique("username", func() string { return u.f.Internet.Username() })
}

// Phone returns a phone number that has not been returned by Unique().Phone() before.
func (u *UniqueFaker) Phone() string { return u.f.unique("phone", u.f.Person.Phone) }

// now returns RefDate, or the current time when RefDate is zero.
func (f *Faker) now() time.Time {
	if f.RefDate.IsZero() {
		return time.Now()
	}
	return f.RefDate
}

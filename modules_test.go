package faker_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"faker"
)

// Property tests for location, person, finance and commerce. Exact values
// are checked against faker.js by TestFakerJSFixtures; these cover the Go
// API and the check digits.

func TestFinanceChecksums(t *testing.T) {
	f := faker.New(7)
	for _, code := range []string{"DE", "FR", "GB", "PL", "ES", "AL"} {
		for i := 0; i < 50; i++ {
			iban := f.Finance.IBAN(faker.IBANOptions{CountryCode: code, Formatted: i%2 == 0})
			if !strings.HasPrefix(iban, code) || !faker.IBANValid(iban) {
				t.Fatalf("IBAN %q is not valid", iban)
			}
		}
	}
	for i := 0; i < 200; i++ {
		if iban := f.Finance.IBAN(); !faker.IBANValid(iban) {
			t.Fatalf("random IBAN %q is not valid", iban)
		}
		if n := f.Finance.CreditCardNumber(); !faker.LuhnCheck(n) {
			t.Fatalf("card %q fails Luhn", n)
		}
		if n := f.Finance.CreditCardNumber("visa"); !faker.LuhnCheck(n) || !strings.HasPrefix(n, "4") {
			t.Fatalf("visa %q", n)
		}
		rn := f.Finance.RoutingNumber()
		if len(rn) != 9 || !abaValid(rn) {
			t.Fatalf("routing number %q", rn)
		}
	}
	if faker.IBANValid("DE00") || faker.IBANValid("DE89370400440532013001") {
		t.Error("IBANValid accepts invalid IBANs")
	}
	if !faker.IBANValid("DE89 3704 0044 0532 0130 00") {
		t.Error("IBANValid rejects a valid IBAN")
	}
	expectFakerPanic(t, "unknown IBAN country", func() { f.Finance.IBAN(faker.IBANOptions{CountryCode: "XX"}) })
	expectFakerPanic(t, "unknown VAT country", func() { f.Finance.VATNumber("XX") })
	expectFakerPanic(t, "unknown bitcoin type", func() { f.Finance.BitcoinAddress(faker.BitcoinOptions{Type: "nope"}) })
	expectFakerPanic(t, "pin length", func() { f.Finance.PIN(0) })

	if v := f.Finance.VATNumber("DE"); !regexp.MustCompile(`^DE\d{9}$`).MatchString(v) {
		t.Errorf("VAT DE %q", v)
	}
	if a := f.Finance.Amount(faker.AmountOptions{Min: faker.Ptr(1000.0), Max: faker.Ptr(5000.0), Symbol: "$", AutoFormat: true}); !regexp.MustCompile(`^\$\d,\d{3}\.\d{2}$`).MatchString(a) {
		t.Errorf("Amount %q", a)
	}
	if b := f.Finance.BIC(faker.BICOptions{IncludeBranchCode: faker.Ptr(true)}); len(b) != 11 {
		t.Errorf("BIC with branch %q", b)
	}
	if a := f.Finance.BitcoinAddress(faker.BitcoinOptions{Type: faker.BitcoinTaproot, Network: faker.BitcoinTestnet}); !strings.HasPrefix(a, "tb1p") || len(a) != 62 {
		t.Errorf("taproot testnet %q", a)
	}
	if len(f.Finance.AccountNumber()) != 8 || len(f.Finance.PIN()) != 4 || len(f.Finance.CreditCardCVV()) != 3 {
		t.Error("default lengths")
	}
	if c := f.Finance.Currency(); c.Code == "" || c.Name == "" {
		t.Errorf("Currency %+v", c)
	}
	for _, s := range []string{f.Finance.AccountName(), f.Finance.CurrencyCode(), f.Finance.CurrencyName(), f.Finance.CurrencyNumericCode(),
		f.Finance.CurrencySymbol(), f.Finance.CreditCardIssuer(), f.Finance.EthereumAddress(), f.Finance.LitecoinAddress(), f.Finance.TransactionType()} {
		if s == "" {
			t.Error("empty finance value")
		}
	}
}

func abaValid(s string) bool {
	w := []int{3, 7, 1}
	sum := 0
	for i, c := range s {
		sum += int(c-'0') * w[i%3]
	}
	return sum%10 == 0
}

func TestCommerceCodes(t *testing.T) {
	f := faker.New(9)
	for i := 0; i < 200; i++ {
		isbn := strings.ReplaceAll(f.Commerce.ISBN(), "-", "")
		if len(isbn) != 13 || !ean13Valid(isbn) {
			t.Fatalf("ISBN-13 %q", isbn)
		}
		isbn10 := f.Commerce.ISBN(faker.ISBNOptions{Variant: 10, Separator: faker.Ptr("")})
		if len(isbn10) != 10 || !isbn10Valid(isbn10) {
			t.Fatalf("ISBN-10 %q", isbn10)
		}
		upc := f.Commerce.UPC("0123")
		if len(upc) != 12 || !strings.HasPrefix(upc, "0123") || !ean13Valid("0"+upc) {
			t.Fatalf("UPC %q", upc)
		}
		p, err := strconv.ParseFloat(f.Commerce.Price(faker.PriceOptions{Min: faker.Ptr(10.0), Max: faker.Ptr(20.0)}), 64)
		if err != nil || p < 10 || p > 20 {
			t.Fatalf("Price %v %v", p, err)
		}
	}
	if p := f.Commerce.Price(faker.PriceOptions{Min: faker.Ptr(-1.0), Symbol: "€"}); p != "€0" {
		t.Errorf("negative price %q", p)
	}
	if p := f.Commerce.Price(faker.PriceOptions{Min: faker.Ptr(5.0), Max: faker.Ptr(5.0), Dec: faker.Ptr(1)}); p != "5.0" {
		t.Errorf("fixed price %q", p)
	}
	if p := f.Commerce.Price(faker.PriceOptions{Dec: faker.Ptr(0)}); strings.Contains(p, ".") {
		t.Errorf("price without decimals %q", p)
	}
	expectFakerPanic(t, "UPC letters", func() { f.Commerce.UPC("12a") })
	expectFakerPanic(t, "UPC too long", func() { f.Commerce.UPC("123456789012") })
	for _, s := range []string{f.Commerce.Department(), f.Commerce.Product(), f.Commerce.ProductAdjective(),
		f.Commerce.ProductMaterial(), f.Commerce.ProductName(), f.Commerce.ProductDescription()} {
		if s == "" || strings.Contains(s, "{{") {
			t.Errorf("commerce value %q", s)
		}
	}
}

func ean13Valid(s string) bool {
	sum := 0
	for i, c := range s {
		d := int(c - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return sum%10 == 0
}

func isbn10Valid(s string) bool {
	sum := 0
	for i, c := range s {
		d := int(c - '0')
		if c == 'X' {
			d = 10
		}
		sum += d * (i + 1)
	}
	return sum%11 == 0
}

func TestLocationAPI(t *testing.T) {
	f := faker.New(4)
	f.Locale = "en_US"
	if z := f.Location.ZipCode(faker.ZipCodeOptions{State: "AK"}); z < "99501" || z > "99950" {
		t.Errorf("ZipCode for AK %q", z)
	}
	if z := f.Location.ZipCode(faker.ZipCodeOptions{Format: "##-??"}); !regexp.MustCompile(`^\d\d-[A-Z]{2}$`).MatchString(z) {
		t.Errorf("ZipCode with format %q", z)
	}
	expectFakerPanic(t, "unknown state", func() { f.Location.ZipCode(faker.ZipCodeOptions{State: "XX"}) })

	for i := 0; i < 100; i++ {
		lat := f.Location.Latitude(faker.CoordinateOptions{Min: faker.Ptr(10.0), Max: faker.Ptr(20.0), Precision: faker.Ptr(2)})
		if lat < 10 || lat > 20 {
			t.Fatalf("Latitude %v", lat)
		}
		c := f.Location.NearbyGPSCoordinate(faker.NearbyOptions{Origin: &[2]float64{89.99, 179.99}, Radius: 100, IsMetric: true})
		if c[0] < -90 || c[0] > 90 || c[1] < -180 || c[1] > 180 {
			t.Fatalf("NearbyGPSCoordinate wraps badly: %v", c)
		}
	}
	if c := f.Location.NearbyGPSCoordinate(); c[0] < -90 || c[0] > 90 {
		t.Errorf("random coordinate %v", c)
	}
	if code := f.Location.CountryCode(faker.Alpha3); len(code) != 3 {
		t.Errorf("alpha-3 %q", code)
	}
	if code := f.Location.CountryCode(faker.Numeric); len(code) != 3 {
		t.Errorf("numeric %q", code)
	}
	if l := f.Location.Language(); l.Name == "" || len(l.Alpha2) != 2 {
		t.Errorf("Language %+v", l)
	}
	if d := f.Location.Direction(faker.DirectionOptions{Abbreviated: true}); len(d) > 2 {
		t.Errorf("abbreviated direction %q", d)
	}
	for _, s := range []string{f.Location.BuildingNumber(), f.Location.CardinalDirection(), f.Location.OrdinalDirection(),
		f.Location.City(), f.Location.Continent(), f.Location.Country(), f.Location.County(), f.Location.PostalAddress(),
		f.Location.SecondaryAddress(), f.Location.State(), f.Location.State(faker.StateOptions{Abbreviated: true}),
		f.Location.Street(), f.Location.StreetAddress(true), f.Location.TimeZone()} {
		if s == "" || strings.Contains(s, "{{") || strings.Contains(s, "#") {
			t.Errorf("location value %q", s)
		}
	}
}

func TestPersonAPI(t *testing.T) {
	f := faker.New(5)
	for i := 0; i < 50; i++ {
		_ = f.Person.FirstName(faker.SexGeneric)
		_ = f.Person.LastName(faker.SexFemale)
		_ = f.Person.MiddleName(faker.SexMale)
		if s := f.Person.SexType(true); s != faker.SexFemale && s != faker.SexMale && s != faker.SexGeneric {
			t.Fatalf("SexType %q", s)
		}
	}
	if n := f.Person.FullName(faker.FullNameOptions{FirstName: "Ada", LastName: "Lovelace"}); !strings.Contains(n, "Ada") || !strings.Contains(n, "Lovelace") {
		t.Errorf("FullName with names %q", n)
	}
	f.Locale = "ru"
	for i := 0; i < 50; i++ {
		// ru has gendered last name patterns ("Иванов"/"Иванова").
		if n := f.Person.LastName(faker.SexFemale); n == "" {
			t.Fatal("ru female last name")
		}
	}
	// ru marks prefixes as not applicable (null), as faker.js does.
	expectFakerPanic(t, "ru prefix", func() { f.Person.Prefix() })
	f.Locale = "en"
	for _, s := range []string{f.Person.Gender(), f.Person.Sex(), f.Person.Prefix(), f.Person.JobTitle(), f.Person.JobArea(),
		f.Person.JobDescriptor(), f.Person.JobType(), f.Person.ZodiacSign()} {
		if s == "" || strings.Contains(s, "{{") {
			t.Errorf("person value %q", s)
		}
	}
	if f.Person.Suffix() == "" || f.Person.Bio() == "" {
		t.Error("Suffix/Bio")
	}
}

func expectFakerPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if _, ok := recover().(*faker.Error); !ok {
			t.Errorf("%s: expected a *faker.Error panic", name)
		}
	}()
	fn()
}

func TestDateAPI(t *testing.T) {
	f := faker.New(8)
	ref := time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC) // leap day
	f.RefDate = ref
	for i := 0; i < 100; i++ {
		if d := f.Date.Recent(faker.DayRangeOptions{Days: faker.Exactly(3)}); d.After(ref) || d.Before(ref.AddDate(0, 0, -3)) {
			t.Fatalf("Recent %v", d)
		}
		if d := f.Date.Soon(faker.DayRangeOptions{Days: faker.Between(2, 5)}); d.Before(ref.AddDate(0, 0, 2)) || d.After(ref.AddDate(0, 0, 5)) {
			t.Fatalf("Soon %v", d)
		}
		if d := f.Date.Anytime(); d.Before(ref.AddDate(-1, 0, -1)) || d.After(ref.AddDate(1, 0, 1)) {
			t.Fatalf("Anytime %v", d)
		}
		if d := f.Date.Past(faker.YearRangeOptions{Years: faker.Between(5, 10)}); d.After(ref.AddDate(-5, 0, 0)) || d.Before(ref.AddDate(-10, 0, -1)) {
			t.Fatalf("Past 5-10 %v", d)
		}
		if d := f.Date.Birthdate(faker.BirthdateOptions{Mode: faker.BirthdateYear, Min: 1990, Max: 1991}); d.Year() < 1990 || d.Year() > 1991 {
			t.Fatalf("Birthdate year %v", d)
		}
		if d := f.Date.Birthdate(); ref.Year()-d.Year() < 18 || ref.Year()-d.Year() > 81 {
			t.Fatalf("Birthdate %v", d)
		}
	}
	dates := f.Date.Betweens(ref, ref.AddDate(0, 1, 0), faker.Exactly(5))
	for i := 1; i < len(dates); i++ {
		if dates[i].Before(dates[i-1]) {
			t.Fatal("Betweens is not sorted")
		}
	}
	f.Locale = "ru"
	if m := f.Date.Month(faker.CalendarOptions{Context: true}); !strings.HasSuffix(m, "я") && !strings.HasSuffix(m, "а") {
		t.Errorf("ru month in context %q", m)
	}
	for _, s := range []string{f.Date.Month(faker.CalendarOptions{Abbreviated: true}), f.Date.Weekday(), f.Date.Weekday(faker.CalendarOptions{Abbreviated: true, Context: true}), f.Date.TimeZone()} {
		if s == "" {
			t.Error("empty date value")
		}
	}
	expectFakerPanic(t, "days 0", func() { f.Date.Recent(faker.DayRangeOptions{Days: faker.Exactly(0)}) })
	expectFakerPanic(t, "years min >= max", func() { f.Date.Future(faker.YearRangeOptions{Years: faker.Between(3, 2)}) })
	expectFakerPanic(t, "age max < min", func() { f.Date.Birthdate(faker.BirthdateOptions{Mode: faker.BirthdateAge, Min: 30, Max: 20}) })
	expectFakerPanic(t, "year max < min", func() { f.Date.Birthdate(faker.BirthdateOptions{Mode: faker.BirthdateYear, Min: 2000, Max: 1990}) })
	expectFakerPanic(t, "unknown mode", func() { f.Date.Birthdate(faker.BirthdateOptions{Mode: "decade"}) })
	if _, err := f.Generate("date_past:0"); err == nil {
		t.Error("tag with an invalid range should return an error")
	}
}

func TestWordStrategies(t *testing.T) {
	f := faker.New(2)
	if w := f.Word.Noun(faker.WordOptions{Length: faker.Exactly(5)}); len(w) != 5 {
		t.Errorf("noun of length 5: %q", w)
	}
	if w := f.Word.Verb(faker.WordOptions{Length: faker.Exactly(99), Strategy: faker.StrategyClosest}); w == "" {
		t.Error("closest")
	}
	short := f.Word.Adjective(faker.WordOptions{Strategy: faker.StrategyShortest})
	long := f.Word.Adjective(faker.WordOptions{Strategy: faker.StrategyLongest})
	if len(short) >= len(long) {
		t.Errorf("shortest %q, longest %q", short, long)
	}
	if w := f.Word.Adverb(faker.WordOptions{Length: faker.Exactly(99), Strategy: faker.StrategyAnyLength}); w == "" {
		t.Error("any-length")
	}
	expectFakerPanic(t, "fail strategy", func() { f.Word.Noun(faker.WordOptions{Length: faker.Exactly(99)}) })
	expectFakerPanic(t, "sample without matches", func() { f.Word.Sample(faker.WordOptions{Length: faker.Exactly(99)}) })
	for _, s := range []string{f.Word.Conjunction(), f.Word.Interjection(), f.Word.Preposition(), f.Word.Sample(), f.Word.Words(faker.Exactly(4))} {
		if s == "" {
			t.Error("empty word")
		}
	}
	f.Locale = "de"
	if s := f.Lorem.Sentence(); s == "" {
		t.Error("de sentence")
	}
}

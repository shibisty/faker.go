package faker

import (
	"net"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// The faker.js locales used below are registered by the blank import of
// faker/locales/all in locales_test.go (same test binary).

const cyrillic = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюяІіЇїЄєҐґ"

func TestLegacyLocales(t *testing.T) {
	for _, code := range Locales() {
		f := New(1)
		f.Locale = code
		if f.Definitions() == nil {
			t.Errorf("legacy locale %q is not available", code)
		}
	}
}

// personNames returns every first and last name of a faker.js locale.
func personNames(f *Faker) map[string]bool {
	names := map[string]bool{}
	person := f.Definitions()["person"].(map[string]any)
	for _, key := range []string{"first_name", "last_name"} {
		entry, _ := person[key].(map[string]any)
		for _, list := range entry {
			for _, n := range toStrings(list) {
				names[n] = true
			}
		}
	}
	return names
}

var phoneChars = regexp.MustCompile(`^[0-9+()\-. x]+$`)

// Person, Location and Phone use the faker.js data of the locale.
func TestPersonAndLocationPerLocale(t *testing.T) {
	for _, tc := range []struct {
		locale   string
		cyrillic bool
	}{{"en", false}, {"ru", true}, {"ua", true}, {"de", false}, {"fr", false}, {"es", false}, {"pl", false}} {
		t.Run(tc.locale, func(t *testing.T) {
			f := New(3)
			f.Locale = tc.locale
			names := personNames(f)
			if len(names) == 0 {
				t.Fatal("no person data")
			}
			for i := 0; i < 100; i++ {
				if first := f.Person.FirstName(); !names[first] {
					t.Fatalf("FirstName %q is not from the %s data", first, tc.locale)
				}
				full := f.Person.FullName()
				if got := strings.ContainsAny(full, cyrillic); got != tc.cyrillic {
					t.Fatalf("FullName %q: cyrillic = %v, want %v", full, got, tc.cyrillic)
				}
				if p := f.Person.Phone(); !phoneChars.MatchString(p) {
					t.Fatalf("Phone %q", p)
				}
				for _, v := range []string{f.Address.City(), f.Address.Street(), f.Address.ZipCode(), f.Address.Country()} {
					if v == "" || strings.Contains(v, "{{") {
						t.Fatalf("address part %q", v)
					}
				}
				if a := f.Address.FullAddress(); strings.Count(a, ", ") < 2 {
					t.Fatalf("FullAddress %q has too few parts", a)
				}
			}
		})
	}
}

var (
	asciiEmail    = regexp.MustCompile(`^[A-Za-z0-9._+\-!#$%&'*/=?^` + "`" + `{|}~]+@[a-z0-9.\-]+$`)
	asciiUsername = regexp.MustCompile(`^[\x21-\x7e]+$`)
)

// faker.js transliterates usernames (and so emails) to ASCII in every locale.
func TestEmailAndUsernameAreASCII(t *testing.T) {
	for _, code := range AvailableLocales() {
		f := New(11)
		f.Locale = code
		if !f.hasDef("internet", "free_email") {
			continue
		}
		for i := 0; i < 30; i++ {
			if e := f.Internet.Email(); !asciiEmail.MatchString(e) {
				t.Fatalf("locale %s: Email %q is not plain ASCII", code, e)
			}
			if u := f.Internet.Username(); !asciiUsername.MatchString(u) {
				t.Fatalf("locale %s: Username %q is not plain ASCII", code, u)
			}
		}
	}
}

func TestInternet(t *testing.T) {
	f := New(5)
	for i := 0; i < 100; i++ {
		u := f.Internet.URL()
		if parsed, err := url.Parse(u); err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			t.Fatalf("URL %q is not a valid https URL", u)
		}
		if ip := net.ParseIP(f.Internet.IPv4()); ip == nil || ip.To4() == nil {
			t.Fatal("IPv4 is not valid")
		}
		if ip := net.ParseIP(f.Internet.IPv6()); ip == nil || ip.To4() != nil {
			t.Fatal("IPv6 is not valid")
		}
		if ip := f.Internet.IPv4(IPOptions{Network: "private-c"}); !strings.HasPrefix(ip, "192.168.") {
			t.Fatalf("private-c IPv4 %q", ip)
		}
		if ip := f.Internet.IPv6(IPOptions{Network: "documentation"}); !strings.HasPrefix(ip, "2001:0db8:") {
			t.Fatalf("documentation IPv6 %q", ip)
		}
		if mac, err := net.ParseMAC(f.Internet.MAC()); err != nil || len(mac) != 6 {
			t.Fatalf("MAC: %v", err)
		}
		if ua := f.Internet.UserAgent(); ua == "" || strings.Contains(ua, "{{") {
			t.Fatalf("UserAgent %q", ua)
		}
		if p := f.Internet.Port(); p < 1 || p > 65535 {
			t.Fatalf("Port %d", p)
		}
	}
	if ip := f.Internet.IPv4(IPOptions{CIDRBlock: "10.1.2.3/32"}); ip != "10.1.2.3" {
		t.Errorf("/32 block: %q", ip)
	}
	for _, bad := range []IPOptions{{CIDRBlock: "1.2.3/8"}, {CIDRBlock: "1.2.3.4/33"}, {CIDRBlock: "300.1.1.1/8"}} {
		expectPanic(t, "IPv4 "+bad.CIDRBlock, func() { f.Internet.IPv4(bad) })
	}
	for _, bad := range []IPOptions{{Network: "nope"}, {CIDRBlock: "::1"}, {CIDRBlock: "1::2::3/64"}, {CIDRBlock: "::1/129"}} {
		expectPanic(t, "IPv6 "+bad.CIDRBlock+bad.Network, func() { f.Internet.IPv6(bad) })
	}
	if ip := f.Internet.IPv6(IPOptions{CIDRBlock: "::ffff:192.0.2.1/120"}); !strings.HasPrefix(ip, "0000:0000:0000:0000:0000:ffff:c000:02") {
		t.Errorf("IPv6 with embedded IPv4: %q", ip)
	}
	if m := f.Internet.MAC("-"); strings.Count(m, "-") != 5 {
		t.Errorf("MAC with dashes %q", m)
	}
	if m := f.Internet.MAC("/"); strings.Count(m, ":") != 5 {
		t.Errorf("MAC with an invalid separator %q", m)
	}
	if e := f.Internet.ExampleEmail(EmailOptions{FirstName: "Jane", LastName: "Doe", AllowSpecialCharacters: true}); !strings.Contains(e, "@example.") {
		t.Errorf("ExampleEmail %q", e)
	}
	if n := f.Internet.DisplayName(NameOptions{FirstName: "O'Neil", LastName: "Van Dam"}); strings.ContainsAny(n, "' ") {
		t.Errorf("DisplayName %q", n)
	}
	if u := f.Internet.Username(NameOptions{FirstName: "Йосип"}); strings.ContainsAny(u, cyrillic) {
		t.Errorf("Username %q", u)
	}
	if c := f.Internet.HTTPStatusCode("serverError"); c < 500 || c > 599 {
		t.Errorf("server error %d", c)
	}
	if jwt := f.Internet.JWT(); strings.Count(jwt, ".") != 2 {
		t.Errorf("JWT %q", jwt)
	}
	if jwt := f.Internet.JWT(JWTOptions{Header: map[string]any{"alg": "none"}, Payload: map[string]any{"sub": "1"}}); !strings.HasPrefix(jwt, "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0.") {
		t.Errorf("JWT with header and payload %q", jwt)
	}
	for _, s := range []string{f.Internet.Protocol(), f.Internet.HTTPMethod(), f.Internet.DomainName(), f.Internet.IP(),
		f.Internet.Emoji(), f.Internet.Emoji("flag"), f.Internet.JWTAlgorithm()} {
		if s == "" {
			t.Error("empty internet value")
		}
	}
}

func TestPassword(t *testing.T) {
	f := New(5)
	word := regexp.MustCompile(`^\w+$`)
	for _, tc := range []struct {
		opts PasswordOptions
		want int
	}{
		{PasswordOptions{}, 15},
		{PasswordOptions{Length: 20}, 20},
		{PasswordOptions{Length: 1}, 1},
		{PasswordOptions{Length: 8, Prefix: "pre"}, 8},
	} {
		p := f.Internet.Password(tc.opts)
		if len(p) != tc.want || !word.MatchString(p) {
			t.Errorf("Password(%+v) = %q, want %d word characters", tc.opts, p, tc.want)
		}
	}
	memorable := f.Internet.Password(PasswordOptions{Length: 10, Memorable: true})
	if !regexp.MustCompile(`^([bcdfghjklmnpqrstvwxyz][aeiou])+$`).MatchString(memorable) {
		t.Errorf("memorable password %q", memorable)
	}
	if p := f.Internet.Password(PasswordOptions{Length: 6, Pattern: regexp.MustCompile(`[A-Z]`)}); !regexp.MustCompile(`^[A-Z]{6}$`).MatchString(p) {
		t.Errorf("password with pattern %q", p)
	}
}

func TestCompanyAndPhone(t *testing.T) {
	f := New(5)
	for i := 0; i < 50; i++ {
		for _, s := range []string{f.Company.Name(), f.Company.CatchPhrase(), f.Company.BuzzPhrase(), f.Company.JobTitle()} {
			if s == "" || strings.Contains(s, "{{") {
				t.Fatalf("company value %q", s)
			}
		}
		if imei := strings.ReplaceAll(f.Phone.IMEI(), "-", ""); len(imei) != 15 || !LuhnCheck(imei) {
			t.Fatalf("IMEI %q", imei)
		}
	}
	if n := f.Phone.Number(PhoneOptions{Style: PhoneInternational}); !strings.HasPrefix(n, "+1") {
		t.Errorf("international %q", n)
	}
	expectPanic(t, "unknown phone style", func() { f.Phone.Number(PhoneOptions{Style: "nope"}) })
}

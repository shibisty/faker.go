package faker_test

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"faker"
	_ "faker/locales/all"
)

// testdata/locales.jsonl is written by scripts/locales/export.sh from
// faker.js: per locale, a hash of faker.rawDefinitions and the result of
// helpers.fake("{{category.entry}}") with seed 42 for every plain list.

type localeFixture struct {
	Code  string            `json:"code"`
	Hash  string            `json:"hash"`
	Picks map[string]string `json:"picks"`
	// Methods are the picked paths that are also faker methods in faker.js;
	// they are checked once Go registers the method too.
	Methods []string `json:"methods"`
}

// testdata/extensions/locales.jsonl holds the same for the locales that
// faker.go's extensions change (extensions/README.md); its records replace
// those of faker.js 10.6.
func loadLocaleFixtures(t *testing.T) []localeFixture {
	t.Helper()
	var out []localeFixture
	index := map[string]int{}
	for _, name := range []string{"testdata/locales.jsonl", "testdata/extensions/locales.jsonl"} {
		file, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(file)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var fx localeFixture
			if err := json.Unmarshal(sc.Bytes(), &fx); err != nil {
				t.Fatal(err)
			}
			if i, ok := index[fx.Code]; ok {
				out[i] = fx
				continue
			}
			index[fx.Code] = len(out)
			out = append(out, fx)
		}
		file.Close()
	}
	return out
}

func TestLocaleDefinitionsMatchFakerJS(t *testing.T) {
	fixtures := loadLocaleFixtures(t)
	if len(fixtures) < 70 {
		t.Fatalf("only %d locale fixtures", len(fixtures))
	}
	picks, pending := 0, 0
	registered := map[string]bool{}
	for _, m := range faker.Methods() {
		registered[m] = true
	}
	for _, fx := range fixtures {
		isMethod := map[string]bool{}
		for _, m := range fx.Methods {
			isMethod["{{"+m+"}}"] = !registered[m]
		}
		f := faker.New(42)
		f.Locale = fx.Code
		sum := sha256.Sum256([]byte(canonical(f.Definitions())))
		if got := hex.EncodeToString(sum[:]); got != fx.Hash {
			t.Errorf("%s: merged definitions differ from faker.js", fx.Code)
			continue
		}
		for expr, want := range fx.Picks {
			if isMethod[expr] {
				pending++
				continue
			}
			f.Seed(42)
			if got := f.Helpers.Fake(expr); got != want {
				t.Errorf("%s %s = %q, want %q", fx.Code, expr, got, want)
			}
			picks++
		}
	}
	t.Logf("%d locales, %d picks match faker.js, %d wait for their method", len(fixtures), picks, pending)
}

func TestLocaleRegistry(t *testing.T) {
	codes := faker.AvailableLocales()
	if len(codes) < 70 {
		t.Fatalf("AvailableLocales() = %d codes", len(codes))
	}
	md, ok := faker.LocaleInfo("ua") // alias of uk
	if !ok || md.Code != "uk" || md.Endonym != "Українська" {
		t.Errorf("LocaleInfo(ua) = %+v, %v", md, ok)
	}
	if _, ok := faker.LocaleInfo("xx"); ok {
		t.Error("LocaleInfo of an unknown code")
	}

	f := faker.New(1)
	f.Locale = "xx"
	func() {
		defer func() {
			e, ok := recover().(*faker.Error)
			if !ok || !strings.Contains(e.Error(), `import _ "faker/locales/xx"`) {
				t.Errorf("unregistered locale: %v", e)
			}
		}()
		f.Definitions()
	}()

	// A custom locale on top of en.
	faker.RegisterLocale("en_TEST", []byte(`{"location":{"city_name":["Testville"]}}`), "en", "base")
	f = faker.New(1)
	f.Locale = "en_TEST"
	if got := f.Helpers.Fake("{{location.city_name}}"); got != "Testville" {
		t.Errorf("custom locale: %q", got)
	}
	if got := f.Helpers.Fake("{{person.last_name.generic}}"); got == "" {
		t.Error("custom locale should fall back to en")
	}
}

// canonical serializes like the fixtures script: sorted keys, JSON.stringify
// for scalars.
func canonical(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return jsNum(x)
	case string:
		return jsonString(x)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = canonical(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = jsonString(k) + ":" + canonical(x[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return fmt.Sprintf("<%T>", v)
}

func jsNum(x float64) string {
	if x == math.Trunc(x) && math.Abs(x) < 1e21 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return strconv.FormatFloat(x, 'g', -1, 64)
}

// jsonString is JSON.stringify for a string: only quotes, backslashes and
// control characters are escaped.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

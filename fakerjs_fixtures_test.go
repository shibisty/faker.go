package faker

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// The fixtures in testdata/fixtures are recorded from faker.js' own seeded
// tests by scripts/fixtures/export.sh: every call with its seed, arguments
// and results. The Go port must return exactly the same values for the same
// seed. Methods that are not ported yet are skipped (and listed with -v).

type fixture struct {
	Module  string            `json:"module"`
	Method  string            `json:"method"`
	Seed    int64             `json:"seed"`
	Test    string            `json:"test"`
	Args    []json.RawMessage `json:"args"`
	Results []json.RawMessage `json:"results"`
}

// fixtureRefDate is the reference date faker.js tests use implicitly ("now"
// is never used in seeded tests that pass; dates pass refDate explicitly).
var fixtureRefDate = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

// fixtureDirs are read in order: testdata/fixtures holds faker.js 10.6's
// calls; testdata/extensions/fixtures the calls of faker.go's additions and
// of the methods whose faker.js fixes after 10.6 faker.go keeps (see
// extensions/README.md). A call recorded in both (same method, seed, test and
// arguments) is checked against the extension's record.
var fixtureDirs = []string{filepath.Join("testdata", "fixtures"), filepath.Join("testdata", "extensions", "fixtures")}

func fixtureKey(fx fixture) string {
	args, _ := json.Marshal(fx.Args)
	return fmt.Sprintf("%s.%s|%d|%s|%s", fx.Module, fx.Method, fx.Seed, fx.Test, args)
}

func loadFixtures(t *testing.T, module string) []fixture {
	t.Helper()
	var out []fixture
	index := map[string]int{}
	for _, dir := range fixtureDirs {
		file, err := os.Open(filepath.Join(dir, module+".jsonl"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(file)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var fx fixture
			if err := json.Unmarshal(sc.Bytes(), &fx); err != nil {
				t.Fatalf("%s: %v", module, err)
			}
			if i, ok := index[fixtureKey(fx)]; ok {
				out[i] = fx
				continue
			}
			index[fixtureKey(fx)] = len(out)
			out = append(out, fx)
		}
		file.Close()
	}
	if out == nil {
		t.Fatalf("no fixtures for %s", module)
	}
	return out
}

func fixtureModules(t *testing.T) []string {
	seen := map[string]bool{}
	var modules []string
	for _, dir := range fixtureDirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			m := strings.TrimSuffix(filepath.Base(f), ".jsonl")
			if !seen[m] {
				seen[m] = true
				modules = append(modules, m)
			}
		}
	}
	sort.Strings(modules)
	return modules
}

// decodeArg turns a recorded argument into the value the method registry
// receives from a fake expression (JSON values; bigints as strings).
func decodeArg(raw json.RawMessage) (any, bool) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, false
	}
	return untag(v)
}

func untag(v any) (any, bool) {
	switch x := v.(type) {
	case map[string]any:
		if s, ok := x["$bigint"].(string); ok {
			return s, true
		}
		if _, ok := x["$function"]; ok {
			return nil, false
		}
		if src, ok := x["$regexp"].(string); ok {
			flags, _ := x["flags"].(string)
			return jsRegExp{Source: src, Flags: flags}, true
		}
		if s, ok := x["$date"].(string); ok {
			return s, true
		}
		if _, ok := x["$undefined"]; ok {
			return nil, true
		}
		out := map[string]any{}
		for k, e := range x {
			d, ok := untag(e)
			if !ok {
				return nil, false
			}
			if d != nil {
				out[k] = d
			}
		}
		return out, true
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			d, ok := untag(e)
			if !ok {
				return nil, false
			}
			out[i] = d
		}
		return out, true
	}
	return v, true
}

// normalize encodes a Go result the way the fixtures encode JS values.
func normalize(v any) any {
	switch x := v.(type) {
	case nil:
		return map[string]any{"$undefined": true}
	case *big.Int:
		return map[string]any{"$bigint": x.String()}
	case time.Time:
		return map[string]any{"$date": x.UTC().Format("2006-01-02T15:04:05.000Z")}
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64, string, bool:
		return x
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = normalize(rv.Index(i).Interface())
		}
		return out
	case reflect.Map:
		out := map[string]any{}
		for _, k := range rv.MapKeys() {
			out[fmt.Sprint(k.Interface())] = normalize(rv.MapIndex(k).Interface())
		}
		return out
	}
	// Structs: through JSON, using their json tags (the faker.js keys).
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("<unencodable %T>", v)
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

// functionCases replay fixtures whose arguments are JS functions (which
// cannot be recorded) with the equivalent Go call. Keyed by the test name
// without the seed.
var functionCases = map[string]func(f *Faker) any{
	"helpers > multiple > with only method": func(f *Faker) any {
		return Multiple(f, func(int) int64 { return f.Number.Int() })
	},
	"helpers > multiple > with method and count": func(f *Faker) any {
		return Multiple(f, func(int) int64 { return f.Number.Int() }, Exactly(5))
	},
	"helpers > multiple > with method and count range": func(f *Faker) any {
		return Multiple(f, func(int) int64 { return f.Number.Int() }, Between(1, 10))
	},
	"helpers > multiple > with SMF method": func(f *Faker) any {
		return Multiple(f, func(int) string { return f.Animal.Type() })
	},
	"helpers > multiple > with method using index": func(f *Faker) any {
		return Multiple(f, func(i int) int { return i * 3 })
	},
	"helpers > maybe > with only value": func(f *Faker) any {
		v, ok := Maybe(f, func() string { return "Hello World!" })
		if !ok {
			return nil
		}
		return v
	},
	"helpers > maybe > with value and probability": func(f *Faker) any {
		v, ok := Maybe(f, func() string { return "Hello World!" }, 0.1)
		if !ok {
			return nil
		}
		return v
	},
	"helpers > uniqueArray > with generator function": func(f *Faker) any {
		return UniqueArrayFunc(f, func() string { return f.String.Sample() }, 3)
	},
	"helpers > mustache > template with method": func(f *Faker) any {
		return f.Helpers.Mustache("Hello {{name}}!", map[string]any{"name": func(string) string { return "John" }})
	},
}

// pendingFixtures are fixtures that cannot pass yet, with the reason.
// Keyed by the test name without the seed.
var pendingFixtures = map[string]string{
	"helpers > enumValue > with default enum":                  "TypeScript enums have no Go counterpart",
	"helpers > enumValue > with enum starting from some index": "TypeScript enums have no Go counterpart",
	"helpers > enumValue > with string enum":                   "TypeScript enums have no Go counterpart",
	"helpers > enumValue > with mixed enum":                    "TypeScript enums have no Go counterpart",
}

var seedInName = regexp.MustCompile(` > \d+ > `)

func caseName(fx fixture) string {
	return seedInName.ReplaceAllString(fx.Test, " > ")
}

func TestFakerJSFixtures(t *testing.T) {
	modules := fixtureModules(t)
	if len(modules) == 0 {
		t.Fatal("no fixtures; run scripts/fixtures/export.sh")
	}
	type stat struct{ passed, skipped int }
	stats := map[string]*stat{}
	missing := map[string]bool{}
	pending := map[string]string{}

	for _, module := range modules {
		st := &stat{}
		stats[module] = st
		for _, fx := range loadFixtures(t, module) {
			path := fx.Module + "." + fx.Method
			name := caseName(fx)
			if reason, ok := pendingFixtures[name]; ok {
				st.skipped++
				pending[name] = reason
				continue
			}
			call, ok := functionCases[name]
			if !ok {
				if _, ok := lookupMethod(path); !ok {
					st.skipped++
					missing[path] = true
					continue
				}
				args := make([]any, 0, len(fx.Args))
				usable := true
				for _, a := range fx.Args {
					d, ok := decodeArg(a)
					if !ok {
						usable = false
						break
					}
					args = append(args, d)
				}
				if !usable {
					t.Errorf("%s: arguments cannot be replayed; add it to functionCases", fx.Test)
					continue
				}
				call = func(f *Faker) any { return f.callMethod(path, args) }
			}
			fk := New(fx.Seed)
			fk.RefDate = fixtureRefDate
			for i, raw := range fx.Results {
				var want any
				_ = json.Unmarshal(raw, &want)
				var got any
				err := func() (err error) {
					defer catch(&err)
					got = normalize(call(fk))
					return nil
				}()
				if err != nil {
					t.Errorf("%s [call %d]: %v", fx.Test, i, err)
					break
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s [call %d]:\n  got  %#v\n  want %#v", fx.Test, i, got, want)
					break
				}
			}
			st.passed++
		}
	}

	if testing.Verbose() {
		names := make([]string, 0, len(stats))
		for m := range stats {
			names = append(names, m)
		}
		sort.Strings(names)
		for _, m := range names {
			t.Logf("%-10s checked %3d, not ported %3d", m, stats[m].passed, stats[m].skipped)
		}
		for name, reason := range pending {
			t.Logf("pending: %s (%s)", name, reason)
		}
	}
}

package faker

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// Locale data ported from faker.js. Every locale is a JSON tree of
// categories ("person", "location", ...) and entries ("first_name",
// "city_pattern", ...), exactly as in faker.js src/locales/<code>. A locale
// falls back to the next locales of its chain, as in faker.js
// (de_AT -> de -> en -> base).
//
// en and base are built in. Other locales are registered by importing their
// package for its side effect:
//
//	import _ "faker/locales/ru"
//
//	f := faker.New()
//	f.Locale = "ru"

//go:embed localedata/en.json
var enJSON []byte

//go:embed localedata/base.json
var baseJSON []byte

type localeEntry struct {
	chain []string
	raw   []byte

	once sync.Once
	data map[string]any
	err  error
}

var (
	localeRegMu sync.RWMutex
	localeReg   = map[string]*localeEntry{}

	mergedMu sync.Mutex
	merged   = map[string]map[string]any{}
)

func init() {
	RegisterLocale("base", baseJSON, "base")
	RegisterLocale("en", ExtendLocale("en", enJSON), "en", "base")
	// Expressions only see locale data when the locale is registered; an
	// unregistered locale fails when a method needs its data.
	definitionsHook = func(f *Faker) map[string]any {
		code := normalizeLocale(f.Locale)
		localeRegMu.RLock()
		_, ok := localeReg[code]
		localeRegMu.RUnlock()
		if !ok {
			return nil
		}
		return mergedDefinitions(code)
	}
}

// RegisterLocale registers faker.js locale data under code. data is the
// JSON of the locale definitions; chain is the fallback order, starting with
// code itself (for example "de_AT", "de", "en", "base"). Every locale of the
// chain must be registered before the locale is used. Registering a code
// again replaces it.
//
// The generated packages in faker/locales call it from init; custom locales
// can use it too.
func RegisterLocale(code string, data []byte, chain ...string) {
	if len(chain) == 0 || chain[0] != code {
		chain = append([]string{code}, chain...)
	}
	localeRegMu.Lock()
	localeReg[code] = &localeEntry{chain: chain, raw: data}
	localeRegMu.Unlock()

	mergedMu.Lock()
	merged = map[string]map[string]any{} // a chain may contain code
	mergedMu.Unlock()
}

// unregisterLocale removes a locale (tests only).
func unregisterLocale(code string) {
	localeRegMu.Lock()
	delete(localeReg, code)
	localeRegMu.Unlock()
	mergedMu.Lock()
	merged = map[string]map[string]any{}
	mergedMu.Unlock()
}

// AvailableLocales returns the codes of the registered faker.js locales
// ("en" plus every imported faker/locales package), without "base".
func AvailableLocales() []string {
	localeRegMu.RLock()
	defer localeRegMu.RUnlock()
	out := make([]string, 0, len(localeReg))
	for code := range localeReg {
		if code != "base" {
			out = append(out, code)
		}
	}
	sort.Strings(out)
	return out
}

func (e *localeEntry) parsed(code string) (map[string]any, error) {
	e.once.Do(func() {
		v, err := decodeOrdered(e.raw)
		if err != nil {
			e.err = fmt.Errorf("faker: locale %q: %w", code, err)
			return
		}
		m, ok := v.(map[string]any)
		if !ok {
			e.err = fmt.Errorf("faker: locale %q: expected a JSON object", code)
			return
		}
		e.data = m
	})
	return e.data, e.err
}

// definitionAliases maps codes used by earlier faker.go versions to faker.js codes.
var definitionAliases = map[string]string{"ua": "uk"}

func normalizeLocale(code string) string {
	if code == "" {
		return "en"
	}
	if a, ok := definitionAliases[code]; ok {
		return a
	}
	return code
}

// mergedDefinitions returns the locale data of code merged along its chain
// with faker.js' mergeLocales rules: per category, the first locale of the
// chain that has an entry wins.
func mergedDefinitions(code string) map[string]any {
	mergedMu.Lock()
	defer mergedMu.Unlock()
	if m, ok := merged[code]; ok {
		return m
	}

	localeRegMu.RLock()
	entry, ok := localeReg[code]
	localeRegMu.RUnlock()
	if !ok {
		throwf("locale %q is not registered; import _ \"faker/locales/%s\"", code, code)
	}

	out := map[string]any{}
	for _, c := range entry.chain {
		localeRegMu.RLock()
		e, ok := localeReg[c]
		localeRegMu.RUnlock()
		if !ok {
			throwf("locale %q falls back to %q, which is not registered; import _ \"faker/locales/%s\"", code, c, c)
		}
		data, err := e.parsed(c)
		if err != nil {
			panic(&Error{Msg: err.Error()})
		}
		for category, v := range data {
			src, _ := v.(map[string]any)
			dst, ok := out[category].(map[string]any)
			if !ok {
				dst = map[string]any{}
				out[category] = dst
			}
			for key, val := range src {
				if _, exists := dst[key]; !exists {
					dst[key] = val
				}
			}
		}
	}
	merged[code] = out
	return out
}

// Definitions returns the faker.js locale data of the Faker's locale,
// merged with its fallback locales (faker.rawDefinitions in faker.js). The
// returned tree is shared: treat it as read-only.
//
// It panics with *Error when the locale is not registered.
func (f *Faker) Definitions() map[string]any {
	return mergedDefinitions(normalizeLocale(f.Locale))
}

// def returns a locale entry, panicking like faker.js' locale proxy when it
// is missing (undefined) or not applicable to the locale (null).
func (f *Faker) def(category, entry string) any {
	cat, _ := f.Definitions()[category].(map[string]any)
	v, ok := cat[entry]
	if !ok {
		throwf("The locale data for '%s.%s' are missing in this locale.\n"+
			"  Please contribute the missing data to the project or use a locale/Faker instance that has these data.\n"+
			"  For more information see https://fakerjs.dev/guide/localization.html", category, entry)
	}
	if v == nil {
		throwf("The locale data for '%s.%s' aren't applicable to this locale.\n"+
			"  If you think this is a bug, please report it at: https://github.com/faker-js/faker", category, entry)
	}
	return v
}

// hasDef reports whether a locale entry exists and is applicable.
func (f *Faker) hasDef(category, entry string) bool {
	cat, _ := f.Definitions()[category].(map[string]any)
	return cat[entry] != nil
}

// defStrings returns a locale entry that is a list of strings.
func (f *Faker) defStrings(category, entry string) []string {
	return toStrings(f.def(category, entry))
}

// pickDef returns a random element of a locale list (helpers.arrayElement
// over faker.definitions.<category>.<entry>).
func (f *Faker) pickDef(category, entry string) string {
	return ArrayElement(f, f.defStrings(category, entry))
}

func toStrings(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, len(x))
		for i, e := range x {
			out[i] = jsString(e)
		}
		return out
	case string:
		return []string{x}
	}
	throwf("expected a list of strings in the locale data, got %T", v)
	return nil
}

// weightedDef reads a locale list of {value, weight} objects.
func weightedDef(v any) []Weighted[string] {
	list, _ := v.([]any)
	out := make([]Weighted[string], 0, len(list))
	for _, e := range list {
		m, _ := e.(map[string]any)
		out = append(out, Weighted[string]{Weight: optNum(m, "weight", 0), Value: jsString(m["value"])})
	}
	return out
}

// LocaleMetadata describes a faker.js locale.
type LocaleMetadata struct {
	Title    string `json:"title"`
	Code     string `json:"code"`
	Country  string `json:"country,omitempty"`
	Language string `json:"language"`
	Endonym  string `json:"endonym"`
	Dir      string `json:"dir"`
	Script   string `json:"script"`
	Variant  string `json:"variant,omitempty"`
}

// LocaleInfo returns the metadata of a registered locale.
func LocaleInfo(code string) (LocaleMetadata, bool) {
	code = normalizeLocale(code)
	localeRegMu.RLock()
	e, ok := localeReg[code]
	localeRegMu.RUnlock()
	if !ok {
		return LocaleMetadata{}, false
	}
	data, err := e.parsed(code)
	if err != nil {
		return LocaleMetadata{}, false
	}
	var md LocaleMetadata
	b, _ := json.Marshal(data["metadata"])
	_ = json.Unmarshal(b, &md)
	return md, true
}

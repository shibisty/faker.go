package faker

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// HelpersModule is faker.helpers. The helpers that take or return arbitrary
// element types are package-level generic functions (Go methods cannot be
// generic): ArrayElement, ArrayElements, ArraySamples, WeightedArrayElement,
// Shuffle, UniqueArray, Maybe, Multiple, ObjectKey, ObjectValue.
type HelpersModule struct{ f *Faker }

// ArrayElement returns a random element of a non-empty slice
// (helpers.arrayElement). It panics with *Error on an empty slice.
func ArrayElement[T any](f *Faker, items []T) T {
	if len(items) == 0 {
		throwf("Cannot get value from empty dataset.")
	}
	return items[f.intn(len(items))]
}

// ArrayElements returns distinct-position elements of items in random order.
// count defaults to a random number in [1, len(items)].
func ArrayElements[T any](f *Faker, items []T, count ...Length) []T {
	if len(items) == 0 {
		return []T{}
	}
	n := first(count).or(Between(1, len(items))).resolve(f)
	if n >= len(items) {
		return Shuffle(f, items)
	}
	if n <= 0 {
		return []T{}
	}
	cp := append([]T(nil), items...)
	i := len(cp)
	min := i - n
	for i > min {
		i--
		j := int(f.Number.intRaw(0, float64(i), 1, nil))
		cp[i], cp[j] = cp[j], cp[i]
	}
	return cp[min:]
}

// ArraySamples returns count elements of items picked independently (with
// repetition). It panics with *Error on an empty slice.
func ArraySamples[T any](f *Faker, items []T, count Length) []T {
	if len(items) == 0 {
		throwf("Cannot get value from empty dataset.")
	}
	n := count.resolve(f)
	out := []T{}
	for i := 0; i < n; i++ {
		out = append(out, ArrayElement(f, items))
	}
	return out
}

// Weighted is a value with a relative weight for WeightedArrayElement.
type Weighted[T any] struct {
	Weight float64
	Value  T
}

// WeightedArrayElement returns a value with probability proportional to its
// weight. It panics with *Error on an empty slice or a non-positive weight.
func WeightedArrayElement[T any](f *Faker, items []Weighted[T]) T {
	if len(items) == 0 {
		throwf("weightedArrayElement expects an array with at least one element")
	}
	total := 0.0
	for _, it := range items {
		if it.Weight <= 0 {
			throwf("weightedArrayElement expects an array of { weight, value } objects where weight is a positive number")
		}
		total += it.Weight
	}
	random := f.Number.floatRaw(0, total, nil, 0, nil)
	current := 0.0
	for _, it := range items {
		current += it.Weight
		if random < current {
			return it.Value
		}
	}
	return items[len(items)-1].Value
}

// Shuffle returns a shuffled copy of items (Fisher-Yates, as helpers.shuffle).
func Shuffle[T any](f *Faker, items []T) []T {
	cp := append([]T(nil), items...)
	ShuffleInPlace(f, cp)
	return cp
}

// ShuffleInPlace shuffles items in place (helpers.shuffle with inplace: true).
func ShuffleInPlace[T any](f *Faker, items []T) {
	for i := len(items) - 1; i > 0; i-- {
		j := int(f.Number.intRaw(0, float64(i), 1, nil))
		items[i], items[j] = items[j], items[i]
	}
}

// UniqueArray returns up to length distinct values of source in random order.
func UniqueArray[T comparable](f *Faker, source []T, length int) []T {
	seen := map[T]bool{}
	set := []T{}
	for _, v := range source {
		if !seen[v] {
			seen[v] = true
			set = append(set, v)
		}
	}
	set = Shuffle(f, set)
	if length < 0 {
		length = 0
	}
	if length > len(set) {
		length = len(set)
	}
	return set[:length]
}

// UniqueArrayFunc calls gen until it has length distinct values or 1000 *
// length attempts were made. A gen that panics with *Error stops early.
func UniqueArrayFunc[T comparable](f *Faker, gen func() T, length int) (out []T) {
	seen := map[T]bool{}
	out = []T{}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(*Error); !ok {
				panic(r)
			}
		}
	}()
	maxAttempts := 1000 * length
	for attempts := 0; len(out) < length && attempts < maxAttempts; attempts++ {
		v := gen()
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// Maybe calls gen with the given probability (default 0.5) and reports
// whether it was called.
func Maybe[T any](f *Faker, gen func() T, probability ...float64) (T, bool) {
	if f.Datatype.Boolean(probability...) {
		return gen(), true
	}
	var zero T
	return zero, false
}

// Multiple calls gen count times (default 3) and returns the results.
func Multiple[T any](f *Faker, gen func(index int) T, count ...Length) []T {
	n := first(count).or(Exactly(3)).resolve(f)
	if n <= 0 {
		return []T{}
	}
	out := make([]T, n)
	for i := range out {
		out[i] = gen(i)
	}
	return out
}

// ObjectKey returns a random key of m. Go maps are unordered, so keys are
// sorted first; results differ from faker.js, where insertion order is used.
func ObjectKey[K interface {
	~string | ~int | ~int64 | ~float64
}, V any](f *Faker, m map[K]V) K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return ArrayElement(f, keys)
}

// ObjectValue returns the value of a random key of m (see ObjectKey).
func ObjectValue[K interface {
	~string | ~int | ~int64 | ~float64
}, V any](f *Faker, m map[K]V) V {
	return m[ObjectKey(f, m)]
}

// RangeToNumber resolves a Length: fixed lengths are returned as they are,
// ranges produce a random number in [min, max].
func (h *HelpersModule) RangeToNumber(l Length) int { return l.resolve(h.f) }

var alphaUpper = splitChars("ABCDEFGHIJKLMNOPQRSTUVWXYZ")

// ReplaceSymbols replaces # with a digit, ? with an uppercase letter and *
// with either.
//
//	f.Helpers.ReplaceSymbols("#####")     // "98441"
//	f.Helpers.ReplaceSymbols("Your pin is: #?*#?*") // "Your pin is: 0T5WB5"
func (h *HelpersModule) ReplaceSymbols(s string) string {
	var b strings.Builder
	for _, unit := range splitUnits(s) {
		switch unit {
		case "#":
			b.WriteString(strconv.Itoa(int(h.f.Number.intRaw(0, 9, 1, nil))))
		case "?":
			b.WriteString(ArrayElement(h.f, alphaUpper))
		case "*":
			if h.f.Datatype.Boolean() {
				b.WriteString(ArrayElement(h.f, alphaUpper))
			} else {
				b.WriteString(strconv.Itoa(int(h.f.Number.intRaw(0, 9, 1, nil))))
			}
		default:
			b.WriteString(unit)
		}
	}
	return b.String()
}

// splitUnits splits s into characters the way a JS loop over charAt(i) sees
// them. Characters outside the BMP stay whole: a lone surrogate half can't
// be represented in a Go string, and both halves are copied unchanged anyway.
func splitUnits(s string) []string { return splitChars(s) }

// legacyReplaceSymbolWithNumber is the faker.js helper used by credit cards:
// symbol becomes a digit 0-9 and "!" a digit 2-9.
func (h *HelpersModule) legacyReplaceSymbolWithNumber(s, symbol string) string {
	var b strings.Builder
	for _, unit := range splitUnits(s) {
		switch unit {
		case symbol:
			b.WriteString(strconv.Itoa(int(h.f.Number.intRaw(0, 9, 1, nil))))
		case "!":
			b.WriteString(strconv.Itoa(int(h.f.Number.intRaw(2, 9, 1, nil))))
		default:
			b.WriteString(unit)
		}
	}
	return b.String()
}

var (
	ccRangeRep = regexp.MustCompile(`(.)\{(\d+),(\d+)\}`)
	ccRep      = regexp.MustCompile(`(.)\{(\d+)\}`)
	ccRange    = regexp.MustCompile(`\[(\d+)-(\d+)\]`)
)

// ReplaceCreditCardSymbols replaces the symbols of a credit card pattern and
// appends a Luhn check digit in place of L. pattern defaults to
// "6453-####-####-####-###L" and symbol to "#".
func (h *HelpersModule) ReplaceCreditCardSymbols(pattern ...string) string {
	s := "6453-####-####-####-###L"
	if len(pattern) > 0 {
		s = pattern[0]
	}
	symbol := "#"
	if len(pattern) > 1 {
		symbol = pattern[1]
	}
	s = h.legacyRegexpStringParse(s)
	s = h.legacyReplaceSymbolWithNumber(s, symbol)
	check := "NaN" // faker.js: a non-digit makes the checksum NaN
	if v, ok := luhnCheckValue(s); ok {
		check = strconv.Itoa(v)
	}
	return strings.Replace(s, "L", check, 1)
}

func (h *HelpersModule) legacyRegexpStringParse(s string) string {
	for {
		m := ccRangeRep.FindStringSubmatchIndex(s)
		if m == nil {
			break
		}
		min, _ := strconv.Atoi(s[m[4]:m[5]])
		max, _ := strconv.Atoi(s[m[6]:m[7]])
		if min > max {
			min, max = max, min
		}
		reps := int(h.f.Number.intRaw(float64(min), float64(max), 1, nil))
		s = s[:m[0]] + strings.Repeat(s[m[2]:m[3]], reps) + s[m[1]:]
	}
	for {
		m := ccRep.FindStringSubmatchIndex(s)
		if m == nil {
			break
		}
		reps, _ := strconv.Atoi(s[m[4]:m[5]])
		s = s[:m[0]] + strings.Repeat(s[m[2]:m[3]], reps) + s[m[1]:]
	}
	for {
		m := ccRange.FindStringSubmatchIndex(s)
		if m == nil {
			break
		}
		min, _ := strconv.Atoi(s[m[2]:m[3]])
		max, _ := strconv.Atoi(s[m[4]:m[5]])
		if min > max {
			min, max = max, min
		}
		v := int(h.f.Number.intRaw(float64(min), float64(max), 1, nil))
		s = s[:m[0]] + strconv.Itoa(v) + s[m[1]:]
	}
	return s
}

// luhnCheckValue returns the Luhn check digit for str, where a trailing L
// (or nothing) stands for the check digit. ok is false when str contains
// characters other than digits, spaces and dashes (NaN in faker.js).
func luhnCheckValue(str string) (int, bool) {
	str = strings.TrimSuffix(str, "L") + "0"
	sum, ok := luhnChecksum(str)
	if !ok {
		return 0, false
	}
	if sum == 0 {
		return 0, true
	}
	return 10 - sum, true
}

func luhnChecksum(str string) (int, bool) {
	var digits []byte
	for _, r := range str {
		switch {
		case r == '-' || unicode.IsSpace(r):
		case r >= '0' && r <= '9':
			digits = append(digits, byte(r))
		default:
			return 0, false
		}
	}
	str = string(digits)
	sum := 0
	alternate := false
	for i := len(str) - 1; i >= 0; i-- {
		n := int(str[i] - '0')
		if alternate {
			n *= 2
			if n > 9 {
				n = n%10 + 1
			}
		}
		sum += n
		alternate = !alternate
	}
	return sum % 10, true
}

// LuhnCheck reports whether str (spaces and dashes ignored) has a valid
// Luhn check digit.
func LuhnCheck(str string) bool {
	sum, ok := luhnChecksum(str)
	return ok && sum == 0
}

var slugifyDrop = regexp.MustCompile(`[^\w.-]+`)

// Slugify turns s into a URL-friendly slug: the text is NFKD-normalized,
// combining marks are removed, spaces become hyphens and other characters
// than letters, digits, "_", "." and "-" are dropped.
func (h *HelpersModule) Slugify(s string) string {
	out := strings.ReplaceAll(stripCombiningMarks(nfkd(s)), " ", "-")
	return slugifyDrop.ReplaceAllString(out, "")
}

// Mustache replaces {{key}} placeholders in text with values from data. A
// value is either a string or a func(match string) string called for every
// occurrence.
func (h *HelpersModule) Mustache(text string, data map[string]any) string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		placeholder := "{{" + k + "}}"
		switch v := data[k].(type) {
		case string:
			text = strings.ReplaceAll(text, placeholder, v)
		case func(string) string:
			var b strings.Builder
			rest := text
			for {
				i := strings.Index(rest, placeholder)
				if i < 0 {
					break
				}
				b.WriteString(rest[:i])
				b.WriteString(v(placeholder))
				rest = rest[i+len(placeholder):]
			}
			b.WriteString(rest)
			text = b.String()
		}
	}
	return text
}

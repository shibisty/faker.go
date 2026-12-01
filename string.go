package faker

import (
	"strconv"
	"strings"
	"time"
)

// StringModule is faker.string: random strings from character sets.
type StringModule struct{ f *Faker }

// Casing selects letter case for String.Alpha, String.Alphanumeric and
// String.Hexadecimal.
type Casing string

// Casing values. The zero value means CasingMixed.
const (
	CasingMixed Casing = "mixed"
	CasingUpper Casing = "upper"
	CasingLower Casing = "lower"
)

var (
	upperChars  = splitChars("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	lowerChars  = splitChars("abcdefghijklmnopqrstuvwxyz")
	digitChars  = splitChars("0123456789")
	hexChars    = splitChars("0123456789abcdefABCDEF")
	octalChars  = splitChars("01234567")
	symbolChars = splitChars("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~")
)

// splitChars splits s into code points, like [...s] in JavaScript.
func splitChars(s string) []string {
	out := make([]string, 0, len(s))
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}

func without(chars []string, exclude []string) []string {
	if len(exclude) == 0 {
		return chars
	}
	ex := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		ex[e] = true
	}
	out := make([]string, 0, len(chars))
	for _, c := range chars {
		if !ex[c] {
			out = append(out, c)
		}
	}
	return out
}

// FromCharacters returns a string of characters picked from characters
// (each code point is one choice). Length defaults to 1.
func (s *StringModule) FromCharacters(characters string, length ...Length) string {
	return s.fromChars(splitChars(characters), first(length).or(Exactly(1)))
}

// FromCharacterList is FromCharacters with the choices given as a slice.
func (s *StringModule) FromCharacterList(characters []string, length ...Length) string {
	return s.fromChars(characters, first(length).or(Exactly(1)))
}

func (s *StringModule) fromChars(chars []string, length Length) string {
	n := length.resolve(s.f)
	if n <= 0 {
		return ""
	}
	if len(chars) == 0 {
		throwf("Unable to generate string: No characters to select from.")
	}
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(PickOne(s.f, chars))
	}
	return b.String()
}

// AlphaOptions are the options of String.Alpha and String.Alphanumeric.
type AlphaOptions struct {
	Length  Length // default 1
	Casing  Casing // default CasingMixed
	Exclude string // characters that must not appear
}

// Alpha returns a string of latin letters.
func (s *StringModule) Alpha(opts ...AlphaOptions) string {
	o := first(opts)
	n := o.Length.or(Exactly(1)).resolve(s.f)
	if n <= 0 {
		return ""
	}
	var chars []string
	switch o.Casing {
	case CasingUpper:
		chars = upperChars
	case CasingLower:
		chars = lowerChars
	default:
		chars = append(append([]string{}, lowerChars...), upperChars...)
	}
	return s.fromChars(without(chars, splitChars(o.Exclude)), Exactly(n))
}

// AlphaN returns n latin letters of mixed case, as string.alpha(n).
func (s *StringModule) AlphaN(n int) string { return s.Alpha(AlphaOptions{Length: Exactly(n)}) }

// Alphanumeric returns a string of digits and latin letters.
func (s *StringModule) Alphanumeric(opts ...AlphaOptions) string {
	o := first(opts)
	n := o.Length.or(Exactly(1)).resolve(s.f)
	if n <= 0 {
		return ""
	}
	chars := append([]string{}, digitChars...)
	switch o.Casing {
	case CasingUpper:
		chars = append(chars, upperChars...)
	case CasingLower:
		chars = append(chars, lowerChars...)
	default:
		chars = append(append(chars, lowerChars...), upperChars...)
	}
	return s.fromChars(without(chars, splitChars(o.Exclude)), Exactly(n))
}

// AlphanumericN returns n alphanumeric characters, as string.alphanumeric(n).
func (s *StringModule) AlphanumericN(n int) string {
	return s.Alphanumeric(AlphaOptions{Length: Exactly(n)})
}

// NumericOptions are the options of String.Numeric.
type NumericOptions struct {
	Length Length // default 1
	// NoLeadingZeros forbids a leading 0 (faker.js allowLeadingZeros: false).
	NoLeadingZeros bool
	Exclude        string // digits that must not appear
}

// Numeric returns a string of digits.
func (s *StringModule) Numeric(opts ...NumericOptions) string {
	o := first(opts)
	n := o.Length.or(Exactly(1)).resolve(s.f)
	if n <= 0 {
		return ""
	}
	exclude := splitChars(o.Exclude)
	allowed := without(digitChars, exclude)
	if len(allowed) == 0 || (o.NoLeadingZeros && len(allowed) == 1 && allowed[0] == "0") {
		throwf("Unable to generate numeric string, because all possible digits are excluded.")
	}
	result := ""
	if o.NoLeadingZeros && !strings.Contains(o.Exclude, "0") {
		result += PickOne(s.f, without(allowed, []string{"0"}))
	}
	return result + s.fromChars(allowed, Exactly(n-len(result)))
}

// NumericN returns n digits, as string.numeric(n).
func (s *StringModule) NumericN(n int) string { return s.Numeric(NumericOptions{Length: Exactly(n)}) }

// PrefixedOptions are the options of String.Binary, String.Octal and
// String.Hexadecimal. A nil Prefix takes the default ("0b", "0o", "0x").
type PrefixedOptions struct {
	Length Length  // default 1
	Prefix *string // default "0b" / "0o" / "0x"
	Casing Casing  // Hexadecimal only; default CasingMixed
}

func (o PrefixedOptions) prefix(def string) string {
	if o.Prefix != nil {
		return *o.Prefix
	}
	return def
}

// Binary returns a binary string such as "0b1011".
func (s *StringModule) Binary(opts ...PrefixedOptions) string {
	o := first(opts)
	return o.prefix("0b") + s.fromChars([]string{"0", "1"}, o.Length.or(Exactly(1)))
}

// Octal returns an octal string such as "0o1736".
func (s *StringModule) Octal(opts ...PrefixedOptions) string {
	o := first(opts)
	return o.prefix("0o") + s.fromChars(octalChars, o.Length.or(Exactly(1)))
}

// Hexadecimal returns a hexadecimal string such as "0xB3a".
func (s *StringModule) Hexadecimal(opts ...PrefixedOptions) string {
	o := first(opts)
	prefix := o.prefix("0x")
	n := o.Length.or(Exactly(1)).resolve(s.f)
	if n <= 0 {
		return prefix
	}
	whole := s.fromChars(hexChars, Exactly(n))
	switch o.Casing {
	case CasingUpper:
		whole = strings.ToUpper(whole)
	case CasingLower:
		whole = strings.ToLower(whole)
	}
	return prefix + whole
}

// Sample returns a string of characters with codes 33..125. Length defaults to 10.
func (s *StringModule) Sample(length ...Length) string {
	n := first(length).or(Exactly(10)).resolve(s.f)
	var b strings.Builder
	for count := 0; count < n; count++ {
		b.WriteRune(rune(s.f.Number.intRaw(33, 125, 1, nil)))
	}
	return b.String()
}

// Symbol returns ASCII punctuation characters. Length defaults to 1.
func (s *StringModule) Symbol(length ...Length) string {
	return s.fromChars(symbolChars, first(length).or(Exactly(1)))
}

// Nanoid returns a nanoid-style id. Length defaults to 21.
func (s *StringModule) Nanoid(length ...Length) string {
	n := first(length).or(Exactly(21)).resolve(s.f)
	if n <= 0 {
		return ""
	}
	gens := []Weighted[func() string]{
		{Weight: 62, Value: func() string { return s.AlphanumericN(1) }},
		{Weight: 2, Value: func() string { return PickOne(s.f, []string{"_", "-"}) }},
	}
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(WeightedArrayElement(s.f, gens)())
	}
	return b.String()
}

// UUIDOptions are the options of String.UUIDWith.
type UUIDOptions struct {
	// Version is 4 (default) or 7.
	Version int
	// RefDate is the timestamp of a v7 UUID. Default: the Faker's RefDate or now.
	RefDate time.Time
}

// UUID returns a random UUID v4.
func (s *StringModule) UUID(opts ...UUIDOptions) string {
	o := first(opts)
	if o.Version == 7 {
		ref := o.RefDate
		if ref.IsZero() {
			ref = s.f.now()
		}
		ms := ref.UnixMilli()
		if ms < 0 {
			ms = 0
		}
		hex := strconv.FormatInt(ms, 16)
		if len(hex) < 12 {
			hex = strings.Repeat("0", 12-len(hex)) + hex
		}
		hex = hex[len(hex)-12:]
		return hex[:8] + "-" + hex[8:] + "-" + s.uuidPattern("7xxx-yxxx-xxxxxxxxxxxx")
	}
	return s.uuidPattern("xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx")
}

// uuidPattern replaces all x first, then all y, as the JS replaceAll chain does.
func (s *StringModule) uuidPattern(p string) string {
	b := []byte(p)
	for i, c := range b {
		if c == 'x' {
			b[i] = s.f.Number.hexDigit(0, 15)
		}
	}
	for i, c := range b {
		if c == 'y' {
			b[i] = s.f.Number.hexDigit(8, 11)
		}
	}
	return string(b)
}

func (n *NumberModule) hexDigit(min, max float64) byte {
	return "0123456789abcdef"[int(n.intRaw(min, max, 1, nil))]
}

const crockfordBase32 = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// ULID returns a ULID with the timestamp of refDate (default: the Faker's
// RefDate or now).
func (s *StringModule) ULID(refDate ...time.Time) string {
	ref := first(refDate)
	if ref.IsZero() {
		ref = s.f.now()
	}
	ms := ref.UnixMilli()
	const maxULID = 1<<48 - 1
	if ms < 0 || ms > maxULID {
		throwf("Unable to generate ULID: the refDate must be between 1970-01-01T00:00:00.000Z and 10889-08-02T05:31:50.655Z, but was %s.",
			ref.UTC().Format("2006-01-02T15:04:05.000Z"))
	}
	ts := make([]byte, 10)
	for i := 9; i >= 0; i-- {
		ts[i] = crockfordBase32[ms%32]
		ms /= 32
	}
	return string(ts) + s.fromChars(splitChars(crockfordBase32), Exactly(16))
}

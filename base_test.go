package faker

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Expected values in this file were produced by faker.js 10.6 with seed 42.

func TestFakeMatchesFakerJS(t *testing.T) {
	cases := map[string]string{
		`{{number.int}}`:                            "3373557479352566",
		`{{number.int(10)}}`:                        "4",
		`{{number.int({"min": 5, "max": 9})}}`:      "6",
		`x{{string.alpha(5)}}y{{string.numeric}}z`:  "xtXMFiy1z",
		`{{helpers.arrayElement(["a","b","c"])}}`:   "b",
		`{{number.float}}`:                          "0.3745401188473625",
		`{{number.float({"max": 0.000001})}}`:       "3.7454011884736246e-7",
		`{{datatype.boolean}}`:                      "true",
		`{{helpers.fromRegExp([A-Z]{3}-[0-9]{2})}}`: "JYT-51",
		`{{number.bigInt}}`:                         "374540118847362",
		`{{helpers.arrayElements(["a","b","c"])}}`:  "c",
		`{{string.uuid}}`:                           "5fb9220d-9b0f-4d32-a248-6492457c3890",
		`{{helpers.fake("{{number.int(9)}}")}}`:     `"number.int(9")}}`,
		`no template`:                               "no template",
		`{{ number.int }}`:                          "{{ number.int }}",
		`{{number.hex(255)}}`:                       "5f",
		`{{helpers.slugify(Héllo Wörld ﬁne!)}}`:     "Hello-World-fine",
	}
	for expr, want := range cases {
		if got := New(42).Helpers.Fake(expr); got != want {
			t.Errorf("Fake(%q) = %q, want %q", expr, got, want)
		}
	}
}

func TestFakeErrors(t *testing.T) {
	for _, expr := range []string{
		"{{nope.method}}",
		"{{number.int(5}}",
		"{{number.int(5)x}}",
		"{{number..int}}",
		"{{number.}}",
	} {
		func() {
			defer func() {
				if _, ok := recover().(*Error); !ok {
					t.Errorf("Fake(%q) should panic with *Error", expr)
				}
			}()
			New(1).Helpers.Fake(expr)
		}()
	}
	// A method result can be indexed like a JS object; strings have no
	// properties, so the expression cannot be resolved.
	func() {
		defer func() {
			if _, ok := recover().(*Error); !ok {
				t.Error("property of a string should not resolve")
			}
		}()
		New(1).Helpers.Fake("{{string.alpha.length}}")
	}()
	if got := New(42).Helpers.FakeOneOf([]string{"{{number.int(10)}}"}); got != "4" {
		t.Errorf("FakeOneOf = %q", got)
	}
}

func TestNumberAPI(t *testing.T) {
	f := New(42)
	got := []string{
		fmt.Sprint(f.Number.Int()),
		fmt.Sprint(f.Number.IntMax(10)),
		fmt.Sprint(f.Number.IntBetween(-5, 5)),
		jsNumber(f.Number.Float()),
		jsNumber(f.Number.FloatMax(5)),
		jsNumber(f.Number.FloatBetween(2, 3)),
		f.Number.Binary(),
		f.Number.Octal(),
		f.Number.Hex(),
		f.Number.Binary(MinMax{Max: Ptr[int64](255)}),
		fmt.Sprint(f.Number.Int(IntOptions{Max: Ptr[int64](100), MultipleOf: 7})),
		jsNumber(f.Number.Float(FloatOptions{Max: Ptr(10.0), FractionDigits: Ptr(2)})),
		jsNumber(f.Number.Float(FloatOptions{Max: Ptr(1.0), MultipleOf: 0.25})),
	}
	want := "3373557479352566|10|3|0.5986584841970366|0.7800932022121826|2.1559945203362028|0|6|9|10110101|0|9.7|1"
	if s := strings.Join(got, "|"); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}
}

func TestDistributorsAndRandomizers(t *testing.T) {
	f := New(42)
	var exp []string
	for i := 0; i < 5; i++ {
		exp = append(exp, fmt.Sprint(f.Number.Int(IntOptions{Max: Ptr[int64](100), Distributor: ExponentialDistributor()})))
	}
	if s := strings.Join(exp, ","); s != "29,94,66,51,11" {
		t.Errorf("exponential: %s", s)
	}

	f = New(42)
	var base []string
	for i := 0; i < 3; i++ {
		base = append(base, jsNumber(f.Number.Float(FloatOptions{Max: Ptr(10.0), Distributor: ExponentialDistributor(ExponentialOptions{Base: 5})})))
	}
	if s := strings.Join(base, ","); s != "2.0680654440165593,9.046777347512274,5.620482174425723" {
		t.Errorf("exponential base 5: %s", s)
	}

	f = New(42)
	var bias []string
	for i := 0; i < 3; i++ {
		bias = append(bias, fmt.Sprint(f.Number.Int(IntOptions{Max: Ptr[int64](10), Distributor: ExponentialDistributor(ExponentialOptions{Bias: 3})})))
	}
	if s := strings.Join(bias, ","); s != "5,10,9" {
		t.Errorf("exponential bias 3: %s", s)
	}

	if ExponentialDistributor(ExponentialOptions{Base: 1}) != nil || UniformDistributor() != nil {
		t.Error("base 1 and uniform should be the nil (uniform) distributor")
	}
	expectPanic(t, "base <= 0", func() { ExponentialDistributor(ExponentialOptions{Base: -1}) })

	f32 := NewWithRandomizer(NewMersenne32Randomizer(42))
	var m32 []string
	for i := 0; i < 3; i++ {
		m32 = append(m32, fmt.Sprint(f32.Number.IntMax(1000)))
	}
	if s := strings.Join(m32, ","); s != "374,797,951" {
		t.Errorf("mersenne32: %s", s)
	}
	f32.Seed(42)
	if v := f32.Number.IntMax(1000); v != 374 {
		t.Errorf("reseeded mersenne32: %d", v)
	}

	f = New(1)
	a := f.Number.Int()
	f.Seed(1)
	if b := f.Number.Int(); a != b {
		t.Error("Seed should restart the sequence")
	}
}

func TestStringAPI(t *testing.T) {
	f := New(42)
	ref := time.UnixMilli(1700000000000)
	got := []string{
		f.String.AlphaN(5),
		f.String.NumericN(5),
		f.String.Alphanumeric(AlphaOptions{Length: Exactly(4), Casing: CasingUpper}),
		f.String.Numeric(NumericOptions{Length: Exactly(6), NoLeadingZeros: true, Exclude: "9"}),
		f.String.Hexadecimal(PrefixedOptions{Length: Exactly(4), Casing: CasingLower, Prefix: Ptr("#")}),
		f.String.Binary(PrefixedOptions{Length: Between(2, 8)}),
		f.String.Symbol(Exactly(3)),
		f.String.Sample(Exactly(4)),
		f.String.Nanoid(Exactly(8)),
		f.String.ULID(ref),
		f.String.UUID(UUIDOptions{Version: 7, RefDate: ref}),
	}
	want := "tXMFi|10867|0YT7|212432|#d368|0b10110|>&#|yzl=|G72gjxYW|01HF7YAT00WKX261AC8TB8H4S2|018bcfe5-6800-7fc3-a0db-bc151d95145b"
	if s := strings.Join(got, "|"); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}
	if New(1).String.Alpha(AlphaOptions{Length: Exactly(0)}) != "" || New(1).String.NumericN(-1) != "" {
		t.Error("non-positive lengths should give empty strings")
	}
	expectPanic(t, "no characters", func() { New(1).String.FromCharacters("") })
	expectPanic(t, "all digits excluded", func() { New(1).String.Numeric(NumericOptions{Exclude: "0123456789"}) })
	expectPanic(t, "ulid before 1970", func() { New(1).String.ULID(time.UnixMilli(-1)) })
}

func TestHelpersAPI(t *testing.T) {
	f := New(42)
	join := func(v []int) string { return strings.Trim(strings.Join(strings.Fields(fmt.Sprint(v)), ","), "[]") }
	got := []string{
		f.Helpers.ReplaceSymbols("#?*-#?*"),
		f.Helpers.ReplaceCreditCardSymbols(),
		f.Helpers.ReplaceCreditCardSymbols("4###-[4-6]##-#{3}L"),
		join(ArrayElements(f, []int{1, 2, 3, 4, 5}, Exactly(2))),
		join(Shuffle(f, []int{1, 2, 3, 4, 5})),
		WeightedArrayElement(f, []Weighted[string]{{Weight: 1, Value: "a"}, {Weight: 3, Value: "b"}}),
		join(UniqueArray(f, []int{1, 1, 2, 3}, 2)),
		fmt.Sprint(f.Helpers.RangeToNumber(Between(1, 9))),
	}
	want := "3Y5-1EW|6453-6709-8211-3542-6129|4471-555-0610|4,1|2,3,1,4,5|b|3,1|5"
	if s := strings.Join(got, "|"); s != want {
		t.Errorf("got  %s\nwant %s", s, want)
	}

	if !LuhnCheck(New(3).Helpers.ReplaceCreditCardSymbols()) || LuhnCheck("1234 5678") || LuhnCheck("12a4") {
		t.Error("LuhnCheck")
	}
	if got := New(1).Helpers.FromRegexp(regexp.MustCompile(`(?i)^a$`)); got != "a" && got != "A" {
		t.Errorf("FromRegexp case-insensitive: %q", got)
	}
	if got := ArrayElements(New(1), []int{}); len(got) != 0 {
		t.Error("ArrayElements of an empty slice")
	}
	if got := ArrayElements(New(1), []int{1, 2}, Exactly(0)); len(got) != 0 {
		t.Error("ArrayElements with count 0")
	}
	if got := Multiple(New(1), func(int) int { return 1 }, Exactly(0)); len(got) != 0 {
		t.Error("Multiple with count 0")
	}
	if got := UniqueArray(New(1), []int{1, 2}, 5); len(got) != 2 {
		t.Error("UniqueArray longer than the source")
	}
	if got := UniqueArrayFunc(New(1), func() int { throwf("boom"); return 0 }, 3); len(got) != 0 {
		t.Error("UniqueArrayFunc should stop on *Error")
	}
	if got := ArraySamples(New(1), []int{1}, Exactly(0)); len(got) != 0 {
		t.Error("ArraySamples with count 0")
	}
	if v := ObjectValue(New(1), map[string]int{"a": 7}); v != 7 {
		t.Error("ObjectValue")
	}
	expectPanic(t, "weighted empty", func() { WeightedArrayElement(New(1), []Weighted[int]{}) })
	expectPanic(t, "weighted zero", func() { WeightedArrayElement(New(1), []Weighted[int]{{Weight: 0, Value: 1}}) })
	expectPanic(t, "samples empty", func() { ArraySamples(New(1), []int{}, Exactly(1)) })
	if v, ok := Maybe(New(1), func() int { return 1 }, 1); !ok || v != 1 {
		t.Error("Maybe with probability 1")
	}
	if _, ok := Maybe(New(1), func() int { return 1 }, 0); ok {
		t.Error("Maybe with probability 0")
	}
}

func TestNumberErrorsAndBigInt(t *testing.T) {
	expectPanic(t, "max < min", func() { New(1).Number.IntBetween(5, 1) })
	expectPanic(t, "no multiple fits", func() { New(1).Number.Int(IntOptions{Min: 1, Max: Ptr[int64](3), MultipleOf: 5}) })
	expectPanic(t, "negative multipleOf", func() { New(1).Number.Int(IntOptions{MultipleOf: -1}) })
	expectPanic(t, "float max < min", func() { New(1).Number.FloatBetween(2, 1) })
	expectPanic(t, "both fractionDigits and multipleOf", func() {
		New(1).Number.Float(FloatOptions{FractionDigits: Ptr(1), MultipleOf: 0.5})
	})
	expectPanic(t, "negative fractionDigits", func() { New(1).Number.Float(FloatOptions{FractionDigits: Ptr(-1)}) })
	expectPanic(t, "no float multiple fits", func() {
		New(1).Number.Float(FloatOptions{Min: 0.1, Max: Ptr(0.2), MultipleOf: 1})
	})
	expectPanic(t, "roman min", func() { New(1).Number.RomanNumeral(MinMax{Min: Ptr[int64](0)}) })
	expectPanic(t, "roman max", func() { New(1).Number.RomanNumeral(MinMax{Max: Ptr[int64](4000)}) })
	expectPanic(t, "bigint max < min", func() { New(1).Number.BigInt(BigIntOptions{Min: big.NewInt(5), Max: big.NewInt(1)}) })
	expectPanic(t, "bigint multipleOf", func() { New(1).Number.BigInt(BigIntOptions{MultipleOf: big.NewInt(0)}) })
	expectPanic(t, "bigint no multiple", func() {
		New(1).Number.BigInt(BigIntOptions{Min: big.NewInt(1), Max: big.NewInt(3), MultipleOf: big.NewInt(5)})
	})
	if v := New(1).Number.BigInt(BigIntOptions{Min: big.NewInt(-10), Max: big.NewInt(-10)}); v.Int64() != -10 {
		t.Errorf("BigInt fixed: %s", v)
	}
	if v := New(1).Number.Int(IntOptions{Min: 4, Max: Ptr[int64](4)}); v != 4 {
		t.Error("Int fixed")
	}
}

func TestJSFormatting(t *testing.T) {
	cases := map[float64]string{
		0: "0", 1: "1", -1.5: "-1.5", 1e21: "1e+21", 1.5e-7: "1.5e-7", 123456789012: "123456789012",
		math.NaN(): "NaN", math.Inf(1): "Infinity", math.Inf(-1): "-Infinity",
	}
	for in, want := range cases {
		if got := jsNumber(in); got != want {
			t.Errorf("jsNumber(%v) = %q, want %q", in, got, want)
		}
	}
	str := map[string]any{
		"undefined": nil, "true": true, "false": false, "7": 7, "8": int64(8), "a,1": []any{"a", 1.0},
		"[object Object]": map[string]any{}, "12": big.NewInt(12), "0.5": float32(0.5),
	}
	for want, in := range str {
		if got := jsString(in); got != want {
			t.Errorf("jsString(%#v) = %q, want %q", in, got, want)
		}
	}
	if jsRound(2.5) != 3 || jsRound(-2.5) != -2 || !math.IsNaN(jsRound(math.NaN())) {
		t.Error("jsRound")
	}
}

func TestErrorRecovery(t *testing.T) {
	err := func() (err error) {
		defer catch(&err)
		throwf("bad %d", 1)
		return nil
	}()
	if err == nil || err.Error() != "faker: bad 1" {
		t.Errorf("catch: %v", err)
	}
	expectPanic(t, "non-faker panics propagate", func() {
		var err error
		defer catch(&err)
		panic("other")
	})
	if Exactly(1).IsSet() != true || (Length{}).IsSet() {
		t.Error("Length.IsSet")
	}
	if len(Methods()) < 30 {
		t.Error("Methods should list the registered methods")
	}
}

func expectPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected a panic", name)
		}
	}()
	fn()
}

// faker.js 10.6, seed 1.
func TestFromRegExpLoneDash(t *testing.T) {
	for pattern, want := range map[string]string{"[0-]": "0", "[a-]{3}": "aaa", "[0-]x": "0x"} {
		if got := New(1).Helpers.FromRegExp(pattern); got != want {
			t.Errorf("FromRegExp(%q) = %q, want %q", pattern, got, want)
		}
	}
	expectPanic(t, "[-]", func() { New(1).Helpers.FromRegExp("[-]") })
}

package faker

import (
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
)

// Helpers to read JSON-decoded arguments of fake expressions, which follow
// the faker.js signatures (a number, or an options object).

func param(params []any, i int) any {
	if i < len(params) {
		return params[i]
	}
	return nil
}

func numParam(v any) (float64, bool) {
	n, ok := v.(float64)
	return n, ok
}

func objParam(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func optNum(m map[string]any, key string, def float64) float64 {
	if n, ok := m[key].(float64); ok {
		return n
	}
	return def
}

func optStr(m map[string]any, key, def string) string {
	if s, ok := m[key].(string); ok {
		return s
	}
	return def
}

func optBool(m map[string]any, key string, def bool) bool {
	if b, ok := m[key].(bool); ok {
		return b
	}
	return def
}

// lengthParam reads a NumberOrRange: a number or {min, max}.
func lengthParam(v any, def Length) Length {
	if n, ok := numParam(v); ok {
		return Exactly(int(n))
	}
	if m := objParam(v); m != nil {
		return Between(int(optNum(m, "min", 0)), int(optNum(m, "max", 0)))
	}
	return def
}

// excludeParam reads an exclude option: a string or an array of strings.
func excludeParam(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		s := ""
		for _, e := range x {
			if c, ok := e.(string); ok {
				s += c
			}
		}
		return s
	}
	return ""
}

// optionsOrNumber normalizes the faker.js overload `number | {...}` to an
// options object, putting a number under key.
func optionsOrNumber(v any, key string) map[string]any {
	if n, ok := numParam(v); ok {
		return map[string]any{key: n}
	}
	if m := objParam(v); m != nil {
		return m
	}
	return map[string]any{}
}

func sortStrings(s []string) { sort.Strings(s) }

// listParam reads an array argument. In struct tags a bare list such as
// [active,blocked] arrives as a string and is split into strings.
func listParam(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case string:
		if len(x) >= 2 && x[0] == '[' && x[len(x)-1] == ']' {
			items := splitTagArgs(x[1 : len(x)-1])
			out := make([]any, len(items))
			for i, it := range items {
				out[i] = parseTagValue(strings.TrimSpace(it), false)
			}
			return out
		}
	}
	return nil
}

// refDateParam reads a date argument: milliseconds since the epoch or a
// date string (ISO 8601). The zero time means "not given".
func refDateParam(v any) time.Time {
	switch x := v.(type) {
	case float64:
		return time.UnixMilli(int64(x)).UTC()
	case string:
		t, err := parseJSDate(x)
		if err != nil {
			throwf("Invalid refDate date: %s", x)
		}
		return t
	case time.Time:
		return x
	}
	return time.Time{}
}

// parseJSDate parses the date strings JavaScript's Date constructor accepts
// in faker's use: ISO 8601 date-times and dates (date-only means UTC).
func parseJSDate(s string) (time.Time, error) {
	layouts := []string{time.RFC3339Nano, "2006-01-02T15:04:05.000Z07:00", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"}
	var err error
	for _, l := range layouts {
		var t time.Time
		if t, err = time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, err
}

func init() {
	registerMethod("number.int", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "max")
		return f.Number.intRaw(optNum(o, "min", 0), optNum(o, "max", MaxSafeInteger), optNum(o, "multipleOf", 1), nil)
	})
	registerMethod("number.float", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "max")
		var fd *int
		if v, ok := o["fractionDigits"].(float64); ok {
			fd = Ptr(int(v))
		}
		return f.Number.floatRaw(optNum(o, "min", 0), optNum(o, "max", 1), fd, optNum(o, "multipleOf", 0), nil)
	})
	baseN := func(def float64, format func(int64) string) method {
		return func(f *Faker, p []any) any {
			o := optionsOrNumber(param(p, 0), "max")
			return format(int64(f.Number.intRaw(optNum(o, "min", 0), optNum(o, "max", def), 1, nil)))
		}
	}
	registerMethod("number.binary", baseN(1, func(n int64) string { return big.NewInt(n).Text(2) }))
	registerMethod("number.octal", baseN(7, func(n int64) string { return big.NewInt(n).Text(8) }))
	registerMethod("number.hex", baseN(15, func(n int64) string { return big.NewInt(n).Text(16) }))
	registerMethod("number.romanNumeral", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "max")
		return f.Number.RomanNumeral(MinMax{Min: Ptr(int64(optNum(o, "min", 1))), Max: Ptr(int64(optNum(o, "max", 3999)))})
	})
	registerMethod("number.bigInt", func(f *Faker, p []any) any {
		var o map[string]any
		switch v := param(p, 0).(type) {
		case string, bool, float64:
			o = map[string]any{"max": v}
		default:
			o = optionsOrNumber(v, "max")
		}
		var opts BigIntOptions
		toBig := func(key string) *big.Int {
			switch v := o[key].(type) {
			case float64:
				return big.NewInt(int64(math.Trunc(v)))
			case string:
				b, ok := new(big.Int).SetString(v, 10)
				if ok {
					return b
				}
				throwf("Cannot convert %s to a BigInt", v)
			case bool:
				if v {
					return big.NewInt(1)
				}
				return big.NewInt(0)
			}
			return nil
		}
		opts.Min, opts.Max, opts.MultipleOf = toBig("min"), toBig("max"), toBig("multipleOf")
		return f.Number.BigInt(opts)
	})

	registerMethod("datatype.boolean", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "probability")
		return f.Datatype.Boolean(optNum(o, "probability", 0.5))
	})

	alphaOpts := func(p []any) AlphaOptions {
		o := optionsOrNumber(param(p, 0), "length")
		return AlphaOptions{
			Length:  lengthParam(o["length"], Exactly(1)),
			Casing:  Casing(optStr(o, "casing", "mixed")),
			Exclude: excludeParam(o["exclude"]),
		}
	}
	registerMethod("string.alpha", func(f *Faker, p []any) any { return f.String.Alpha(alphaOpts(p)) })
	registerMethod("string.alphanumeric", func(f *Faker, p []any) any { return f.String.Alphanumeric(alphaOpts(p)) })
	registerMethod("string.numeric", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "length")
		return f.String.Numeric(NumericOptions{
			Length:         lengthParam(o["length"], Exactly(1)),
			NoLeadingZeros: !optBool(o, "allowLeadingZeros", true),
			Exclude:        excludeParam(o["exclude"]),
		})
	})
	prefixed := func(p []any) PrefixedOptions {
		o := objParam(param(p, 0))
		opts := PrefixedOptions{Length: lengthParam(o["length"], Exactly(1)), Casing: Casing(optStr(o, "casing", "mixed"))}
		if s, ok := o["prefix"].(string); ok {
			opts.Prefix = &s
		}
		return opts
	}
	registerMethod("string.binary", func(f *Faker, p []any) any { return f.String.Binary(prefixed(p)) })
	registerMethod("string.octal", func(f *Faker, p []any) any { return f.String.Octal(prefixed(p)) })
	registerMethod("string.hexadecimal", func(f *Faker, p []any) any { return f.String.Hexadecimal(prefixed(p)) })
	registerMethod("string.fromCharacters", func(f *Faker, p []any) any {
		l := lengthParam(param(p, 1), Exactly(1))
		switch c := param(p, 0).(type) {
		case string:
			return f.String.FromCharacters(c, l)
		case []any:
			list := make([]string, 0, len(c))
			for _, e := range c {
				list = append(list, jsString(e))
			}
			return f.String.FromCharacterList(list, l)
		}
		return f.String.FromCharacterList(nil, l)
	})
	registerMethod("string.sample", func(f *Faker, p []any) any { return f.String.Sample(lengthParam(param(p, 0), Exactly(10))) })
	registerMethod("string.symbol", func(f *Faker, p []any) any { return f.String.Symbol(lengthParam(param(p, 0), Exactly(1))) })
	registerMethod("string.nanoid", func(f *Faker, p []any) any { return f.String.Nanoid(lengthParam(param(p, 0), Exactly(21))) })
	registerMethod("string.uuid", func(f *Faker, p []any) any {
		o := objParam(param(p, 0))
		return f.String.UUID(UUIDOptions{Version: int(optNum(o, "version", 4)), RefDate: refDateParam(o["refDate"])})
	})
	registerMethod("string.ulid", func(f *Faker, p []any) any {
		return f.String.ULID(refDateParam(objParam(param(p, 0))["refDate"]))
	})

	registerMethod("helpers.arrayElement", func(f *Faker, p []any) any {
		arr := listParam(param(p, 0))
		return ArrayElement(f, arr)
	})
	registerMethod("helpers.arrayElements", func(f *Faker, p []any) any {
		arr := listParam(param(p, 0))
		if len(p) > 1 {
			return ArrayElements(f, arr, lengthParam(p[1], Length{}))
		}
		return ArrayElements(f, arr)
	})
	registerMethod("helpers.arraySamples", func(f *Faker, p []any) any {
		arr := listParam(param(p, 0))
		return ArraySamples(f, arr, lengthParam(param(p, 1), Exactly(1)))
	})
	registerMethod("helpers.uniqueArray", func(f *Faker, p []any) any {
		arr := listParam(param(p, 0))
		n, _ := numParam(param(p, 1))
		return UniqueArray(f, arr, int(n))
	})
	registerMethod("helpers.mustache", func(f *Faker, p []any) any {
		text, _ := param(p, 0).(string)
		data := map[string]any{}
		for k, v := range objParam(param(p, 1)) {
			if s, ok := v.(string); ok {
				data[k] = s
			}
		}
		return f.Helpers.Mustache(text, data)
	})
	registerMethod("helpers.objectKey", func(f *Faker, p []any) any {
		return ObjectKey(f, objParam(param(p, 0)))
	})
	registerMethod("helpers.objectValue", func(f *Faker, p []any) any {
		return ObjectValue(f, objParam(param(p, 0)))
	})
	registerMethod("helpers.objectEntry", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		k := ObjectKey(f, m)
		return []any{k, m[k]}
	})
	registerMethod("helpers.shuffle", func(f *Faker, p []any) any {
		arr := listParam(param(p, 0))
		return Shuffle(f, arr)
	})
	registerMethod("helpers.weightedArrayElement", func(f *Faker, p []any) any {
		arr, _ := param(p, 0).([]any)
		items := make([]Weighted[any], 0, len(arr))
		for _, e := range arr {
			m := objParam(e)
			items = append(items, Weighted[any]{Weight: optNum(m, "weight", 0), Value: m["value"]})
		}
		return WeightedArrayElement(f, items)
	})
	registerMethod("helpers.fromRegExp", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case jsRegExp:
			return f.Helpers.fromJSRegExp(v)
		case string:
			return f.Helpers.FromRegExp(v)
		}
		return f.Helpers.FromRegExp("")
	})
	registerMethod("helpers.replaceSymbols", func(f *Faker, p []any) any {
		s, _ := param(p, 0).(string)
		return f.Helpers.ReplaceSymbols(s)
	})
	registerMethod("helpers.replaceCreditCardSymbols", func(f *Faker, p []any) any {
		args := []string{}
		for _, v := range p {
			if s, ok := v.(string); ok {
				args = append(args, s)
			}
		}
		return f.Helpers.ReplaceCreditCardSymbols(args...)
	})
	registerMethod("helpers.slugify", func(f *Faker, p []any) any {
		s, _ := param(p, 0).(string)
		return f.Helpers.Slugify(s)
	})
	registerMethod("helpers.fake", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case string:
			return f.Helpers.Fake(v)
		case []any:
			return f.Helpers.Fake(jsString(ArrayElement(f, v)))
		}
		return ""
	})
	registerMethod("helpers.rangeToNumber", func(f *Faker, p []any) any {
		return float64(lengthParam(param(p, 0), Exactly(0)).resolve(f))
	})
}

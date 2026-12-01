package faker

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
)

// jsRound is JavaScript's Math.round: halves round toward +Infinity.
func jsRound(x float64) float64 {
	x = float64(x) // round an inlined product first: no fused multiply-add on arm64
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	r := math.Floor(x)
	if x-r >= 0.5 {
		r++
	}
	return r
}

// jsNumber formats a float the way JavaScript's Number.prototype.toString does.
func jsNumber(x float64) string {
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	case x == 0:
		return "0"
	}
	abs := math.Abs(x)
	if abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	s := strconv.FormatFloat(x, 'e', -1, 64) // 1.5e-07
	mant, exp, _ := strings.Cut(s, "e")
	sign := exp[0]
	exp = strings.TrimLeft(exp[1:], "0")
	return mant + "e" + string(sign) + exp
}

// jsString is JavaScript's String(value) for the values faker produces.
func jsString(v any) string {
	switch x := v.(type) {
	case nil:
		return "undefined"
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return jsNumber(x)
	case float32:
		return jsNumber(float64(x))
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case fmt.Stringer:
		return x.String()
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		parts := make([]string, rv.Len())
		for i := range parts {
			e := rv.Index(i).Interface()
			if e != nil {
				parts[i] = jsString(e)
			}
		}
		return strings.Join(parts, ",")
	case reflect.Map, reflect.Struct:
		return "[object Object]"
	}
	return fmt.Sprint(v)
}

// jsToFixed is JavaScript's Number.prototype.toFixed: the exact decimal
// value of x rounded half away from zero to digits places.
func jsToFixed(x float64, digits int) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return jsNumber(x)
	}
	if math.Abs(x) >= 1e21 {
		return jsNumber(x)
	}
	neg := x < 0
	if neg {
		x = -x
	}
	exact := new(big.Float).SetPrec(2048).SetFloat64(x).Text('f', 1100)
	intPart, frac, _ := strings.Cut(exact, ".")
	for len(frac) < digits+1 {
		frac += "0"
	}
	keep := intPart + frac[:digits]
	roundUp := frac[digits] >= '5'
	if roundUp {
		b := []byte(keep)
		i := len(b) - 1
		for ; i >= 0; i-- {
			if b[i] == '9' {
				b[i] = '0'
				continue
			}
			b[i]++
			break
		}
		keep = string(b)
		if i < 0 {
			keep = "1" + keep
		}
	}
	n := len(keep) - digits
	out := keep[:n]
	if digits > 0 {
		out += "." + keep[n:]
	}
	if neg {
		out = "-" + out // JS keeps the sign: (-0.004).toFixed(0) === "-0"
	}
	return out
}

// jsLocaleString formats x like Number.prototype.toLocaleString in the
// en-US locale with minimumFractionDigits: minDigits (grouping with commas,
// at most max(minDigits, 3) fraction digits).
func jsLocaleString(x float64, minDigits int) string {
	maxDigits := minDigits
	if maxDigits < 3 {
		maxDigits = 3
	}
	s := jsToFixed(x, maxDigits)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, frac, _ := strings.Cut(s, ".")
	for len(frac) > minDigits && strings.HasSuffix(frac, "0") {
		frac = frac[:len(frac)-1]
	}
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := b.String()
	if frac != "" {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

// utf16Len is the length of s in UTF-16 code units (JavaScript's length).
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

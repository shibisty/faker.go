package faker

import (
	"faker/internal/jsmath"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// MaxSafeInteger is JavaScript's Number.MAX_SAFE_INTEGER (2^53 - 1), the
// default upper bound of Number.Int.
const MaxSafeInteger = 1<<53 - 1

// NumberModule is faker.number: integers, floats and numbers in other bases.
type NumberModule struct{ f *Faker }

// IntOptions are the options of Number.Int.
type IntOptions struct {
	// Min is the lower bound (inclusive). Default 0.
	Min int64
	// Max is the upper bound (inclusive). Default MaxSafeInteger.
	Max *int64
	// MultipleOf makes the result a multiple of it. Default 1.
	MultipleOf int64
	// Distributor shapes the distribution. Default uniform.
	Distributor Distributor
}

// Int returns an integer in [Min, Max], by default in [0, MaxSafeInteger].
// It panics with *Error when no integer fits the options.
//
//	f.Number.Int()                                            // 2900970162509863
//	f.Number.Int(faker.IntOptions{Min: 10, Max: faker.Ptr[int64](100)}) // 57
func (n *NumberModule) Int(opts ...IntOptions) int64 {
	o := first(opts)
	max := float64(MaxSafeInteger)
	if o.Max != nil {
		max = float64(*o.Max)
	}
	mult := o.MultipleOf
	if mult == 0 {
		mult = 1
	}
	return int64(n.intRaw(float64(o.Min), max, float64(mult), o.Distributor))
}

// IntMax returns an integer in [0, max], as number.int(max) in faker.js.
func (n *NumberModule) IntMax(max int64) int64 {
	return int64(n.intRaw(0, float64(max), 1, nil))
}

// IntBetween returns an integer in [min, max].
func (n *NumberModule) IntBetween(min, max int64) int64 {
	return int64(n.intRaw(float64(min), float64(max), 1, nil))
}

// intRaw is fakeNumberInt with JS number semantics (all values are float64).
func (n *NumberModule) intRaw(min, max, multipleOf float64, d Distributor) float64 {
	if multipleOf != math.Trunc(multipleOf) || math.Abs(multipleOf) > MaxSafeInteger {
		throwf("multipleOf should be an integer.")
	}
	if multipleOf <= 0 {
		throwf("multipleOf should be greater than 0.")
	}
	effectiveMin := math.Ceil(min / multipleOf)
	effectiveMax := math.Floor(max / multipleOf)
	if effectiveMin == effectiveMax {
		return effectiveMin * multipleOf
	}
	if effectiveMax < effectiveMin {
		if max >= min {
			throwf("No suitable integer value between %s and %s found.", jsNumber(min), jsNumber(max))
		}
		throwf("Max %s should be greater than min %s.", jsNumber(max), jsNumber(min))
	}
	real := n.f.distribute(d)
	delta := effectiveMax - effectiveMin + 1
	return (math.Floor(real*delta) + effectiveMin) * multipleOf
}

func (f *Faker) distribute(d Distributor) float64 {
	if d == nil {
		return f.next()
	}
	return d(f.next)
}

// FloatOptions are the options of Number.Float.
type FloatOptions struct {
	// Min is the lower bound (inclusive). Default 0.
	Min float64
	// Max is the upper bound (exclusive, unless MultipleOf or FractionDigits
	// is set). Default 1.
	Max *float64
	// FractionDigits is the maximum number of digits after the point.
	// Cannot be combined with MultipleOf.
	FractionDigits *int
	// MultipleOf makes the result a multiple of it.
	MultipleOf float64
	// Distributor shapes the distribution. Default uniform.
	Distributor Distributor
}

// Float returns a float in [Min, Max), by default in [0, 1).
//
//	f.Number.Float()                                                    // 0.5688541042618454
//	f.Number.Float(faker.FloatOptions{Max: faker.Ptr(100.0), FractionDigits: faker.Ptr(2)}) // 37.45
func (n *NumberModule) Float(opts ...FloatOptions) float64 {
	o := first(opts)
	max := 1.0
	if o.Max != nil {
		max = *o.Max
	}
	return n.floatRaw(o.Min, max, o.FractionDigits, o.MultipleOf, o.Distributor)
}

// FloatMax returns a float in [0, max), as number.float(max) in faker.js.
func (n *NumberModule) FloatMax(max float64) float64 {
	return n.floatRaw(0, max, nil, 0, nil)
}

// FloatBetween returns a float in [min, max).
func (n *NumberModule) FloatBetween(min, max float64) float64 {
	return n.floatRaw(min, max, nil, 0, nil)
}

func (n *NumberModule) floatRaw(min, max float64, fractionDigits *int, multipleOf float64, d Distributor) float64 {
	if max < min {
		throwf("Max %s should be greater than min %s.", jsNumber(max), jsNumber(min))
	}
	if fractionDigits != nil {
		if multipleOf != 0 {
			throwf("multipleOf and fractionDigits cannot be set at the same time.")
		}
		if *fractionDigits < 0 {
			throwf("fractionDigits should be greater than or equal to 0.")
		}
		multipleOf = jsmath.Pow(10, -float64(*fractionDigits))
	}
	if multipleOf != 0 {
		if multipleOf < 0 {
			throwf("multipleOf should be greater than 0.")
		}
		scale := jsmath.Pow(10, math.Max(math.Max(decimalPlaces(min), decimalPlaces(max)), decimalPlaces(multipleOf)))
		scaledStep := jsRound(multipleOf * scale)
		isExact := scaledStep == math.Trunc(scaledStep) && math.Abs(scaledStep) <= MaxSafeInteger
		factor := scale
		if !isExact {
			logPrecision := jsmath.Log10(multipleOf)
			if multipleOf < 1 && logPrecision == math.Trunc(logPrecision) && math.Abs(logPrecision) <= MaxSafeInteger {
				factor = jsmath.Pow(10, -logPrecision)
			} else {
				factor = 1 / multipleOf
			}
		}
		var tempInt float64
		func() {
			defer func() {
				if r := recover(); r != nil {
					if _, ok := r.(*Error); ok {
						throwf("No suitable float value between %s and %s that is a multiple of %s found.",
							jsNumber(min), jsNumber(max), jsNumber(multipleOf))
					}
					panic(r)
				}
			}()
			if isExact {
				tempInt = n.intRaw(jsRound(min*factor), jsRound(max*factor), scaledStep, d)
			} else {
				tempInt = n.intRaw(min*factor, max*factor, 1, d)
			}
		}()
		return tempInt / factor
	}
	real := n.f.distribute(d)
	return float64(real*(max-min)) + min // float64(): no FMA, as in JS
}

// decimalPlaces is the helper of the same name in faker.js number.float.
func decimalPlaces(v float64) float64 {
	for digits := 0; digits <= 15; digits++ {
		scale := jsmath.Pow(10, float64(digits))
		if jsRound(v*scale)/scale == v {
			return float64(digits)
		}
	}
	return math.Inf(1)
}

// MinMax are the options of Number.Binary, Number.Octal, Number.Hex and
// Number.RomanNumeral. A nil field takes the method's default.
type MinMax struct {
	Min *int64
	Max *int64
}

func (o MinMax) bounds(defMin, defMax int64) (float64, float64) {
	min, max := defMin, defMax
	if o.Min != nil {
		min = *o.Min
	}
	if o.Max != nil {
		max = *o.Max
	}
	return float64(min), float64(max)
}

// Binary returns a binary number as a string, by default in [0, 1].
func (n *NumberModule) Binary(opts ...MinMax) string {
	min, max := first(opts).bounds(0, 1)
	return strconv.FormatInt(int64(n.intRaw(min, max, 1, nil)), 2)
}

// Octal returns an octal number as a string, by default in [0, 7].
func (n *NumberModule) Octal(opts ...MinMax) string {
	min, max := first(opts).bounds(0, 7)
	return strconv.FormatInt(int64(n.intRaw(min, max, 1, nil)), 8)
}

// Hex returns a lowercase hexadecimal number as a string, by default in [0, 15].
func (n *NumberModule) Hex(opts ...MinMax) string {
	min, max := first(opts).bounds(0, 15)
	return strconv.FormatInt(int64(n.intRaw(min, max, 1, nil)), 16)
}

// RomanNumeral returns a roman numeral, by default for a value in [1, 3999].
func (n *NumberModule) RomanNumeral(opts ...MinMax) string {
	min, max := first(opts).bounds(1, 3999)
	if min < 1 {
		throwf("Min value %s should be 1 or greater.", jsNumber(min))
	}
	if max > 3999 {
		throwf("Max value %s should be 3999 or less.", jsNumber(max))
	}
	num := int(n.intRaw(min, max, 1, nil))
	lookup := []struct {
		s string
		v int
	}{
		{"M", 1000}, {"CM", 900}, {"D", 500}, {"CD", 400}, {"C", 100}, {"XC", 90},
		{"L", 50}, {"XL", 40}, {"X", 10}, {"IX", 9}, {"V", 5}, {"IV", 4}, {"I", 1},
	}
	var b strings.Builder
	for _, l := range lookup {
		b.WriteString(strings.Repeat(l.s, num/l.v))
		num %= l.v
	}
	return b.String()
}

// BigIntOptions are the options of Number.BigInt. Nil fields take defaults:
// Min 0, Max Min + 999999999999999, MultipleOf 1.
type BigIntOptions struct {
	Min        *big.Int
	Max        *big.Int
	MultipleOf *big.Int
}

// BigInt returns an arbitrary-precision integer in [Min, Max].
func (n *NumberModule) BigInt(opts ...BigIntOptions) *big.Int {
	o := first(opts)
	min := big.NewInt(0)
	if o.Min != nil {
		min = new(big.Int).Set(o.Min)
	}
	max := new(big.Int).Add(min, big.NewInt(999999999999999))
	if o.Max != nil {
		max = new(big.Int).Set(o.Max)
	}
	if max.Cmp(min) < 0 {
		throwf("Max %s should be larger than min %s.", max, min)
	}
	mult := big.NewInt(1)
	if o.MultipleOf != nil {
		mult = new(big.Int).Set(o.MultipleOf)
	}
	if mult.Sign() <= 0 {
		throwf("multipleOf should be greater than 0.")
	}
	// JS BigInt division truncates toward zero, like big.Int.Quo/Rem.
	q, r := new(big.Int).QuoRem(min, mult, new(big.Int))
	effectiveMin := q
	if r.Sign() > 0 {
		effectiveMin = new(big.Int).Add(q, big.NewInt(1))
	}
	q2, r2 := new(big.Int).QuoRem(max, mult, new(big.Int))
	effectiveMax := q2
	if r2.Sign() < 0 {
		effectiveMax = new(big.Int).Sub(q2, big.NewInt(1))
	}
	if effectiveMin.Cmp(effectiveMax) == 0 {
		return effectiveMin.Mul(effectiveMin, mult)
	}
	if effectiveMax.Cmp(effectiveMin) < 0 {
		throwf("No suitable bigint value between %s and %s found.", min, max)
	}
	delta := new(big.Int).Sub(effectiveMax, effectiveMin)
	var offset *big.Int
	if delta.Cmp(big.NewInt(MaxSafeInteger)) < 0 {
		offset = big.NewInt(int64(n.intRaw(0, float64(delta.Int64()), 1, nil)))
	} else {
		digits := n.f.String.Numeric(NumericOptions{Length: Exactly(len(delta.String()))})
		offset, _ = new(big.Int).SetString(digits, 10)
		offset.Rem(offset, new(big.Int).Add(delta, big.NewInt(1)))
	}
	res := new(big.Int).Add(effectiveMin, offset)
	return res.Mul(res, mult)
}

func first[T any](opts []T) T {
	var zero T
	if len(opts) > 0 {
		return opts[0]
	}
	return zero
}

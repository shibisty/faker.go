package faker

import "fmt"

// Error is the error faker reports for invalid arguments or missing locale
// data, the counterpart of FakerError in faker.js.
//
// Generator methods panic with an *Error, the same way faker.js throws:
// invalid options are a programming mistake. Generate, FillStruct and
// FillSlice recover it and return it as an error.
type Error struct {
	Msg string
}

func (e *Error) Error() string { return "faker: " + e.Msg }

func throwf(format string, args ...any) {
	panic(&Error{Msg: fmt.Sprintf(format, args...)})
}

// catch converts a panic with *Error into err. Other panics propagate.
func catch(err *error) {
	if r := recover(); r != nil {
		if fe, ok := r.(*Error); ok {
			*err = fe
			return
		}
		panic(r)
	}
}

// Ptr returns a pointer to v. Option fields whose zero value is meaningful
// (for example Max in IntOptions) are pointers:
//
//	f.Number.Int(faker.IntOptions{Max: faker.Ptr[int64](10)})
func Ptr[T any](v T) *T { return &v }

// Length is a fixed length or a random length in an inclusive range, the
// counterpart of faker.js' `number | { min, max }` (NumberOrRange). The zero
// value means "use the default".
type Length struct {
	min, max int
	set      bool
}

// Exactly returns a fixed Length.
func Exactly(n int) Length { return Length{min: n, max: n, set: true} }

// Between returns a Length chosen uniformly in [min, max].
func Between(min, max int) Length { return Length{min: min, max: max, set: true} }

// IsSet reports whether the length was set (the zero value is not).
func (l Length) IsSet() bool { return l.set }

func (l Length) or(def Length) Length {
	if l.set {
		return l
	}
	return def
}

// resolve returns the number of items: fixed lengths consume no randomness,
// ranges call Number.Int (faker.js helpers.rangeToNumber).
func (l Length) resolve(f *Faker) int {
	if l.min == l.max {
		return l.min
	}
	return int(f.Number.intRaw(float64(l.min), float64(l.max), 1, nil))
}

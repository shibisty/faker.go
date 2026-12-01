package faker

import (
	"faker/internal/jsmath"

	"faker/internal/mersenne"
)

// Randomizer is the source of randomness of a Faker, the counterpart of the
// Randomizer interface in faker.js. Next returns a float in [0, 1).
//
// Implementations do not have to be safe for concurrent use: Faker
// serializes calls to Next and Seed.
type Randomizer interface {
	Next() float64
	Seed(seed int64)
}

// mersenne53 is the default randomizer, identical to faker.js'
// generateMersenne53Randomizer.
type mersenne53 struct{ t *mersenne.Twister }

// NewMersenne53Randomizer returns the default randomizer: MT19937 producing
// 53-bit floats, the same sequence faker.js produces for the same seed.
func NewMersenne53Randomizer(seed int64) Randomizer {
	return &mersenne53{t: mersenne.New(uint32(seed))}
}

func (r *mersenne53) Next() float64   { return r.t.NextF53() }
func (r *mersenne53) Seed(seed int64) { r.t.Seed(uint32(seed)) }

// mersenne32 matches faker.js' generateMersenne32Randomizer.
type mersenne32 struct{ t *mersenne.Twister }

// NewMersenne32Randomizer returns an MT19937 randomizer producing 32-bit
// floats (faster, less precise), as faker.js' generateMersenne32Randomizer.
func NewMersenne32Randomizer(seed int64) Randomizer {
	return &mersenne32{t: mersenne.New(uint32(seed))}
}

func (r *mersenne32) Next() float64   { return r.t.NextF32() }
func (r *mersenne32) Seed(seed int64) { r.t.Seed(uint32(seed)) }

// Distributor maps the randomizer output to a float in [0, 1) with some
// distribution. Used by Number.Int and Number.Float.
type Distributor func(next func() float64) float64

// UniformDistributor returns every value with the same probability (the default).
func UniformDistributor() Distributor { return nil }

// ExponentialDistributor favors small values. Base must be greater than 0;
// a base of 1 is uniform. Bias is an alternative way to set the base:
// bias <= 0 means base = 1 - bias, bias > 0 means base = 1 / (bias + 1).
// With both zero the default bias -1 (base 2) is used.
type ExponentialOptions struct {
	Base float64
	Bias float64
}

// ExponentialDistributor returns a distributor that favors lower values,
// as faker.js' exponentialDistributor.
func ExponentialDistributor(opts ...ExponentialOptions) Distributor {
	var o ExponentialOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	base := o.Base
	if base == 0 {
		bias := o.Bias
		if bias == 0 {
			bias = -1
		}
		if bias <= 0 {
			base = -bias + 1
		} else {
			base = 1 / (bias + 1)
		}
	}
	if base == 1 {
		return nil
	}
	if base <= 0 {
		throwf("Base should be greater than 0.")
	}
	return func(next func() float64) float64 {
		return (jsmath.Pow(base, next()) - 1) / (base - 1)
	}
}

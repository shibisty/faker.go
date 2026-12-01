// Package mersenne is a port of the MT19937 Mersenne Twister used by faker.js
// (src/internal/mersenne.ts). It produces bit-identical sequences to the
// JavaScript implementation, so a seeded Go faker matches a seeded faker.js.
package mersenne

const (
	n         = 624
	m         = 397
	matrixA   = 0x9908b0df
	maskUpper = 0x80000000
	maskLower = 0x7fffffff

	highMultiplier53 = 67108864.0
	floatify32       = 1.0 / 4294967296.0
	floatify53       = 1.0 / 9007199254740992.0
)

// Twister is an MT19937 generator. It is not safe for concurrent use.
type Twister struct {
	states [n]uint32
	index  int
}

// New returns a Twister seeded with seed.
func New(seed uint32) *Twister {
	t := &Twister{}
	t.Seed(seed)
	return t
}

// Seed resets the state from a 32-bit seed. faker.js converts larger numbers
// with ToInt32 semantics, which equals truncation to the low 32 bits.
func (t *Twister) Seed(seed uint32) {
	numberSeeded(&t.states, seed)
	twist(&t.states)
	t.index = 0
}

// SeedArray resets the state from an array of 32-bit values
// (init_by_array in the reference implementation).
func (t *Twister) SeedArray(seed []uint32) {
	if len(seed) == 0 {
		t.Seed(0)
		return
	}
	s := &t.states
	numberSeeded(s, 19650218)

	idxOut, idxSeed := 1, 0
	iterations := n
	if len(seed) > n {
		iterations = len(seed)
	}
	for ; iterations != 0; iterations-- {
		xored := s[idxOut-1] ^ (s[idxOut-1] >> 30)
		s[idxOut] = (s[idxOut] ^ (xored * 1664525)) + seed[idxSeed] + uint32(idxSeed)
		idxOut++
		idxSeed++
		if idxOut >= n {
			s[0] = s[n-1]
			idxOut = 1
		}
		if idxSeed >= len(seed) {
			idxSeed = 0
		}
	}
	for iterations = n - 1; iterations != 0; iterations-- {
		s[idxOut] = (s[idxOut] ^ ((s[idxOut-1] ^ (s[idxOut-1] >> 30)) * 1566083941)) - uint32(idxOut)
		idxOut++
		if idxOut >= n {
			s[0] = s[n-1]
			idxOut = 1
		}
	}
	s[0] = 0x80000000
	twist(s)
	t.index = 0
}

func numberSeeded(s *[n]uint32, seed uint32) {
	s[0] = seed
	for i := 1; i < n; i++ {
		xored := s[i-1] ^ (s[i-1] >> 30)
		s[i] = 1812433253*xored + uint32(i)
	}
}

func twist(s *[n]uint32) {
	mix := func(y uint32) uint32 {
		v := y >> 1
		if y&1 != 0 {
			v ^= matrixA
		}
		return v
	}
	for i := 0; i < n-m; i++ {
		y := (s[i] & maskUpper) + (s[i+1] & maskLower)
		s[i] = s[i+m] ^ mix(y)
	}
	for i := n - m; i < n-1; i++ {
		y := (s[i] & maskUpper) + (s[i+1] & maskLower)
		s[i] = s[i+m-n] ^ mix(y)
	}
	y := (s[n-1] & maskUpper) + (s[0] & maskLower)
	s[n-1] = s[m-1] ^ mix(y)
}

// NextU32 returns the next 32-bit value.
func (t *Twister) NextU32() uint32 {
	y := t.states[t.index]
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	t.index++
	if t.index >= n {
		twist(&t.states)
		t.index = 0
	}
	return y
}

// NextF32 returns a float in [0, 1) built from one 32-bit value.
func (t *Twister) NextF32() float64 { return float64(t.NextU32()) * floatify32 }

// NextU53 returns a 53-bit value built from two 32-bit values.
func (t *Twister) NextU53() float64 {
	high := t.NextU32() >> 5
	low := t.NextU32() >> 6
	return float64(high)*highMultiplier53 + float64(low)
}

// NextF53 returns a float in [0, 1) with 53 bits of precision.
func (t *Twister) NextF53() float64 { return t.NextU53() * floatify53 }

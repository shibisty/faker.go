package jsmath

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// testdata/v8.json was produced by Node 22 (V8 12.4); each row is
// [x, y, x ** y, a, Math.sin(a), Math.cos(a), l, Math.log10(l)], with NaN
// stored as the string "NaN".
func TestMatchesV8(t *testing.T) {
	b, err := os.ReadFile("testdata/v8.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw [][]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	num := func(v any) float64 {
		if f, ok := v.(float64); ok {
			return f
		}
		return math.NaN()
	}
	same := func(a, b float64) bool {
		return a == b && math.Signbit(a) == math.Signbit(b) || math.IsNaN(a) && math.IsNaN(b)
	}
	for _, row := range raw {
		r := make([]float64, len(row))
		for i, v := range row {
			r[i] = num(v)
		}
		if got := Pow(r[0], r[1]); !same(got, r[2]) {
			t.Errorf("Pow(%v, %v) = %v, want %v", r[0], r[1], got, r[2])
		}
		if got := Sin(r[3]); !same(got, r[4]) {
			t.Errorf("Sin(%v) = %v, want %v", r[3], got, r[4])
		}
		if got := Cos(r[3]); !same(got, r[5]) {
			t.Errorf("Cos(%v) = %v, want %v", r[3], got, r[5])
		}
		if got := Log10(r[6]); !same(got, r[7]) {
			t.Errorf("Log10(%v) = %v, want %v", r[6], got, r[7])
		}
	}
}

func TestPowersOfTen(t *testing.T) {
	// 10 ** -n and 0.1 ** n in Node 22.
	want := map[float64][2]float64{
		4: {0.00009999999999999999, 0.00010000000000000002},
		6: {0.000001, 0.0000010000000000000004},
		8: {1e-8, 1.0000000000000005e-8},
	}
	for n, w := range want {
		if Pow(10, -n) != w[0] || Pow(0.1, n) != w[1] {
			t.Errorf("n=%v: %v %v", n, Pow(10, -n), Pow(0.1, n))
		}
	}
}

func TestSpecialCases(t *testing.T) {
	inf := math.Inf(1)
	nan := math.NaN()
	cases := []struct{ x, y, want float64 }{
		{2, 0, 1}, {nan, 0, 1}, {2, nan, nan}, {1, inf, nan}, {-1, -inf, nan},
		{2, inf, inf}, {0.5, inf, 0}, {2, -inf, 0}, {0.5, -inf, inf},
		{3, 1, 3}, {4, -1, 0.25}, {3, 2, 9}, {4, 0.5, 2},
		{0, -1, inf}, {math.Copysign(0, -1), 3, math.Copysign(0, -1)}, {inf, 2, inf}, {inf, -2, 0},
		{-8, 1.0 / 3, nan}, {-2, 3, -8}, {-2, 4, 16}, {-2, 1e20, inf},
		{1.0000001, 1e10, math.Inf(1)}, {0.999, 1e10, 0}, {2, 1e10, inf}, {2, -1e10, 0},
		{2, 1024, inf}, {2, -1075, 0}, {2, -1074, 5e-324}, {1.0000000001, 3e9, 1.349858841062101},
	}
	for _, c := range cases {
		got := Pow(c.x, c.y)
		if !(got == c.want && math.Signbit(got) == math.Signbit(c.want)) && !(math.IsNaN(got) && math.IsNaN(c.want)) {
			t.Errorf("Pow(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
	if !math.IsNaN(Sin(inf)) || !math.IsNaN(Cos(nan)) || Sin(0) != 0 || Cos(0) != 1 {
		t.Error("sin/cos special cases")
	}
	if Sin(1e10) != math.Sin(1e10) || Cos(1e10) != math.Cos(1e10) {
		t.Error("huge arguments fall back to math")
	}
	if !math.IsInf(Log10(0), -1) || !math.IsNaN(Log10(-1)) || Log10(1000) != 3 || !math.IsInf(Log10(inf), 1) {
		t.Error("log10 special cases")
	}
	if Log10(5e-324) != -323.3062153431158 {
		t.Errorf("log10 subnormal: %v", Log10(5e-324))
	}
}

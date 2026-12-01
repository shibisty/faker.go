package mersenne

import "testing"

// Reference values come from faker.js src/internal/mersenne.ts.
func TestMatchesFakerJS(t *testing.T) {
	cases := []struct {
		seed  int64
		u32   [5]uint32
		after float64 // NextF53 after 1300 more NextU32 calls (crosses a twist)
	}{
		{42, [5]uint32{1608637542, 3421126067, 4083286876, 787846414, 3143890026}, 0.5577422659504374},
		{1337, [5]uint32{1125387415, 2407456957, 681542492, 913057000, 1194544295}, 0.5728401180480797},
		{1211, [5]uint32{3987963694, 1971455295, 3837431513, 3342642318, 968819065}, 0.08865162816064254},
		{0, [5]uint32{2357136044, 2546248239, 3071714933, 3626093760, 2588848963}, 0.09656287855673873},
		{4294967295, [5]uint32{419326371, 479346978, 3918654476, 2416749639, 3388880820}, 0.00361837698776446},
		{123456789012, [5]uint32{842175645, 990583930, 3316051557, 2852070181, 1200200141}, 0.32175808344825996},
	}
	for _, c := range cases {
		tw := New(uint32(c.seed))
		for i, want := range c.u32 {
			if got := tw.NextU32(); got != want {
				t.Fatalf("seed %d value %d: got %d, want %d", c.seed, i, got, want)
			}
		}
		for i := 0; i < 1300; i++ {
			tw.NextU32()
		}
		if got := tw.NextF53(); got != c.after {
			t.Fatalf("seed %d NextF53: got %v, want %v", c.seed, got, c.after)
		}
	}

	neg := int64(-5)
	if got := New(uint32(neg)).NextU32(); got != 1844333030 {
		t.Fatalf("negative seed: got %d", got)
	}

	arr := &Twister{}
	arr.SeedArray([]uint32{1, 2, 3})
	if a, b := arr.NextU32(), arr.NextU32(); a != 2619334238 || b != 1552691353 {
		t.Fatalf("array seed: got %d %d", a, b)
	}
}

func TestNextF32Range(t *testing.T) {
	tw := New(7)
	for i := 0; i < 1000; i++ {
		if v := tw.NextF32(); v < 0 || v >= 1 {
			t.Fatalf("NextF32 out of range: %v", v)
		}
	}
}

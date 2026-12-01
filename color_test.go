package faker

import (
	"fmt"
	"testing"
)

// Expected values: faker.js 10.6 with seed 42 and the same options.
func TestColorFormatsMatchFakerJS(t *testing.T) {
	cases := []struct {
		name string
		fn   func(f *Faker) string
		want string
	}{
		{"rgb css", func(f *Faker) string { return f.Color.RGB(RGBOptions{Format: "css"}) }, "rgb(95, 243, 187)"},
		{"rgb css alpha", func(f *Faker) string { return f.Color.RGB(RGBOptions{Format: "css", IncludeAlpha: true}) }, "rgba(95, 243, 187, 0.6)"},
		{"rgb binary", func(f *Faker) string { return f.Color.RGB(RGBOptions{Format: "binary"}) }, "01011111 11110011 10111011"},
		{"rgb binary alpha", func(f *Faker) string { return f.Color.RGB(RGBOptions{Format: "binary", IncludeAlpha: true}) },
			"01011111 11110011 10111011 00111111000110011001100110011010"},
		{"rgb decimal", func(f *Faker) string { return fmt.Sprint(f.Color.RGBValues(true)) }, "[95 243 187 0.6]"},
		{"rgb hex upper", func(f *Faker) string {
			return f.Color.RGB(RGBOptions{Casing: CasingUpper, Prefix: Ptr("0x"), IncludeAlpha: true})
		}, "0x8EAD331D"},
		{"cmyk css", func(f *Faker) string { return ColorCSS(f.Color.CMYK(), "cmyk") }, "cmyk(37%, 96%, 73%, 60%)"},
		{"cmyk binary", func(f *Faker) string { return ColorBinary(f.Color.CMYK()) },
			"00111110101111010111000010100100 00111111011101011100001010001111 00111111001110101110000101001000 00111111000110011001100110011010"},
		{"hsl css", func(f *Faker) string { return ColorCSS(f.Color.HSL(), "hsl") }, "hsl(135deg 96% 73%)"},
		{"hsla css", func(f *Faker) string { return ColorCSS(f.Color.HSL(true), "hsla") }, "hsl(135deg 96% 73% / 0.6)"},
		{"hwb css", func(f *Faker) string { return ColorCSS(f.Color.HWB(), "hwb") }, "hwb(135 96% 73%)"},
		{"lab css", func(f *Faker) string { return ColorCSS(f.Color.LAB(), "lab") }, "lab(37% 90.1429 46.3988)"},
		{"lch css", func(f *Faker) string { return ColorCSS(f.Color.LCH(), "lch") }, "lch(37% 218.7 263.5)"},
		{"space css", func(f *Faker) string { return ColorCSS(f.Color.ColorByCSSColorSpace(), "color", "display-p3") },
			"color(display-p3 0.3745 0.9508 0.732)"},
		{"lab binary", func(f *Faker) string { return ColorBinary(f.Color.LAB()) },
			"00111110101111111100001110110101 01000010101101000100100100101010 01000010001110011001100001011111"},
	}
	for _, c := range cases {
		if got := c.fn(New(42)); got != c.want {
			t.Errorf("%s = %q, want %q", c.name, got, c.want)
		}
	}
	if got := ColorCSS([]float64{1, 2, 3}, "rgb"); got != "rgb(1, 2, 3)" {
		t.Errorf("ColorCSS rgb %q", got)
	}
	if got := ColorCSS([]float64{0.5}, "color"); got != "color(sRGB 0.5 undefined undefined)" {
		t.Errorf("ColorCSS with missing values %q", got)
	}
	if got := ColorCSS([]float64{}, "cmyk"); got != "cmyk(NaN%, NaN%, NaN%, NaN%)" {
		t.Errorf("ColorCSS cmyk without values %q", got)
	}
	expectPanic(t, "unknown format", func() { New(1).Color.RGB(RGBOptions{Format: "nope"}) })
	if got := New(42).Color.RGB(RGBOptions{Casing: CasingMixed}); len(got) != 7 {
		t.Errorf("mixed hex %q", got)
	}
}

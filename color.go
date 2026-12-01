package faker

import (
	"math"
	"strconv"
	"strings"
)

// ColorModule is faker.color: color names, color spaces and color values in
// RGB, HSL, HWB, CMYK, LAB, LCH and CSS color spaces.
//
// faker.js returns either numbers or a string depending on a format option;
// here the methods return the numbers ([]float64) and ColorCSS / ColorBinary
// format them, which consumes no randomness.
type ColorModule struct{ f *Faker }

// Human returns a color name such as "red".
func (c *ColorModule) Human() string { return c.f.pickDef("color", "human") }

// Space returns a color space name such as "sRGB".
func (c *ColorModule) Space() string { return c.f.pickDef("color", "space") }

// CSS color functions and spaces.
var (
	CSSFunctions = []string{"rgb", "rgba", "hsl", "hsla", "hwb", "cmyk", "lab", "lch", "color"}
	CSSSpaces    = []string{"sRGB", "display-p3", "rec2020", "a98-rgb", "prophoto-rgb"}
)

// CSSSupportedFunction returns a CSS color function such as "hsla".
func (c *ColorModule) CSSSupportedFunction() string { return ArrayElement(c.f, CSSFunctions) }

// CSSSupportedSpace returns a CSS color space such as "display-p3".
func (c *ColorModule) CSSSupportedSpace() string { return ArrayElement(c.f, CSSSpaces) }

func (c *ColorModule) unit(multipleOf float64) float64 {
	return c.f.Number.floatRaw(0, 1, nil, multipleOf, nil)
}

// RGBOptions are the options of Color.RGB.
type RGBOptions struct {
	// Format is "hex" (default), "css" or "binary".
	Format string
	// Prefix of hex colors; nil means "#".
	Prefix *string
	// Casing of hex colors; CasingLower by default.
	Casing       Casing
	IncludeAlpha bool
}

// RGB returns an RGB color, by default as "#ffa500".
func (c *ColorModule) RGB(opts ...RGBOptions) string {
	o := first(opts)
	switch o.Format {
	case "", "hex":
		n := 6
		if o.IncludeAlpha {
			n = 8
		}
		empty := ""
		hex := c.f.String.Hexadecimal(PrefixedOptions{Length: Exactly(n), Prefix: &empty})
		switch o.Casing {
		case CasingUpper:
			hex = strings.ToUpper(hex)
		case CasingMixed:
		default:
			hex = strings.ToLower(hex)
		}
		prefix := "#"
		if o.Prefix != nil {
			prefix = *o.Prefix
		}
		return prefix + hex
	case "css", "binary":
		values := c.RGBValues(o.IncludeAlpha)
		if o.Format == "binary" {
			return ColorBinary(values)
		}
		fn := "rgb"
		if o.IncludeAlpha {
			fn = "rgba"
		}
		return ColorCSS(values, fn)
	}
	throwf("Unknown color format %q.", o.Format)
	return ""
}

// RGBValues returns red, green, blue (0-255) and, with includeAlpha, alpha (0-1).
func (c *ColorModule) RGBValues(includeAlpha ...bool) []float64 {
	v := make([]float64, 0, 4)
	for i := 0; i < 3; i++ {
		v = append(v, c.f.Number.intRaw(0, 255, 1, nil))
	}
	if first(includeAlpha) {
		v = append(v, c.unit(0.01))
	}
	return v
}

// CMYK returns cyan, magenta, yellow and key in [0, 1].
func (c *ColorModule) CMYK() []float64 {
	return []float64{c.unit(0.01), c.unit(0.01), c.unit(0.01), c.unit(0.01)}
}

// HSL returns hue (0-360), saturation and lightness (0-1) and, with
// includeAlpha, alpha.
func (c *ColorModule) HSL(includeAlpha ...bool) []float64 {
	v := []float64{c.f.Number.intRaw(0, 360, 1, nil)}
	n := 2
	if first(includeAlpha) {
		n = 3
	}
	for i := 0; i < n; i++ {
		v = append(v, c.unit(0.01))
	}
	return v
}

// HWB returns hue (0-360), whiteness and blackness (0-1).
func (c *ColorModule) HWB() []float64 {
	return []float64{c.f.Number.intRaw(0, 360, 1, nil), c.unit(0.01), c.unit(0.01)}
}

// LAB returns lightness (0-1) and the a and b axes (-100 to 100).
func (c *ColorModule) LAB() []float64 {
	l := c.unit(0.000001)
	a := c.f.Number.floatRaw(-100, 100, nil, 0.0001, nil)
	b := c.f.Number.floatRaw(-100, 100, nil, 0.0001, nil)
	return []float64{l, a, b}
}

// LCH returns lightness (0-1), chroma (0-230) and hue (0-360).
func (c *ColorModule) LCH() []float64 {
	l := c.unit(0.000001)
	ch := c.f.Number.floatRaw(0, 230, nil, 0.1, nil)
	h := c.f.Number.floatRaw(0, 360, nil, 0.1, nil)
	return []float64{l, ch, h}
}

// ColorByCSSColorSpace returns three channels in [0, 1] for a CSS color()
// function; format them with ColorCSS(values, "color", space).
func (c *ColorModule) ColorByCSSColorSpace() []float64 {
	return []float64{c.unit(0.0001), c.unit(0.0001), c.unit(0.0001)}
}

func pct(v float64) string { return jsNumber(jsRound(v * 100)) }

// ColorCSS formats color values as a CSS function: cssFunction is one of
// CSSFunctions; space (for "color") is one of CSSSpaces, "sRGB" by default.
func ColorCSS(values []float64, cssFunction string, space ...string) string {
	v := func(i int) string {
		if i < len(values) {
			return jsNumber(values[i])
		}
		return "undefined"
	}
	p := func(i int) string {
		if i < len(values) {
			return pct(values[i])
		}
		return "NaN"
	}
	switch cssFunction {
	case "rgba":
		return "rgba(" + v(0) + ", " + v(1) + ", " + v(2) + ", " + v(3) + ")"
	case "color":
		sp := "sRGB"
		if len(space) > 0 && space[0] != "" {
			sp = space[0]
		}
		return "color(" + sp + " " + v(0) + " " + v(1) + " " + v(2) + ")"
	case "cmyk":
		return "cmyk(" + p(0) + "%, " + p(1) + "%, " + p(2) + "%, " + p(3) + "%)"
	case "hsl":
		return "hsl(" + v(0) + "deg " + p(1) + "% " + p(2) + "%)"
	case "hsla":
		return "hsl(" + v(0) + "deg " + p(1) + "% " + p(2) + "% / " + v(3) + ")"
	case "hwb":
		return "hwb(" + v(0) + " " + p(1) + "% " + p(2) + "%)"
	case "lab":
		return "lab(" + p(0) + "% " + v(1) + " " + v(2) + ")"
	case "lch":
		return "lch(" + p(0) + "% " + v(1) + " " + v(2) + ")"
	default:
		return "rgb(" + v(0) + ", " + v(1) + ", " + v(2) + ")"
	}
}

// ColorBinary formats color values as binary: integers as 8 bits, other
// values as the 32 bits of a big-endian float32.
func ColorBinary(values []float64) string {
	parts := make([]string, len(values))
	for i, v := range values {
		if math.Mod(v, 1) != 0 {
			bits := math.Float32bits(float32(v))
			var b strings.Builder
			for shift := 24; shift >= 0; shift -= 8 {
				b.WriteString(leftPad(strconv.FormatUint(uint64(bits>>uint(shift)&0xff), 2), 8))
			}
			parts[i] = b.String()
			continue
		}
		parts[i] = leftPad(strconv.FormatUint(uint64(uint32(int64(v))), 2), 8)
	}
	return strings.Join(parts, " ")
}

func init() {
	cm := func(f *Faker) *ColorModule { return f.Color }
	format := func(values []float64, m map[string]any, fn, space string) any {
		switch optStr(m, "format", "decimal") {
		case "css":
			return ColorCSS(values, fn, space)
		case "binary":
			return ColorBinary(values)
		}
		out := make([]any, len(values))
		for i, v := range values {
			out[i] = v
		}
		return out
	}
	registerMethod("color.human", func(f *Faker, p []any) any { return cm(f).Human() })
	registerMethod("color.space", func(f *Faker, p []any) any { return cm(f).Space() })
	registerMethod("color.cssSupportedFunction", func(f *Faker, p []any) any { return cm(f).CSSSupportedFunction() })
	registerMethod("color.cssSupportedSpace", func(f *Faker, p []any) any { return cm(f).CSSSupportedSpace() })
	registerMethod("color.rgb", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		alpha := optBool(m, "includeAlpha", false)
		if optStr(m, "format", "hex") == "decimal" {
			return format(cm(f).RGBValues(alpha), m, "", "")
		}
		o := RGBOptions{Format: optStr(m, "format", "hex"), Casing: Casing(optStr(m, "casing", "lower")), IncludeAlpha: alpha}
		if s, ok := m["prefix"].(string); ok {
			o.Prefix = &s
		}
		return cm(f).RGB(o)
	})
	registerMethod("color.cmyk", func(f *Faker, p []any) any {
		return format(cm(f).CMYK(), objParam(param(p, 0)), "cmyk", "")
	})
	registerMethod("color.hsl", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		alpha := optBool(m, "includeAlpha", false)
		fn := "hsl"
		if alpha {
			fn = "hsla"
		}
		return format(cm(f).HSL(alpha), m, fn, "")
	})
	registerMethod("color.hwb", func(f *Faker, p []any) any { return format(cm(f).HWB(), objParam(param(p, 0)), "hwb", "") })
	registerMethod("color.lab", func(f *Faker, p []any) any { return format(cm(f).LAB(), objParam(param(p, 0)), "lab", "") })
	registerMethod("color.lch", func(f *Faker, p []any) any { return format(cm(f).LCH(), objParam(param(p, 0)), "lch", "") })
	registerMethod("color.colorByCSSColorSpace", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return format(cm(f).ColorByCSSColorSpace(), m, "color", optStr(m, "space", "sRGB"))
	})
}

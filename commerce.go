package faker

import (
	"faker/internal/jsmath"
	"math"
	"strconv"
	"strings"
)

// CommerceModule is faker.commerce: products, departments, prices and codes.
type CommerceModule struct{ f *Faker }

func (c *CommerceModule) productName() map[string]any { return c.f.defMap("commerce", "product_name") }

// Department returns a store department such as "Garden".
func (c *CommerceModule) Department() string { return c.f.pickDef("commerce", "department") }

// Product returns a product such as "Chair".
func (c *CommerceModule) Product() string {
	return ArrayElement(c.f, mapStrings(c.productName(), "product"))
}

// ProductAdjective returns an adjective such as "Ergonomic".
func (c *CommerceModule) ProductAdjective() string {
	return ArrayElement(c.f, mapStrings(c.productName(), "adjective"))
}

// ProductMaterial returns a material such as "Wooden".
func (c *CommerceModule) ProductMaterial() string {
	return ArrayElement(c.f, mapStrings(c.productName(), "material"))
}

// ProductName returns a product name such as "Ergonomic Wooden Chair".
func (c *CommerceModule) ProductName() string { return c.f.fakeAny(c.productName()["pattern"]) }

// ProductDescription returns a product description.
func (c *CommerceModule) ProductDescription() string {
	return c.f.fakeAny(c.f.def("commerce", "product_description"))
}

// PriceOptions are the options of Commerce.Price. Nil fields take the
// defaults: Min 1, Max 1000, Dec 2.
type PriceOptions struct {
	Min, Max *float64
	Dec      *int
	Symbol   string
}

// Price returns a price as a string, such as "828.99". Like faker.js, the
// last digit tends to be 9, 5 or 0.
func (c *CommerceModule) Price(opts ...PriceOptions) string {
	o := first(opts)
	min, max, dec := 1.0, 1000.0, 2
	if o.Min != nil {
		min = *o.Min
	}
	if o.Max != nil {
		max = *o.Max
	}
	if o.Dec != nil {
		dec = *o.Dec
	}
	if min < 0 || max < 0 {
		return o.Symbol + "0"
	}
	if min == max {
		return o.Symbol + jsToFixed(min, dec)
	}
	generated := c.f.Number.floatRaw(min, max, &dec, 0, nil)
	if dec == 0 {
		return o.Symbol + jsToFixed(generated, dec)
	}
	oldLastDigit := math.Mod(generated*jsmath.Pow(10, float64(dec)), 10)
	random := float64(c.f.Number.intRaw(0, 9, 1, nil))
	newLastDigit := WeightedArrayElement(c.f, []Weighted[float64]{
		{Weight: 5, Value: 9}, {Weight: 3, Value: 5}, {Weight: 1, Value: 0}, {Weight: 1, Value: random},
	})
	fraction := jsmath.Pow(0.1, float64(dec))
	combined := generated - float64(oldLastDigit*fraction) + float64(newLastDigit*fraction)
	if min <= combined && combined <= max {
		return o.Symbol + jsToFixed(combined, dec)
	}
	return o.Symbol + jsToFixed(generated, dec)
}

// isbnRules are faker.js' ISBN_LENGTH_RULES: per group, the registrant
// length for an element value up to rangeMaximum.
var isbnRules = []struct {
	group string
	rules [][2]int
}{
	{"0", [][2]int{
		{1999999, 2}, {2279999, 3}, {2289999, 4}, {3689999, 3}, {3699999, 4}, {6389999, 3}, {6397999, 4},
		{6399999, 7}, {6449999, 3}, {6459999, 7}, {6479999, 3}, {6489999, 7}, {6549999, 3}, {6559999, 4},
		{6999999, 3}, {8499999, 4}, {8999999, 5}, {9499999, 6}, {9999999, 7},
	}},
	{"1", [][2]int{
		{99999, 3}, {299999, 2}, {349999, 3}, {399999, 4}, {499999, 3}, {699999, 2}, {999999, 4},
		{3979999, 3}, {5499999, 4}, {6499999, 5}, {6799999, 4}, {6859999, 5}, {7139999, 4}, {7169999, 3},
		{7319999, 4}, {7399999, 7}, {7749999, 5}, {7753999, 7}, {7763999, 5}, {7764999, 7}, {7769999, 5},
		{7782999, 7}, {7899999, 5}, {7999999, 4}, {8004999, 5}, {8049999, 5}, {8379999, 5}, {8384999, 7},
		{8671999, 5}, {8675999, 4}, {8697999, 5}, {9159999, 6}, {9165059, 7}, {9168699, 6}, {9169079, 7},
		{9195999, 6}, {9196549, 7}, {9729999, 6}, {9877999, 4}, {9911499, 6}, {9911999, 7}, {9989899, 6},
		{9999999, 7},
	}},
}

// ISBNOptions are the options of Commerce.ISBN.
type ISBNOptions struct {
	// Variant is 10 or 13 (default).
	Variant int
	// Separator between the parts; nil means "-".
	Separator *string
}

// ISBN returns an ISBN-13 (or ISBN-10) with a valid check digit.
func (c *CommerceModule) ISBN(opts ...ISBNOptions) string {
	o := first(opts)
	variant := o.Variant
	if variant == 0 {
		variant = 13
	}
	sep := "-"
	if o.Separator != nil {
		sep = *o.Separator
	}
	entry := isbnRules[c.f.intn(len(isbnRules))]
	element := c.f.String.NumericN(8)
	value, _ := strconv.Atoi(element[:len(element)-1])
	length := 0
	for _, r := range entry.rules {
		if value <= r[0] {
			length = r[1]
			break
		}
	}
	if length == 0 {
		throwf("Unable to find a registrant length for the group %s", entry.group)
	}
	data := []string{"978", entry.group, element[:length], element[length:]}
	if variant == 10 {
		data = data[1:]
	}
	isbn := strings.Join(data, "")
	checksum := 0
	for i := 0; i < variant-1; i++ {
		weight := 1
		if variant == 10 {
			weight = i + 1
		} else if i%2 == 1 {
			weight = 3
		}
		checksum += weight * int(isbn[i]-'0')
	}
	if variant == 10 {
		checksum %= 11
	} else {
		checksum = (10 - checksum%10) % 10
	}
	if checksum == 10 {
		data = append(data, "X")
	} else {
		data = append(data, strconv.Itoa(checksum))
	}
	return strings.Join(data, sep)
}

// UPC returns a 12-digit UPC-A code starting with prefix (up to 11 digits).
func (c *CommerceModule) UPC(prefix ...string) string {
	p := first(prefix)
	for _, r := range p {
		if r < '0' || r > '9' {
			throwf("Prefix must contain only numeric digits")
		}
	}
	if len(p) > 11 {
		throwf("Prefix must be at most 11 numeric digits")
	}
	body := p + c.f.String.NumericN(11-len(p))
	sum := 0
	for i := 0; i < 11; i++ {
		n := int(body[i] - '0')
		if i%2 == 0 {
			n *= 3
		}
		sum += n
	}
	return body + strconv.Itoa((10-sum%10)%10)
}

func init() {
	com := func(f *Faker) *CommerceModule { return f.Commerce }
	registerMethod("commerce.department", func(f *Faker, p []any) any { return com(f).Department() })
	registerMethod("commerce.product", func(f *Faker, p []any) any { return com(f).Product() })
	registerMethod("commerce.productAdjective", func(f *Faker, p []any) any { return com(f).ProductAdjective() })
	registerMethod("commerce.productMaterial", func(f *Faker, p []any) any { return com(f).ProductMaterial() })
	registerMethod("commerce.productName", func(f *Faker, p []any) any { return com(f).ProductName() })
	registerMethod("commerce.productDescription", func(f *Faker, p []any) any { return com(f).ProductDescription() })
	registerMethod("commerce.price", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := PriceOptions{Symbol: optStr(m, "symbol", "")}
		if v, ok := m["min"].(float64); ok {
			o.Min = &v
		}
		if v, ok := m["max"].(float64); ok {
			o.Max = &v
		}
		if v, ok := m["dec"].(float64); ok {
			o.Dec = Ptr(int(v))
		}
		return com(f).Price(o)
	})
	registerMethod("commerce.isbn", func(f *Faker, p []any) any {
		var o ISBNOptions
		switch v := param(p, 0).(type) {
		case float64:
			o.Variant = int(v)
		case map[string]any:
			o.Variant = int(optNum(v, "variant", 13))
			if s, ok := v["separator"].(string); ok {
				o.Separator = &s
			}
		}
		return com(f).ISBN(o)
	})
	registerMethod("commerce.upc", func(f *Faker, p []any) any {
		return com(f).UPC(optStr(objParam(param(p, 0)), "prefix", ""))
	})
}

package faker

import (
	"faker/internal/jsmath"
	"math"
	"regexp"
)

// LocationModule is faker.location: addresses, places and coordinates.
type LocationModule struct{ f *Faker }

// fakeAny evaluates a locale pattern that is a string or a list of strings
// (helpers.fake accepts both).
func (f *Faker) fakeAny(v any) string {
	if s, ok := v.(string); ok {
		return f.Helpers.Fake(s)
	}
	return f.Helpers.FakeOneOf(toStrings(v))
}

var hashRun = regexp.MustCompile(`#+`)

// replaceHashRuns replaces every run of # with digits without a leading zero
// (`.replaceAll(/#+/g, m => string.numeric({length, allowLeadingZeros: false}))`).
func (f *Faker) replaceHashRuns(s string) string {
	return hashRun.ReplaceAllStringFunc(s, func(m string) string {
		return f.String.Numeric(NumericOptions{Length: Exactly(len(m)), NoLeadingZeros: true})
	})
}

func (f *Faker) defMap(category, entry string) map[string]any {
	m, ok := f.def(category, entry).(map[string]any)
	if !ok {
		throwf("expected an object in the locale data for '%s.%s'", category, entry)
	}
	return m
}

func mapStrings(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok || v == nil {
		throwf("The locale data for '%s' are missing in this locale.", key)
	}
	return toStrings(v)
}

// BuildingNumber returns a building number such as "1234".
func (l *LocationModule) BuildingNumber() string {
	return l.f.replaceHashRuns(l.f.pickDef("location", "building_number"))
}

// Direction options: Abbreviated returns "N" instead of "North".
type DirectionOptions struct{ Abbreviated bool }

// CardinalDirection returns "North", "East", "South" or "West".
func (l *LocationModule) CardinalDirection(opts ...DirectionOptions) string {
	d := l.f.defMap("location", "direction")
	key := "cardinal"
	if first(opts).Abbreviated {
		key = "cardinal_abbr"
	}
	return ArrayElement(l.f, mapStrings(d, key))
}

// OrdinalDirection returns "Northeast", "Southwest", ...
func (l *LocationModule) OrdinalDirection(opts ...DirectionOptions) string {
	d := l.f.defMap("location", "direction")
	key := "ordinal"
	if first(opts).Abbreviated {
		key = "ordinal_abbr"
	}
	return ArrayElement(l.f, mapStrings(d, key))
}

// Direction returns a cardinal or ordinal direction.
func (l *LocationModule) Direction(opts ...DirectionOptions) string {
	d := l.f.defMap("location", "direction")
	var data []string
	if first(opts).Abbreviated {
		data = append(append(data, mapStrings(d, "cardinal_abbr")...), mapStrings(d, "ordinal_abbr")...)
	} else {
		data = append(append(data, mapStrings(d, "cardinal")...), mapStrings(d, "ordinal")...)
	}
	return ArrayElement(l.f, data)
}

// City returns a city name for the locale.
func (l *LocationModule) City() string { return l.f.fakeAny(l.f.def("location", "city_pattern")) }

// Continent returns a continent name.
func (l *LocationModule) Continent() string { return l.f.pickDef("location", "continent") }

// Country returns a country name for the locale.
func (l *LocationModule) Country() string { return l.f.pickDef("location", "country") }

// CountryCodeVariant selects the format of Location.CountryCode.
type CountryCodeVariant string

// Country code variants. The zero value means Alpha2.
const (
	Alpha2  CountryCodeVariant = "alpha-2"
	Alpha3  CountryCodeVariant = "alpha-3"
	Numeric CountryCodeVariant = "numeric"
)

// CountryCode returns an ISO 3166-1 country code, alpha-2 by default.
func (l *LocationModule) CountryCode(variant ...CountryCodeVariant) string {
	key := "alpha2"
	switch first(variant) {
	case Alpha3:
		key = "alpha3"
	case Numeric:
		key = "numeric"
	}
	codes, _ := l.f.def("location", "country_code").([]any)
	m, _ := ArrayElement(l.f, codes).(map[string]any)
	return jsString(m[key])
}

// County returns a county name (locales that have counties).
func (l *LocationModule) County() string { return l.f.pickDef("location", "county") }

// Language is a language returned by Location.Language.
type Language struct {
	Name   string `json:"name"`
	Alpha2 string `json:"alpha2"`
	Alpha3 string `json:"alpha3"`
}

// Language returns a language with its ISO 639 codes.
func (l *LocationModule) Language() Language {
	list, _ := l.f.def("location", "language").([]any)
	m, _ := ArrayElement(l.f, list).(map[string]any)
	return Language{Name: jsString(m["name"]), Alpha2: jsString(m["alpha2"]), Alpha3: jsString(m["alpha3"])}
}

// CoordinateOptions are the options of Location.Latitude and Location.Longitude.
// Nil fields take the defaults: the full range and 4 fraction digits.
type CoordinateOptions struct {
	Min, Max  *float64
	Precision *int
}

func (o CoordinateOptions) resolve(min, max float64) (float64, float64, int) {
	p := 4
	if o.Min != nil {
		min = *o.Min
	}
	if o.Max != nil {
		max = *o.Max
	}
	if o.Precision != nil {
		p = *o.Precision
	}
	return min, max, p
}

// Latitude returns a latitude in [-90, 90] with 4 fraction digits by default.
func (l *LocationModule) Latitude(opts ...CoordinateOptions) float64 {
	min, max, p := first(opts).resolve(-90, 90)
	return l.f.Number.floatRaw(min, max, &p, 0, nil)
}

// Longitude returns a longitude in [-180, 180] with 4 fraction digits by default.
func (l *LocationModule) Longitude(opts ...CoordinateOptions) float64 {
	min, max, p := first(opts).resolve(-180, 180)
	return l.f.Number.floatRaw(min, max, &p, 0, nil)
}

// NearbyOptions are the options of Location.NearbyGPSCoordinate.
type NearbyOptions struct {
	// Origin is [latitude, longitude]; nil returns a random coordinate.
	Origin *[2]float64
	// Radius is the maximum distance from Origin. Default 10.
	Radius float64
	// IsMetric means Radius is in kilometers instead of miles.
	IsMetric bool
}

// NearbyGPSCoordinate returns a [latitude, longitude] within Radius of Origin.
func (l *LocationModule) NearbyGPSCoordinate(opts ...NearbyOptions) [2]float64 {
	o := first(opts)
	if o.Origin == nil {
		return [2]float64{l.Latitude(), l.Longitude()}
	}
	radius := o.Radius
	if radius == 0 {
		radius = 10
	}
	five, three := 5, 3
	angle := l.f.Number.floatRaw(0, 2*math.Pi, &five, 0, nil)
	radiusMetric := radius
	if !o.IsMetric {
		radiusMetric = radius * 1.60934
	}
	distanceKm := l.f.Number.floatRaw(0, radiusMetric, &three, 0, nil) * 0.995
	kmPerDegree := 40000.0 / 360
	deg := distanceKm / kmPerDegree
	c := [2]float64{o.Origin[0] + float64(jsmath.Sin(angle)*deg), o.Origin[1] + float64(jsmath.Cos(angle)*deg)}
	c[0] = math.Mod(c[0], 180)
	if math.Abs(c[0]) > 90 {
		sign := 1.0
		if c[0] < 0 {
			sign = -1
		}
		c[0] = float64(sign*180) - c[0]
		c[1] += 180
	}
	c[1] = math.Mod(math.Mod(c[1], 360)+540, 360) - 180
	return c
}

// PostalAddress returns a full postal address for the locale.
func (l *LocationModule) PostalAddress() string {
	return l.f.fakeAny(l.f.def("location", "postal_address"))
}

// SecondaryAddress returns an apartment or suite, such as "Apt. 861".
func (l *LocationModule) SecondaryAddress() string {
	return l.f.replaceHashRuns(l.f.fakeAny(l.f.def("location", "secondary_address")))
}

// StateOptions: Abbreviated returns "CA" instead of "California".
type StateOptions struct{ Abbreviated bool }

// State returns a state, province or region for the locale.
func (l *LocationModule) State(opts ...StateOptions) string {
	if first(opts).Abbreviated {
		return l.f.pickDef("location", "state_abbr")
	}
	return l.f.pickDef("location", "state")
}

// Street returns a street name without a house number.
func (l *LocationModule) Street() string { return l.f.fakeAny(l.f.def("location", "street_pattern")) }

// StreetAddress returns a street with a building number; with useFullAddress
// it also includes the secondary address.
func (l *LocationModule) StreetAddress(useFullAddress ...bool) string {
	formats := l.f.defMap("location", "street_address")
	key := "normal"
	if first(useFullAddress) {
		key = "full"
	}
	return l.f.fakeAny(formats[key])
}

// TimeZone returns an IANA time zone name such as "Europe/Kyiv".
func (l *LocationModule) TimeZone() string { return l.f.pickDef("location", "time_zone") }

// ZipCodeOptions are the options of Location.ZipCode.
type ZipCodeOptions struct {
	// State picks the format of a state (locales with postcode_by_state).
	State string
	// Format is a pattern where # becomes a digit and ? a letter.
	Format string
}

// ZipCode returns a postal code in the locale's format.
func (l *LocationModule) ZipCode(opts ...ZipCodeOptions) string {
	o := first(opts)
	if o.State != "" {
		byState := l.f.defMap("location", "postcode_by_state")
		pattern, ok := byState[o.State]
		if !ok || pattern == nil {
			throwf("No zip code definition found for state \"%s\"", o.State)
		}
		return l.f.fakeAny(pattern)
	}
	var formats []string
	if o.Format != "" {
		formats = []string{o.Format}
	} else {
		formats = toStrings(l.f.def("location", "postcode"))
	}
	return l.f.Helpers.ReplaceSymbols(ArrayElement(l.f, formats))
}

func init() {
	loc := func(f *Faker) *LocationModule { return f.Location }
	abbr := func(p []any) bool {
		return optBool(objParam(param(p, 0)), "abbreviated", false)
	}
	registerMethod("location.buildingNumber", func(f *Faker, p []any) any { return loc(f).BuildingNumber() })
	registerMethod("location.cardinalDirection", func(f *Faker, p []any) any {
		return loc(f).CardinalDirection(DirectionOptions{Abbreviated: abbr(p)})
	})
	registerMethod("location.ordinalDirection", func(f *Faker, p []any) any {
		return loc(f).OrdinalDirection(DirectionOptions{Abbreviated: abbr(p)})
	})
	registerMethod("location.direction", func(f *Faker, p []any) any {
		return loc(f).Direction(DirectionOptions{Abbreviated: abbr(p)})
	})
	registerMethod("location.city", func(f *Faker, p []any) any { return loc(f).City() })
	registerMethod("location.continent", func(f *Faker, p []any) any { return loc(f).Continent() })
	registerMethod("location.country", func(f *Faker, p []any) any { return loc(f).Country() })
	registerMethod("location.countryCode", func(f *Faker, p []any) any {
		v := param(p, 0)
		if m := objParam(v); m != nil {
			v = m["variant"]
		}
		s, _ := v.(string)
		return loc(f).CountryCode(CountryCodeVariant(s))
	})
	registerMethod("location.county", func(f *Faker, p []any) any { return loc(f).County() })
	registerMethod("location.language", func(f *Faker, p []any) any { return loc(f).Language() })
	coord := func(p []any) CoordinateOptions {
		m := objParam(param(p, 0))
		var o CoordinateOptions
		if v, ok := m["min"].(float64); ok {
			o.Min = &v
		}
		if v, ok := m["max"].(float64); ok {
			o.Max = &v
		}
		if v, ok := m["precision"].(float64); ok {
			o.Precision = Ptr(int(v))
		}
		return o
	}
	registerMethod("location.latitude", func(f *Faker, p []any) any { return loc(f).Latitude(coord(p)) })
	registerMethod("location.longitude", func(f *Faker, p []any) any { return loc(f).Longitude(coord(p)) })
	registerMethod("location.nearbyGPSCoordinate", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := NearbyOptions{Radius: optNum(m, "radius", 0), IsMetric: optBool(m, "isMetric", false)}
		if origin, ok := m["origin"].([]any); ok && len(origin) == 2 {
			lat, _ := origin[0].(float64)
			lon, _ := origin[1].(float64)
			o.Origin = &[2]float64{lat, lon}
		}
		c := loc(f).NearbyGPSCoordinate(o)
		return []any{c[0], c[1]}
	})
	registerMethod("location.postalAddress", func(f *Faker, p []any) any { return loc(f).PostalAddress() })
	registerMethod("location.secondaryAddress", func(f *Faker, p []any) any { return loc(f).SecondaryAddress() })
	registerMethod("location.state", func(f *Faker, p []any) any { return loc(f).State(StateOptions{Abbreviated: abbr(p)}) })
	registerMethod("location.street", func(f *Faker, p []any) any { return loc(f).Street() })
	registerMethod("location.streetAddress", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case bool:
			return loc(f).StreetAddress(v)
		case map[string]any:
			return loc(f).StreetAddress(optBool(v, "useFullAddress", false))
		}
		return loc(f).StreetAddress()
	})
	registerMethod("location.timeZone", func(f *Faker, p []any) any { return loc(f).TimeZone() })
	registerMethod("location.zipCode", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case string:
			return loc(f).ZipCode(ZipCodeOptions{Format: v})
		case map[string]any:
			return loc(f).ZipCode(ZipCodeOptions{State: optStr(v, "state", ""), Format: optStr(v, "format", "")})
		}
		return loc(f).ZipCode()
	})
}

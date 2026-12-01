package faker

import (
	"strconv"
	"strings"
)

// Airline is an airline returned by Airline.Airline.
type Airline struct {
	Name     string `json:"name"`
	IATACode string `json:"iataCode"`
}

// Airplane is an aircraft model returned by Airline.Airplane.
type Airplane struct {
	Name         string `json:"name"`
	IATATypeCode string `json:"iataTypeCode"`
}

// Airport is an airport returned by Airline.Airport.
type Airport struct {
	Name     string `json:"name"`
	IATACode string `json:"iataCode"`
}

func (f *Faker) pickObject(category, entry string) map[string]any {
	list, _ := f.def(category, entry).([]any)
	m, _ := ArrayElement(f, list).(map[string]any)
	return m
}

// Airline returns an airline with its IATA code.
func (m *AirlineModule) Airline() Airline {
	o := m.f.pickObject("airline", "airline")
	return Airline{Name: jsString(o["name"]), IATACode: jsString(o["iataCode"])}
}

// Airplane returns an aircraft model with its IATA type code.
func (m *AirlineModule) Airplane() Airplane {
	o := m.f.pickObject("airline", "airplane")
	return Airplane{Name: jsString(o["name"]), IATATypeCode: jsString(o["iataTypeCode"])}
}

// Airport returns an airport with its IATA code.
func (m *AirlineModule) Airport() Airport {
	o := m.f.pickObject("airline", "airport")
	return Airport{Name: jsString(o["name"]), IATACode: jsString(o["iataCode"])}
}

// Aircraft types of Airline.Seat.
const (
	AircraftNarrowbody = "narrowbody"
	AircraftRegional   = "regional"
	AircraftWidebody   = "widebody"
)

// AircraftType returns "narrowbody", "regional" or "widebody".
func (m *AirlineModule) AircraftType() string {
	return ArrayElement(m.f, []string{AircraftNarrowbody, AircraftRegional, AircraftWidebody})
}

// FlightNumberOptions are the options of Airline.FlightNumber.
type FlightNumberOptions struct {
	Length          Length // default 1-4 digits
	AddLeadingZeros bool   // pad to 4 digits
}

// FlightNumber returns a flight number such as "2405".
func (m *AirlineModule) FlightNumber(opts ...FlightNumberOptions) string {
	o := first(opts)
	n := m.f.String.Numeric(NumericOptions{Length: o.Length.or(Between(1, 4)), NoLeadingZeros: true})
	if o.AddLeadingZeros {
		n = leftPad(n, 4)
	}
	return n
}

// RecordLocatorOptions are the options of Airline.RecordLocator.
type RecordLocatorOptions struct {
	AllowNumerics                  bool
	AllowVisuallySimilarCharacters bool
}

// RecordLocator returns a 6-character booking reference such as "KIFRWE".
func (m *AirlineModule) RecordLocator(opts ...RecordLocatorOptions) string {
	o := first(opts)
	exclude := ""
	if !o.AllowNumerics {
		exclude += "0123456789"
	}
	if !o.AllowVisuallySimilarCharacters {
		exclude += "0O1IL"
	}
	return m.f.String.Alphanumeric(AlphaOptions{Length: Exactly(6), Casing: CasingUpper, Exclude: exclude})
}

var aircraftSeats = map[string]struct {
	rows  int
	seats []string
}{
	AircraftRegional:   {20, []string{"A", "B", "C", "D"}},
	AircraftNarrowbody: {35, []string{"A", "B", "C", "D", "E", "F"}},
	AircraftWidebody:   {60, []string{"A", "B", "C", "D", "E", "F", "G", "H", "J", "K"}},
}

// Seat returns a seat such as "24D"; aircraftType defaults to narrowbody.
func (m *AirlineModule) Seat(aircraftType ...string) string {
	t := first(aircraftType)
	if t == "" {
		t = AircraftNarrowbody
	}
	cfg, ok := aircraftSeats[t]
	if !ok {
		throwf("Unknown aircraft type %q.", t)
	}
	row := m.f.Number.intRaw(1, float64(cfg.rows), 1, nil)
	return strconv.Itoa(int(row)) + ArrayElement(m.f, cfg.seats)
}

// ChemicalElement is an element returned by Science.ChemicalElement.
type ChemicalElement struct {
	Symbol       string `json:"symbol"`
	Name         string `json:"name"`
	AtomicNumber int    `json:"atomicNumber"`
}

// ChemicalElement returns a chemical element.
func (m *ScienceModule) ChemicalElement() ChemicalElement {
	o := m.f.pickObject("science", "chemical_element")
	n, _ := o["atomicNumber"].(float64)
	return ChemicalElement{Symbol: jsString(o["symbol"]), Name: jsString(o["name"]), AtomicNumber: int(n)}
}

// Unit is a unit returned by Science.Unit.
type Unit struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

// Unit returns an SI unit.
func (m *ScienceModule) Unit() Unit {
	o := m.f.pickObject("science", "unit")
	return Unit{Name: jsString(o["name"]), Symbol: jsString(o["symbol"])}
}

// Description returns a food description.
func (m *FoodModule) Description() string { return m.f.fakeAny(m.f.def("food", "description_pattern")) }

// Dish returns a dish name in title case.
func (m *FoodModule) Dish() string {
	var s string
	if m.f.Datatype.Boolean() {
		s = m.f.fakeAny(m.f.def("food", "dish_pattern"))
	} else {
		s = m.f.pickDef("food", "dish")
	}
	words := strings.Split(s, " ")
	for i, w := range words {
		words[i] = jsUpperFirst(w)
	}
	return strings.Join(words, " ")
}

// Phrase returns a hacker phrase.
func (m *HackerModule) Phrase() string { return m.f.fakeAny(m.f.def("hacker", "phrase")) }

// MongodbObjectID returns a MongoDB ObjectId (24 lowercase hex digits).
func (m *DatabaseModule) MongodbObjectID() string {
	empty := ""
	return m.f.String.Hexadecimal(PrefixedOptions{Length: Exactly(24), Casing: CasingLower, Prefix: &empty})
}

// Color returns a color name, as color.human.
func (m *VehicleModule) Color() string { return m.f.Color.Human() }

// Vehicle returns a manufacturer and model such as "Tesla Model S".
func (m *VehicleModule) Vehicle() string { return m.Manufacturer() + " " + m.Model() }

var (
	vinWeights         = []int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}
	vinTransliteration = map[rune]int{
		'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8, 'J': 1, 'K': 2, 'L': 3, 'M': 4,
		'N': 5, 'P': 7, 'R': 9, 'S': 2, 'T': 3, 'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9,
	}
)

// VIN returns a vehicle identification number with a valid check digit.
func (m *VehicleModule) VIN() string {
	ex := "oiqOIQ"
	vin := m.f.String.Alphanumeric(AlphaOptions{Length: Exactly(10), Casing: CasingUpper, Exclude: ex}) +
		m.f.String.Alpha(AlphaOptions{Length: Exactly(1), Casing: CasingUpper, Exclude: ex}) +
		m.f.String.Alphanumeric(AlphaOptions{Length: Exactly(1), Casing: CasingUpper, Exclude: ex}) +
		m.f.String.NumericN(5)
	sum := 0
	for i, c := range vin {
		v, ok := vinTransliteration[c]
		if !ok {
			v = int(c - '0')
		}
		sum += v * vinWeights[i]
	}
	check := strconv.Itoa(sum % 11)
	if sum%11 == 10 {
		check = "X"
	}
	return vin[:8] + check + vin[9:]
}

// VRM returns a UK vehicle registration mark such as "MF56UPA".
func (m *VehicleModule) VRM() string {
	return m.f.String.Alpha(AlphaOptions{Length: Exactly(2), Casing: CasingUpper}) +
		m.f.String.NumericN(2) +
		m.f.String.Alpha(AlphaOptions{Length: Exactly(3), Casing: CasingUpper})
}

func init() {
	registerMethod("airline.airline", func(f *Faker, p []any) any { return f.Airline.Airline() })
	registerMethod("airline.airplane", func(f *Faker, p []any) any { return f.Airline.Airplane() })
	registerMethod("airline.airport", func(f *Faker, p []any) any { return f.Airline.Airport() })
	registerMethod("airline.aircraftType", func(f *Faker, p []any) any { return f.Airline.AircraftType() })
	registerMethod("airline.flightNumber", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return f.Airline.FlightNumber(FlightNumberOptions{Length: lengthParam(m["length"], Length{}), AddLeadingZeros: optBool(m, "addLeadingZeros", false)})
	})
	registerMethod("airline.recordLocator", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return f.Airline.RecordLocator(RecordLocatorOptions{AllowNumerics: optBool(m, "allowNumerics", false),
			AllowVisuallySimilarCharacters: optBool(m, "allowVisuallySimilarCharacters", false)})
	})
	registerMethod("airline.seat", func(f *Faker, p []any) any {
		return f.Airline.Seat(optStr(objParam(param(p, 0)), "aircraftType", ""))
	})
	registerMethod("science.chemicalElement", func(f *Faker, p []any) any { return f.Science.ChemicalElement() })
	registerMethod("science.unit", func(f *Faker, p []any) any { return f.Science.Unit() })
	registerMethod("food.description", func(f *Faker, p []any) any { return f.Food.Description() })
	registerMethod("food.dish", func(f *Faker, p []any) any { return f.Food.Dish() })
	registerMethod("hacker.phrase", func(f *Faker, p []any) any { return f.Hacker.Phrase() })
	registerMethod("database.mongodbObjectId", func(f *Faker, p []any) any { return f.Database.MongodbObjectID() })
	registerMethod("vehicle.color", func(f *Faker, p []any) any { return f.Vehicle.Color() })
	registerMethod("vehicle.vehicle", func(f *Faker, p []any) any { return f.Vehicle.Vehicle() })
	registerMethod("vehicle.vin", func(f *Faker, p []any) any { return f.Vehicle.VIN() })
	registerMethod("vehicle.vrm", func(f *Faker, p []any) any { return f.Vehicle.VRM() })
}

package faker

import (
	"math/big"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Every faker.js method can be used as a tag; without arguments it returns
// a value or an error (a few need arguments), never a panic.
func TestEveryMethodAsTag(t *testing.T) {
	needArgs := 0
	for _, name := range Methods() {
		v, err := New(1).Generate(name)
		if err != nil {
			needArgs++
			continue
		}
		if v == nil {
			t.Errorf("%s returned nil", name)
		}
	}
	if needArgs > 25 {
		t.Errorf("%d methods fail without arguments", needArgs)
	}
}

func TestMethodTags(t *testing.T) {
	type Record struct {
		Small    int            `fake:"number.int:100"`
		Dice     int8           `fake:"number.int:min=1,max=6"`
		Amount   string         `fake:"finance.amount:min=10,max=99,dec=0"`
		AmountF  float64        `fake:"finance.amount:min=10,max=99"`
		Price    float32        `fake:"commerce.price"`
		IBAN     string         `fake:"finance.iban:countryCode=DE,formatted=true"`
		Code     string         `fake:"string.alpha:length.min=3,length.max=8,casing=upper"`
		Plate    string         `fake:"helpers.fromRegExp:[A-Z]{3}-[0-9]{2,4}"`
		Flag     string         `fake:"internet.emoji:types=[flag]"`
		Name     string         `fake:"{{person.firstName}} {{person.lastName}}"`
		HSL      []float64      `fake:"color.hsl"`
		HSLArr   [3]float64     `fake:"color.hsl"`
		Coord    [2]float64     `fake:"location.nearbyGPSCoordinate"`
		PastISO  string         `fake:"date.past:refDate=\"2024-01-01T00:00:00Z\""`
		Past     time.Time      `fake:"date.past"`
		Dates    []time.Time    `fake:"date.betweens:from=0,to=86400000,count=4"`
		Big      int64          `fake:"number.bigInt:max=1000"`
		BigS     string         `fake:"number.bigInt"`
		BigP     *big.Int       `fake:"number.bigInt"`
		Words    []string       `fake:"word.noun"`
		Nouns    []string       `fake:"word.noun" fakesize:"2"`
		Currency Currency       `fake:"finance.currency"`
		Ptr      *string        `fake:"vehicle.vin"`
		Comma    string         `fake:"helpers.slugify:a\\, b"`
		Count    uint16         `fake:"internet.port"`
		IntStr   string         `fake:"number.int:9"`
		Seats    []string       `fake:"airline.seat:aircraftType=regional" fakesize:"2"`
		Status   map[string]int `fake:"-"`
	}
	ref := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC) // dates must not depend on now
	f := New(7)
	f.RefDate = ref
	var r Record
	if err := f.FillStruct(&r); err != nil {
		t.Fatal(err)
	}
	check := func(name string, ok bool, v any) {
		t.Helper()
		if !ok {
			t.Errorf("%s = %#v", name, v)
		}
	}
	check("Small", r.Small >= 0 && r.Small <= 100, r.Small)
	check("Dice", r.Dice >= 1 && r.Dice <= 6, r.Dice)
	check("Amount", regexp.MustCompile(`^\d\d$`).MatchString(r.Amount), r.Amount)
	check("AmountF", r.AmountF >= 10 && r.AmountF <= 99, r.AmountF)
	check("Price", r.Price >= 1 && r.Price <= 1000, r.Price)
	check("IBAN", strings.HasPrefix(r.IBAN, "DE") && strings.Contains(r.IBAN, " "), r.IBAN)
	check("Code", regexp.MustCompile(`^[A-Z]{3,8}$`).MatchString(r.Code), r.Code)
	check("Plate", regexp.MustCompile(`^[A-Z]{3}-\d{2,4}$`).MatchString(r.Plate), r.Plate)
	check("Flag", r.Flag != "", r.Flag)
	check("Name", strings.Count(r.Name, " ") >= 1 && !strings.Contains(r.Name, "{{"), r.Name)
	check("HSL", len(r.HSL) == 3 && r.HSL[0] <= 360, r.HSL)
	check("HSLArr", r.HSLArr[1] <= 1, r.HSLArr)
	check("Coord", r.Coord[0] >= -90 && r.Coord[0] <= 90, r.Coord)
	check("PastISO", regexp.MustCompile(`^2023-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`).MatchString(r.PastISO), r.PastISO)
	check("Past", !r.Past.IsZero(), r.Past)
	check("Dates", len(r.Dates) == 4 && !r.Dates[3].Before(r.Dates[0]), r.Dates)
	check("Big", r.Big >= 0 && r.Big <= 1000, r.Big)
	check("BigS", regexp.MustCompile(`^\d+$`).MatchString(r.BigS), r.BigS)
	check("BigP", r.BigP != nil && r.BigP.Sign() >= 0, r.BigP)
	check("Words", len(r.Words) == DefaultSliceSize && r.Words[2] != "", r.Words)
	check("Nouns", len(r.Nouns) == 2, r.Nouns)
	check("Currency", r.Currency.Code != "", r.Currency)
	check("Ptr", r.Ptr != nil && len(*r.Ptr) == 17, r.Ptr)
	check("Comma", r.Comma == "a-b", r.Comma)
	check("Count", r.Count >= 1, r.Count)
	check("IntStr", regexp.MustCompile(`^\d$`).MatchString(r.IntStr), r.IntStr)
	check("Seats", len(r.Seats) == 2 && regexp.MustCompile(`^\d+[A-D]$`).MatchString(r.Seats[1]), r.Seats)

	var again Record
	g := New(7)
	g.RefDate = ref
	_ = g.FillStruct(&again)
	if !reflect.DeepEqual(r, again) {
		t.Error("method tags are not deterministic")
	}
}

func TestMethodTagErrors(t *testing.T) {
	f := New(1)
	for tag, want := range map[string]string{
		"nope.method":                      "unknown method",
		"number.int:min=1,5":               "positional argument",
		"number.int:length=1,length.min=2": "both a value and an object",
		"number.int:min=9,max=1":           "Max 1 should be greater than min 9",
		"date.between":                     "Invalid from date",
	} {
		if _, err := f.Generate(tag); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Generate(%q) error = %v, want %q", tag, err, want)
		}
	}
	var dest struct {
		X int `fake:"commerce.productName"`
	}
	if err := f.FillStruct(&dest); err == nil || !strings.Contains(err.Error(), "is not an integer") {
		t.Errorf("text into int: %v", err)
	}
	var tooBig struct {
		X int8 `fake:"number.int:min=1000,max=2000"`
	}
	if err := f.FillStruct(&tooBig); err == nil || !strings.Contains(err.Error(), "overflows") {
		t.Errorf("overflow: %v", err)
	}
	if err := Register("my.gen", func(*Faker, []string) (any, error) { return 1, nil }); err == nil {
		t.Error("Register accepted a dotted name")
	}
	if got := splitTagArgs(`a,"b,c",[d,e],{f,g},(h,i)`); len(got) != 5 {
		t.Errorf("splitTagArgs = %q", got)
	}
	params, err := parseTagArgs(`1,x,types=[a,"b"],deep.k=true`)
	if err != nil || len(params) != 3 || params[0] != 1.0 || params[1] != "x" {
		t.Fatalf("parseTagArgs = %#v, %v", params, err)
	}
	opts := params[2].(map[string]any)
	if !reflect.DeepEqual(opts["types"], []any{"a", "b"}) || opts["deep"].(map[string]any)["k"] != true {
		t.Errorf("options = %#v", opts)
	}
}

func TestArrayElementTag(t *testing.T) {
	var r struct {
		Status string   `fake:"helpers.arrayElement:[active,blocked,deleted]"`
		Roles  []string `fake:"helpers.arrayElements:[admin,editor,viewer],2"`
		Level  int      `fake:"helpers.arrayElement:[1,2,3]"`
	}
	if err := New(3).FillStruct(&r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains("active blocked deleted", r.Status) || len(r.Roles) != 2 || r.Level < 1 || r.Level > 3 {
		t.Errorf("%+v", r)
	}
}

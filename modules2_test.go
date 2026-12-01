package faker_test

import (
	"encoding/base64"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"faker"
)

func vinValid(vin string) bool {
	weights := []int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}
	translit := "0123456789.ABCDEFGH..JKLMN.P.R..STUVWXYZ"
	sum := 0
	for i, c := range vin {
		v := strings.IndexRune(translit, c)
		if c >= 'A' {
			v = map[rune]int{'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8, 'J': 1, 'K': 2, 'L': 3, 'M': 4,
				'N': 5, 'P': 7, 'R': 9, 'S': 2, 'T': 3, 'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9}[c]
		}
		sum += v * weights[i]
	}
	check := "0123456789X"[sum%11]
	return vin[8] == check
}

func TestVehicleAirlineScience(t *testing.T) {
	f := faker.New(3)
	for i := 0; i < 200; i++ {
		vin := f.Vehicle.VIN()
		if len(vin) != 17 || strings.ContainsAny(vin, "IOQ") || !vinValid(vin) {
			t.Fatalf("VIN %q", vin)
		}
		if seat := f.Airline.Seat(faker.AircraftWidebody); !regexp.MustCompile(`^([1-9]|[1-5]\d|60)[A-HJK]$`).MatchString(seat) {
			t.Fatalf("seat %q", seat)
		}
		if rl := f.Airline.RecordLocator(); !regexp.MustCompile(`^[A-HJ-KM-NP-Z]{6}$`).MatchString(rl) {
			t.Fatalf("record locator %q", rl)
		}
	}
	if n := f.Airline.FlightNumber(faker.FlightNumberOptions{Length: faker.Exactly(2), AddLeadingZeros: true}); !regexp.MustCompile(`^00[1-9]\d$`).MatchString(n) {
		t.Errorf("flight number %q", n)
	}
	expectFakerPanic(t, "unknown aircraft", func() { f.Airline.Seat("blimp") })
	if a := f.Airline.Airline(); a.Name == "" || len(a.IATACode) != 2 {
		t.Errorf("airline %+v", a)
	}
	if e := f.Science.ChemicalElement(); e.AtomicNumber < 1 || e.Symbol == "" {
		t.Errorf("element %+v", e)
	}
	if v := f.Vehicle.VRM(); !regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z]{3}$`).MatchString(v) {
		t.Errorf("VRM %q", v)
	}
	for _, s := range []string{f.Airline.AircraftType(), f.Airline.Airplane().Name, f.Airline.Airport().IATACode, f.Science.Unit().Symbol,
		f.Vehicle.Vehicle(), f.Vehicle.Color(), f.Vehicle.Bicycle(), f.Vehicle.Fuel(), f.Vehicle.Type(),
		f.Animal.Dog(), f.Animal.Type(), f.Book.Title(), f.Database.Column(), f.Database.MongodbObjectID(),
		f.Food.Dish(), f.Food.Description(), f.Hacker.Phrase(), f.Medical.BloodType(), f.Music.SongName(),
		f.Color.Human(), f.Color.Space(), f.Color.CSSSupportedFunction(), f.Color.CSSSupportedSpace()} {
		if s == "" || strings.Contains(s, "{{") {
			t.Errorf("value %q", s)
		}
	}
}

func TestSystemGitImage(t *testing.T) {
	f := faker.New(4)
	ref := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	cron := regexp.MustCompile(`^(\S+ ){5}\S+$|^@\w+$`)
	for i := 0; i < 100; i++ {
		if c := f.System.Cron(faker.CronOptions{IncludeYear: true, IncludeNonStandard: true}); !cron.MatchString(c) {
			t.Fatalf("cron %q", c)
		}
		if n := f.System.NetworkInterface(); !regexp.MustCompile(`^(P\d)?(en|wl|ww)[osxp]`).MatchString(n) {
			t.Fatalf("network interface %q", n)
		}
		if name := f.System.FileName(faker.Exactly(2)); strings.Count(name, ".") < 2 {
			t.Fatalf("file name %q", name)
		}
	}
	if n := f.System.NetworkInterface(faker.NetworkInterfaceOptions{Type: "wl", Schema: "mac"}); !regexp.MustCompile(`^wlx[0-9a-f]{12}$`).MatchString(n) {
		t.Errorf("mac interface %q", n)
	}
	if e := f.System.FileExt("application/pdf"); e != "pdf" {
		t.Errorf("pdf extension %q", e)
	}
	expectFakerPanic(t, "unknown mime", func() { f.System.FileExt("x/y") })
	if n := f.System.CommonFileName("txt"); !strings.HasSuffix(n, ".txt") {
		t.Errorf("CommonFileName %q", n)
	}
	for _, s := range []string{f.System.CommonFileType(), f.System.FilePath(), f.System.FileType(), f.System.MimeType(), f.System.Semver()} {
		if s == "" {
			t.Error("empty system value")
		}
	}

	if d := f.Git.CommitDate(ref); !regexp.MustCompile(`^(Fri|Sat) (May|Jun) \d+ \d\d:\d\d:\d\d 2024 [+-]\d{4}$`).MatchString(d) {
		t.Errorf("commit date %q", d)
	}
	entry := f.Git.CommitEntry(faker.CommitEntryOptions{Merge: faker.Ptr(true), EOL: "LF", RefDate: ref})
	if !strings.HasPrefix(entry, "commit ") || !strings.Contains(entry, "\nMerge: ") || strings.Contains(entry, "\r") {
		t.Errorf("commit entry %q", entry)
	}
	if sha := f.Git.CommitSha(7); len(sha) != 7 {
		t.Errorf("short sha %q", sha)
	}
	if b := f.Git.Branch(); strings.Contains(b, " ") {
		t.Errorf("branch %q", b)
	}

	uri := f.Image.DataURI(faker.DataURIOptions{Width: 10, Height: 20, Color: "red", Type: "svg-base64"})
	svg, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, "data:image/svg+xml;base64,"))
	if err != nil || !strings.Contains(string(svg), `width="10" height="20"`) || !strings.Contains(string(svg), `x="5" y="10"`) {
		t.Errorf("data uri %q", svg)
	}
	plain := f.Image.DataURI(faker.DataURIOptions{Type: "svg-uri"})
	if decoded, err := url.PathUnescape(strings.TrimPrefix(plain, "data:image/svg+xml;charset=UTF-8,")); err != nil || !strings.HasPrefix(decoded, "<svg") {
		t.Errorf("svg uri %q", plain)
	}
	for _, u := range []string{f.Image.Avatar(), f.Image.AvatarGitHub(), f.Image.URL(), f.Image.PersonPortrait(faker.PortraitOptions{Sex: faker.SexGeneric, Size: 64}),
		f.Image.URLLoremFlickr(faker.LoremFlickrOptions{Category: "cats"}), f.Image.URLPicsumPhotos(faker.PicsumOptions{Grayscale: faker.Ptr(true), Blur: faker.Ptr(3)})} {
		if parsed, err := url.Parse(u); err != nil || parsed.Scheme != "https" {
			t.Errorf("image url %q", u)
		}
	}
}

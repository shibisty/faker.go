package faker

import (
	"sort"
	"time"
)

// DateModule is faker.date: dates relative to a reference date, birthdates,
// months, weekdays and time zones. Dates are UTC with millisecond
// precision, like JavaScript's Date.
type DateModule struct{ f *Faker }

// refDate returns ref, or the Faker's RefDate (time.Now when unset).
func (d *DateModule) refDate(ref time.Time) time.Time {
	if ref.IsZero() {
		ref = d.f.now()
	}
	return time.UnixMilli(ref.UnixMilli()).UTC()
}

func msTime(ms float64) time.Time { return time.UnixMilli(int64(ms)).UTC() }

// withYear is Date.prototype.setUTCFullYear(year): Feb 29 overflows to Mar 1.
func withYear(t time.Time, year int) time.Time {
	return time.Date(year, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// sameDayInYear is faker.js' sameDayInYear: the same day in year, or the
// last day of the month when it does not exist (Feb 29).
func sameDayInYear(t time.Time, year int) time.Time {
	r := withYear(t, year)
	if r.Month() != t.Month() {
		r = time.Date(year, r.Month(), 0, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	}
	return r
}

// RefDateOptions are the options of Date.Anytime.
type RefDateOptions struct {
	RefDate time.Time // default: the Faker's RefDate or now
}

// Anytime returns a date within a year before or after the reference date.
func (d *DateModule) Anytime(opts ...RefDateOptions) time.Time {
	t := d.refDate(first(opts).RefDate).UnixMilli()
	year := int64(1000 * 60 * 60 * 24 * 365)
	return d.between(float64(t-year), float64(t+year))
}

// YearRangeOptions are the options of Date.Past and Date.Future.
type YearRangeOptions struct {
	// Years is the range in years. Exactly(n) means "up to n years", like a
	// number in faker.js; Between(a, b) means a to b years. Default 1.
	Years   Length
	RefDate time.Time
}

func (o YearRangeOptions) years() (int, int) {
	if !o.Years.IsSet() {
		return 0, 1
	}
	if o.Years.min == o.Years.max {
		return 0, o.Years.max
	}
	return o.Years.min, o.Years.max
}

func checkRange(min, max int, unit string) {
	if max <= 0 {
		throwf("%s must be greater than 0.", unit)
	}
	if min >= max {
		throwf("The maximum amount of %s must be greater than the minimum amount of %s.", lower(unit), lower(unit))
	}
}

func lower(s string) string {
	if s == "Years" {
		return "years"
	}
	return "days"
}

// Past returns a date in the past, up to a year before the reference date by default.
func (d *DateModule) Past(opts ...YearRangeOptions) time.Time {
	o := first(opts)
	min, max := o.years()
	checkRange(min, max, "Years")
	t := d.refDate(o.RefDate)
	from := withYear(t, t.Year()-max)
	to := sameDayInYear(t, t.Year()-min)
	return d.between(float64(from.UnixMilli()), float64(to.UnixMilli()-1000))
}

// Future returns a date in the future, up to a year after the reference date by default.
func (d *DateModule) Future(opts ...YearRangeOptions) time.Time {
	o := first(opts)
	min, max := o.years()
	checkRange(min, max, "Years")
	t := d.refDate(o.RefDate)
	from := withYear(t, t.Year()+min)
	to := sameDayInYear(t, t.Year()+max)
	return d.between(float64(from.UnixMilli()+1000), float64(to.UnixMilli()))
}

// Between returns a date between from and to (inclusive).
func (d *DateModule) Between(from, to time.Time) time.Time {
	return d.between(float64(from.UnixMilli()), float64(to.UnixMilli()))
}

func (d *DateModule) between(fromMs, toMs float64) time.Time {
	if fromMs > toMs {
		throwf("`from` date must be before `to` date.")
	}
	return msTime(d.f.Number.intRaw(fromMs, toMs, 1, nil))
}

// Betweens returns sorted dates between from and to; count defaults to 3.
func (d *DateModule) Betweens(from, to time.Time, count ...Length) []time.Time {
	dates := Multiple(d.f, func(int) time.Time { return d.Between(from, to) }, first(count).or(Exactly(3)))
	sort.SliceStable(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	return dates
}

// DayRangeOptions are the options of Date.Recent and Date.Soon.
type DayRangeOptions struct {
	// Days is the range in days. Exactly(n) means "up to n days", like a
	// number in faker.js; Between(a, b) means a to b days. Default 1.
	Days    Length
	RefDate time.Time
}

func (o DayRangeOptions) days() (int, int) {
	if !o.Days.IsSet() {
		return 0, 1
	}
	if o.Days.min == o.Days.max {
		return 0, o.Days.max
	}
	return o.Days.min, o.Days.max
}

// Recent returns a date within the last day before the reference date by default.
func (d *DateModule) Recent(opts ...DayRangeOptions) time.Time {
	o := first(opts)
	min, max := o.days()
	checkRange(min, max, "Days")
	t := d.refDate(o.RefDate)
	from := t.AddDate(0, 0, -max)
	to := t.AddDate(0, 0, -min)
	return d.between(float64(from.UnixMilli()), float64(to.UnixMilli()-1000))
}

// Soon returns a date within the next day after the reference date by default.
func (d *DateModule) Soon(opts ...DayRangeOptions) time.Time {
	o := first(opts)
	min, max := o.days()
	checkRange(min, max, "Days")
	t := d.refDate(o.RefDate)
	from := t.AddDate(0, 0, min)
	to := t.AddDate(0, 0, max)
	return d.between(float64(from.UnixMilli()+1000), float64(to.UnixMilli()))
}

// Birthdate modes.
const (
	BirthdateAge  = "age"
	BirthdateYear = "year"
)

// BirthdateOptions are the options of Date.Birthdate. Without a Mode the
// age is 18 to 80 years. With BirthdateAge, Min and Max are ages; with
// BirthdateYear they are years of birth.
type BirthdateOptions struct {
	Mode     string
	Min, Max int
	RefDate  time.Time
}

// Birthdate returns a date of birth, by default for an age of 18 to 80.
func (d *DateModule) Birthdate(opts ...BirthdateOptions) time.Time {
	o := first(opts)
	mode, min, max := o.Mode, o.Min, o.Max
	if mode == "" {
		mode, min, max = BirthdateAge, 18, 80
	}
	ref := d.refDate(o.RefDate)
	refYear := ref.Year()
	switch mode {
	case BirthdateAge:
		oneDay := int64(24 * 60 * 60 * 1000)
		from := sameDayInYear(ref, refYear-max-1).UnixMilli() + oneDay
		to := sameDayInYear(ref, refYear-min).UnixMilli()
		if from > to {
			throwf("Max age %d should be greater than or equal to min age %d.", max, min)
		}
		return d.between(float64(from), float64(to))
	case BirthdateYear:
		from := time.Date(min, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
		to := time.Date(max, 12, 30, 0, 0, 0, 0, time.UTC).UnixMilli()
		if from > to {
			throwf("Max year %d should be greater than or equal to min year %d.", max, min)
		}
		return d.between(float64(from), float64(to))
	}
	throwf("Unknown birthdate mode %q.", mode)
	return time.Time{}
}

// Birthday returns a birthday for an age in [minAge, maxAge].
//
// Deprecated: use Birthdate(faker.BirthdateOptions{Mode: faker.BirthdateAge, Min: minAge, Max: maxAge}).
func (d *DateModule) Birthday(minAge, maxAge int) time.Time {
	return d.Birthdate(BirthdateOptions{Mode: BirthdateAge, Min: minAge, Max: maxAge})
}

// CalendarOptions are the options of Date.Month and Date.Weekday.
type CalendarOptions struct {
	// Abbreviated returns "Jan" instead of "January".
	Abbreviated bool
	// Context returns the form used inside a date, in locales that have one
	// (for example the genitive in Russian).
	Context bool
}

func (d *DateModule) calendar(entry string, o CalendarOptions) string {
	source := d.f.defMap("date", entry)
	key := "wide"
	if o.Abbreviated {
		key = "abbr"
	}
	if o.Context && source[key+"_context"] != nil {
		key += "_context"
	}
	v, ok := source[key]
	if !ok || v == nil {
		throwf("The locale data for 'date.%s.%s' are missing in this locale.", entry, key)
	}
	return ArrayElement(d.f, toStrings(v))
}

// Month returns a month name such as "October".
func (d *DateModule) Month(opts ...CalendarOptions) string { return d.calendar("month", first(opts)) }

// Weekday returns a weekday name such as "Monday".
func (d *DateModule) Weekday(opts ...CalendarOptions) string {
	return d.calendar("weekday", first(opts))
}

// TimeZone returns an IANA time zone such as "America/Chicago".
func (d *DateModule) TimeZone() string { return d.f.pickDef("date", "time_zone") }

func init() {
	dm := func(f *Faker) *DateModule { return f.Date }
	yearOpts := func(m map[string]any) YearRangeOptions {
		return YearRangeOptions{Years: lengthParam(m["years"], Length{}), RefDate: refDateParam(m["refDate"])}
	}
	dayOpts := func(m map[string]any) DayRangeOptions {
		return DayRangeOptions{Days: lengthParam(m["days"], Length{}), RefDate: refDateParam(m["refDate"])}
	}
	calOpts := func(m map[string]any) CalendarOptions {
		return CalendarOptions{Abbreviated: optBool(m, "abbreviated", false), Context: optBool(m, "context", false)}
	}
	registerMethod("date.anytime", func(f *Faker, p []any) any {
		return dm(f).Anytime(RefDateOptions{RefDate: refDateParam(objParam(param(p, 0))["refDate"])})
	})
	registerMethod("date.past", func(f *Faker, p []any) any { return dm(f).Past(yearOpts(objParam(param(p, 0)))) })
	registerMethod("date.future", func(f *Faker, p []any) any { return dm(f).Future(yearOpts(objParam(param(p, 0)))) })
	registerMethod("date.between", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return dm(f).Between(requiredDate(m["from"], "from"), requiredDate(m["to"], "to"))
	})
	registerMethod("date.betweens", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return dm(f).Betweens(requiredDate(m["from"], "from"), requiredDate(m["to"], "to"), lengthParam(m["count"], Exactly(3)))
	})
	registerMethod("date.recent", func(f *Faker, p []any) any { return dm(f).Recent(dayOpts(objParam(param(p, 0)))) })
	registerMethod("date.soon", func(f *Faker, p []any) any { return dm(f).Soon(dayOpts(objParam(param(p, 0)))) })
	registerMethod("date.birthdate", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := BirthdateOptions{RefDate: refDateParam(m["refDate"])}
		if mode, ok := m["mode"].(string); ok {
			o.Mode, o.Min, o.Max = mode, int(optNum(m, "min", 18)), int(optNum(m, "max", 80))
		} else if _, hasMin := m["min"]; hasMin {
			o.Mode, o.Min, o.Max = BirthdateAge, int(optNum(m, "min", 18)), int(optNum(m, "max", 80))
		}
		return dm(f).Birthdate(o)
	})
	registerMethod("date.month", func(f *Faker, p []any) any { return dm(f).Month(calOpts(objParam(param(p, 0)))) })
	registerMethod("date.weekday", func(f *Faker, p []any) any { return dm(f).Weekday(calOpts(objParam(param(p, 0)))) })
	registerMethod("date.timeZone", func(f *Faker, p []any) any { return dm(f).TimeZone() })
}

// requiredDate reads a from/to argument; missing or invalid dates panic.
func requiredDate(v any, name string) time.Time {
	if v == nil {
		throwf("Invalid %s date: undefined", name)
	}
	t := refDateParam(v)
	if t.IsZero() {
		throwf("Invalid %s date: %v", name, v)
	}
	return t
}

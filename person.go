package faker

import (
	"math"
	"strings"
)

// PersonModule is faker.person: names, sex, gender, jobs and similar.
type PersonModule struct{ f *Faker }

// Sex selects the gendered locale data of person methods.
type Sex string

// Sex values. Generic means locale data without a gender.
const (
	SexFemale  Sex = "female"
	SexGeneric Sex = "generic"
	SexMale    Sex = "male"
)

// selectDefinition is faker.js' selectDefinition: picks the female, male or
// generic list of a person entry ({female, male, generic}).
func (p *PersonModule) selectDefinition(sex Sex, entry map[string]any) []any {
	if sex == "" {
		sex = p.SexType()
	}
	generic, hasGeneric := entry["generic"].([]any)
	female, hasFemale := entry["female"].([]any)
	male, hasMale := entry["male"].([]any)
	if sex == SexGeneric {
		if hasGeneric {
			return generic
		}
		// fakeHelpersArrayElement(fakerCore, [female, male]) ?? []
		pick := ArrayElement(p.f, []any{entry["female"], entry["male"]})
		if list, ok := pick.([]any); ok {
			return list
		}
		return []any{}
	}
	binary, hasBinary := female, hasFemale
	if sex != SexFemale {
		binary, hasBinary = male, hasMale
	}
	if hasBinary {
		if hasGeneric {
			return WeightedArrayElement(p.f, []Weighted[[]any]{
				{Weight: 3 * math.Sqrt(float64(len(binary))), Value: binary},
				{Weight: math.Sqrt(float64(len(generic))), Value: generic},
			})
		}
		return binary
	}
	if hasGeneric {
		return generic
	}
	return []any{}
}

func (p *PersonModule) entry(name string) map[string]any { return p.f.defMap("person", name) }

func (p *PersonModule) pickEntry(name string, sex []Sex) string {
	return jsString(ArrayElement(p.f, p.selectDefinition(first(sex), p.entry(name))))
}

// FirstName returns a first name, optionally of the given sex.
func (p *PersonModule) FirstName(sex ...Sex) string { return p.pickEntry("first_name", sex) }

// MiddleName returns a middle name (a patronymic in some locales).
func (p *PersonModule) MiddleName(sex ...Sex) string { return p.pickEntry("middle_name", sex) }

// Prefix returns a name prefix such as "Mr." or "Dr.".
func (p *PersonModule) Prefix(sex ...Sex) string { return p.pickEntry("prefix", sex) }

// LastName returns a last name, optionally of the given sex.
func (p *PersonModule) LastName(sex ...Sex) string {
	person, _ := p.f.Definitions()["person"].(map[string]any)
	if patterns, ok := person["last_name_pattern"].(map[string]any); ok {
		chosen := p.selectDefinition(first(sex), patterns)
		pattern := WeightedArrayElement(p.f, weightedDef(chosen))
		return p.f.Helpers.Fake(pattern)
	}
	return p.pickEntry("last_name", sex)
}

// FullNameOptions are the options of Person.FullName.
type FullNameOptions struct {
	FirstName string
	LastName  string
	Sex       Sex
}

// FullName returns a full name for the locale, possibly with a prefix,
// middle name or suffix.
func (p *PersonModule) FullName(opts ...FullNameOptions) string {
	o := first(opts)
	sex := o.Sex
	if sex == "" {
		sex = ArrayElement(p.f, []Sex{SexFemale, SexMale})
	}
	firstName := o.FirstName
	if firstName == "" {
		firstName = p.FirstName(sex)
	}
	lastName := o.LastName
	if lastName == "" {
		lastName = p.LastName(sex)
	}
	pattern := WeightedArrayElement(p.f, weightedDef(p.f.def("person", "name")))
	return mustacheOrdered(pattern, []mustacheValue{
		{"person.prefix", func() string { return p.Prefix(sex) }},
		{"person.firstName", func() string { return firstName }},
		{"person.middleName", func() string { return p.MiddleName(sex) }},
		{"person.lastName", func() string { return lastName }},
		{"person.suffix", func() string { return p.Suffix() }},
	})
}

type mustacheValue struct {
	key string
	fn  func() string
}

// mustacheOrdered is helpers.mustache with the keys in a fixed order (the
// insertion order of the JS object), calling fn for every occurrence.
func mustacheOrdered(text string, values []mustacheValue) string {
	for _, v := range values {
		placeholder := "{{" + v.key + "}}"
		if !strings.Contains(text, placeholder) {
			continue
		}
		var b strings.Builder
		rest := text
		for {
			i := strings.Index(rest, placeholder)
			if i < 0 {
				break
			}
			b.WriteString(rest[:i])
			b.WriteString(v.fn())
			rest = rest[i+len(placeholder):]
		}
		b.WriteString(rest)
		text = b.String()
	}
	return text
}

// Gender returns a gender such as "Agender" or "Trans woman".
func (p *PersonModule) Gender() string { return p.f.pickDef("person", "gender") }

// Sex returns "female" or "male" in the locale's language.
func (p *PersonModule) Sex() string { return p.f.pickDef("person", "sex") }

// SexType returns SexFemale or SexMale; with includeGeneric also SexGeneric.
func (p *PersonModule) SexType(includeGeneric ...bool) Sex {
	if first(includeGeneric) {
		// helpers.enumValue(Sex): the keys Female, Generic, Male.
		return ArrayElement(p.f, []Sex{SexFemale, SexGeneric, SexMale})
	}
	return ArrayElement(p.f, []Sex{SexFemale, SexMale})
}

// Suffix returns a name suffix such as "Jr." or "PhD".
func (p *PersonModule) Suffix() string { return p.f.pickDef("person", "suffix") }

// Bio returns a short biography such as "photographer, dad, gamer 🎮".
func (p *PersonModule) Bio() string { return p.f.fakeAny(p.f.def("person", "bio_pattern")) }

// JobTitle returns a job title such as "Global Accounts Engineer".
func (p *PersonModule) JobTitle() string { return p.f.fakeAny(p.f.def("person", "job_title_pattern")) }

// JobArea returns a job area such as "Brand".
func (p *PersonModule) JobArea() string { return p.f.pickDef("person", "job_area") }

// JobDescriptor returns a job descriptor such as "Customer".
func (p *PersonModule) JobDescriptor() string { return p.f.pickDef("person", "job_descriptor") }

// JobType returns a job type such as "Assistant".
func (p *PersonModule) JobType() string { return p.f.pickDef("person", "job_type") }

// ZodiacSign returns a western zodiac sign.
func (p *PersonModule) ZodiacSign() string { return p.f.pickDef("person", "western_zodiac_sign") }

func init() {
	sexParam := func(p []any) []Sex {
		if s, ok := param(p, 0).(string); ok {
			return []Sex{Sex(s)}
		}
		return nil
	}
	person := func(f *Faker) *PersonModule { return f.Person }
	registerMethod("person.firstName", func(f *Faker, p []any) any { return person(f).FirstName(sexParam(p)...) })
	registerMethod("person.middleName", func(f *Faker, p []any) any { return person(f).MiddleName(sexParam(p)...) })
	registerMethod("person.lastName", func(f *Faker, p []any) any { return person(f).LastName(sexParam(p)...) })
	registerMethod("person.prefix", func(f *Faker, p []any) any { return person(f).Prefix(sexParam(p)...) })
	registerMethod("person.fullName", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return person(f).FullName(FullNameOptions{
			FirstName: optStr(m, "firstName", ""), LastName: optStr(m, "lastName", ""), Sex: Sex(optStr(m, "sex", "")),
		})
	})
	registerMethod("person.gender", func(f *Faker, p []any) any { return person(f).Gender() })
	registerMethod("person.sex", func(f *Faker, p []any) any { return person(f).Sex() })
	registerMethod("person.sexType", func(f *Faker, p []any) any {
		return string(person(f).SexType(optBool(objParam(param(p, 0)), "includeGeneric", false)))
	})
	registerMethod("person.suffix", func(f *Faker, p []any) any { return person(f).Suffix() })
	registerMethod("person.bio", func(f *Faker, p []any) any { return person(f).Bio() })
	registerMethod("person.jobTitle", func(f *Faker, p []any) any { return person(f).JobTitle() })
	registerMethod("person.jobArea", func(f *Faker, p []any) any { return person(f).JobArea() })
	registerMethod("person.jobDescriptor", func(f *Faker, p []any) any { return person(f).JobDescriptor() })
	registerMethod("person.jobType", func(f *Faker, p []any) any { return person(f).JobType() })
	registerMethod("person.zodiacSign", func(f *Faker, p []any) any { return person(f).ZodiacSign() })
}

// Username returns an ASCII username.
//
// Deprecated: faker.js has it as internet.username; use Internet.Username.
func (p *PersonModule) Username() string { return p.f.Internet.Username() }

// Phone returns a phone number in the locale's format.
//
// Deprecated: faker.js has it as phone.number; use Phone.Number.
func (p *PersonModule) Phone() string { return p.f.Phone.Number() }

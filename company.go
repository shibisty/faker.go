package faker

// CompanyModule is faker.company: company names and business phrases.
type CompanyModule struct{ f *Faker }

// Name returns a company name such as "Zieme, Hauck and McClure".
func (c *CompanyModule) Name() string { return c.f.fakeAny(c.f.def("company", "name_pattern")) }

// CatchPhrase returns a catch phrase such as "Upgradable systematic flexibility".
func (c *CompanyModule) CatchPhrase() string {
	return c.CatchPhraseAdjective() + " " + c.CatchPhraseDescriptor() + " " + c.CatchPhraseNoun()
}

// CatchPhraseAdjective returns the adjective of a catch phrase.
func (c *CompanyModule) CatchPhraseAdjective() string { return c.f.pickDef("company", "adjective") }

// CatchPhraseDescriptor returns the descriptor of a catch phrase.
func (c *CompanyModule) CatchPhraseDescriptor() string { return c.f.pickDef("company", "descriptor") }

// CatchPhraseNoun returns the noun of a catch phrase.
func (c *CompanyModule) CatchPhraseNoun() string { return c.f.pickDef("company", "noun") }

// BuzzPhrase returns a buzz phrase such as "cultivate synergistic e-markets".
func (c *CompanyModule) BuzzPhrase() string {
	return c.BuzzVerb() + " " + c.BuzzAdjective() + " " + c.BuzzNoun()
}

// BuzzAdjective returns a buzz adjective such as "one-to-one".
func (c *CompanyModule) BuzzAdjective() string { return c.f.pickDef("company", "buzz_adjective") }

// BuzzNoun returns a buzz noun such as "paradigms".
func (c *CompanyModule) BuzzNoun() string { return c.f.pickDef("company", "buzz_noun") }

// BuzzVerb returns a buzz verb such as "empower".
func (c *CompanyModule) BuzzVerb() string { return c.f.pickDef("company", "buzz_verb") }

// JobTitle returns a job title.
//
// Deprecated: faker.js has it as person.jobTitle; use Person.JobTitle.
func (c *CompanyModule) JobTitle() string { return c.f.Person.JobTitle() }

// PhoneModule is faker.phone: phone numbers and IMEIs.
type PhoneModule struct{ f *Faker }

// Phone number styles of Phone.Number.
const (
	PhoneHuman         = "human"         // with extensions and separators (default)
	PhoneNational      = "national"      // the national format
	PhoneInternational = "international" // E.164
	PhoneMobile        = "mobile"        // a mobile number in the national format
)

// PhoneOptions are the options of Phone.Number.
type PhoneOptions struct {
	Style string // PhoneHuman by default
}

// Number returns a phone number in the locale's format.
func (p *PhoneModule) Number(opts ...PhoneOptions) string {
	style := first(opts).Style
	if style == "" {
		style = PhoneHuman
	}
	formats := p.f.defMap("phone_number", "format")
	v, ok := formats[style]
	if !ok || v == nil {
		throwf("The locale data for 'phone_number.format.%s' are missing in this locale.", style)
	}
	return p.f.Helpers.legacyReplaceSymbolWithNumber(ArrayElement(p.f, toStrings(v)), "#")
}

// IMEI returns an IMEI with a valid Luhn check digit.
func (p *PhoneModule) IMEI() string {
	return p.f.Helpers.ReplaceCreditCardSymbols("##-######-######-L", "#")
}

func init() {
	co := func(f *Faker) *CompanyModule { return f.Company }
	for name, fn := range map[string]func(*CompanyModule) string{
		"name": (*CompanyModule).Name, "catchPhrase": (*CompanyModule).CatchPhrase,
		"catchPhraseAdjective": (*CompanyModule).CatchPhraseAdjective, "catchPhraseDescriptor": (*CompanyModule).CatchPhraseDescriptor,
		"catchPhraseNoun": (*CompanyModule).CatchPhraseNoun, "buzzPhrase": (*CompanyModule).BuzzPhrase,
		"buzzAdjective": (*CompanyModule).BuzzAdjective, "buzzNoun": (*CompanyModule).BuzzNoun, "buzzVerb": (*CompanyModule).BuzzVerb,
	} {
		fn := fn
		registerMethod("company."+name, func(f *Faker, p []any) any { return fn(co(f)) })
	}
	registerMethod("phone.number", func(f *Faker, p []any) any {
		return f.Phone.Number(PhoneOptions{Style: optStr(objParam(param(p, 0)), "style", "")})
	})
	registerMethod("phone.imei", func(f *Faker, p []any) any { return f.Phone.IMEI() })
}

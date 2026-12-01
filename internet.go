package faker

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// InternetModule is faker.internet: emails, usernames, domains, URLs, IP and
// MAC addresses, passwords, user agents, emojis, JWTs and more.
type InternetModule struct{ f *Faker }

// NameOptions give the names Internet.Email, Internet.Username and
// Internet.DisplayName are built from; empty names are random.
type NameOptions struct {
	FirstName string
	LastName  string
}

// EmailOptions are the options of Internet.Email and Internet.ExampleEmail.
type EmailOptions struct {
	FirstName string
	LastName  string
	// Provider is the domain, a free email provider of the locale by default.
	Provider string
	// AllowSpecialCharacters puts one special character such as "!" or "%"
	// into the local part.
	AllowSpecialCharacters bool
}

var (
	emailDrop     = regexp.MustCompile(`[^A-Za-z0-9._+-]+`)
	emailDots     = regexp.MustCompile(`\.{2,}`)
	usernameChars = []string{".", "_", "-"}
	specialChars  = splitChars(".!#$%&'*+-/=?^_`{|}~")
)

// Email returns an email address such as "kassandra.haley@gmail.com".
func (i *InternetModule) Email(opts ...EmailOptions) string {
	o := first(opts)
	provider := o.Provider
	if provider == "" {
		provider = i.f.pickDef("internet", "free_email")
	}
	local := i.username(o.FirstName, o.LastName)
	local = emailDrop.ReplaceAllString(local, "")
	if len(local) > 50 {
		local = local[:50]
	}
	if o.AllowSpecialCharacters {
		from := ArrayElement(i.f, usernameChars)
		to := ArrayElement(i.f, specialChars)
		local = strings.Replace(local, from, to, 1)
	}
	local = emailDots.ReplaceAllString(local, ".")
	local = strings.TrimPrefix(local, ".")
	local = strings.TrimSuffix(local, ".")
	return local + "@" + provider
}

// ExampleEmail returns an address at an example domain (example.com, ...).
func (i *InternetModule) ExampleEmail(opts ...EmailOptions) string {
	o := first(opts)
	o.Provider = i.f.pickDef("internet", "example_email")
	return i.Email(o)
}

// Username returns a username such as "Nettie_Zboncak40", transliterated
// to ASCII.
func (i *InternetModule) Username(opts ...NameOptions) string {
	o := first(opts)
	return i.username(o.FirstName, o.LastName)
}

func (i *InternetModule) username(firstName, lastName string) string {
	hasLastName := lastName != ""
	if firstName == "" {
		firstName = i.f.Person.FirstName()
	}
	if lastName == "" {
		lastName = i.f.Person.LastName()
	}
	sep := ArrayElement(i.f, []string{".", "_"})
	dis := strconv.Itoa(int(i.f.Number.intRaw(0, 99, 1, nil)))
	strategies := []func() string{
		func() string { return firstName + sep + lastName + dis },
		func() string { return firstName + sep + lastName },
	}
	if !hasLastName {
		strategies = append(strategies, func() string { return firstName + dis })
	}
	result := ArrayElement(i.f, strategies)()
	result = stripCombiningMarks(nfkd(result))
	var b strings.Builder
	for _, r := range result {
		ch := string(r)
		if m, ok := charMapping[ch]; ok && m != "" {
			b.WriteString(m)
		} else if r < 0x80 {
			b.WriteRune(r)
		} else {
			b.WriteString(strconv.FormatInt(int64(r), 36))
		}
	}
	out := strings.ReplaceAll(b.String(), "'", "")
	return strings.ReplaceAll(out, " ", "")
}

// DisplayName returns a display name such as "Nettie.Zboncak40"; unlike a
// username it keeps the characters of the names.
func (i *InternetModule) DisplayName(opts ...NameOptions) string {
	o := first(opts)
	firstName, lastName := o.FirstName, o.LastName
	if firstName == "" {
		firstName = i.f.Person.FirstName()
	}
	if lastName == "" {
		lastName = i.f.Person.LastName()
	}
	sep := ArrayElement(i.f, []string{".", "_"})
	dis := strconv.Itoa(int(i.f.Number.intRaw(0, 99, 1, nil)))
	strategies := []func() string{
		func() string { return firstName + dis },
		func() string { return firstName + sep + lastName },
		func() string { return firstName + sep + lastName + dis },
	}
	result := ArrayElement(i.f, strategies)()
	result = strings.ReplaceAll(result, "'", "")
	return strings.ReplaceAll(result, " ", "")
}

// Protocol returns "http" or "https".
func (i *InternetModule) Protocol() string { return ArrayElement(i.f, []string{"http", "https"}) }

// HTTPMethod returns GET, POST, PUT, DELETE or PATCH.
func (i *InternetModule) HTTPMethod() string {
	return ArrayElement(i.f, []string{"GET", "POST", "PUT", "DELETE", "PATCH"})
}

// HTTPStatusCode returns a status code; types limits the classes
// ("informational", "success", "redirection", "clientError", "serverError").
func (i *InternetModule) HTTPStatusCode(types ...string) int {
	codes := i.f.defMap("internet", "http_status_code")
	if len(types) == 0 {
		types = jsKeys(codes)
	}
	t := ArrayElement(i.f, types)
	list, _ := codes[t].([]any)
	n, _ := ArrayElement(i.f, list).(float64)
	return int(n)
}

// URLOptions are the options of Internet.URL.
type URLOptions struct {
	// AppendSlash adds a trailing slash; nil means random.
	AppendSlash *bool
	// Protocol is "https" (default) or "http".
	Protocol string
}

// URL returns a URL such as "https://hungry-gift.info/".
func (i *InternetModule) URL(opts ...URLOptions) string {
	o := first(opts)
	var slash bool
	if o.AppendSlash != nil {
		slash = *o.AppendSlash
	} else {
		slash = i.f.Datatype.Boolean()
	}
	protocol := o.Protocol
	if protocol == "" {
		protocol = "https"
	}
	s := protocol + "://" + i.DomainName()
	if slash {
		s += "/"
	}
	return s
}

// DomainName returns a domain such as "slow-timer.info".
func (i *InternetModule) DomainName() string { return i.DomainWord() + "." + i.DomainSuffix() }

// DomainSuffix returns a top-level domain such as "com".
func (i *InternetModule) DomainSuffix() string { return i.f.pickDef("internet", "domain_suffix") }

var domainSlug = regexp.MustCompile(`(?i)^[a-z][a-z-]*[a-z]$`)

func (i *InternetModule) domainSlug(word string) string {
	if s := i.f.Helpers.Slugify(word); domainSlug.MatchString(s) {
		return s
	}
	if s := i.f.Helpers.Slugify(i.f.Lorem.Word()); domainSlug.MatchString(s) {
		return s
	}
	return i.f.String.Alpha(AlphaOptions{Casing: CasingLower, Length: Between(4, 8)})
}

// DomainWord returns the name part of a domain, such as "close-reality".
func (i *InternetModule) DomainWord() string {
	w1 := i.domainSlug(i.f.Word.Adjective())
	w2 := i.domainSlug(i.f.Word.Noun())
	return strings.ToLower(w1 + "-" + w2)
}

// IP returns an IPv4 or IPv6 address.
func (i *InternetModule) IP() string {
	if i.f.Datatype.Boolean() {
		return i.IPv4()
	}
	return i.IPv6()
}

// IPv4 networks of IPv4Options.Network.
var ipv4Networks = map[string]string{
	"any": "0.0.0.0/0", "loopback": "127.0.0.0/8", "private-a": "10.0.0.0/8", "private-b": "172.16.0.0/12",
	"private-c": "192.168.0.0/16", "test-net-1": "192.0.2.0/24", "test-net-2": "198.51.100.0/24",
	"test-net-3": "203.0.113.0/24", "link-local": "169.254.0.0/16", "multicast": "224.0.0.0/4",
}

// IPOptions are the options of Internet.IPv4 and Internet.IPv6: a CIDR block
// or a named network ("loopback", "private-a", "link-local", ...).
type IPOptions struct {
	CIDRBlock string
	Network   string
}

var cidr4 = regexp.MustCompile(`^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}/\d{1,2}$`)

// IPv4 returns an IPv4 address, within a network or CIDR block if given.
func (i *InternetModule) IPv4(opts ...IPOptions) string {
	o := first(opts)
	network := o.Network
	if network == "" {
		network = "any"
	}
	block := o.CIDRBlock
	if block == "" {
		block = ipv4Networks[network]
	}
	if !cidr4.MatchString(block) {
		throwf("Invalid CIDR block provided: %s. Must be in the format x.x.x.x/y.", block)
	}
	ipText, subnet, _ := strings.Cut(block, "/")
	subnetValue, _ := strconv.Atoi(subnet)
	if subnetValue > 32 {
		throwf("Invalid CIDR block provided: %s. Prefix length must be between 0 and 32.", block)
	}
	var octets [4]uint32
	for k, part := range strings.Split(ipText, ".") {
		n, _ := strconv.Atoi(part)
		if n > 255 {
			throwf("Invalid CIDR block provided: %s. Each octet must be between 0 and 255.", block)
		}
		octets[k] = uint32(n)
	}
	if subnetValue == 32 {
		return ipText
	}
	mask := uint32(0xffffffff) >> uint(subnetValue)
	raw := octets[0]<<24 | octets[1]<<16 | octets[2]<<8 | octets[3]
	host := uint32(i.f.Number.intRaw(0, float64(mask), 1, nil))
	ip := raw&^mask | host
	return strconv.Itoa(int(ip>>24&0xff)) + "." + strconv.Itoa(int(ip>>16&0xff)) + "." +
		strconv.Itoa(int(ip>>8&0xff)) + "." + strconv.Itoa(int(ip&0xff))
}

var ipv6Networks = map[string]string{
	"any": "::/0", "loopback": "::1/128", "unique-local": "fd00::/8", "link-local": "fe80::/64",
	"multicast": "ff00::/8", "documentation": "2001:db8::/32",
}

var (
	ipv6Chars = regexp.MustCompile(`(?i)[^\da-f:.]`)
	ipv6Octet = regexp.MustCompile(`^(0|[1-9]\d{0,2})$`)
	ipv6Group = regexp.MustCompile(`(?i)^[\da-f]{1,4}$`)
	nonDigit  = regexp.MustCompile(`\D`)
)

func parseIPv6(address string) ([]int, bool) {
	if len(address) > 45 || ipv6Chars.MatchString(address) {
		return nil, false
	}
	if strings.Contains(address, ".") {
		last := strings.LastIndex(address, ":")
		if last < 0 {
			return nil, false
		}
		octets := strings.Split(address[last+1:], ".")
		if len(octets) != 4 {
			return nil, false
		}
		var n [4]int
		for k, o := range octets {
			v, _ := strconv.Atoi(o)
			if !ipv6Octet.MatchString(o) || v > 255 {
				return nil, false
			}
			n[k] = v
		}
		address = address[:last+1] + strconv.FormatInt(int64(n[0]<<8|n[1]), 16) + ":" + strconv.FormatInt(int64(n[2]<<8|n[3]), 16)
	}
	halves := strings.Split(address, "::")
	if len(halves) > 2 {
		return nil, false
	}
	var left, right []string
	if halves[0] != "" {
		left = strings.Split(halves[0], ":")
	}
	if len(halves) > 1 && halves[1] != "" {
		right = strings.Split(halves[1], ":")
	}
	groups := append(append([]string{}, left...), right...)
	for _, g := range groups {
		if !ipv6Group.MatchString(g) {
			return nil, false
		}
	}
	if len(halves) == 1 && len(groups) != 8 || len(halves) == 2 && len(groups) >= 8 {
		return nil, false
	}
	out := make([]int, 0, 8)
	for _, g := range left {
		v, _ := strconv.ParseInt(g, 16, 32)
		out = append(out, int(v))
	}
	for k := 0; k < 8-len(groups); k++ {
		out = append(out, 0)
	}
	for _, g := range right {
		v, _ := strconv.ParseInt(g, 16, 32)
		out = append(out, int(v))
	}
	return out, true
}

// IPv6 returns an IPv6 address, within a network or CIDR block if given.
func (i *InternetModule) IPv6(opts ...IPOptions) string {
	o := first(opts)
	network := o.Network
	if network == "" {
		network = "any"
	}
	block := o.CIDRBlock
	if block == "" {
		var ok bool
		if block, ok = ipv6Networks[network]; !ok {
			throwf("Invalid network provided: %s. Must be one of: any, loopback, unique-local, link-local, multicast, documentation.", network)
		}
	}
	parts := strings.Split(block, "/")
	groups, ok := parseIPv6(parts[0])
	if !ok || len(parts) != 2 || parts[1] == "" || nonDigit.MatchString(parts[1]) || len(parts[1]) > 3 || atoi(parts[1]) > 128 {
		throwf("Invalid CIDR block provided: %s. Must contain an IPv6 address and a prefix length between 0 and 128.", block)
	}
	prefix := atoi(parts[1])
	out := make([]string, 8)
	if prefix != 0 {
		for k, g := range groups {
			hostBits := (k+1)*16 - prefix
			if hostBits < 0 {
				hostBits = 0
			}
			if hostBits > 16 {
				hostBits = 16
			}
			mask := 1<<uint(hostBits) - 1
			host := 0
			if hostBits != 0 {
				host = int(i.f.Number.intRaw(0, float64(mask), 1, nil))
			}
			out[k] = leftPad(strconv.FormatInt(int64(g&^mask|host), 16), 4)
		}
		return strings.Join(out, ":")
	}
	empty := ""
	for k := range out {
		out[k] = i.f.String.Hexadecimal(PrefixedOptions{Length: Exactly(4), Casing: CasingLower, Prefix: &empty})
	}
	return strings.Join(out, ":")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func leftPad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	return s
}

// Port returns a port number in [1, 65535].
func (i *InternetModule) Port() int { return int(i.f.Number.intRaw(1, 65535, 1, nil)) }

// UserAgent returns a browser user agent string.
func (i *InternetModule) UserAgent() string {
	return i.f.fakeAny(i.f.def("internet", "user_agent_pattern"))
}

// MAC returns a MAC address; separator is ":" (default), "-" or "".
func (i *InternetModule) MAC(separator ...string) string {
	sep := ":"
	if len(separator) > 0 && (separator[0] == "-" || separator[0] == "") {
		sep = separator[0]
	}
	var b strings.Builder
	for k := 0; k < 12; k++ {
		b.WriteString(i.f.Number.Hex(MinMax{Max: Ptr[int64](15)}))
		if k != 11 && k%2 == 1 {
			b.WriteString(sep)
		}
	}
	return b.String()
}

// PasswordOptions are the options of Internet.Password.
type PasswordOptions struct {
	Length int // default 15
	// Memorable alternates consonants and vowels.
	Memorable bool
	// Pattern every character must match; `\w` by default.
	Pattern *regexp.Regexp
	Prefix  string
}

var (
	pwVowel     = regexp.MustCompile(`[aeiouAEIOU]$`)
	pwConsonant = regexp.MustCompile(`[bcdfghjklmnpqrstvwxyzBCDFGHJKLMNPQRSTVWXYZ]$`)
	pwWord      = regexp.MustCompile(`\w`)
)

// Password returns a password, 15 characters long by default.
func (i *InternetModule) Password(opts ...PasswordOptions) string {
	o := first(opts)
	length := o.Length
	if length == 0 {
		length = 15
	}
	pattern := o.Pattern
	if pattern == nil {
		pattern = pwWord
	}
	result := o.Prefix
	for utf16Len(result) < length {
		if o.Memorable {
			if pwConsonant.MatchString(result) {
				pattern = pwVowel
			} else {
				pattern = pwConsonant
			}
		}
		ch := string(rune(i.f.Number.intRaw(0, 94, 1, nil) + 33))
		if o.Memorable {
			ch = strings.ToLower(ch)
		}
		if pattern.MatchString(ch) {
			result += ch
		}
	}
	return result
}

// Emoji types of Internet.Emoji.
var EmojiTypes = []string{"smiley", "body", "person", "nature", "food", "travel", "activity", "object", "symbol", "flag"}

// Emoji returns an emoji; types limits the categories (see EmojiTypes).
func (i *InternetModule) Emoji(types ...string) string {
	emoji := i.f.defMap("internet", "emoji")
	if len(types) == 0 {
		types = jsKeys(emoji)
	}
	t := ArrayElement(i.f, types)
	return ArrayElement(i.f, toStrings(emoji[t]))
}

// JWTAlgorithm returns a JWT signing algorithm such as "HS256".
func (i *InternetModule) JWTAlgorithm() string { return i.f.pickDef("internet", "jwt_algorithm") }

// JWTOptions are the options of Internet.JWT. Header and Payload replace the
// random ones; they are encoded with encoding/json (keys sorted).
type JWTOptions struct {
	Header  map[string]any
	Payload map[string]any
	RefDate time.Time
}

// JWT returns a JSON Web Token with a random signature (not verifiable).
func (i *InternetModule) JWT(opts ...JWTOptions) string {
	o := first(opts)
	ref := i.f.Date.refDate(o.RefDate)
	var header, payload string
	if o.Header != nil {
		b, _ := json.Marshal(o.Header)
		header = string(b)
	} else {
		header = `{"alg":` + jsonQuote(i.JWTAlgorithm()) + `,"typ":"JWT"}`
	}
	if o.Payload != nil {
		b, _ := json.Marshal(o.Payload)
		payload = string(b)
	} else {
		iat := i.f.Date.Recent(DayRangeOptions{RefDate: ref})
		exp := i.f.Date.Soon(DayRangeOptions{RefDate: iat})
		nbf := i.f.Date.Between(iat, exp)
		secs := func(t time.Time) string { return jsNumber(jsRound(float64(t.UnixMilli()) / 1000)) }
		payload = `{"iat":` + secs(iat) + `,"exp":` + secs(exp) + `,"nbf":` + secs(nbf) +
			`,"iss":` + jsonQuote(i.f.Company.Name()) + `,"sub":` + jsonQuote(i.f.String.UUID()) +
			`,"aud":` + jsonQuote(i.f.String.UUID()) + `,"jti":` + jsonQuote(i.f.String.UUID()) + `}`
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(header)) + "." + enc.EncodeToString([]byte(payload)) + "." + i.f.String.AlphanumericN(64)
}

// jsonQuote is JSON.stringify for a string.
func jsonQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00` + leftPad(strconv.FormatInt(int64(r), 16), 2))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func init() {
	im := func(f *Faker) *InternetModule { return f.Internet }
	emailOpts := func(p []any) EmailOptions {
		m := objParam(param(p, 0))
		return EmailOptions{FirstName: optStr(m, "firstName", ""), LastName: optStr(m, "lastName", ""),
			Provider: optStr(m, "provider", ""), AllowSpecialCharacters: optBool(m, "allowSpecialCharacters", false)}
	}
	nameOpts := func(p []any) NameOptions {
		m := objParam(param(p, 0))
		return NameOptions{FirstName: optStr(m, "firstName", ""), LastName: optStr(m, "lastName", "")}
	}
	ipOpts := func(p []any) IPOptions {
		m := objParam(param(p, 0))
		return IPOptions{CIDRBlock: optStr(m, "cidrBlock", ""), Network: optStr(m, "network", "")}
	}
	stringList := func(v any) []string {
		list, _ := v.([]any)
		out := []string{}
		for _, e := range list {
			out = append(out, jsString(e))
		}
		return out
	}
	registerMethod("internet.email", func(f *Faker, p []any) any { return im(f).Email(emailOpts(p)) })
	registerMethod("internet.exampleEmail", func(f *Faker, p []any) any { return im(f).ExampleEmail(emailOpts(p)) })
	registerMethod("internet.username", func(f *Faker, p []any) any { return im(f).Username(nameOpts(p)) })
	registerMethod("internet.displayName", func(f *Faker, p []any) any { return im(f).DisplayName(nameOpts(p)) })
	registerMethod("internet.protocol", func(f *Faker, p []any) any { return im(f).Protocol() })
	registerMethod("internet.httpMethod", func(f *Faker, p []any) any { return im(f).HTTPMethod() })
	registerMethod("internet.httpStatusCode", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		if t, ok := m["types"]; ok {
			return float64(im(f).HTTPStatusCode(stringList(t)...))
		}
		return float64(im(f).HTTPStatusCode())
	})
	registerMethod("internet.url", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := URLOptions{Protocol: optStr(m, "protocol", "")}
		if v, ok := m["appendSlash"].(bool); ok {
			o.AppendSlash = &v
		}
		return im(f).URL(o)
	})
	registerMethod("internet.domainName", func(f *Faker, p []any) any { return im(f).DomainName() })
	registerMethod("internet.domainSuffix", func(f *Faker, p []any) any { return im(f).DomainSuffix() })
	registerMethod("internet.domainWord", func(f *Faker, p []any) any { return im(f).DomainWord() })
	registerMethod("internet.ip", func(f *Faker, p []any) any { return im(f).IP() })
	registerMethod("internet.ipv4", func(f *Faker, p []any) any { return im(f).IPv4(ipOpts(p)) })
	registerMethod("internet.ipv6", func(f *Faker, p []any) any { return im(f).IPv6(ipOpts(p)) })
	registerMethod("internet.port", func(f *Faker, p []any) any { return float64(im(f).Port()) })
	registerMethod("internet.userAgent", func(f *Faker, p []any) any { return im(f).UserAgent() })
	registerMethod("internet.mac", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case string:
			return im(f).MAC(v)
		case map[string]any:
			if s, ok := v["separator"].(string); ok {
				return im(f).MAC(s)
			}
		}
		return im(f).MAC()
	})
	registerMethod("internet.password", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := PasswordOptions{Length: int(optNum(m, "length", 15)), Memorable: optBool(m, "memorable", false), Prefix: optStr(m, "prefix", "")}
		if re, ok := m["pattern"].(jsRegExp); ok {
			o.Pattern = regexp.MustCompile(re.Source)
		}
		return im(f).Password(o)
	})
	registerMethod("internet.emoji", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		if t, ok := m["types"]; ok {
			return im(f).Emoji(stringList(t)...)
		}
		return im(f).Emoji()
	})
	registerMethod("internet.jwtAlgorithm", func(f *Faker, p []any) any { return im(f).JWTAlgorithm() })
	registerMethod("internet.jwt", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := JWTOptions{RefDate: refDateParam(m["refDate"])}
		if h, ok := m["header"].(map[string]any); ok {
			o.Header = h
		}
		if pl, ok := m["payload"].(map[string]any); ok {
			o.Payload = pl
		}
		return im(f).JWT(o)
	})
}

package faker

import (
	"strconv"
	"strings"
)

// FinanceModule is faker.finance: accounts, amounts, cards, currencies,
// IBAN/BIC and crypto addresses.
type FinanceModule struct{ f *Faker }

type ibanPart struct {
	kind  byte // 'a' letter, 'c' letter or digit, 'n' digit
	count int
}

type ibanFormat struct {
	country string
	bban    []ibanPart
}

// AccountName returns an account name such as "Savings Account".
func (fm *FinanceModule) AccountName() string {
	return fm.f.pickDef("finance", "account_type") + " Account"
}

// AccountNumber returns a numeric account number, 8 digits by default.
func (fm *FinanceModule) AccountNumber(length ...int) string {
	n := 8
	if len(length) > 0 {
		n = length[0]
	}
	return fm.f.String.Numeric(NumericOptions{Length: Exactly(n)})
}

// AmountOptions are the options of Finance.Amount. Nil fields take the
// defaults: Min 0, Max 1000, Dec 2.
type AmountOptions struct {
	Min, Max *float64
	Dec      *int
	// Symbol is put in front of the amount, such as "$".
	Symbol string
	// AutoFormat groups thousands with commas (en-US toLocaleString).
	AutoFormat bool
}

// Amount returns a money amount as a string, such as "617.87".
func (fm *FinanceModule) Amount(opts ...AmountOptions) string {
	o := first(opts)
	min, max, dec := 0.0, 1000.0, 2
	if o.Min != nil {
		min = *o.Min
	}
	if o.Max != nil {
		max = *o.Max
	}
	if o.Dec != nil {
		dec = *o.Dec
	}
	v := fm.f.Number.floatRaw(min, max, &dec, 0, nil)
	if o.AutoFormat {
		return o.Symbol + jsLocaleString(v, dec)
	}
	return o.Symbol + jsToFixed(v, dec)
}

// BICOptions are the options of Finance.BIC.
type BICOptions struct {
	// IncludeBranchCode adds a 3-character branch code. Nil means random.
	IncludeBranchCode *bool
}

// BIC returns a SWIFT/BIC code.
func (fm *FinanceModule) BIC(opts ...BICOptions) string {
	o := first(opts)
	var includeBranch bool
	if o.IncludeBranchCode != nil {
		includeBranch = *o.IncludeBranchCode
	} else {
		includeBranch = fm.f.Datatype.Boolean()
	}
	bank := fm.f.String.Alpha(AlphaOptions{Length: Exactly(4), Casing: CasingUpper})
	country := ArrayElement(fm.f, ibanISO3166)
	location := fm.f.String.Alphanumeric(AlphaOptions{Length: Exactly(2), Casing: CasingUpper})
	branch := ""
	if includeBranch {
		if fm.f.Datatype.Boolean() {
			branch = fm.f.String.Alphanumeric(AlphaOptions{Length: Exactly(3), Casing: CasingUpper})
		} else {
			branch = "XXX"
		}
	}
	return bank + country + location + branch
}

// Bitcoin address families and networks.
const (
	BitcoinLegacy  = "legacy"
	BitcoinSegwit  = "segwit"
	BitcoinBech32  = "bech32"
	BitcoinTaproot = "taproot"

	BitcoinMainnet = "mainnet"
	BitcoinTestnet = "testnet"
)

type bitcoinSpec struct {
	mainnet, testnet string
	min, max         int
	casing           Casing
	exclude          string
}

var bitcoinSpecs = map[string]bitcoinSpec{
	BitcoinLegacy:  {"1", "m", 26, 34, CasingMixed, "0OIl"},
	BitcoinSegwit:  {"3", "2", 26, 34, CasingMixed, "0OIl"},
	BitcoinBech32:  {"bc1", "tb1", 42, 42, CasingLower, "1bBiIoO"},
	BitcoinTaproot: {"bc1p", "tb1p", 62, 62, CasingLower, "1bBiIoO"},
}

// BitcoinOptions are the options of Finance.BitcoinAddress.
type BitcoinOptions struct {
	Type    string // BitcoinLegacy, ...; random by default
	Network string // BitcoinMainnet (default) or BitcoinTestnet
}

// BitcoinAddress returns a Bitcoin address of a random or given family.
func (fm *FinanceModule) BitcoinAddress(opts ...BitcoinOptions) string {
	o := first(opts)
	typ := o.Type
	if typ == "" {
		typ = ArrayElement(fm.f, []string{BitcoinLegacy, BitcoinSegwit, BitcoinBech32, BitcoinTaproot})
	}
	spec, ok := bitcoinSpecs[typ]
	if !ok {
		throwf("Unknown bitcoin address type %q.", typ)
	}
	prefix := spec.mainnet
	if o.Network == BitcoinTestnet {
		prefix = spec.testnet
	}
	length := int(fm.f.Number.intRaw(float64(spec.min), float64(spec.max), 1, nil))
	return prefix + fm.f.String.Alphanumeric(AlphaOptions{
		Length: Exactly(length - len(prefix)), Casing: spec.casing, Exclude: spec.exclude,
	})
}

// CreditCardCVV returns a 3-digit card verification value.
func (fm *FinanceModule) CreditCardCVV() string {
	return fm.f.String.NumericN(3)
}

// CreditCardIssuer returns a card issuer such as "visa".
func (fm *FinanceModule) CreditCardIssuer() string {
	return ArrayElement(fm.f, jsKeys(fm.f.defMap("finance", "credit_card")))
}

// CreditCardNumber returns a Luhn-valid card number. issuer is an issuer of
// the locale ("visa", "mastercard", ...) or a format such as
// "6453-####-####-####-###L"; empty means a random issuer.
func (fm *FinanceModule) CreditCardNumber(issuer ...string) string {
	iss := first(issuer)
	formats := fm.f.defMap("finance", "credit_card")
	var format string
	if v, ok := formats[strings.ToLower(iss)]; ok {
		format = ArrayElement(fm.f, toStrings(v))
	} else if strings.Contains(iss, "#") {
		format = iss
	} else {
		key := ArrayElement(fm.f, jsKeys(formats))
		format = ArrayElement(fm.f, toStrings(formats[key]))
	}
	format = strings.ReplaceAll(format, "/", "")
	return fm.f.Helpers.ReplaceCreditCardSymbols(format)
}

// Currency is a currency returned by Finance.Currency.
type Currency struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Symbol      string `json:"symbol"`
	NumericCode string `json:"numericCode"`
}

func currencyOf(v any) Currency {
	m, _ := v.(map[string]any)
	return Currency{
		Name: jsString(m["name"]), Code: jsString(m["code"]),
		Symbol: jsString(m["symbol"]), NumericCode: jsString(m["numericCode"]),
	}
}

// Currency returns a currency with its name, code, symbol and numeric code.
func (fm *FinanceModule) Currency() Currency {
	list, _ := fm.f.def("finance", "currency").([]any)
	return currencyOf(ArrayElement(fm.f, list))
}

// CurrencyCode returns an ISO 4217 currency code such as "USD".
func (fm *FinanceModule) CurrencyCode() string { return fm.Currency().Code }

// CurrencyName returns a currency name such as "US Dollar".
func (fm *FinanceModule) CurrencyName() string { return fm.Currency().Name }

// CurrencyNumericCode returns an ISO 4217 numeric code such as "840".
func (fm *FinanceModule) CurrencyNumericCode() string { return fm.Currency().NumericCode }

// CurrencySymbol returns a currency symbol such as "$".
func (fm *FinanceModule) CurrencySymbol() string {
	list, _ := fm.f.def("finance", "currency").([]any)
	var withSymbol []any
	for _, c := range list {
		if currencyOf(c).Symbol != "" {
			withSymbol = append(withSymbol, c)
		}
	}
	if len(withSymbol) == 0 {
		throwf("Cannot get currency symbol from dataset with no currency symbols.")
	}
	return currencyOf(ArrayElement(fm.f, withSymbol)).Symbol
}

// EthereumAddress returns an Ethereum address ("0x" and 40 hex digits).
func (fm *FinanceModule) EthereumAddress() string {
	return fm.f.String.Hexadecimal(PrefixedOptions{Length: Exactly(40), Casing: CasingLower})
}

// IBANOptions are the options of Finance.IBAN.
type IBANOptions struct {
	// Formatted groups the IBAN in blocks of 4 characters.
	Formatted bool
	// CountryCode such as "DE"; random by default.
	CountryCode string
}

var (
	ibanAlpha      = splitChars("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	ibanPattern10  = []string{"01", "02", "03", "04", "05", "06", "07", "08", "09"}
	ibanPattern100 = []string{"001", "002", "003", "004", "005", "006", "007", "008", "009"}
)

// IBAN returns an IBAN with a valid checksum. The bank code and account
// number are random, so country-specific validation may still fail.
func (fm *FinanceModule) IBAN(opts ...IBANOptions) string {
	o := first(opts)
	var format *ibanFormat
	if o.CountryCode != "" {
		for i := range ibanFormats {
			if ibanFormats[i].country == o.CountryCode {
				format = &ibanFormats[i]
				break
			}
		}
		if format == nil {
			throwf("Country code %s not supported.", o.CountryCode)
		}
	} else {
		format = &ibanFormats[fm.f.intn(len(ibanFormats))]
	}
	f := fm.f
	digit := func() string { return strconv.Itoa(int(f.Number.intRaw(0, 9, 1, nil))) }
	s := ""
	count := 0
	for _, part := range format.bban {
		c := part.count
		count += part.count
		for c > 0 {
			switch part.kind {
			case 'a':
				s += ArrayElement(f, ibanAlpha)
			case 'c':
				if f.Datatype.Boolean(0.8) {
					s += digit()
				} else {
					s += ArrayElement(f, ibanAlpha)
				}
			default:
				if c >= 3 && f.Datatype.Boolean(0.3) {
					if f.Datatype.Boolean() {
						s += ArrayElement(f, ibanPattern100)
						c -= 2
					} else {
						s += ArrayElement(f, ibanPattern10)
						c--
					}
				} else {
					s += digit()
				}
			}
			c--
		}
		if len(s) > count {
			s = s[:count]
		}
	}
	checksum := 98 - ibanMod97(ibanToDigits(s+format.country+"00"))
	cs := strconv.Itoa(checksum)
	if checksum < 10 {
		cs = "0" + cs
	}
	result := format.country + cs + s
	if o.Formatted {
		return prettyPrintIBAN(result)
	}
	return result
}

func ibanToDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteString(strconv.Itoa(int(r) - 55))
		case r >= 'a' && r <= 'z':
			b.WriteString(strconv.Itoa(int(r-'a'+'A') - 55))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func ibanMod97(digits string) int {
	m := 0
	for _, c := range digits {
		m = (m*10 + int(c-'0')) % 97
	}
	return m
}

func prettyPrintIBAN(iban string) string {
	var parts []string
	for i := 0; i < len(iban); i += 4 {
		end := i + 4
		if end > len(iban) {
			end = len(iban)
		}
		parts = append(parts, iban[i:end])
	}
	return strings.Join(parts, " ")
}

// IBANValid reports whether iban (spaces allowed) has a valid mod-97 checksum.
func IBANValid(iban string) bool {
	s := strings.ToUpper(strings.ReplaceAll(iban, " ", ""))
	if len(s) < 5 {
		return false
	}
	return ibanMod97(ibanToDigits(s[4:]+s[:4])) == 1
}

// LitecoinAddress returns a Litecoin address.
func (fm *FinanceModule) LitecoinAddress() string {
	length := int(fm.f.Number.intRaw(26, 33, 1, nil))
	return fm.f.String.FromCharacters("LM3") +
		fm.f.String.FromCharacters("123456789abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ", Exactly(length-1))
}

// PIN returns a numeric PIN, 4 digits by default.
func (fm *FinanceModule) PIN(length ...int) string {
	n := 4
	if len(length) > 0 {
		n = length[0]
	}
	if n < 1 {
		throwf("minimum length is 1")
	}
	return fm.f.String.NumericN(n)
}

// RoutingNumber returns an ABA routing number with a valid check digit.
func (fm *FinanceModule) RoutingNumber() string {
	symbol := fm.f.pickDef("finance", "federal_reserve_routing_symbol")
	routing := symbol + fm.f.String.NumericN(4)
	digit := func(i int) int {
		if i < len(routing) && routing[i] >= '0' && routing[i] <= '9' {
			return int(routing[i] - '0')
		}
		return 0
	}
	sum := 0
	for i := 0; i < len(routing); i += 3 {
		sum += digit(i)*3 + digit(i+1)*7 + digit(i+2)
	}
	check := (sum+9)/10*10 - sum
	return routing + strconv.Itoa(check)
}

// TransactionDescription returns a transaction description.
func (fm *FinanceModule) TransactionDescription() string {
	return fm.f.fakeAny(fm.f.def("finance", "transaction_description_pattern"))
}

// TransactionType returns a transaction type such as "deposit".
func (fm *FinanceModule) TransactionType() string { return fm.f.pickDef("finance", "transaction_type") }

type vatFormat struct {
	code     string
	patterns []string
}

// VATNumber returns an EU VAT number for countryCode (random by default).
func (fm *FinanceModule) VATNumber(countryCode ...string) string {
	code := first(countryCode)
	if code == "" {
		code = ArrayElement(fm.f, vatNumberCountryCodes)
	}
	for _, v := range vatNumberFormats {
		if v.code == code {
			pattern := v.patterns[0]
			if len(v.patterns) > 1 {
				pattern = ArrayElement(fm.f, v.patterns)
			}
			return fm.f.Helpers.FromRegExp(pattern)
		}
	}
	throwf("Country code %s not supported.", code)
	return ""
}

func init() {
	fin := func(f *Faker) *FinanceModule { return f.Finance }
	lengthOpt := func(p []any, def int) int {
		o := optionsOrNumber(param(p, 0), "length")
		return int(optNum(o, "length", float64(def)))
	}
	registerMethod("finance.accountName", func(f *Faker, p []any) any { return fin(f).AccountName() })
	registerMethod("finance.accountNumber", func(f *Faker, p []any) any { return fin(f).AccountNumber(lengthOpt(p, 8)) })
	registerMethod("finance.amount", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		o := AmountOptions{Symbol: optStr(m, "symbol", ""), AutoFormat: optBool(m, "autoFormat", false)}
		if v, ok := m["min"].(float64); ok {
			o.Min = &v
		}
		if v, ok := m["max"].(float64); ok {
			o.Max = &v
		}
		if v, ok := m["dec"].(float64); ok {
			o.Dec = Ptr(int(v))
		}
		return fin(f).Amount(o)
	})
	registerMethod("finance.bic", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		var o BICOptions
		if v, ok := m["includeBranchCode"].(bool); ok {
			o.IncludeBranchCode = &v
		}
		return fin(f).BIC(o)
	})
	registerMethod("finance.bitcoinAddress", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return fin(f).BitcoinAddress(BitcoinOptions{Type: optStr(m, "type", ""), Network: optStr(m, "network", "")})
	})
	registerMethod("finance.creditCardCVV", func(f *Faker, p []any) any { return fin(f).CreditCardCVV() })
	registerMethod("finance.creditCardIssuer", func(f *Faker, p []any) any { return fin(f).CreditCardIssuer() })
	registerMethod("finance.creditCardNumber", func(f *Faker, p []any) any {
		switch v := param(p, 0).(type) {
		case string:
			return fin(f).CreditCardNumber(v)
		case map[string]any:
			return fin(f).CreditCardNumber(optStr(v, "issuer", ""))
		}
		return fin(f).CreditCardNumber()
	})
	registerMethod("finance.currency", func(f *Faker, p []any) any { return fin(f).Currency() })
	registerMethod("finance.currencyCode", func(f *Faker, p []any) any { return fin(f).CurrencyCode() })
	registerMethod("finance.currencyName", func(f *Faker, p []any) any { return fin(f).CurrencyName() })
	registerMethod("finance.currencyNumericCode", func(f *Faker, p []any) any { return fin(f).CurrencyNumericCode() })
	registerMethod("finance.currencySymbol", func(f *Faker, p []any) any { return fin(f).CurrencySymbol() })
	registerMethod("finance.ethereumAddress", func(f *Faker, p []any) any { return fin(f).EthereumAddress() })
	registerMethod("finance.iban", func(f *Faker, p []any) any {
		m := objParam(param(p, 0))
		return fin(f).IBAN(IBANOptions{Formatted: optBool(m, "formatted", false), CountryCode: optStr(m, "countryCode", "")})
	})
	registerMethod("finance.litecoinAddress", func(f *Faker, p []any) any { return fin(f).LitecoinAddress() })
	registerMethod("finance.pin", func(f *Faker, p []any) any { return fin(f).PIN(lengthOpt(p, 4)) })
	registerMethod("finance.routingNumber", func(f *Faker, p []any) any { return fin(f).RoutingNumber() })
	registerMethod("finance.transactionDescription", func(f *Faker, p []any) any { return fin(f).TransactionDescription() })
	registerMethod("finance.transactionType", func(f *Faker, p []any) any { return fin(f).TransactionType() })
	registerMethod("finance.vatNumber", func(f *Faker, p []any) any {
		return fin(f).VATNumber(optStr(objParam(param(p, 0)), "countryCode", ""))
	})
}

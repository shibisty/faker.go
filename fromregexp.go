package faker

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// FromRegExp generates a string that matches a simple regular expression
// pattern, as faker.js helpers.fromRegExp with a string argument. Supported:
// literal characters, ".", character classes ([a-z0-9], [^abc]) and the
// quantifiers ?, *, +, {n} and {n,m}. Anchors are not stripped from strings.
//
//	f.Helpers.FromRegExp("#{5}")        // "#####"
//	f.Helpers.FromRegExp("[A-Z]{3}-\\d") // "QWE-\\d" (escapes are not supported)
func (h *HelpersModule) FromRegExp(pattern string) string {
	return h.fromRegExp(pattern, false)
}

// FromRegexp is FromRegExp for a compiled pattern, as faker.js does for a
// RegExp object: leading ^ and trailing $ are removed and a leading (?i)
// flag makes letters match in both cases.
func (h *HelpersModule) FromRegexp(re *regexp.Regexp) string {
	src := re.String()
	ci := false
	if strings.HasPrefix(src, "(?i)") {
		ci = true
		src = src[4:]
	}
	src = strings.TrimLeft(src, "^")
	src = strings.TrimRight(src, "$")
	return h.fromRegExp(src, ci)
}

// jsRegExp is a JavaScript RegExp literal (source and flags), as it can
// appear in fake expression arguments and fixtures.
type jsRegExp struct {
	Source string
	Flags  string
}

func (h *HelpersModule) fromJSRegExp(re jsRegExp) string {
	src := strings.TrimLeft(re.Source, "^")
	src = strings.TrimRight(src, "$")
	return h.fromRegExp(src, strings.Contains(re.Flags, "i"))
}

func isASCIILetter(s string) bool {
	return len(s) == 1 && (s[0] >= 'a' && s[0] <= 'z' || s[0] >= 'A' && s[0] <= 'Z')
}

func (h *HelpersModule) fromRegExp(pattern string, ci bool) string {
	f := h.f
	if pattern == "." {
		return f.String.AlphanumericN(1)
	}
	if ci && isASCIILetter(pattern) {
		return f.String.FromCharacterList([]string{strings.ToLower(pattern), strings.ToUpper(pattern)})
	}
	pattern = h.replaceUnquantifiedTokens(pattern, ci)

	for {
		start, end, char, qMin, qMax, qSym, ok := findSingleCharQuantifier(pattern)
		if !ok {
			break
		}
		reps := h.repetitions(qSym, qMin, qMax)
		var repl string
		switch {
		case char == ".":
			repl = f.String.AlphanumericN(reps)
		case ci:
			repl = f.String.FromCharacterList([]string{strings.ToLower(char), strings.ToUpper(char)}, Exactly(reps))
		default:
			repl = strings.Repeat(char, max0(reps))
		}
		pattern = pattern[:start] + repl + pattern[end:]
	}

	for {
		m := rangeAlphanumericReg.FindStringSubmatchIndex(pattern)
		if m == nil {
			break
		}
		group := func(i int) (string, bool) {
			if m[2*i] < 0 {
				return "", false
			}
			return pattern[m[2*i]:m[2*i+1]], true
		}
		negation, _ := group(1)
		dash, _ := group(2)
		ranges, _ := group(3)
		qMin, hasMin := group(4)
		qMax, hasMax := group(5)
		qSym, _ := group(6)

		var codes []rune
		if dash == "-" {
			codes = append(codes, '-')
		}
		rest := []rune(ranges)
		for {
			rm := singleRangeReg.FindString(string(rest))
			if rm == "" {
				break
			}
			if strings.Contains(rm, "-") {
				parts := strings.SplitN(rm, "-", 2)
				// A lone "-" splits into empty parts: codePointAt gives NaN in
				// faker.js, so the loop below adds nothing.
				if parts[0] == "" || parts[1] == "" {
					n := len([]rune(rm))
					if n > len(rest) {
						n = len(rest)
					}
					rest = rest[n:]
					continue
				}
				lo, hi := []rune(parts[0])[0], []rune(parts[1])[0]
				if lo > hi {
					throwf("Character range provided is out of order.")
				}
				for c := lo; c <= hi; c++ {
					if ci && jsNotNumeric(c) {
						codes = append(codes, firstRune(strings.ToUpper(string(c))), firstRune(strings.ToLower(string(c))))
					} else {
						codes = append(codes, c)
					}
				}
			} else {
				c := []rune(rm)[0]
				if ci && jsNotNumeric(c) {
					codes = append(codes, firstRune(strings.ToUpper(rm)), firstRune(strings.ToLower(rm)))
				} else {
					codes = append(codes, c)
				}
			}
			// faker.js drops len(match) characters from the start of the
			// remaining ranges, wherever the match was. Kept as is.
			n := len([]rune(rm))
			if n > len(rest) {
				n = len(rest)
			}
			rest = rest[n:]
		}

		minPtr, maxPtr := optional(qMin, hasMin), optional(qMax, hasMax)
		reps := h.repetitions(qSym, minPtr, maxPtr)

		if negation == "^" {
			excluded := map[rune]bool{}
			for _, c := range codes {
				excluded[c] = true
			}
			codes = codes[:0]
			for _, r := range [][2]rune{{'0', '9'}, {'A', 'Z'}, {'a', 'z'}} {
				for c := r[0]; c <= r[1]; c++ {
					if !excluded[c] {
						codes = append(codes, c)
					}
				}
			}
		}
		var b strings.Builder
		for i := 0; i < reps; i++ {
			b.WriteRune(ArrayElement(f, codes))
		}
		pattern = pattern[:m[0]] + b.String() + pattern[m[1]:]
	}

	for {
		m := rangeRepReg.FindStringSubmatchIndex(pattern)
		if m == nil {
			break
		}
		min, _ := strconv.Atoi(pattern[m[4]:m[5]])
		max, _ := strconv.Atoi(pattern[m[6]:m[7]])
		if min > max {
			throwf("Numbers out of order in {} quantifier.")
		}
		reps := int(f.Number.intRaw(float64(min), float64(max), 1, nil))
		pattern = pattern[:m[0]] + strings.Repeat(pattern[m[2]:m[3]], reps) + pattern[m[1]:]
	}
	for {
		m := repReg.FindStringSubmatchIndex(pattern)
		if m == nil {
			break
		}
		reps, _ := strconv.Atoi(pattern[m[4]:m[5]])
		pattern = pattern[:m[0]] + strings.Repeat(pattern[m[2]:m[3]], reps) + pattern[m[1]:]
	}
	return pattern
}

var (
	rangeAlphanumericReg = regexp.MustCompile(`\[(\^|)(-|)(.+?)\](?:\{(\d+)(?:,(\d+)|)\}|(\?|\*|\+)|)`)
	singleRangeReg       = regexp.MustCompile("(\\d-\\d|\\w-\\w|\\d|\\w|[-!@#$&()`.+,/\"])")
	rangeRepReg          = regexp.MustCompile(`(.)\{(\d+),(\d+)\}`)
	repReg               = regexp.MustCompile(`(.)\{(\d+)\}`)
)

func optional(s string, ok bool) *string {
	if !ok {
		return nil
	}
	return &s
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

// jsNotNumeric is Number.isNaN(Number(ch)) for a single character: digits
// and whitespace convert to numbers in JavaScript.
func jsNotNumeric(c rune) bool {
	return !(c >= '0' && c <= '9') && !unicode.IsSpace(c)
}

// repetitions is getRepetitionsBasedOnQuantifierParameters.
func (h *HelpersModule) repetitions(sym string, min, max *string) int {
	f := h.f
	if sym != "" {
		switch sym {
		case "?":
			if f.Datatype.Boolean() {
				return 0
			}
			return 1
		case "*", "+":
			limit := 1.0
			for f.Datatype.Boolean() {
				limit *= 2
			}
			lo := 0.0
			if sym == "+" {
				lo = 1
			}
			return int(f.Number.intRaw(lo, limit, 1, nil))
		default:
			throwf("Unknown quantifier symbol provided.")
		}
	}
	if min != nil && max != nil {
		lo, _ := strconv.Atoi(*min)
		hi, _ := strconv.Atoi(*max)
		return int(f.Number.intRaw(float64(lo), float64(hi), 1, nil))
	}
	if min != nil {
		n, _ := strconv.Atoi(*min)
		return n
	}
	return 1
}

// replaceUnquantifiedTokens is replaceUnquantifiedRegExpTokens: an
// unquantified "." outside a class becomes an alphanumeric character and, in
// case-insensitive mode, an unquantified letter becomes either case.
func (h *HelpersModule) replaceUnquantifiedTokens(pattern string, ci bool) string {
	units := []rune(pattern)
	var b strings.Builder
	inClass := false
	for i := 0; i < len(units); i++ {
		c := units[i]
		if c == '\\' {
			b.WriteRune(c)
			if i+1 < len(units) {
				i++
				b.WriteRune(units[i])
			}
			continue
		}
		if c == '[' {
			inClass = true
			b.WriteRune(c)
			continue
		}
		if c == ']' {
			inClass = false
			b.WriteRune(c)
			continue
		}
		hasQuantifier := false
		if i+1 < len(units) {
			switch units[i+1] {
			case '?', '*', '+', '{':
				hasQuantifier = true
			}
		}
		if !inClass && !hasQuantifier && c == '.' {
			b.WriteString(h.f.String.AlphanumericN(1))
			continue
		}
		if !inClass && !hasQuantifier && ci && isASCIILetter(string(c)) {
			b.WriteString(h.f.String.FromCharacterList([]string{strings.ToLower(string(c)), strings.ToUpper(string(c))}))
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// findSingleCharQuantifier finds the first match of faker.js'
//
//	/([.A-Za-z0-9])(?:\{(\d+)(?:,(\d+)|)\}|(\?|\*|\+))(?![^[]*]|[^{]*})/
//
// RE2 has no lookahead, so the pattern is matched by hand. Indices are byte
// offsets; the matched characters are all ASCII.
func findSingleCharQuantifier(p string) (start, end int, char string, qMin, qMax *string, qSym string, ok bool) {
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	digits := func(i int) int {
		j := i
		for j < len(p) && isDigit(p[j]) {
			j++
		}
		return j
	}
	for i := 0; i+1 < len(p); i++ {
		c := p[i]
		if !(c == '.' || isDigit(c) || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			continue
		}
		j := i + 1
		var mn, mx *string
		sym := ""
		switch p[j] {
		case '{':
			d1 := digits(j + 1)
			if d1 == j+1 {
				continue
			}
			s1 := p[j+1 : d1]
			mn = &s1
			k := d1
			if k < len(p) && p[k] == ',' {
				d2 := digits(k + 1)
				if d2 > k+1 && d2 < len(p) && p[d2] == '}' {
					s2 := p[k+1 : d2]
					mx = &s2
					k = d2
				}
			}
			if k >= len(p) || p[k] != '}' {
				continue
			}
			j = k + 1
		case '?', '*', '+':
			sym = string(p[j])
			j++
		default:
			continue
		}
		if lookaheadBlocks(p[j:]) {
			continue
		}
		return i, j, string(c), mn, mx, sym, true
	}
	return 0, 0, "", nil, nil, "", false
}

// lookaheadBlocks reports whether (?![^[]*]|[^{]*}) fails at the start of s:
// a "]" before any "[", or a "}" before any "{".
func lookaheadBlocks(s string) bool {
	if i := strings.IndexByte(s, ']'); i >= 0 && !strings.Contains(s[:i], "[") {
		return true
	}
	if i := strings.IndexByte(s, '}'); i >= 0 && !strings.Contains(s[:i], "{") {
		return true
	}
	return false
}

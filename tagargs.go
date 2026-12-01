package faker

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Tags with faker.js method names:
//
//	fake:"vehicle.vin"                          no arguments
//	fake:"number.int:100"                       positional arguments (faker.js order)
//	fake:"finance.amount:min=10,max=99,dec=0"   key=value pairs form one options object
//	fake:"string.alpha:length.min=3,length.max=8,casing=upper"
//	fake:"{{person.firstName}} {{person.lastName}}" a helpers.fake template
//
// Values are JSON literals when they parse as JSON (10, 1.5, true, null,
// "text", [1,2]), otherwise plain strings. A [a,b] value of a key that is not
// valid JSON becomes a list of strings. Commas inside (), [], {} or quotes do
// not split arguments; \, is a literal comma. Positional arguments come first;
// the options object, if any, is the last argument.

var optionKey = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*(\.[A-Za-z][A-Za-z0-9]*)*$`)

// splitTagArgs splits on commas outside brackets and quotes.
func splitTagArgs(s string) []string {
	var parts []string
	var cur strings.Builder
	depth := 0
	inQuote := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && s[i+1] == ',':
			cur.WriteByte(',')
			i++
			continue
		case c == '"':
			inQuote = !inQuote
		case inQuote:
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			if depth > 0 {
				depth--
			}
		case c == ',' && depth == 0:
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	return append(parts, cur.String())
}

func parseTagValue(s string, isOption bool) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err == nil {
		return v
	}
	if isOption && len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		items := splitTagArgs(s[1 : len(s)-1])
		list := make([]any, len(items))
		for i, it := range items {
			list[i] = parseTagValue(strings.TrimSpace(it), false)
		}
		return list
	}
	return s
}

// parseTagArgs turns the argument part of a method tag into the parameters
// a fake expression would pass.
func parseTagArgs(s string) ([]any, error) {
	if s == "" {
		return nil, nil
	}
	var params []any
	var opts map[string]any
	for _, raw := range splitTagArgs(s) {
		arg := strings.TrimSpace(raw)
		if key, value, ok := strings.Cut(arg, "="); ok && optionKey.MatchString(key) {
			if opts == nil {
				opts = map[string]any{}
			}
			if err := setOption(opts, strings.Split(key, "."), parseTagValue(value, true)); err != nil {
				return nil, err
			}
			continue
		}
		if opts != nil {
			return nil, fmt.Errorf("positional argument %q after key=value options", arg)
		}
		params = append(params, parseTagValue(arg, false))
	}
	if opts != nil {
		params = append(params, opts)
	}
	return params, nil
}

func setOption(m map[string]any, path []string, value any) error {
	for _, k := range path[:len(path)-1] {
		next, ok := m[k].(map[string]any)
		if !ok {
			if _, exists := m[k]; exists {
				return fmt.Errorf("option %q is both a value and an object", k)
			}
			next = map[string]any{}
			m[k] = next
		}
		m = next
	}
	m[path[len(path)-1]] = value
	return nil
}

// generateMethod runs a faker.js method tag (name contains a dot).
func (f *Faker) generateMethod(name, args string) (any, error) {
	m, ok := lookupMethod(name)
	if !ok {
		return nil, fmt.Errorf("unknown method %q (see faker.Methods())", name)
	}
	params, err := parseTagArgs(args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return m(f, params), nil
}

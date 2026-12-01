package faker

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"sync"
)

// method is a faker method callable from helpers.fake expressions and struct
// tags. params are the JSON-decoded call arguments (numbers are float64,
// objects map[string]any); a call without parentheses passes nil.
type method func(f *Faker, params []any) any

var (
	methodsMu sync.RWMutex
	methods   = map[string]method{} // "number.int" -> method
	modules   = map[string]bool{}   // "number"
)

// registerMethod adds a built-in method under "module.name" (faker.js names).
func registerMethod(path string, m method) {
	mod, _, _ := strings.Cut(path, ".")
	methodsMu.Lock()
	defer methodsMu.Unlock()
	methods[path] = m
	modules[mod] = true
}

func lookupMethod(path string) (method, bool) {
	methodsMu.RLock()
	defer methodsMu.RUnlock()
	m, ok := methods[path]
	return m, ok
}

func hasModule(name string) bool {
	methodsMu.RLock()
	defer methodsMu.RUnlock()
	return modules[name]
}

// Methods returns the faker.js-style paths of all built-in methods
// ("location.city", "number.int", ...), usable in Fake patterns.
func Methods() []string {
	methodsMu.RLock()
	defer methodsMu.RUnlock()
	out := make([]string, 0, len(methods))
	for k := range methods {
		out = append(out, k)
	}
	sortStrings(out)
	return out
}

// Nodes of the faker side of an expression: faker -> module -> method.
type (
	rootNode   struct{}
	moduleNode struct{ name string }
	methodNode struct{ path string }
)

func (f *Faker) callMethod(path string, params []any) any {
	m, ok := lookupMethod(path)
	if !ok {
		return nil
	}
	return m(f, params)
}

// definitionsHook returns the locale data tree used as the second entry
// point of expressions (faker.definitions in faker.js). Set by the locale
// support; nil means no locale data.
var definitionsHook func(f *Faker) map[string]any

// Fake evaluates the {{...}} expressions in pattern, as helpers.fake:
// methods ("{{person.firstName}}"), methods with JSON arguments
// ("{{number.int({\"min\": 1, \"max\": 9})}}") and locale data
// ("{{location.city_name}}"). Results are evaluated again, so locale
// patterns can refer to other patterns.
//
//	f.Helpers.Fake("{{number.int(9)}} items") // "4 items"
func (h *HelpersModule) Fake(pattern string) string {
	for {
		loc := fakeStart.FindStringIndex(pattern)
		if loc == nil {
			return pattern
		}
		start := loc[0]
		end := strings.Index(pattern[start:], "}}")
		if end < 0 {
			return pattern
		}
		end += start
		token := pattern[start+2 : end+2]
		expr := strings.Replace(strings.Replace(token, "}}", "", 1), "{{", "", 1)
		result := h.f.eval(expr)
		pattern = pattern[:start] + jsString(result) + pattern[end+2:]
	}
}

// FakeOneOf picks one of patterns and evaluates it with Fake.
func (h *HelpersModule) FakeOneOf(patterns []string) string {
	return h.Fake(ArrayElement(h.f, patterns))
}

var fakeStart = regexp.MustCompile(`\{\{[a-z]`)

// eval is fakeEval from faker.js (src/modules/helpers/_eval.ts).
func (f *Faker) eval(expression string) any {
	if expression == "" {
		throwf("Eval expression cannot be empty.")
	}
	var defs any
	if definitionsHook != nil {
		if d := definitionsHook(f); d != nil {
			defs = d
		}
	}
	current := []any{rootNode{}, defs}
	remaining := expression
	for {
		var index int
		if strings.HasPrefix(remaining, "(") {
			index, current = f.evalFunction(remaining, current)
		} else {
			index, current = f.evalExpression(remaining, current)
		}
		remaining = remaining[index:]
		next := current[:0:0]
		for _, v := range current {
			if isNil(v) {
				continue
			}
			if isSlice(v) {
				v = pickAny(f, v)
			}
			next = append(next, v)
		}
		current = next
		if remaining == "" || len(current) == 0 {
			break
		}
	}
	if len(current) == 0 {
		throwf("Cannot resolve expression '%s'", expression)
	}
	if m, ok := current[0].(methodNode); ok {
		return f.callMethod(m.path, nil)
	}
	return current[0]
}

func (f *Faker) evalFunction(input string, entries []any) (int, []any) {
	index, params := findParams(input)
	var nextChar byte
	if index+1 < len(input) {
		nextChar = input[index+1]
	}
	switch nextChar {
	case '.', '(', 0:
	default:
		throwf("Expected dot ('.'), open parenthesis ('('), or nothing after function call but got '%c'", nextChar)
	}
	out := make([]any, len(entries))
	for i, e := range entries {
		if m, ok := e.(methodNode); ok {
			out[i] = f.callMethod(m.path, params)
		}
	}
	step := index + 1
	if nextChar == '.' {
		step = index + 2
	}
	return step, out
}

func findParams(input string) (int, []any) {
	index := strings.Index(input[1:], ")")
	if index < 0 {
		throwf("Missing closing parenthesis in '%s'", input)
	}
	index++
	for index != -1 {
		params := input[1:index]
		var out []any
		if json.Unmarshal([]byte("["+params+"]"), &out) == nil {
			return index, out
		}
		if !strings.ContainsAny(params, `'"`) {
			if json.Unmarshal([]byte(`["`+params+`"]`), &out) == nil {
				return index, out
			}
		}
		next := strings.Index(input[index+1:], ")")
		if next < 0 {
			break
		}
		index += next + 1
	}
	index = strings.LastIndex(input, ")")
	return index, []any{input[1:index]}
}

func (f *Faker) evalExpression(input string, entries []any) (int, []any) {
	index := strings.IndexAny(input, ".(")
	dot := index >= 0 && input[index] == '.'
	if index < 0 {
		index = len(input)
	}
	key := input[:index]
	if key == "" {
		throwf("Expression parts cannot be empty in '%s'", input)
	}
	if dot {
		if index+1 >= len(input) || input[index+1] == '.' || input[index+1] == '(' {
			throwf("Found dot without property name in '%s'", input)
		}
	}
	out := make([]any, len(entries))
	for i, e := range entries {
		out[i] = f.resolveProperty(e, key)
	}
	if dot {
		index++
	}
	return index, out
}

func (f *Faker) resolveProperty(entry any, key string) any {
	switch e := entry.(type) {
	case nil:
		return nil
	case rootNode:
		if hasModule(key) {
			return moduleNode{name: key}
		}
		return nil
	case moduleNode:
		path := e.name + "." + key
		if _, ok := lookupMethod(path); ok {
			return methodNode{path: path}
		}
		return nil
	case methodNode:
		var result any
		func() {
			defer func() {
				if r := recover(); r != nil {
					if _, ok := r.(*Error); !ok {
						panic(r)
					}
					result = nil
				}
			}()
			result = f.callMethod(e.path, nil)
		}()
		return f.resolveProperty(result, key)
	case map[string]any:
		return e[key]
	}
	return nil
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Pointer, reflect.Interface, reflect.Func:
		return rv.IsNil()
	}
	return false
}

func isSlice(v any) bool {
	k := reflect.ValueOf(v).Kind()
	return k == reflect.Slice || k == reflect.Array
}

// pickAny is helpers.arrayElement for a slice of any type.
func pickAny(f *Faker, v any) any {
	rv := reflect.ValueOf(v)
	if rv.Len() == 0 {
		throwf("Cannot get value from empty dataset.")
	}
	return rv.Index(f.intn(rv.Len())).Interface()
}

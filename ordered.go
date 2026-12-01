package faker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"sync"
)

// Locale data is decoded into map[string]any, which forgets the order of
// object keys. faker.js picks random keys of some locale objects
// (finance.credit_card), and JavaScript orders keys: integer-like keys
// ascending, then the others in insertion order. decodeOrdered records the
// insertion order of every decoded object so that jsKeys can reproduce it.

var keyOrder sync.Map // map pointer (uintptr) -> []string

func decodeOrdered(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("unexpected data after the JSON value")
	}
	return v, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			m := map[string]any{}
			var keys []string
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				if _, dup := m[k]; !dup {
					keys = append(keys, k)
				}
				m[k] = v
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			keyOrder.Store(reflect.ValueOf(m).Pointer(), keys)
			return m, nil
		case '[':
			list := []any{}
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return list, nil
		}
		return nil, fmt.Errorf("unexpected %v", t)
	default:
		return tok, nil // string, float64, bool, nil
	}
}

// jsKeys returns the keys of m in JavaScript's Object.keys order when m was
// decoded by decodeOrdered, sorted otherwise.
func jsKeys(m map[string]any) []string {
	var keys []string
	if v, ok := keyOrder.Load(reflect.ValueOf(m).Pointer()); ok && len(v.([]string)) == len(m) {
		keys = append(keys, v.([]string)...)
	} else {
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
	}
	var ints, rest []string
	for _, k := range keys {
		if isArrayIndex(k) {
			ints = append(ints, k)
		} else {
			rest = append(rest, k)
		}
	}
	sort.Slice(ints, func(i, j int) bool {
		a, _ := strconv.ParseUint(ints[i], 10, 32)
		b, _ := strconv.ParseUint(ints[j], 10, 32)
		return a < b
	})
	return append(ints, rest...)
}

func isArrayIndex(k string) bool {
	if k == "" || (len(k) > 1 && k[0] == '0') {
		return false
	}
	n, err := strconv.ParseUint(k, 10, 32)
	return err == nil && n < 1<<32-1
}

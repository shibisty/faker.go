package faker

// faker.go's own locale data. faker.go is a port of faker.js 10.6; what faker.go adds
// to it lives apart from the exported faker.js data, in extensions/, so that exporting
// faker.js again (scripts/locales/export.sh) does not lose it:
//
//   - extensions/data/<code>.json holds definitions a faker.js locale lacks (whole
//     categories such as "medical", or single entries); ExtendLocale merges them into
//     the locale's data and never replaces faker.js data;
//   - extensions/locales/<code>.json are whole locales faker.js 10.6 does not have
//     (is_IS), registered by their faker/locales/<code> package like the others.
//
// See extensions/README.md for where the data comes from.

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
)

//go:embed extensions/data/*.json
var extensionFS embed.FS

// ExtendLocale returns the data of the faker.js locale code (JSON, as passed to
// RegisterLocale) with faker.go's extensions for code merged in: categories and entries
// the locale lacks are inserted at their sorted position, as faker.js orders them.
// Without extensions for code, data is returned as is. The faker/locales packages
// register their data through it.
func ExtendLocale(code string, data []byte) []byte {
	ext, err := extensionFS.ReadFile("extensions/data/" + code + ".json")
	if err != nil {
		return data
	}
	merged, err := mergeLocaleJSON(data, ext)
	if err != nil {
		panic(fmt.Sprintf("faker: extensions for %q: %v", code, err))
	}
	return merged
}

type rawPair struct {
	key   string
	value json.RawMessage
}

func readObject(data []byte) ([]rawPair, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	var pairs []rawPair
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		pairs = append(pairs, rawPair{kt.(string), v})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after the JSON object")
	}
	return pairs, nil
}

func writeObject(pairs []rawPair) []byte {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(p.key)
		b.Write(k)
		b.WriteByte(':')
		b.Write(p.value)
	}
	b.WriteByte('}')
	return b.Bytes()
}

// insertSorted inserts p before the first key that sorts after it.
func insertSorted(pairs []rawPair, p rawPair) []rawPair {
	i := 0
	for i < len(pairs) && pairs[i].key < p.key {
		i++
	}
	pairs = append(pairs, rawPair{})
	copy(pairs[i+1:], pairs[i:])
	pairs[i] = p
	return pairs
}

// mergeLocaleJSON adds the categories and entries of ext that base lacks; an entry both
// have is an error (extensions never replace faker.js data).
func mergeLocaleJSON(base, ext []byte) ([]byte, error) {
	bp, err := readObject(base)
	if err != nil {
		return nil, err
	}
	ep, err := readObject(ext)
	if err != nil {
		return nil, err
	}
	for _, cat := range ep {
		i := -1
		for j := range bp {
			if bp[j].key == cat.key {
				i = j
				break
			}
		}
		if i < 0 {
			bp = insertSorted(bp, cat)
			continue
		}
		entries, err := readObject(bp[i].value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cat.key, err)
		}
		add, err := readObject(cat.value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", cat.key, err)
		}
		for _, e := range add {
			for _, have := range entries {
				if have.key == e.key {
					return nil, fmt.Errorf("%s.%s is faker.js data", cat.key, e.key)
				}
			}
			entries = insertSorted(entries, e)
		}
		bp[i].value = writeObject(entries)
	}
	return writeObject(bp), nil
}

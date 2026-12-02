package faker

import "testing"

func TestMergeLocaleJSON(t *testing.T) {
	got, err := mergeLocaleJSON([]byte(`{"b":{"x":[1],"z":[3]},"d":{}}`), []byte(`{"a":{"q":[0]},"b":{"y":[2],"zz":[4]},"c":{"w":[5]}}`))
	if err != nil || string(got) != `{"a":{"q":[0]},"b":{"x":[1],"y":[2],"z":[3],"zz":[4]},"c":{"w":[5]},"d":{}}` {
		t.Errorf("%s %v", got, err)
	}
	for _, c := range [][2]string{
		{`{"b":{"x":[1]}}`, `{"b":{"x":[2]}}`},
		{`[]`, `{}`},
		{`{}`, `[]`},
		{`{"b":[1]}`, `{"b":{"x":[2]}}`},
		{`{"b":{"x":[1]}}`, `{"b":[2]}`},
		{`{"a":1} x`, `{}`},
		{`{"a":}`, `{}`},
		{`{"a":1`, `{}`},
	} {
		if _, err := mergeLocaleJSON([]byte(c[0]), []byte(c[1])); err == nil {
			t.Errorf("%s + %s: no error", c[0], c[1])
		}
	}
	if string(ExtendLocale("xx", []byte(`{}`))) != `{}` {
		t.Error("no extensions")
	}
	defer func() {
		if recover() == nil {
			t.Error("a clash with faker.js data must panic")
		}
	}()
	ExtendLocale("en", []byte(`{"medical":{"allergen":["x"]}}`))
}

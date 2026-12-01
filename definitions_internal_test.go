package faker

import (
	"strings"
	"testing"
)

func TestDefinitionHelpers(t *testing.T) {
	f := New(42)
	if !f.hasDef("person", "first_name") || f.hasDef("person", "nope") {
		t.Error("hasDef")
	}
	if got := f.pickDef("location", "street_suffix"); got == "" {
		t.Error("pickDef")
	}
	if w := weightedDef(f.def("person", "name")); len(w) == 0 || w[0].Weight <= 0 || w[0].Value == "" {
		t.Errorf("weightedDef: %v", w)
	}
	if got := toStrings([]string{"a"}); got[0] != "a" {
		t.Error("toStrings []string")
	}
	if got := toStrings("a"); got[0] != "a" {
		t.Error("toStrings string")
	}
	expectPanic(t, "toStrings of a map", func() { toStrings(map[string]any{}) })

	missing := func() (err error) {
		defer catch(&err)
		f.def("person", "nope")
		return nil
	}()
	if missing == nil || !strings.Contains(missing.Error(), "are missing in this locale") {
		t.Errorf("missing entry: %v", missing)
	}

	t.Cleanup(func() {
		for _, c := range []string{"xx_NULL", "xx_BROKEN", "xx_ORPHAN"} {
			unregisterLocale(c)
		}
	})
	RegisterLocale("xx_NULL", []byte(`{"person":{"suffix":null}}`), "en", "base")
	g := New(1)
	g.Locale = "xx_NULL"
	notApplicable := func() (err error) {
		defer catch(&err)
		g.def("person", "suffix")
		return nil
	}()
	if notApplicable == nil || !strings.Contains(notApplicable.Error(), "aren't applicable") {
		t.Errorf("null entry: %v", notApplicable)
	}

	RegisterLocale("xx_BROKEN", []byte(`{`), "xx_BROKEN")
	expectPanic(t, "invalid JSON", func() { mergedDefinitions("xx_BROKEN") })
	RegisterLocale("xx_ORPHAN", []byte(`{}`), "xx_ORPHAN", "nope")
	expectPanic(t, "missing parent", func() { mergedDefinitions("xx_ORPHAN") })
	if normalizeLocale("") != "en" || normalizeLocale("ua") != "uk" {
		t.Error("normalizeLocale")
	}
}

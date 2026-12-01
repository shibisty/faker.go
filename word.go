package faker

import (
	"math"
	"strings"
)

// WordModule is faker.word: words of the locale by part of speech.
type WordModule struct{ f *Faker }

// Length strategies for words whose list has no word of the requested length.
const (
	StrategyFail      = "fail"       // panic (default)
	StrategyClosest   = "closest"    // words with the closest length
	StrategyShortest  = "shortest"   // the shortest words
	StrategyLongest   = "longest"    // the longest words
	StrategyAnyLength = "any-length" // any word
)

// WordOptions are the options of the Word methods and Lorem.Word.
type WordOptions struct {
	// Length of the word in UTF-16 code units, as JavaScript counts.
	Length Length
	// Strategy when no word has the length: StrategyFail by default.
	Strategy string
}

// filterWordListByLength is faker.js' filterWordListByLength.
func filterWordListByLength(list []string, o WordOptions) []string {
	strategy := o.Strategy
	if strategy == "" {
		strategy = StrategyFail
	}
	if o.Length.IsSet() {
		min, max := o.Length.min, o.Length.max
		var out []string
		for _, w := range list {
			if n := utf16Len(w); n >= min && n <= max {
				out = append(out, w)
			}
		}
		if len(out) > 0 {
			return out
		}
		return applyStrategy(list, strategy, min, max)
	}
	if strategy == StrategyShortest || strategy == StrategyLongest {
		return applyStrategy(list, strategy, 0, 0)
	}
	return list
}

func applyStrategy(list []string, strategy string, min, max int) []string {
	filter := func(keep func(n int) bool) []string {
		out := []string{}
		for _, w := range list {
			if keep(utf16Len(w)) {
				out = append(out, w)
			}
		}
		return out
	}
	switch strategy {
	case StrategyClosest:
		below, above := math.Inf(-1), math.Inf(1)
		for _, w := range list {
			n := float64(utf16Len(w))
			if n < float64(min) && n > below {
				below = n
			}
			if n > float64(max) && n < above {
				above = n
			}
		}
		offset := math.Min(float64(min)-below, above-float64(max))
		return filter(func(n int) bool {
			return float64(n) == float64(min)-offset || float64(n) == float64(max)+offset
		})
	case StrategyShortest, StrategyLongest:
		best := -1
		for _, w := range list {
			n := utf16Len(w)
			if best < 0 || strategy == StrategyShortest && n < best || strategy == StrategyLongest && n > best {
				best = n
			}
		}
		return filter(func(n int) bool { return n == best })
	case StrategyAnyLength:
		return list
	default:
		throwf("No words found that match the given length.")
		return nil
	}
}

func (w *WordModule) pick(entry string, opts []WordOptions) string {
	return ArrayElement(w.f, filterWordListByLength(w.f.defStrings("word", entry), first(opts)))
}

// Adjective returns an adjective such as "fluffy".
func (w *WordModule) Adjective(opts ...WordOptions) string { return w.pick("adjective", opts) }

// Adverb returns an adverb such as "quickly".
func (w *WordModule) Adverb(opts ...WordOptions) string { return w.pick("adverb", opts) }

// Conjunction returns a conjunction such as "although".
func (w *WordModule) Conjunction(opts ...WordOptions) string { return w.pick("conjunction", opts) }

// Interjection returns an interjection such as "wow".
func (w *WordModule) Interjection(opts ...WordOptions) string { return w.pick("interjection", opts) }

// Noun returns a noun such as "kettle".
func (w *WordModule) Noun(opts ...WordOptions) string { return w.pick("noun", opts) }

// Preposition returns a preposition such as "under".
func (w *WordModule) Preposition(opts ...WordOptions) string { return w.pick("preposition", opts) }

// Verb returns a verb such as "dance".
func (w *WordModule) Verb(opts ...WordOptions) string { return w.pick("verb", opts) }

// Sample returns a word of a random part of speech.
func (w *WordModule) Sample(opts ...WordOptions) string {
	methods := Shuffle(w.f, []func(...WordOptions) string{
		w.Adjective, w.Adverb, w.Conjunction, w.Interjection, w.Noun, w.Preposition, w.Verb,
	})
	for _, m := range methods {
		if s, ok := tryString(func() string { return m(opts...) }); ok {
			return s
		}
	}
	throwf("No matching word data available for the current locale")
	return ""
}

// tryString calls fn and reports false if it panicked with *Error (a
// try/catch in faker.js).
func tryString(fn func() string) (s string, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, isErr := r.(*Error); !isErr {
				panic(r)
			}
			ok = false
		}
	}()
	return fn(), true
}

// Words returns words of random parts of speech separated by spaces; count
// defaults to 1-3.
func (w *WordModule) Words(count ...Length) string {
	words := Multiple(w.f, func(int) string { return w.Sample() }, first(count).or(Between(1, 3)))
	return strings.Join(words, " ")
}

func wordOptionsParam(p []any) WordOptions {
	switch v := param(p, 0).(type) {
	case float64:
		return WordOptions{Length: Exactly(int(v))}
	case map[string]any:
		return WordOptions{Length: lengthParam(v["length"], Length{}), Strategy: optStr(v, "strategy", "")}
	}
	return WordOptions{}
}

func init() {
	wm := func(f *Faker) *WordModule { return f.Word }
	for name, get := range map[string]func(*WordModule) func(...WordOptions) string{
		"adjective":    func(w *WordModule) func(...WordOptions) string { return w.Adjective },
		"adverb":       func(w *WordModule) func(...WordOptions) string { return w.Adverb },
		"conjunction":  func(w *WordModule) func(...WordOptions) string { return w.Conjunction },
		"interjection": func(w *WordModule) func(...WordOptions) string { return w.Interjection },
		"noun":         func(w *WordModule) func(...WordOptions) string { return w.Noun },
		"preposition":  func(w *WordModule) func(...WordOptions) string { return w.Preposition },
		"verb":         func(w *WordModule) func(...WordOptions) string { return w.Verb },
		"sample":       func(w *WordModule) func(...WordOptions) string { return w.Sample },
	} {
		get := get
		registerMethod("word."+name, func(f *Faker, p []any) any { return get(wm(f))(wordOptionsParam(p)) })
	}
	registerMethod("word.words", func(f *Faker, p []any) any {
		o := optionsOrNumber(param(p, 0), "count")
		return wm(f).Words(lengthParam(o["count"], Length{}))
	})
}

package faker

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// LoremModule is faker.lorem: placeholder text from the locale's lorem
// word list (classic pseudo-Latin in most locales).
type LoremModule struct{ f *Faker }

// Word returns a lorem word.
func (l *LoremModule) Word(opts ...WordOptions) string {
	return ArrayElement(l.f, filterWordListByLength(l.f.defStrings("lorem", "word"), first(opts)))
}

// Words returns lorem words separated by spaces; count defaults to 3.
func (l *LoremModule) Words(count ...Length) string {
	words := Multiple(l.f, func(int) string { return l.Word() }, first(count).or(Exactly(3)))
	return strings.Join(words, " ")
}

// Sentence returns a capitalized sentence ending with a period; the word
// count defaults to 3-10.
func (l *LoremModule) Sentence(wordCount ...Length) string {
	return jsUpperFirst(l.Words(first(wordCount).or(Between(3, 10)))) + "."
}

// SentencesOptions are the options of Lorem.Sentences.
type SentencesOptions struct {
	Count     Length  // default 2-6
	Separator *string // default " "
}

// Sentences returns sentences joined by a space.
func (l *LoremModule) Sentences(opts ...SentencesOptions) string {
	o := first(opts)
	sep := " "
	if o.Separator != nil {
		sep = *o.Separator
	}
	return l.sentences(o.Count.or(Between(2, 6)), sep)
}

func (l *LoremModule) sentences(count Length, sep string) string {
	return strings.Join(Multiple(l.f, func(int) string { return l.Sentence() }, count), sep)
}

// Paragraph returns sentences joined by spaces; the sentence count defaults to 3.
func (l *LoremModule) Paragraph(sentenceCount ...Length) string {
	return l.sentences(first(sentenceCount).or(Exactly(3)), " ")
}

// ParagraphsOptions are the options of Lorem.Paragraphs.
type ParagraphsOptions struct {
	Count     Length  // default 3
	Separator *string // default "\n"
}

// Paragraphs returns paragraphs joined by a newline.
func (l *LoremModule) Paragraphs(opts ...ParagraphsOptions) string {
	o := first(opts)
	sep := "\n"
	if o.Separator != nil {
		sep = *o.Separator
	}
	return strings.Join(Multiple(l.f, func(int) string { return l.Paragraph() }, o.Count.or(Exactly(3))), sep)
}

// Lines returns sentences joined by newlines; the line count defaults to 1-5.
func (l *LoremModule) Lines(lineCount ...Length) string {
	return l.sentences(first(lineCount).or(Between(1, 5)), "\n")
}

// Slug returns lorem words joined by hyphens; the word count defaults to 3.
func (l *LoremModule) Slug(wordCount ...Length) string {
	return l.f.Helpers.Slugify(l.Words(first(wordCount).or(Exactly(3))))
}

// Text returns a sentence, sentences, a paragraph, paragraphs or lines.
func (l *LoremModule) Text() string {
	methods := []func() string{
		func() string { return l.Sentence() },
		func() string { return l.Sentences() },
		func() string { return l.Paragraph() },
		func() string { return l.Paragraphs() },
		func() string { return l.Lines() },
	}
	return ArrayElement(l.f, methods)()
}

// specialUpper are the characters whose JavaScript toUpperCase is longer
// than one character (full case mapping).
var specialUpper = map[rune]string{
	'ß': "SS", 'ŉ': "ʼN", 'ǰ': "J̌", 'ﬀ': "FF", 'ﬁ': "FI", 'ﬂ': "FL", 'ﬃ': "FFI", 'ﬄ': "FFL", 'ﬅ': "ST", 'ﬆ': "ST",
}

// jsUpperFirst is s.charAt(0).toUpperCase() + s.substring(1).
func jsUpperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	if up, ok := specialUpper[r]; ok {
		return up + s[size:]
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func init() {
	lm := func(f *Faker) *LoremModule { return f.Lorem }
	countArg := func(p []any, def Length) Length { return lengthParam(param(p, 0), def) }
	sepArg := func(p []any) *string {
		if s, ok := param(p, 1).(string); ok {
			return &s
		}
		return nil
	}
	registerMethod("lorem.word", func(f *Faker, p []any) any { return lm(f).Word(wordOptionsParam(p)) })
	registerMethod("lorem.words", func(f *Faker, p []any) any { return lm(f).Words(countArg(p, Exactly(3))) })
	registerMethod("lorem.sentence", func(f *Faker, p []any) any { return lm(f).Sentence(countArg(p, Between(3, 10))) })
	registerMethod("lorem.sentences", func(f *Faker, p []any) any {
		return lm(f).Sentences(SentencesOptions{Count: countArg(p, Between(2, 6)), Separator: sepArg(p)})
	})
	registerMethod("lorem.paragraph", func(f *Faker, p []any) any { return lm(f).Paragraph(countArg(p, Exactly(3))) })
	registerMethod("lorem.paragraphs", func(f *Faker, p []any) any {
		return lm(f).Paragraphs(ParagraphsOptions{Count: countArg(p, Exactly(3)), Separator: sepArg(p)})
	})
	registerMethod("lorem.lines", func(f *Faker, p []any) any { return lm(f).Lines(countArg(p, Between(1, 5))) })
	registerMethod("lorem.slug", func(f *Faker, p []any) any { return lm(f).Slug(countArg(p, Exactly(3))) })
	registerMethod("lorem.text", func(f *Faker, p []any) any { return lm(f).Text() })
}

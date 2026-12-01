package faker

import "strings"

// nfkd returns the NFKD normalization of s (String.prototype.normalize('NFKD')).
func nfkd(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 0xAC00 && r <= 0xD7A3:
			// Hangul syllables decompose algorithmically into jamo.
			const sBase, lBase, vBase, tBase, vCount, tCount = 0xAC00, 0x1100, 0x1161, 0x11A7, 21, 28
			i := int(r - sBase)
			b.WriteRune(rune(lBase + i/(vCount*tCount)))
			b.WriteRune(rune(vBase + i%(vCount*tCount)/tCount))
			if t := i % tCount; t != 0 {
				b.WriteRune(rune(tBase + t))
			}
		default:
			if d, ok := nfkdTable[r]; ok {
				b.WriteString(d)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// stripCombiningMarks removes U+0300..U+036F (combining diacritical marks).
func stripCombiningMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36F {
			return -1
		}
		return r
	}, s)
}

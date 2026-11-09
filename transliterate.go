package faker

import "strings"

var cyrillicToLatin = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "",
	'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	// Ukrainian letters
	'і': "i", 'ї': "yi", 'є': "ye", 'ґ': "g",
	// the apostrophe in Ukrainian names (Мар'яна) is not needed in email/username
	'\'': "", 'ʼ': "", '’': "",
}

// latinToASCII folds the letters of the de, fr, es and pl locales for
// emails and usernames.
var latinToASCII = map[rune]string{
	'ä': "ae", 'ö': "oe", 'ü': "ue", 'ß': "ss",
	'à': "a", 'â': "a", 'á': "a", 'ç': "c", 'é': "e", 'è': "e", 'ê': "e", 'ë': "e",
	'î': "i", 'ï': "i", 'í': "i", 'ô': "o", 'ó': "o", 'û': "u", 'ù': "u", 'ú': "u", 'ÿ': "y",
	'ñ': "n", 'œ': "oe", 'æ': "ae",
	'ą': "a", 'ć': "c", 'ę': "e", 'ł': "l", 'ń': "n", 'ś': "s", 'ź': "z", 'ż': "z",
}

// transliterate converts Cyrillic to Latin (for emails/usernames built from
// Russian and Ukrainian names) and lowercases the result; Latin characters are left as is.
func transliterate(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if lat, ok := cyrillicToLatin[r]; ok {
			b.WriteString(lat)
			continue
		}
		if lat, ok := latinToASCII[r]; ok {
			b.WriteString(lat)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

package sqldb

import "unicode"

// Like reports whether the text matches the pattern of a LIKE: % stands for any run of characters and _ for
// one character. Letters match whatever their case, in every alphabet: "ż" matches "Ż".
//
// SQLite's own LIKE ignores case only for the letters a to z, so a program that runs slogic on SQLite
// registers this function with its driver under the name like, with two arguments (pattern, text); SQLite
// then uses it for every LIKE (ADR 0001, decision 139). This package links no driver and cannot do it itself.
func Like(pattern, text string) bool {
	return like([]rune(pattern), []rune(text))
}

// like: dopasowanie z nawrotem tylko do ostatniego %, więc czas jest najwyżej iloczynem długości.
func like(p, s []rune) bool {
	pi, si := 0, 0
	star, mark := -1, 0
	for si < len(s) {
		switch {
		case pi < len(p) && p[pi] == '%':
			star, mark = pi, si
			pi++
		case pi < len(p) && (p[pi] == '_' || fold(p[pi]) == fold(s[si])):
			pi++
			si++
		case star >= 0:
			mark++
			pi, si = star+1, mark
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '%' {
		pi++
	}
	return pi == len(p)
}

// fold: litera bez względu na wielkość; ToUpper przed ToLower zrównuje też litery o trzech postaciach.
func fold(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }

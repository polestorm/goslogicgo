package sqldb

import "unicode"

// Like reports whether the text matches the pattern of a LIKE: % stands for any run of characters and _ for
// one character. Letters match whatever their case, in every alphabet: "ż" matches "Ż".
//
// SQLite's own LIKE ignores case only for the letters a to z, so a program that runs slogic on SQLite
// registers this function with its driver under the name like, with two arguments (pattern, text); SQLite
// then uses it for every LIKE (ADR 0001, decision 139). This package links no driver and cannot do it itself.
func Like(pattern, text string) bool {
	return like(pattern, 0, []rune(text))
}

// LikeEscape is Like for a pattern written with an escape character (LIKE … ESCAPE): the character after it
// stands for itself, so with the escape "!" the pattern "100!%" matches only the text "100%". A program
// registers it with SQLite under the name like with three arguments (pattern, text, escape).
func LikeEscape(pattern, text string, escape rune) bool {
	return like(pattern, escape, []rune(text))
}

// sign is one character of the pattern: a literal one, or % or _ in the meaning of a pattern.
type sign struct {
	r   rune
	any bool // % or _ as a character of the pattern
}

// like: matching that goes back only to the last %, so the time is at most the product of the lengths.
func like(pattern string, escape rune, s []rune) bool {
	var p []sign
	literal := false
	for _, r := range pattern {
		switch {
		case literal:
			p = append(p, sign{r: r})
			literal = false
		case escape != 0 && r == escape:
			literal = true
		default:
			p = append(p, sign{r: r, any: r == '%' || r == '_'})
		}
	}
	pi, si := 0, 0
	star, mark := -1, 0
	for si < len(s) {
		switch {
		case pi < len(p) && p[pi].any && p[pi].r == '%':
			star, mark = pi, si
			pi++
		case pi < len(p) && (p[pi].any || fold(p[pi].r) == fold(s[si])):
			pi++
			si++
		case star >= 0:
			mark++
			pi, si = star+1, mark
		default:
			return false
		}
	}
	for pi < len(p) && p[pi].any && p[pi].r == '%' {
		pi++
	}
	return pi == len(p)
}

// fold: a letter regardless of case; ToUpper before ToLower also makes letters with three forms equal.
func fold(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }

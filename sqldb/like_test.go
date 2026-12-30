package sqldb

import "testing"

// REQ: SQLDB-001
func TestLike(t *testing.T) {
	for _, c := range []struct {
		pattern, text string
		want          bool
	}{
		{"%ż%", "Żywność", true},
		{"%Ż%", "książki", true},
		{"%ań", "Poznań", true},
		{"%AŃ", "Gdańsk", false},
		{"%AŃ%", "Gdańsk", true},
		{"", "", true},
		{"", "a", false},
		{"%", "", true},
		{"%%", "cokolwiek", true},
		{"_", "", false},
		{"_", "ł", true},
		{"a_c", "AŁC", true},
		{"a_c", "ac", false},
		{"a%b%c", "aXXbYYbZZc", true},
		{"a%b%c", "aXXbYY", false},
		{"%abc", "ababc", true},
		{"abc", "abcd", false},
		{"ΣΊΣΥΦΟΣ", "σίσυφος", true},
		{"straße", "STRASSE", false}, // ß and SS have a different number of letters; we do not treat them as equal
	} {
		if got := Like(c.pattern, c.text); got != c.want {
			t.Errorf("Like(%q, %q) = %v, want %v", c.pattern, c.text, got, c.want)
		}
	}
}

// The character after the escape character is literal: a pattern from a text typed by the user does not widen the search.
//
// REQ: SQLDB-001
func TestLikeEscape(t *testing.T) {
	for _, c := range []struct {
		pattern, text string
		want          bool
	}{
		{"%100!%%", "rabat 100% dziś", true},
		{"%100!%%", "1000X", false},
		{"%a!_b%", "a_b", true},
		{"%a!_b%", "axb", false},
		{"%!!%", "wow!", true},
		{"%Ż!%%", "ż%", true},
		{"%a_b%", "axb", true},
	} {
		if got := LikeEscape(c.pattern, c.text, '!'); got != c.want {
			t.Errorf("LikeEscape(%q, %q) = %v", c.pattern, c.text, got)
		}
	}
}

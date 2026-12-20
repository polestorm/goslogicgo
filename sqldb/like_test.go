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
		{"straße", "STRASSE", false}, // ß i SS to różna liczba liter; nie zrównujemy
	} {
		if got := Like(c.pattern, c.text); got != c.want {
			t.Errorf("Like(%q, %q) = %v, want %v", c.pattern, c.text, got, c.want)
		}
	}
}

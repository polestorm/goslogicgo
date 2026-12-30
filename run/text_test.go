package run

import (
	"math"
	"testing"
)

// TestSubstring: places are counted in characters from 1, and what lies outside the text is left out.
// REQ: RUN-057
func TestSubstring(t *testing.T) {
	const all = math.MaxInt64
	for _, c := range []struct {
		text         string
		start, count int64
		want         string
	}{
		{"MON-04", 1, 3, "MON"}, {"MON-04", 5, all, "04"}, {"MON-04", 5, 100, "04"}, {"żółw", 2, 2, "ół"}, {"żółw", 4, 1, "w"},
		{"abc", 4, all, ""}, {"abc", 4, 1, ""}, {"abc", 100, 5, ""}, {"abc", 1, 0, ""}, {"abc", 2, -1, ""}, {"abc", 0, 2, "a"},
		{"abc", -1, 2, ""}, {"abc", -1, 4, "ab"}, {"abc", 0, all, "abc"}, {"abc", -5, all, "abc"}, {"", 1, 1, ""},
		{"abc", math.MinInt64, 5, ""}, {"abc", math.MinInt64, all, "abc"}, {"abc", 1, all - 1, "abc"}, {"abc", all, all, ""},
	} {
		if got := substring(c.text, c.start, c.count); got != c.want {
			t.Errorf("substring(%q, %d, %d) = %q, want %q", c.text, c.start, c.count, got, c.want)
		}
	}
}

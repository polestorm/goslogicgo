package run

import (
	"strings"
	"testing"
)

func dec(t *testing.T, s string) Decimal {
	t.Helper()
	d, ok := ParseDecimal(s)
	if !ok {
		t.Fatalf("ParseDecimal(%q)", s)
	}
	return d
}

// TestDecimal: decimal arithmetic is exact, a division has 10 places, a half goes away from zero (point 113).
// REQ: RUN-001
func TestDecimal(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{dec(t, "0.1").Add(dec(t, "0.2")).String(), "0.3"},
		{(&exec{}).sized(dec(t, "1.50").Mul(dec(t, "2"))).String(), "3"},
		{dec(t, "1").Sub(dec(t, "1.07")).String(), "-0.07"},
		{divide(dec(t, "1"), dec(t, "3")).String(), "0.3333333333"},
		{divide(dec(t, "2"), dec(t, "3")).String(), "0.6666666667"},
		{divide(dec(t, "-2"), dec(t, "3")).String(), "-0.6666666667"},
		{divide(dec(t, "1"), dec(t, "-8")).String(), "-0.125"},
		{round(dec(t, "2.5"), 0).String(), "3"},
		{round(dec(t, "-2.5"), 0).String(), "-3"},
		{round(dec(t, "2.345"), 2).String(), "2.35"},
		{round(dec(t, "2.344"), 2).String(), "2.34"},
		{round(dec(t, "1250"), -2).String(), "1300"},
		{round(dec(t, "0.004"), 2).String(), "0"},
		{dec(t, "-0.00").String(), "0"},
		{dec(t, "100").String(), "100"},
		{NewDecimal(1999, 2).String(), "19.99"},
		{round(divide(dec(t, "123.45").Mul(dec(t, "23")), dec(t, "100")), 2).String(), "28.39"},
	} {
		if c.got != c.want {
			t.Errorf("got %s, want %s", c.got, c.want)
		}
	}
	if _, ok := ParseDecimal(strings.Repeat("9", maxDigits) + ".5"); ok {
		t.Error("a number longer than the machine holds")
	}
	if dec(t, "1.0").Cmp(dec(t, "1")) != 0 || dec(t, "-1").Cmp(dec(t, "0.5")) >= 0 {
		t.Error("Cmp")
	}
	if n, ok := dec(t, "42.0").Int64(); !ok || n != 42 {
		t.Error("Int64 of a whole number")
	}
	if _, ok := dec(t, "42.5").Int64(); ok {
		t.Error("Int64 of a fraction")
	}
	for _, bad := range []string{"", "-", ".", "1e5", "1,5", "--1", "1.-5", "abc"} {
		if _, ok := ParseDecimal(bad); ok {
			t.Errorf("ParseDecimal(%q) accepted", bad)
		}
	}
}

package run

import (
	"strings"
	"testing"
)

// TestLoops: counting up and down, a step, bounds computed once, break and continue in every loop.
// REQ: RUN-059, RUN-060
func TestLoops(t *testing.T) {
	for body, want := range map[string]string{
		`for $i = 1 to 5 { $o = "{$o}{$i}"; }`:                                                                           "12345",
		`for $i = 1 to 10 step 3 { $o = "{$o}{$i} "; }`:                                                                  "1 4 7 10 ",
		`for $i = 3 to 1 step -1 { $o = "{$o}{$i}"; }`:                                                                   "321",
		`for $i = 5 to 1 { $o = "never"; }`:                                                                              "",
		`let $n = 3; for $i = 1 to $n { $n = 100; $o = "{$o}{$i}"; }`:                                                    "123",
		`for $i = 9223372036854775806 to 9223372036854775807 { $o = "{$o}x"; }`:                                          "xx",
		`for $i = 1 to 9 { if $i == 3 { continue; } if $i == 6 { break; } $o = "{$o}{$i}"; }`:                            "1245",
		`for $i = 1 to 2 { for $k = 1 to 9 { if $k == 3 { break; } $o = "{$o}{$i}{$k} "; } }`:                            "11 12 21 22 ",
		`let $n = 0; while true { $n = $n + 1; if mod($n, 2) == 0 { continue; } if $n > 7 { break; } $o = "{$o}{$n}"; }`: "1357",
		`for $c in [Box].* { if $c.name == "B" { continue; } if $c.name == "C" { break; } $o = "{$o}{$c.name}"; }`:       "AInner",
		`[A] = 3; for $i = 1 to [A] { $o = "{$o}{$i}"; }`:                                                                "123",
	} {
		in, w, _ := start(t, `on click in [Go] { let $o = ""; `+body+` [Out] = $o; }`, Options{})
		if err := in.Handle("Go", "click", nil); err != nil || w.props["out.value"] != want {
			t.Errorf("%s: %q, %v; want %q", body, w.props["out.value"], err, want)
		}
	}
	for body, want := range map[string]string{
		`let $n: int = null; for $i = 1 to $n { }`:                                  "run.loop: the last number of the loop is empty",
		`let $n = 0; for $i = 1 to 3 step $n { }`:                                   "run.loop: a step of 0",
		`[A] = 1.5; for $i = [A] to 3 { }`:                                          "run.loop: the first number of the loop is 1.5",
		`for $i = 1 to 9223372036854775807 { }`:                                     "run.limit",
		`let $a = list(1, 2); let $x = $a[3];`:                                      "run.index: there is no element 3 in an array of 2",
		`let $a = list(1, 2); let $n = 0; $a[$n] = 1;`:                              "run.index: there is no element 0 in an array of 2",
		`let $a = list(1); let $n: int = null; let $x = $a[$n];`:                    "run.index: the number of the element is empty",
		`let $n = 0; let $a = repeated(1, $n - 1);`:                                 "run.index: a value cannot be repeated -1 times",
		`let $n = 100001; let $a = repeated(1, $n);`:                                "run.limit",
		`let $s = ""; let $a = split("abc", $s);`:                                   "run.index: split needs a separator",
		`let $a = repeated("0123456789", 100000); let $t = join($a, "0123456789");`: "run.limit",
		`let $a = repeated(1, 100000); add 1 to $a;`:                                "run.limit",
		`let $a = repeated(1, 100000); while true { let $b = $a; $b[1] = 2; }`:      "run.limit",
	} {
		in, _, _ := start(t, `on click in [Go] { `+body+` }`, Options{})
		if err := in.Handle("Go", "click", nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v; want %s", body, err, want)
		}
	}
}

// TestArrays: making, reading, changing, copying, splitting and joining.
// REQ: RUN-061, RUN-062, RUN-063
func TestArrays(t *testing.T) {
	for body, want := range map[string]string{
		`let $a: text[]; $o = "{$a.count} {$a.isEmpty} {$a.isSet}";`:                                             "0 true false",
		`let $a = list("pn", "wt"); add "śr" to $a; $o = "{$a.count} {$a[1]} {$a[3]}";`:                          "3 pn śr",
		`let $a = repeated(0.00, 3); $a[2] = 5; add 1 to $a; for $x in $a { $o = "{$o}{$x + 0.5} "; }`:           "0.5 5.5 0.5 1.5 ",
		`let $a: decimal[] = list(1, 2); $o = "{$a[1] / $a[2]}";`:                                                "0.5",
		`let $a = list("a"); let $b = $a; add "b" to $b; $b[1] = "x"; $o = join($a, ",") + "|" + join($b, ",");`: "a|x,b",
		`let $a = list("a"); let $b = $a; $a[1] = "x"; $o = $a[1] + $b[1];`:                                      "xa",
		`let $a = list("a", "b"); let $b = f($a); $o = "{$a.count}{$b.count}{$b[3]}";`:                           "23f",
		`let $a = list("a", "b"); for $x in $a { add $x + "!" to $a; } $o = join($a, "");`:                       "aba!b!",
		`$o = join(split("a;;b", ";"), "-") + "{split("a;;b", ";").count}";`:                                     "a--b3",
		`$o = "{split("", ";").count}{split(";", ";").count}{split("abc", ";").count}";`:                         "021",
		`let $a = if [A].isSet { list(1) } else { list(1, 2) }; $o = "{$a.count}";`:                              "2",
		`let $a = split("5|7", "|"); $o = "{split("5|7", "|")[2]}{$a[$a.count]}";`:                               "77",
		`add "z" to $w; $o = join($w, "");`:                                                                      "wz",
		`let $a = list(null, "b"); $o = "{$a[1].isEmpty}{$a[2]}";`:                                               "trueb",
		`let $add = add(1, 2); $o = "{$add}"; add (("q")) to $w; $o = $o + join($w, "");`:                        "3wq",
	} {
		in, w, _ := start(t, `let $w = list("w"); function f($t: text[]): text[] { add "f" to $t; return $t; }
function add($a: int, $b: int): int { return $a + $b; } on click in [Go] { let $o = ""; `+body+` [Out] = $o; }`, Options{})
		if err := in.Handle("W", "create", nil); err != nil {
			t.Fatal(err)
		}
		if err := in.Handle("Go", "click", nil); err != nil || w.props["out.value"] != want {
			t.Errorf("%s: %q, %v; want %q", body, w.props["out.value"], err, want)
		}
	}
}

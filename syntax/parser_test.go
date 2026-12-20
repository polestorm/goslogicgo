package syntax

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func codes(errs []*Error) string {
	var c []string
	for _, e := range errs {
		c = append(c, strings.TrimPrefix(e.Code, "syntax."))
	}
	return strings.Join(c, " ")
}

const window = "form [W] for @T as $record;\n"

// TestErrors: każdy rodzaj pomyłki daje jeden błąd ze stałym kodem, a nie lawinę.
// REQ: SYN-002, SYN-003, API-004
func TestErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"ok", window + "on click in [B] { [A] = 1; }", ""},
		{"bare variable in let", window + "on click in [B] { let x = 1; }", "dollar"},
		{"bare name as value", window + "on click in [B] { [A] = total; }", "bare-name"},
		{"single quotes", window + "on click in [B] { [A] = 'x'; }", "single-quote"},
		{"let without value", window + "on click in [B] { let $x; }", "let-needs-value"},
		{"missing semicolon", window + "on click in [B] { [A] = 1 [C] = 2; }", "unexpected"},
		{"assignment in condition", window + "on click in [B] { if [A] = 1 { save; } }", "unexpected"},
		{"unused value", window + "on click in [B] { [A] + 1; }", "not-statement"},
		{"bad target", window + "on click in [B] { 1 = [A]; }", "bad-target"},
		{"command at top level", window + "[A] = 1;", "outside-block"},
		{"rules hold assignments", window + "rules { save; }", "rule-not-assignment"},
		{"rules in without as", window + "rules in [L] { }", "unexpected"},
		{"unknown action", window + "before print { }", "unknown-action"},
		{"unknown type", "function f($a: number): int { return 1; }", "unknown-type"},
		{"cond expr without else", window + "rules { [A] = if [B] { 1 }; }", "else-required"},
		{"as without block", window + "on click in [B] { new [F] as $x; }", "as-needs-block"},
		{"open as without block", window + "on click in [B] { open [F](1) as $x; }", "as-needs-block"},
		{"window parameters are gone", "form [W]($a: int);", "unexpected"},
		{"open with block", window + "on click in [B] { open [F](1, \"a\") readonly as $w { $w.A = 1; } let $r = open [G] as $w { $w.B = 2; }; }", ""},
		{"row type", "function f($c: @Customers, $n: int): @Customers { return $c; }", ""},
		{"loop over controls", window + "on click in [B] { for $e in [Box].edit { $e.value = null; } for $c in [Box].* { $c.enabled = false; } }", ""},
		{"star outside a loop", window + "on click in [B] { [A] = [Box].*; }", "unexpected"},
		{"sql verb", window + "on click in [B] { let $x = sql(drop table T); }", "sql-verb"},
		{"sql not closed", window + "on click in [B] { let $x = sql(select 1; }", "unterminated"},
		{"string not closed", window + "on click in [B] { fail \"abc; }\n", "unterminated unexpected"},
		{"comment not closed", window + "/* abc", "unterminated"},
		{"bad character", window + "on click in [B] { [A] = 1 # 2; }", "bad-char unexpected"},
		{"lone dollar", window + "on click in [B] { [A] = $ ; }", "bad-char unexpected"},
		{"two form lines", window + "form [X];", "misplaced"},
		{"shared file with handler", "function f(): int { return 1; }\non click in [B] { }", "misplaced"},
		{"window file with start", window + "start [W];", "misplaced"},
		{"bad insertion", window + "on click in [B] { fail \"a {1 +} b\"; }", "unexpected"},
		{"empty insertion", window + "on click in [B] { fail \"a {} b\"; }", "unexpected"},
		{"one error per statement", window + "on click in [B] { [A] = = = ; [C] = ) ) ; }", "unexpected unexpected"},
		{"recovery after block", window + "on click in [B] { if { [A] = 1; } [C] = x; }", "unexpected bare-name"},
	}
	for _, c := range cases {
		_, errs := Parse([]byte(c.src), Options{})
		if got := codes(errs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
			for _, e := range errs {
				t.Logf("  %v", e)
			}
		}
	}
}

// TestForeignFile: plik, który nie jest slogic, dostaje jeden błąd, niezależnie od długości (ADR 0002 pkt 4).
// REQ: SYN-004
func TestForeignFile(t *testing.T) {
	for _, src := range []string{
		"", "   \n", "<?xml version=\"1.0\"?>\n<a><b/></a>", "program P;\nbegin\n  writeln('x');\nend.",
		"#include <stdio.h>\nint main() { return 0; }", "package main\nfunc main() {}", "\x00\x01\x02\xff\xfe",
		strings.Repeat("{ ] ) ' # ", 1000),
	} {
		_, errs := Parse([]byte(src), Options{})
		if len(errs) != 1 || errs[0].Code != ErrNotSlogic {
			t.Errorf("%.20q: got %s", src, codes(errs))
		}
	}
}

// TestErrorLimit: po limicie błędów czytanie się kończy, a ostatni wpis mówi o limicie; limit da się zmienić.
// REQ: SYN-005
func TestErrorLimit(t *testing.T) {
	src := window + "on click in [B] {" + strings.Repeat(" [A] = ;", 100) + " }"
	for _, c := range []struct{ max, want int }{{0, DefaultMaxErrors}, {2, 2}, {50, 50}, {100, 100}, {500, 100}} {
		_, errs := Parse([]byte(src), Options{MaxErrors: c.max})
		n := len(errs)
		limited := n > 0 && errs[n-1].Code == ErrTooManyErrors
		if limited {
			n--
		}
		if n != c.want || limited != (c.want < 100) {
			t.Errorf("max %d: %d errors, limit note %v", c.max, n, limited)
		}
	}
}

// TestPositions: błąd wskazuje wiersz i kolumnę w znakach, także wewnątrz wstawki w napisie.
// REQ: API-004
func TestPositions(t *testing.T) {
	cases := []struct {
		src       string
		line, col int
	}{
		{window + "on click in [B] {\n    [Ą] = żółw;\n}", 3, 11},
		{window + "on click in [B] {\n    fail \"ąę {$a + b} x\";\n}", 3, 20},
		{window + "on click in [B] {\n    [A] = 1 # 2;\n}", 3, 13},
	}
	for _, c := range cases {
		_, errs := Parse([]byte(c.src), Options{})
		if len(errs) == 0 || errs[0].Pos.Line != c.line || errs[0].Pos.Col != c.col {
			t.Errorf("%q: got %v, want %d:%d", c.src, errs, c.line, c.col)
		}
	}
}

// TestTree: drzewo oddaje to, co zapisano: wiązania, nazwy nadane przez as, zapytania z wartościami skryptu.
// REQ: SYN-006
func TestTree(t *testing.T) {
	src := `form [InvoiceForm] for @Invoices as $record;
detail [Lines] for @InvoiceLines;
grid [G] for sql(select Id, Name from Products where Price > [Min] and Name = 'a)b' and Id = $record.Id);
let $count = 0;
rules in [Lines] as $row { $row.Net = $row.Quantity * $row.Price + 1; }
on click in [Digits].button as $b { new [F] as $inv { $inv.A = "x {$b.caption} y"; } }
on click in [Box].* as $s { let $id = new [F]; open [F]($id) readonly; }
before save { if not [A].isSet or [B] == 1 and [C] ?? 2 > 1 { fail [A], "m"; } }
`
	file, errs := Parse([]byte(src), Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	form := file.Decls[0].(*FormDecl)
	if form.Name.Text != "InvoiceForm" || form.Source.Table.Text != "Invoices" || form.Record.Text != "record" {
		t.Errorf("form: %+v", form)
	}
	if d := file.Decls[1].(*BindDecl); !d.Detail || d.Name.Text != "Lines" {
		t.Errorf("detail: %+v", d)
	}
	q := file.Decls[2].(*BindDecl).Source.SQL
	if q.Verb != "select" || !strings.HasSuffix(q.Text, "$record.Id") || len(q.Refs) != 2 ||
		q.Refs[0].Name.Text != "Min" || !q.Refs[0].Form || q.Refs[1].Name.Text != "record" || q.Refs[1].Form {
		t.Errorf("sql: %+v", q)
	}
	rule := file.Decls[4].(*RulesDecl)
	if rule.In.Text != "Lines" || rule.Row.Text != "row" || len(rule.Rules) != 1 {
		t.Errorf("rules: %+v", rule)
	}
	if sum := rule.Rules[0].Value.(*BinaryExpr); sum.Op != "+" || sum.X.(*BinaryExpr).Op != "*" {
		t.Errorf("precedence: %+v", sum)
	}
	h := file.Decls[5].(*HandlerDecl)
	if h.Event.Text != "click" || h.In.Kind.Text != "button" || h.Arg.Text != "b" {
		t.Errorf("handler: %+v", h)
	}
	n := h.Body.Stmts[0].(*ExprStmt).X.(*NewExpr)
	parts := n.Body.Stmts[0].(*AssignStmt).Value.(*StringLit).Parts
	if n.As.Text != "inv" || len(parts) != 3 || parts[0].Text != "x " || parts[1].Expr == nil || parts[2].Text != " y" {
		t.Errorf("new: %+v %+v", n, parts)
	}
	if h := file.Decls[6].(*HandlerDecl); !h.In.All || !h.Body.Stmts[1].(*ExprStmt).X.(*OpenExpr).Readonly {
		t.Errorf("handler 2: %+v", h)
	}
	cond := file.Decls[7].(*HandlerDecl).Body.Stmts[0].(*IfStmt).Cond.(*BinaryExpr)
	if cond.Op != "or" || cond.X.(*UnaryExpr).Op != "not" || cond.Y.(*BinaryExpr).Op != "and" {
		t.Errorf("condition: %+v", cond)
	}
}

// TestKeywordCase: wielkość liter w słowach języka nie ma znaczenia (ADR 0001 pkt 67).
// REQ: SYN-007
func TestKeywordCase(t *testing.T) {
	_, errs := Parse([]byte("FORM [W] FOR @T AS $r;\nOn Click In [B] { IF [A] == 1 AND NOT [C] { Save; } }"), Options{})
	if len(errs) > 0 {
		t.Error(errs)
	}
}

// TestHostile: wrogie wejście kończy się błędem, nie paniką ani wyczerpaniem stosu; limit jest liczony
// w poziomach zagnieżdżenia, nie w czasie (ADR 0002 pkt 5).
// REQ: SAFE-003
func TestHostile(t *testing.T) {
	deep := func(open, close string, n int) string {
		return window + "on click in [B] { [A] = " + strings.Repeat(open, n) + "1" + strings.Repeat(close, n) + "; }"
	}
	for name, src := range map[string]string{
		"parens":  deep("(", ")", 100000),
		"minus":   deep("-", "", 100000),
		"not":     deep("not ", "", 100000),
		"blocks":  window + "on click in [B] " + strings.Repeat("{ if [A] ", 100000),
		"else if": window + "on click in [B] { if [A] { }" + strings.Repeat(" else if [A] { }", 100000) + " }",
		"strings": deep("\"{", "}\"", 1000),
		"sum":     window + "on click in [B] { [A] = 1" + strings.Repeat(" + 1", 100000) + "; }",
		"dots":    window + "on click in [B] { [A] = $a" + strings.Repeat(".b", 100000) + "; }",
	} {
		_, errs := Parse([]byte(src), Options{})
		if got := codes(errs); got != "too-deep" {
			t.Errorf("%s: got %.80q, want too-deep", name, got)
		}
	}
}

// TestTruncated: każdy początek każdego przykładu czyta się bez paniki i dwa razy daje to samo.
// REQ: SAFE-003, DET-001
func TestTruncated(t *testing.T) {
	files, _ := filepath.Glob("../examples/*/*.slogic")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i <= len(src); i += 7 {
			_, a := Parse(src[:i], Options{})
			_, b := Parse(src[:i], Options{})
			if codes(a) != codes(b) {
				t.Fatalf("%s[:%d]: two runs differ", f, i)
			}
		}
	}
}

// FuzzParse: dowolne wejście kończy się drzewem i listą błędów w granicach limitu.
// REQ: SAFE-003
func FuzzParse(f *testing.F) {
	files, _ := filepath.Glob("../examples/*/*.slogic")
	for _, name := range files {
		if src, err := os.ReadFile(name); err == nil {
			f.Add(src)
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		file, errs := Parse(src, Options{})
		if file == nil || len(errs) > DefaultMaxErrors+1 {
			t.Fatalf("file %v, %d errors", file, len(errs))
		}
		for _, e := range errs {
			if e.Code == "" || e.Msg == "" || e.Pos.Line < 1 || e.Pos.Col < 1 {
				t.Fatalf("incomplete error %+v", e)
			}
		}
	})
}

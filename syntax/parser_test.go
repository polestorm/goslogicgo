package syntax

import (
	"fmt"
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

// TestErrors: every kind of mistake gives one error with a stable code, not an avalanche.
// REQ: SYN-002, SYN-003, SYN-008, API-004
func TestErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"ok", window + "on click in [B] { [A] = 1; }", ""},
		{"bare variable in let", window + "on click in [B] { let x = 1; }", "dollar"},
		{"bare name as value", window + "on click in [B] { [A] = total; }", "bare-name"},
		{"single quotes", window + "on click in [B] { [A] = 'x'; }", "single-quote"},
		{"break outside a loop", window + "on click in [B] { break; }", "outside-loop"},
		{"continue in a window block", window + "on click in [B] { while true { new [F] as $w { continue; } } }", "outside-loop"},
		{"loop without to", window + "on click in [B] { for $i = 1 { } }", "unexpected"},
		{"add without to", window + "on click in [B] { add 1; }", "unexpected"},
		{"add with braces in the value", window + "on click in [B] { add (if $a { 1 } else { 2 }) + if $b { 3 } else { 4 } to $l; }", ""},
		{"field after a window block", window + "on click in [B] { open [F] as $w { $w.x = 1; } [A] = 2; new [F] as $w { } [A] = 3; }", ""},
		{"brace in a text inside insertions", window + `on click in [B] { $a = "x {f("y {g("}")}")}"; }`, ""},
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
		{"quoted column", window + "on click in [B] { let $n = $row.\"Count\" + [CustomerId].\"Value\"; $record.\"Old\" = 1; }", ""},
		{"quoted text after dot", window + "on click in [B] { let $n = $row.\"two words\"; }", "unexpected"},
		{"loop over controls", window + "on click in [B] { for $e in [Box].edit { $e.value = null; } for $c in [Box].* { $c.enabled = false; } }", ""},
		{"star outside a loop", window + "on click in [B] { [A] = [Box].*; }", "unexpected"},
		{"sql verb", window + "on click in [B] { let $x = sql(grant all); }", "sql-verb"},
		{"sql comment", window + "on click in [B] { let $x = sql(select Id -- it's ( a comment\n from T); let $y = 1 -- 2; }", "sql-comment"},
		{"language comment in sql", window + "on click in [B] { let $x = sql(select Id // it's ( a comment\n from T where Id = 1 - -2); }", ""},
		{"expression statement in rules", window + "rules { [A] + 1; }", "not-statement"},
		{"replacement character is a character", window + "on click in [B] { [A] = \"\uFFFD\"; }", ""},
		{"replacement character outside a text", window + "on click in [B] { [A] = \uFFFD; }", "bad-char unexpected"},
		{"invalid byte in a text", window + "on click in [B] { [A] = \"a\xff b\"; }", "bad-char"},
		{"invalid byte in a comment", window + "// \xff\n", "bad-char"},
		{"invalid bytes reported once", window + "on click in [B] { [A] = \"\xff\xfe\"; } // \xff", "bad-char"},
		{"long chain in sql", window + "on click in [B] { let $x = sql(select a from T where a = $r" + strings.Repeat(".b", 6000) + "); }", "too-deep"},
		{"sql not closed", window + "on click in [B] { let $x = sql(select 1; }", "unterminated"},
		{"string not closed", window + "on click in [B] { fail \"abc; }\n", "unterminated unexpected"},
		{"comment not closed", window + "/* abc", "unterminated"},
		{"bad character", window + "on click in [B] { [A] = 1 # 2; }", "bad-char unexpected"},
		{"lone dollar", window + "on click in [B] { [A] = $ ; }", "bad-char unexpected"},
		{"two form lines", window + "form [X];", "misplaced"},
		{"shared file with handler", "function f(): int { return 1; }\non click in [B] { }", "misplaced"},
		{"window file with start", window + "start [W];", "misplaced"},
		{"window file with runmode", window + "runmode window;", "misplaced"},
		{"window file with language", window + "language pl;", "misplaced"},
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

// TestForeignFile: a file that is not slogic gets one error, whatever its length (ADR 0002 point 4).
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

// TestErrorLimit: after the limit of errors reading stops, and the last entry tells about the limit; the limit can be
// changed.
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

// TestPositions: an error points to the line and the column in characters, also inside an insertion in a text.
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

// TestTree: the tree holds what was written: bindings, names given by as, queries with values of the script.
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

// TestKeywordCase: the case of letters in the words of the language does not matter (ADR 0001 point 67).
// TestAsk: a question with options in any order gets into the tree, and mistakes in the options give one error.
// REQ: SYN-010
func TestAsk(t *testing.T) {
	src := window + `on click in [B] {
    if ask "Delete {[A]}?" { delete; }
    let $a = ask "Close?" answers okcancel;
    let $b = ASK "Drop?" skip no "Keep" yes "Drop";
    let $c = not ask "x" and true;
}`
	file, errs := Parse([]byte(src), Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	body := file.Decls[1].(*HandlerDecl).Body.Stmts
	first := body[0].(*IfStmt).Cond.(*AskExpr)
	if len(first.Text.Parts) != 3 || first.Answers.Text != "" || first.Yes != nil || first.No != nil || first.Skip {
		t.Errorf("plain question: %+v", first)
	}
	if x := body[1].(*LetStmt).Value.(*AskExpr); x.Answers.Text != "okcancel" || x.Skip {
		t.Errorf("answers: %+v", x)
	}
	if x := body[2].(*LetStmt).Value.(*AskExpr); !x.Skip || x.Yes.Parts[0].Text != "Drop" || x.No.Parts[0].Text != "Keep" {
		t.Errorf("own texts: %+v", x)
	}
	// ask binds tighter than the operators: (not (ask "x")) and true
	if _, binary := body[3].(*LetStmt).Value.(*BinaryExpr); !binary {
		t.Errorf("ask took the rest of the expression: %T", body[3].(*LetStmt).Value)
	}
	cases := []struct{ name, body, want string }{
		{"question is a text", `let $a = ask $q;`, "unexpected"},
		{"unknown pair", `let $a = ask "x" answers maybe;`, "unexpected"},
		{"answer is a text", `let $a = ask "x" yes 1;`, "unexpected"},
		{"option twice", `let $a = ask "x" skip skip;`, "unexpected"},
		{"unused answer", `ask "x";`, "not-statement"},
	}
	for _, c := range cases {
		_, errs := Parse([]byte(window+"on click in [B] { "+c.body+" }"), Options{})
		if got := codes(errs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// REQ: SYN-007
func TestKeywordCase(t *testing.T) {
	_, errs := Parse([]byte("FORM [W] FOR @T AS $r;\nOn Click In [B] { IF [A] == 1 AND NOT [C] { Save; } }"), Options{})
	if len(errs) > 0 {
		t.Error(errs)
	}
}

// TestHostile: hostile input ends with an error, not with a panic or an exhausted stack; the limit is counted in levels
// of nesting, not in time (ADR 0002 point 5).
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

// TestTruncated: every beginning of every example reads without a panic and gives the same twice.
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

// FuzzParse: any input ends with a tree and a list of errors within the limit.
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

func query(t *testing.T, sql string) (Query, []*Error) {
	t.Helper()
	file, errs := Parse([]byte(window+"on click in [B] { let $x = sql("+sql+"); }"), Options{})
	if len(errs) > 0 {
		return nil, errs
	}
	return file.Decls[1].(*HandlerDecl).Body.Stmts[0].(*LetStmt).Value.(*SQLExpr).Query, nil
}

// TestSQLScope: the constructs in scope (ADR 0001 points 74, 88, 90, 91, 95) read without an error.
// REQ: SQL-001, SQL-007
func TestSQLScope(t *testing.T) {
	for _, sql := range []string{
		"select 1",
		"select \"Order\", o.\"Group\", \"Items\".Name from \"Items\" o join \"Select\" as \"s\" on \"s\".Id = o.\"From\" where \"Group\".isEmpty and \"Order\" = $row.\"Count\" order by \"Order\"",
		"insert into \"Table\" (\"Order\", Name) values (1, 'x')",
		"update \"Table\" set \"Order\" = 2 where \"Group\" = 1",
		"select * from Products",
		"select p.*, c.Name from Products p join Categories c on c.Id = p.CategoryId",
		"select distinct City as Town, count(*) Total from Customers group by City having count(*) > 1 order by City desc, 2 limit 10",
		"select a from T inner join U on U.Id = T.UId left join V on V.Id = T.VId left outer join W as w on w.Id = T.WId",
		"select a from T where a = 1 and b <> 2 and c != 3 and d < 4 and e <= 5 and f > 6 and g >= 7 or not h = 8",
		"select a from T where a like 'x%' and b not like '%y' and c in (1, 2, $v) and d not in (select Id from U)",
		"select a from T where a between 1 and 5 and b not between $lo and [Hi] and c is null and d is not null",
		"select a from T where a.isEmpty and t.b.isSet and [Search].isEmpty and $row.Name.isSet",
		"select (select max(Price) from Products p where p.CategoryId = c.Id) as Top from Categories c",
		"select case when a > 1 then 'x' when a < 0 then 'y' else 'it''s' end from T",
		"select coalesce(a, b, 0), nullif(a, 0), upper(n), lower(n), trim(n), length(n), replace(n, 'a', 'b') from T",
		"select substring(n from 1 for 3), substring(n from 2), abs(a), round(a), round(a, 2), div(a, 2), mod(a, 2), -a + 1 * (b - 2) / 3 from T",
		"select current_date, current_timestamp, today(), year(d), month(d), day(d), extract(year from d) from T",
		"select addDays(d, 30), addMonths(d, 1), addYears(d, 1), daysBetween(d, current_date) from T",
		"select cast(a as text), cast(b as decimal(12,2)), count(distinct a), sum(a), min(a), max(a), avg(a) from T",
		"select First, Last, Next, Open, Close, Form, Value, Number from T where New = true and Save = false",
		"select a || ' ' || b from T where a || b = 'x'",
		"insert into Counters (Series, Period, Value) values ($series, $period, 1)",
		"select Name from Customers c where exists (select 1 from Orders o where o.CustomerId = c.Id) and not exists (select 1 from Log)",
		"update Counters set Value = $current + 1, Series = upper(Series) where Series = $series",
		"update T set a = 1 where true",
		"delete from T where Id = [Id]",
		"delete from T where true",
	} {
		if _, errs := query(t, sql); len(errs) > 0 {
			t.Errorf("%s\n  %v", sql, errs)
		}
	}
}

// TestSQLErrors: a construct out of scope gives an error with its name, and a mistake in a query gives one error.
// REQ: SQL-002, SQL-003, SQL-005, SQL-006
func TestSQLErrors(t *testing.T) {
	cases := []struct{ sql, code, text string }{
		{"select a from T union select a from U", "sql.out-of-scope", "union"},
		{"select a from T intersect select a from U", "sql.out-of-scope", "intersect"},
		{"select a from T except select a from U", "sql.out-of-scope", "except"},
		{"with x as (select 1) select * from x", "sql.out-of-scope", "with"},
		{"select sum(a) over (partition by b) from T", "sql.out-of-scope", "window functions"},
		{"insert into T (a) select a from U", "sql.out-of-scope", "insert … select"},
		{"select a from T right join U on U.Id = T.Id", "sql.out-of-scope", "right join"},
		{"select a from T full join U on U.Id = T.Id", "sql.out-of-scope", "full join"},
		{"select a from T cross join U", "sql.out-of-scope", "cross join"},
		{"select a from T, U", "sql.out-of-scope", "list of tables"},
		{"select a from T join U using (Id)", "sql.out-of-scope", "using"},
		{"insert into T values (1, 2)", "sql.columns-required", "insert into T (Column"},
		{"select a from T where exists (1)", "sql.unexpected", "select"},
		{"select a from T limit 10 offset 5", "sql.out-of-scope", "offset"},
		{"select a from T limit 5, 10", "sql.out-of-scope", "offset"},
		{"select case a when 1 then 2 end from T", "sql.out-of-scope", "case with a value"},
		{"insert into T (a) values (1), (2)", "sql.out-of-scope", "several rows"},
		{"replace into T (a) values (1)", "sql.out-of-scope", "replace"},
		{"drop table T", "sql.out-of-scope", "change the schema"},
		{"select a from T where a like 'x' escape '!'", "sql.out-of-scope", "escape"},
		{"select regexp_replace(a, 'x', 'y') from T", "sql.unknown-function", "regexp_replace"},
		{"select round(a, 1, 2) from T", "sql.unexpected", "1 to 2 values"},
		{"select nullif(a) from T", "sql.unexpected", "2 values"},
		{"select a from T where a == 1", "sql.unexpected", "equality is written ="},
		{"select a from T where a = \"x y\"", "sql.unexpected", "single quotes"},
		{"select a from T where a = \"\"", "sql.unexpected", "single quotes"},
		{"select a from @T", "sql.unexpected", "without @"},
		{"select a from T where", "sql.unexpected", "the end of the query"},
		{"select from T", "sql.unexpected", "expected a value"},
		{"select a from T where a = 1 2", "sql.unexpected", "the end of the query"},
		{"select a from T join U", "sql.unexpected", "\"on\""},
		{"update T a = 1", "sql.unexpected", "\"set\""},
		{"select cast(a as number) from T", "syntax.unknown-type", "cast"},
		{"select t.a.b from T", "sql.unexpected", "operator"},
		{"update T set a = 1", "sql.where-required", "update needs where"},
		{"delete from T", "sql.where-required", "where true"},
		{"", "syntax.sql-verb", "starts with"},
	}
	for _, c := range cases {
		_, errs := query(t, c.sql)
		if len(errs) != 1 || errs[0].Code != c.code || !strings.Contains(errs[0].Msg, c.text) {
			t.Errorf("%s\n  got %v\n  want %s … %s", c.sql, errs, c.code, c.text)
		}
	}
}

// TestSQLTree: the tree of a query holds the precedence of operators, the values from the script and slogic's own
// additions.
// REQ: SQL-004
func TestSQLTree(t *testing.T) {
	q, errs := query(t, `select i.Id, c.Name as Customer, extract(year from i.IssueDate) Y
		from Invoices i join Customers c on c.Id = i.CustomerId
		where i.PaidDate.isEmpty and not [OnlyUnpaid] or i.Total > $row.Limit + 1 * 2 and c.Name like '%' || [Search] || '%'`)
	if errs != nil {
		t.Fatal(errs)
	}
	s := q.(*SelectQuery)
	if len(s.Items) != 3 || s.Items[1].Alias.Text != "Customer" || s.Items[2].Alias.Text != "Y" ||
		s.Items[2].Expr.(*SQLCall).Func != "year" || s.From.Alias.Text != "i" || len(s.Joins) != 1 || s.Joins[0].Left {
		t.Errorf("select: %+v", s)
	}
	or := s.Where.(*SQLBinary)
	if or.Op != "or" {
		t.Fatalf("where: %+v", or)
	}
	left := or.X.(*SQLBinary)
	if e := left.X.(*SQLEmpty); left.Op != "and" || e.Set || e.Column.Table.Text != "i" || e.Column.Name.Text != "PaidDate" {
		t.Errorf("isEmpty: %+v", left)
	}
	if v := left.Y.(*SQLUnary).X.(*SQLValue).Expr.(*FormRef); v.Name.Text != "OnlyUnpaid" {
		t.Errorf("form value: %+v", v)
	}
	right := or.Y.(*SQLBinary)
	gt := right.X.(*SQLBinary)
	sum := gt.Y.(*SQLBinary)
	if gt.Op != ">" || sum.Op != "+" || sum.Y.(*SQLBinary).Op != "*" ||
		sum.X.(*SQLValue).Expr.(*MemberExpr).Name.Text != "Limit" {
		t.Errorf("precedence: %+v", gt)
	}
	like := right.Y.(*SQLLike)
	if cat := like.Pattern.(*SQLBinary); cat.Op != "||" || cat.Y.(*SQLLiteral).Text != "%" {
		t.Errorf("like: %+v", like)
	}
}

// TestSQLHostile: a deeply nested query ends with an error, not with an exhausted stack.
// REQ: SAFE-003
func TestSQLHostile(t *testing.T) {
	for name, sql := range map[string]string{
		"parens":     "select " + strings.Repeat("(", 50000) + "1" + strings.Repeat(")", 50000),
		"subqueries": "select " + strings.Repeat("(select ", 50000) + "1" + strings.Repeat(")", 50000),
		"not":        "select 1 from T where " + strings.Repeat("not ", 50000) + "a",
		"minus":      "select " + strings.Repeat("- ", 50000) + "1", // with spaces: two minus signs side by side are a comment
		"case":       "select " + strings.Repeat("case when ", 50000) + "1",
		"sum":        "select 1" + strings.Repeat(" + 1", 50000),
		"or":         "select 1 from T where a" + strings.Repeat(" or a", 50000),
	} {
		if _, errs := query(t, sql); codes(errs) != "too-deep" {
			t.Errorf("%s: got %.80s", name, codes(errs))
		}
	}
}

// REQ: SYN-009
func TestLanguageWordAsFunctionName(t *testing.T) {
	_, errs := Parse([]byte("function Next($a: int): int { return $a; }"), Options{})
	if len(errs) != 1 || !strings.Contains(errs[0].Msg, `"Next" is a word of the language`) {
		t.Errorf("got %v", errs)
	}
}

// Two minus signs in sql( … ) are an error, not a silent subtraction of a negative number; outside a query they are
// still two minus signs.
//
// REQ: SYN-011
func TestSQLComment(t *testing.T) {
	toks, errs := Tokens([]byte("let $x = sql(select Id -- note\n from T) - sql(select 1); let $y = 1 -- 2;"), false, 0)
	if codes(errs) != "sql-comment" || errs[0].Pos.Col != 24 {
		t.Fatalf("errors: %v", errs)
	}
	minus, note := 0, false
	for _, tok := range toks {
		if tok.Kind == Minus {
			minus++
		}
		note = note || tok.Text == "note"
	}
	if note || minus != 3 {
		t.Errorf("%d minus tokens (want 3), the comment is read: %v", minus, note)
	}
}

// A library line stands in the program file, also as the first one; a library in Pascal is still not a slogic file.
//
// REQ: LIB-003
func TestLibraryLine(t *testing.T) {
	for _, src := range []string{"library barcode;\nlibrary sign;\nstart [W];", "library barcode;", "start [W];\nlibrary barcode;",
		"library a from \"example.com/a\" version \"v1.0.0\";", "library a from \"./a\";\nbinary \"x\";", "binary \"x\";"} {
		f, errs := Parse([]byte(src), Options{})
		if len(errs) > 0 || f.Kind != AppFile {
			t.Errorf("%q: %v, kind %v", src, errs, f.Kind)
		}
	}
	for src, code := range map[string]string{
		"library Foo;\nuses SysUtils;\nbegin end.": ErrNotSlogic,
		"start [W];\nlibrary barcode":              ErrUnexpected,
		"start [W];\nlibrary open;":                ErrUnexpected,
		"form [W];\nlibrary barcode;":              ErrMisplaced,
	} {
		if _, errs := Parse([]byte(src), Options{}); len(errs) != 1 || errs[0].Code != code {
			t.Errorf("%q: %v, want %s", src, errs, code)
		}
	}
	// the word is not reserved, and file is a type that cast does not convert to
	if _, errs := Parse([]byte("function library($f: file): text { return $f.name; }"), Options{}); len(errs) > 0 {
		t.Error(errs)
	}
	if _, errs := Parse([]byte("function f() { let $x = sql(select cast(A as file) from T); }"), Options{}); len(errs) != 1 || errs[0].Code != ErrUnknownType {
		t.Error(errs)
	}
}

// TestNewWords: the words of loops and arrays start a statement only in their place, so functions of these names from
// older programs still work.
// REQ: SYN-012
func TestNewWords(t *testing.T) {
	tree, errs := Parse([]byte(`function add($a: int): int { return $a; }
function break() { }
function continue($to: int, $step: int) { }
function g($a: text[]): decimal[] {
  add(1); break(); continue(1, 2); add (1) to $a; add ($a + 1) * 2 to $a; add f(1, 2) to $a;
  for $i = 1 to 10 step 2 { break; }
  let $n: int[];
}
`), Options{})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	body := tree.Decls[3].(*FuncDecl).Body.Stmts
	want := []string{"*syntax.ExprStmt", "*syntax.ExprStmt", "*syntax.ExprStmt", "*syntax.AddStmt", "*syntax.AddStmt", "*syntax.AddStmt", "*syntax.CountStmt", "*syntax.LetStmt"}
	for i, s := range body {
		if got := fmt.Sprintf("%T", s); i >= len(want) || got != want[i] {
			t.Errorf("statement %d is %s", i+1, got)
		}
	}
}

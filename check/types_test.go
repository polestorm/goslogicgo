package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/form"
)

const typesSchema = `schema for sqlite;
create table Customers (Id int primary key auto, Name text not null, City text, "Count" int);
create table Orders (Id int primary key auto, CustomerId int not null references Customers, Total decimal(12,2),
    Paid bool, Day date, Qty int);
create table Lines (Id int primary key auto, OrderId int not null references Orders on delete cascade,
    Price decimal(12,2), Qty int);
create table Free (Id int primary key, A int);
create table NoKey (A int, B text);
create table Two (Id int primary key, O1 int references Orders, O2 int references Orders);
`

// typesProgram: a window W on the table Orders with a grid Lines, and a window F on the table Customers that gives an
// int.
func typesProgram(header, body string) fstest.MapFS {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	if header == "" {
		header = "form [W] for @Orders as $rec;\ndetail [Lines] for @Lines;\n"
	}
	return fstest.MapFS{
		"app.slogic":  file("database \"x\" schema \"schema.sql\";\nstart [W];\n"),
		"schema.sql":  file(typesSchema),
		"W.sform.xml": file("<form/>"), "W.slogic": file(header + body + "\n"),
		"F.sform.xml": file("<form/>"), "F.slogic": file("form [F] for @Customers as $c;\nafter save { close $c.Id; }\n"),
		"Lib.slogic": file("function twice($n: int): int { return $n * 2; }\n" +
			"function note($t: text) { sql(insert into Free (Id, A) values (1, 2)); }\n" +
			"function pick(): int { let $id = new [F]; return $id ?? 0; }\n"),
	}
}

func typeCodes(t *testing.T, fsys fstest.MapFS) string {
	t.Helper()
	problems, err := Program(fsys, Options{Forms: testForm})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range problems {
		out = append(out, p.Code)
	}
	return strings.Join(out, " ")
}

// acceptedBodies: correct contents of the window W of typesProgram; they are also seeds of FuzzCompile.
var acceptedBodies = map[string]string{
	"numbers":    `on click in [Save] { let $n = 1; $n = $n + 2; let $d: decimal = $n; $d = $d / 3; let $t = "a {$n}"; let $b = $n > 1 and not [Name].isEmpty; if $b { } let $x: int = null; let $i = round($d) + div(7, 2) + mod($n, 2); let $w = -$d * 2; }`,
	"record":     `on click in [Save] { let $a = $rec.Total + 1; let $c = [CustomerId].City; let $q = [CustomerId]."Count"; [Name] = $c ?? "x"; let $r = @Customers($rec.CustomerId).Name; $rec.Day = today(); let $p = $rec.Paid or $rec.Day.isEmpty; }`,
	"loops":      `on click in [Save] { for $l in [Lines] { let $p = $l.Price * $l.Qty; $l.A = 1; } for $r in sql(select Id, Name from Customers) { [Name] = $r.Name; } let $cnt = sql(select count(*) from Customers); $cnt = $cnt + 1; for $e in [Box].edit { $e.value = null; } for $c in [Box].* { let $n = $c.caption; } let $k = 0; while $k < 3 { $k = $k + 1; } }`,
	"messages":   `on click in [Save] { save; message "Saved {$rec.Total}"; message warning "Low" title "Stock" ok "Got it" skip; } before save { let $a = ask error "Go on?" title "T" answers yesnocancel; if $a.isEmpty { fail "no"; } if ask info "x" yes "A" no "B" cancel "C" skip { } }`,
	"window":     `on click in [Save] { let $id = new [F]; if $id.isSet { [CustomerId] = $id; } new [F] as $w { $w.Name = "x"; $w.City = [Name]; } open [F](1) as $w { $w.Name = "y"; } }`,
	"functions":  `function f($a: int, $c: @Customers): decimal { if $a > 0 { return $a; } else { return $c.Id / 2; } } function g() { fail "x"; } on click in [Save] { let $v = f(1, @Customers(1)) + Lib.twice(2); g(); Lib.note("a"); }`,
	"rules":      `rules { [Net] = 1; [Name].visible = [Net] > 0; } rules in [Lines] as $row { $row.A = $row.Price * $row.Qty; }`,
	"order":      `on click in [Save] { let $id = new [F]; let $p = Lib.pick(); open [F]; sql(delete from Free where Id = 1); save; }`,
	"senders":    `on change in [Lines] as $row { $row.A = $row.Qty; } on change in [Name] as $s { let $v = $s.value; } on click in [Box].* as $b { if $b == [Save] { let $n = $b.caption; } } before delete in [Lines] as $row { if $row.Qty > 0 { fail [Name], "no {$row.Qty}"; } }`,
	"dates":      `on click in [Save] { let $d = addDays($rec.Day, 3); let $n = daysBetween($d, today()) + year($d); let $c = if $n > 0 { 1 } else { 2.5 }; let $late = $d < today(); }`,
	"writes":     `on click in [Save] { let $n = 2; sql(insert into Orders (CustomerId, Total, Paid, Day, Qty) values ([CustomerId], $n, true, '2026-01-31', $n * 2)); sql(update Orders set Total = Total + 1, Qty = Qty * 2, Day = null, Paid = Qty > 1 where Id = $rec.Id); sql(update Lines set Price = round(Price * 1.1, 2) where OrderId = $rec.Id); }`,
	"fill":       `on click in [Save] { fill [Box] from sql(select Name from Customers where Id = 1); fill [W] from sql(select Id as CustomerId, Name from Customers where Id = 1); fill matching [Box] from @Customers(1); fill matching [W] from sql(select * from Customers where Id = 1); } on change in [Lines] as $row { fill $row from sql(select Price, Qty from Lines where Id = 1); fill matching $row from @Orders(1); }`,
	"earlier":    `rules { [Name].visible = [CustomerId].changed; } on change in [CustomerId] as $s { if $s.changed and ($rec.Total).old > 5 { [CustomerId] = [CustomerId].old; } let $d = $rec.Day.old; if $d.isSet or $rec.Paid.old { $rec.Total = $rec.Total.old * 1.1; } for $l in ([Lines]) { } }`,
	"window var": `let $total: decimal = 0; rules { [Net] = $total; } on click in [Save] { $total = $total + 1; }`,
}

// TestTypesAccepted: correct programs give no remark; the check reports only what it is certain of.
// REQ: TYPE-001
func TestTypesAccepted(t *testing.T) {
	for name, body := range acceptedBodies {
		if got := typeCodes(t, typesProgram("", body)); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	// a window without a database and without a form reader: unknown types give no remarks
	problems, _ := Program(fstest.MapFS{
		"C.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
		"C.slogic":    &fstest.MapFile{Data: []byte("form [C];\nrules { [Vat] = round(([Net] ?? 0) * ([Rate] ?? 23) / 100, 2); }\non click in [Clear] { [Net] = null; if [Flag] { [Note] = \"x\"; } }\n")},
	}, Options{})
	if len(problems) != 0 {
		t.Errorf("without forms: %v", problems)
	}
}

// TestTypes: mistakes in types, variables, functions, windows and rules give an error with a stable code.
// REQ: TYPE-002, TYPE-003, TYPE-004, TYPE-005, TYPE-006, TYPE-007, TYPE-011, TYPE-012, TYPE-021, TYPE-023, TYPE-024, TYPE-025, TYPE-026, TYPE-027, TYPE-028, TYPE-029
func TestTypes(t *testing.T) {
	// REQ: NAME-015
	for body, want := range map[string]string{"save;": "name.no-record", "first;": "name.no-record", "cancel;": ""} {
		if got := typeCodes(t, typesProgram("form [W];\n", "on click in [Save] { "+body+" }")); got != want {
			t.Errorf("%s in a window without a record: %q", body, got)
		}
	}
	block := func(s string) string { return "on click in [Save] { " + s + " }" }
	cases := []struct{ name, body, want string }{
		{"decimal into int", block(`let $n = 0; $n = $n + 1.5;`), "type.narrowing"},
		{"division into int", block(`let $n = 4; $n = $n / 2;`), "type.narrowing"},
		{"decimal column into int column", block(`$rec.Qty = $rec.Total;`), "type.narrowing"},
		{"number into text", block(`[Name] = 5;`), "type.mismatch"},
		{"text plus number", block(`let $t = "a" + 1;`), "type.mismatch"},
		{"text compared with number", block(`if [Name] == 1 { }`), "type.mismatch"},
		{"date plus number", block(`let $d = $rec.Day + 1;`), "type.mismatch"},
		{"logic on numbers", block(`let $b = 1 and 2;`), "type.mismatch"},
		{"not on a text", block(`let $b = not [Name];`), "type.mismatch"},
		{"branches of different types", block(`let $v = if true { 1 } else { "a" };`), "type.mismatch"},
		{"declared type", block(`let $t: text = 5;`), "type.mismatch"},
		{"built-in argument", block(`let $t = upper(5);`), "type.mismatch"},
		{"member of a number", block(`let $n = 1; let $m = $n.Foo;`), "type.mismatch"},
		{"value into a button", block(`[Save] = 1;`), "type.mismatch"},
		{"loop over a text", block(`for $x in [Name] { }`), "type.mismatch"},
		{"fill with a star", block(`fill [Box] from sql(select * from Customers where Id = 1);`), "type.fill"},
		{"fill from a table row without matching", block(`fill [Box] from @Customers(1);`), "type.fill"},
		{"fill with a column that has no field", block(`fill [Box] from sql(select Name, City from Customers where Id = 1);`), "type.fill"},
		{"fill with a field outside the group", block(`fill [Box] from sql(select Id as CustomerId from Customers where Id = 1);`), "type.fill"},
		{"fill into one control", block(`fill matching [Name] from @Customers(1);`), "type.fill"},
		{"fill from a number", block(`fill matching [Box] from 5;`), "type.fill"},
		{"fill with a column of another type", block(`fill [Box] from sql(select Id as Name from Customers where Id = 1);`), "type.mismatch"},
		{"fill a row with an unknown column", "on change in [Lines] as $row { fill $row from sql(select City from Customers where Id = 1); }", "type.fill"},
		{"fail with a number", block(`fail 5;`), "type.mismatch"},
		{"log with a number", block(`log 5;`), "type.mismatch"},
		{"log in rules", "rules { log \"x\"; }", "syntax.rule-not-assignment"},
		{"function named log", "function log() { }", "syntax.unexpected"},
		{"number as a condition", block(`if $rec.Qty { }`), "type.condition"},
		{"text as a while condition", block(`while [Name] { }`), "type.condition"},
		{"value into a row", block(`[Lines][0] = null;`), "type.row-number"},
		{"row by its number", block(`let $first = [Lines][0];`), "type.row-number"},
		{"column of a row by its number", block(`let $v = [Lines][0].Qty;`), "type.row-number"},
		{"value into a column of a row by its number", block(`[Lines][0].Qty = 1;`), "type.row-number"},
		{"row of a query by its number", block(`let $v = sql(select Id from Customers)[0];`), "type.row-number"},
		{"value into a row that is not kept", block(`@Customers(1).Name = "x";`), "type.mismatch"},
		{"value into the record a field points to", block(`[CustomerId].City = "x";`), "type.mismatch"},
		{"another record of the window", block(`$rec = @Orders(1);`), "type.mismatch"},
		{"rows kept in a variable", block(`let $x = [Lines]; for $r in $x { }`), "type.mismatch type.mismatch"},
		{"controls of a group kept in a variable", block(`let $x = [Box]; for $e in $x.edit { }`), "type.mismatch type.mismatch"},
		{"loop over a query that gives no rows", block(`for $r in sql(delete from Free where Id = 1) { }`), "type.mismatch"},
		{"count of a text", block(`let $n = $rec.CustomerId.count;`), "name.unknown-property"},
		{"column of a property", block(`let $n = [Name].visible.A;`), "type.mismatch"},
		{"value of a button", block(`let $x = [Save].isSet;`), "name.unknown-property"},
		{"value of a group", block(`let $x = [Box];`), "type.mismatch"},
		{"two controls compared", block(`let $x = [Save] == [Box];`), "type.mismatch type.mismatch"},
		{"count of a field in a variable", block(`for $e in [Box].edit { let $x = $e.count; }`), "name.unknown-property"},
		{"count of a query", block(`let $x = sql(select Id from Free).count;`), "name.unknown-property"},
		{"column of a counted value", block(`let $x = sql(select count(*) from Free).A;`), "type.mismatch"},
		{"loop over a property", block(`for $x in [Name].caption { }`), "type.mismatch"},
		{"fill the record", block(`fill matching $rec from @Customers(1);`), "type.fill"},
		{"fill a row nobody holds", block(`fill matching @Customers(1) from @Customers(2);`), "type.fill"},
		{"fill from a grid", block(`fill matching [Box] from [Lines];`), "type.fill"},
		{"close in a function", `function f() { close; }`, "type.close"},
		{"delete in a function", `function f() { delete; }`, "type.close"},
		{"save in a function", `function f() { save; }`, ""},
		{"save in a function that meets close", `function f() { save; } after save { if true { close; } }`, "type.close"},
		{"array of two types", block(`let $a = list(1, "a");`), "type.mismatch"},
		{"empty array without a type", block(`let $a = list();`), "type.null-needs-type"},
		{"array that is null", block(`let $a: text[] = null;`), "type.mismatch"},
		{"null into an array", block(`let $a: text[]; $a = null;`), "type.mismatch"},
		{"array of whole numbers and a decimal", block(`let $a = repeated(0, 12); $a[1] = 1.5;`), "type.narrowing"},
		{"decimal array into a whole one", block(`let $a: int[] = list(1.5);`), "type.mismatch"},
		{"text added to numbers", block(`let $a = list(1); add "x" to $a;`), "type.mismatch"},
		{"add to a number", block(`let $n = 1; add 1 to $n;`), "type.mismatch"},
		{"add to a field", block(`add 1 to [Net];`), "type.mismatch"},
		{"element 0", block(`let $a = list(1); let $x = $a[0];`), "type.index"},
		{"element with a text number", block(`let $a = list(1); let $x = $a["1"];`), "type.mismatch"},
		{"element of a number", block(`let $n = 1; let $x = $n[1];`), "type.mismatch"},
		{"array in a text", block(`let $a = list(1); let $t = "{$a}";`), "type.mismatch"},
		{"array into a field", block(`[Name] = list("a");`), "type.mismatch"},
		{"array in a query", block(`let $a = list(1); let $n = sql(select count(*) from Free where A = $a);`), "type.mismatch"},
		{"arrays compared", block(`let $a = list(1); if $a == $a { }`), "type.mismatch type.mismatch"},
		{"array of arrays", block(`let $a = list(1); let $b = list($a);`), "type.mismatch"},
		{"word of an array", block(`let $a = list(1); let $x = $a.size;`), "type.mismatch"},
		{"date or datetime as a date", block(`let $d: date = null; let $x: datetime = null; let $a: datetime = $d ?? $x; let $b: date = $d ?? $x;`), "type.mismatch"},
		{"join of numbers", block(`let $t = join(list(1), ",");`), "type.mismatch"},
		{"array as an argument", `function f($a: text[]) { } ` + block(`f(list(1));`), "type.mismatch"},
		{"array as a result", `function f(): text[] { return "a"; }`, "type.mismatch"},
		{"bound that is a decimal", block(`for $i = 1 to 2.5 { }`), "type.mismatch"},
		{"step of 0", block(`for $i = 1 to 2 step 0 { }`), "type.step"},
		{"variable of the loop changed", block(`for $i = 1 to 2 { $i = 5; }`), "type.mismatch"},
		{"variable of the loop outside", block(`for $i = 1 to 2 { } let $x = $i;`), "name.unknown-variable"},
		{"code after break", block(`while true { break; let $x = 1; }`), "warn.unreachable"},
		{"code after continue", block(`for $i = 1 to 2 { if $i == 1 { continue; } let $x = 1; }`), ""},
		{"window as a value", block(`let $x = [W];`), "type.mismatch"},
		{"property of the window", block(`let $x = [W].caption;`), "type.mismatch"},
		{"value into the window", block(`[W] = 1;`), "type.mismatch"},
		{"property of the window set", block(`[W].caption = "x";`), "type.mismatch"},
		{"window in a query", block(`let $x = sql(select Id from Customers where Id = [W]);`), "type.mismatch"},
		{"fail at the window", block(`fail [W], "x";`), "type.mismatch"},
		{"column of a button", block(`let $x = [Save]."Qty";`), "type.mismatch"},
		{"column of a grid", block(`let $x = [Lines]."Qty";`), "type.mismatch"},
		{"column of any control", block(`for $b in [Box].* { let $x = $b."Qty"; }`), "type.mismatch"},
		{"property no control has", block(`for $b in [Box].* { let $x = $b.Foo; }`), "name.unknown-property"},
		{"column of a property kept in a variable", block(`let $v = [Name].visible; let $n = $v.A;`), "type.mismatch"},
		{"column of a property in a loop", block(`for $e in [Box].* { let $n = $e.visible.A; }`), "type.mismatch"},
		{"value of a value", block(`let $n = $rec.CustomerId.value;`), "name.unknown-property"},
		{"earlier value of a field without a column", block(`let $n = [Name].old;`), "name.unknown-property"},
		{"change of a field without a column", block(`if [Name].changed { }`), "name.unknown-property"},
		{"earlier value in a row of a grid", block(`for $l in [Lines] { if $l.Price.changed { } }`), "name.unknown-property"},
		{"earlier value of a variable", block(`let $a = [CustomerId]; if $a.changed { }`), "name.unknown-property"},
		{"earlier value in a copy of the record", block(`let $a = $rec; if $a.Total.changed { }`), "name.unknown-property"},
		{"earlier value set", block(`[CustomerId].old = 1;`), "type.mismatch"},
		{"type of the earlier value", block(`let $t: text = $rec.Total.old;`), "type.mismatch"},
		{"row of a field", block(`let $v = [Name][0];`), "type.mismatch"},
		{"column of a field", block(`let $v = [Name].[Name];`), "type.mismatch"},
		{"whole number too large", block(`let $n = 9223372036854775808;`), "type.number"},
		{"largest whole number", block(`let $n = 9223372036854775807; let $d = 9223372036854775808.0;`), ""},
		{"decimal too long", block(`let $n = 1.` + strings.Repeat("1", 200) + `;`), "type.number"},
		{"value into a row of a field", block(`[Name][0] = "x";`), "type.mismatch"},
		{"table without a key", block(`let $r = @Customers;`), "name.key-count"},
		{"empty variable", block(`let $x = null;`), "type.null-needs-type"},
		{"unknown variable", block(`$zzz = 1;`), "name.unknown-variable"},
		{"unknown variable in a query", block(`let $n = sql(select count(*) from Free where A = $zzz);`), "name.unknown-variable"},
		{"variable out of its block", block(`if true { let $x = 1; } let $y = $x;`), "name.unknown-variable"},
		{"variable twice", block(`let $x = 1; let $X = 2;`), "name.duplicate-variable"},
		{"column of the record", block(`let $x = $rec.Nope;`), "name.unknown-column"},
		{"column of a grid row", block(`for $l in [Lines] { let $x = $l.Nope; }`), "name.unknown-column"},
		{"column of a query row", block(`for $r in sql(select Id from Free) { let $x = $r.A; }`), "name.unknown-column"},
		{"column of the looked up record", block(`let $x = [CustomerId].Nope;`), "name.unknown-column"},
		{"word of the language on a row", block(`let $x = @Customers(1).count;`), "name.unknown-property"},
		{"field of another window", block(`new [F] as $w { $w.Nope = 1; }`), "name.unknown-control"},
		{"type of a field of another window", block(`new [F] as $w { $w.Name = 1; }`), "type.mismatch"},
		{"result of a window", block(`let $id = new [F]; [Name] = $id;`), "type.mismatch"},
		{"argument of a function", block(`let $n = Lib.twice("a");`), "type.mismatch"},
		{"result of a function", block(`[Name] = Lib.twice(1);`), "type.mismatch"},
		{"function without a result used", block(`let $n = Lib.note("a");`), "type.mismatch"},
		{"missing return", `function f($a: int): int { if $a > 0 { return 1; } }`, "type.return"},
		{"return without a value", `function f(): int { return; }`, "type.return"},
		{"return in a function without a result", `function f() { return 1; }`, "type.return"},
		{"return of another type", `function f(): int { return 1.5; }`, "type.narrowing"},
		{"close with two types", block(`close 1;`) + ` after save { close "a"; }`, "type.close"},
		{"two rules", `rules { [Net] = 1; [Net] = 2; }`, "rule.duplicate"},
		{"rule and command", `rules { [Net] = 1; } ` + block(`[Net] = 2;`), "rule.assigned"},
		{"rules in a circle of two", `let $k = 1; rules { [Net] = length([Name]); [Name] = "a {[Net]}"; }`, "rule.cycle rule.not-readonly"},
		{"row rules in a circle", `rules in [Lines] as $row { $row.A = length($row.Note); $row.Note = "a {$row.A}"; }`, "rule.cycle"},
		{"write in a rule", `rules { [Net] = sql(delete from Free where Id = 1); }`, "rule.query"},
		{"window in a rule", `rules { [Net] = new [F]; }`, "rule.query"},
		{"question in a rule", `rules { [Net] = if ask "x" { 1 } else { 2 }; }`, "rule.query"},
		{"writing function in a rule", `rules { [Net] = Lib.pick(); }`, "rule.query"},
		{"rule for a field the user can change", `rules { [Name] = "a"; }`, "rule.not-readonly"},
		{"insert of a text into a number", block(`sql(insert into Free (Id, A) values (1, 'a'));`), "type.mismatch"},
		{"insert of a variable of another type", block(`let $t = "a"; sql(insert into Free (Id, A) values (1, $t));`), "type.mismatch"},
		{"update with a decimal into an int", block(`sql(update Free set A = 1.5 where Id = 1);`), "type.narrowing"},
		{"update with a field of another type", block(`sql(update Free set A = [Name] where Id = 1);`), "type.mismatch"},
		{"write then ask", block(`save; if ask "Again?" { }`), "run.write-before-window"},
		{"two buttons and a third text", block(`if ask "x" answers okcancel cancel "Back" { }`), "syntax.unexpected"},
		{"message in rules", "rules { message \"x\"; }", "syntax.rule-not-assignment"},
		{"message without a text", block(`message 5;`), "syntax.bare-name"},
		{"message with a number inside", block(`message "a" title "{1 + "b"}";`), "type.mismatch"},
		{"ask is not a number", block(`let $n = 1 + ask "x";`), "type.mismatch"},
		{"write then wait", block(`sql(delete from Free where Id = 1); let $id = new [F];`), "run.write-before-window"},
		{"write then an open statement", block(`save; open [F](1);`), "run.write-before-window"},
		{"write then a new statement", block(`sql(delete from Free where Id = 1); new [F];`), "run.write-before-window"},
		{"save then wait", block(`save; let $id = open [F](1);`), "run.write-before-window"},
		{"write in a function then wait", block(`Lib.note("a"); let $id = new [F];`), "run.write-before-window"},
		{"write then wait in a function", block(`sql(delete from Free where Id = 1); let $n = Lib.pick();`), "run.write-before-window"},
		{"write and wait in a loop", block(`let $k = 0; while $k < 3 { let $id = new [F]; sql(delete from Free where Id = $id); $k = $k + 1; }`), "run.write-before-window"},
		{"write in one branch then wait", block(`if true { save; } let $id = new [F];`), "run.write-before-window"},
	}
	for _, c := range cases {
		if got := typeCodes(t, typesProgram("", c.body)); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q", c.name, got, c.want)
		}
	}
	// a detail grid needs one foreign key to the table of the window (point 48)
	for header, want := range map[string]string{
		"form [W] for @Orders;\ndetail [Lines] for @Free;\n":      "name.no-link",
		"form [W] for @Orders;\ndetail [Lines] for @Two;\n":       "name.no-link",
		"form [W] for @Orders;\ndetail [Lines] for @Two by O1;\n": "",
		"form [W] for @Orders;\ngrid [Lines] for @Free;\n":        "",
		"form [W] for @Customers;\ndetail [Lines] for @Orders;\n": "",
		// what the machine does not run is stopped here, not in front of the user (point 180)
		"form [W] for sql(select Id from Orders);\n":                         "name.no-record",
		"form [W] for $v;\nlet $v = 1;\n":                                    "name.no-record",
		"form [W];\non click in [Save] { let $n = [Lines].count; }\n":        "name.not-a-grid",
		"form [W];\non click in [Save] { for $l in [Lines] { } }\n":          "name.not-a-grid",
		"form [W] for @Orders;\ngrid [Lines] for $v;\nlet $v = 1;\n":         "grid.not-supported",
		"form [W] for @Orders;\ndetail [Lines] for @Two by O1 of [Lines];\n": "grid.not-supported",
	} {
		if got := typeCodes(t, typesProgram(header, "")); got != want {
			t.Errorf("%q:\n  got  %q\n  want %q", header, got, want)
		}
	}
}

// TestBrokenPrograms: a program cut short in any place of a file does not crash the check.
// REQ: SAFE-003
func TestBrokenPrograms(t *testing.T) {
	base := typesProgram("", `let $total: decimal = 0;
function f($a: int, $c: @Customers): decimal { if $a > 0 { return $a; } else { return $c.Id / 2; } }
rules { [Net] = $total; [Name].visible = [Net] > 0; }
rules in [Lines] as $row { $row.A = $row.Price * $row.Qty; }
on click in [Save] { let $id = new [F] as $w { $w.Name = "x"; }; for $l in [Lines] { $l.A = f(1, @Customers($id)); }
  for $r in sql(select c.Id, c.Name as N from Customers c join Orders o on o.CustomerId = c.Id) { [Name] = $r.N; }
  for $e in [Box].edit { $e.value = null; } if [CustomerId].City.isSet { close $id; } sql(delete from Free where Id = $id); }
on change in [Lines] as $row { $row.A = $row.Qty; }`)
	src := base["W.slogic"].Data
	for cut := 0; cut < len(src); cut++ {
		fsys := fstest.MapFS{}
		for name, f := range base {
			fsys[name] = f
		}
		fsys["W.slogic"] = &fstest.MapFile{Data: src[:cut]}
		if _, err := Program(fsys, Options{Forms: testForm}); err != nil {
			t.Fatal(err)
		}
	}
	if got := typeCodes(t, base); got != "" {
		t.Errorf("the whole program: %q", got)
	}
}

// TestFormAttributes: the checks that compare the script with the values of attributes in the form file. The test form
// serves both windows of the program (W and F), so some remarks come twice.
// REQ: TYPE-008, TYPE-009, TYPE-010, WARN-002
func TestFormAttributes(t *testing.T) {
	// with changes the controls of the test form before the check
	with := func(change func(f *form.Form)) form.Reader {
		return func(name string, src []byte) (*form.Form, error) {
			f, err := testForm(name, src)
			if err == nil {
				change(f)
			}
			return f, err
		}
	}
	set := func(control, column, attr, value string) form.Reader {
		return with(func(f *form.Form) {
			ctl := f.Control(control)
			if column != "" {
				for i := range ctl.Columns {
					if ctl.Columns[i].Name == column {
						ctl = &ctl.Columns[i]
					}
				}
			}
			set := map[string]string{}
			for k, v := range ctl.Set {
				set[k] = v
			}
			set[attr] = value
			ctl.Set = set
		})
	}
	lookupColumn := with(func(f *form.Form) {
		grid := f.Control("Lines")
		grid.Columns = append(grid.Columns, form.Control{Name: "Qty", Kind: "lookup"})
	})
	const orders = "form [W] for @Orders as $rec;\n"
	cases := []struct {
		name, header, body string
		read               form.Reader
		want               string
	}{
		{"editable grid over one table", orders + "grid [Lines] for sql(select Id, A from Free);\n", "", set("Lines", "", "editable", "true"), ""},
		{"editable grid over a join", orders + "grid [Lines] for sql(select f.Id, f.A from Free f join Orders o on o.Id = f.A);\n", "", set("Lines", "", "editable", "true"), "grid.read-only"},
		{"editable grid without the key", orders + "grid [Lines] for sql(select A from Free);\n", "", set("Lines", "", "insertable", "true"), "grid.read-only"},
		{"grid over a join that only shows rows", orders + "grid [Lines] for sql(select f.Id, f.A from Free f join Orders o on o.Id = f.A);\n", "", testForm, ""},
		{"source equal to the foreign key", "", "", set("CustomerId", "", "source", "customers"), ""},
		{"source against the foreign key", "", "", set("CustomerId", "", "source", "Free"), "name.source-mismatch"},
		{"source that is no table", "", "", set("CustomerId", "", "source", "Nope"), "name.unknown-table name.unknown-table"},
		{"lookup on a column without a foreign key", "form [W] for @Two as $rec;\n", "", with(func(f *form.Form) { f.Control("CustomerId").Name = "Id" }), "name.no-list name.no-list"},
		{"lookup column without a foreign key", "", "", lookupColumn, "name.no-list"},
		{"rule for an editable column", "", `rules in [Lines] as $row { $row.Note = "a"; }`, set("Lines", "", "editable", "true"), "rule.not-readonly"},
		{"rule for a read-only column", "", `rules in [Lines] as $row { $row.A = 1; }`, set("Lines", "", "editable", "true"), ""},
		{"rule for a field in a disabled group", "", `rules { [Name] = "a"; }`, set("Box", "", "enabled", "false"), ""},
		{"number field without decimals", "form [W];\n", `on click in [Save] { let $n: int = 0; $n = [Net]; }`, set("Net", "", "decimals", "0"), ""},
		{"number field with decimals", "form [W];\n", `on click in [Save] { let $n: int = 0; $n = [Net]; }`, set("Net", "", "decimals", "2"), "type.narrowing"},
		{"spelling", "", `function Add($a: int): int { return $a; } on click in [Save] { let $Sum = add(1) + 0.5; let $c = [customerid].City; $sum = $rec.total + sql(select count(*) from customers where NAME = 'a'); }`, testForm, ""},
	}
	for _, c := range cases {
		problems, err := Program(typesProgram(c.header, c.body), Options{Forms: c.read})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range problems {
			if c.name == "spelling" || !p.Warning {
				got = append(got, p.Code)
			}
		}
		if c.name == "spelling" {
			c.want = strings.TrimSpace(strings.Repeat("warn.spelling ", 6))
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q\n  %v", c.name, strings.Join(got, " "), c.want, problems)
		}
	}
}

// TestLoginTypes: login gives the type to the key of the person, user.* have their types, and mistakes have their
// codes.
// REQ: TYPE-020
func TestLoginTypes(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"a program with login", `on click in [Save] { let $n: int = user.id; let $t: text = user.name; if user.isEmpty or not user.isSet { logout; } login $rec.Id as "x {$rec.Id}"; }`, ""},
		{"a text key", `on click in [Save] { login "k" as "x"; let $t: text = user.id; }`, ""},
		{"user.id without login", `on click in [Save] { let $n = user.id; let $t = user.name; let $b = user.isSet; }`, "type.no-login"},
		{"a key that is a bool", `on click in [Save] { login true as "x"; }`, "type.mismatch"},
		{"a name that is a number", `on click in [Save] { login 1 as 2; }`, "type.mismatch"},
		{"keys of two types", `on click in [Save] { login 1 as "a"; } on click in [Name] { login "k" as "a"; }`, "type.mismatch"},
		{"user.id of the wrong type", `on click in [Save] { login 1 as "a"; let $t: text = user.id; }`, "type.mismatch"},
		{"logout in a function", `function f() { logout; } on click in [Save] { f(); }`, "type.logout"},
		{"login in a function", `function f() { login 1 as "a"; } on click in [Save] { f(); }`, "type.logout"},
	} {
		if got := typeCodes(t, typesProgram("", c.body)); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q", c.name, got, c.want)
		}
	}
}

// TestReviewFindings: correct programs that the check rejected, and mistakes that it let through (the review of
// 2026-12-24, ADR 0001 point 175).
//
// REQ: TYPE-001, TYPE-002, TYPE-022
func TestReviewFindings(t *testing.T) {
	for _, c := range []struct{ name, header, body, want string }{
		// a variable of the window read in the query of a grid, which the check works out before the declarations
		{"window variable in a grid query", "form [W] for @Orders as $rec;\ngrid [Lines] for sql(select Id, Price + $limit as P from Lines);\n", "let $limit: int = 5;", ""},
		{"row loop in parentheses", "", "on click in [Save] { for $r in (sql(select Price from Lines)) { } }", ""},
		{"unknown column of a grid", "", "on click in [Save] { let $x = [Lines].Nope; }", "name.unknown-property"},
		{"write in a value before the window", "", "on click in [Save] { let $x = sql(delete from Free where Id = 1); new [F]; }", "run.write-before-window"},
		{"rows of two columns compared", "", "on click in [Save] { if sql(select Id, Price from Lines) < sql(select Id, Price from Lines) { } }", "type.mismatch"},
		{"unknown property of an event variable", "", "on change in [Name] as $s { let $x = $s.colour; }", "name.unknown-property"},
		{"div of a decimal", "", "on click in [Save] { let $n = div($rec.Total, 2) + mod(7, 2.5); }", "type.mismatch type.mismatch"},
		{"div of a decimal in a query", "", "on click in [Save] { let $n = sql(select div(Total, 2) + mod(Qty, 2.5) + div(Qty, 2) + mod(round(Total), 3) from Orders where Id = 1); }", "type.mismatch type.mismatch"},
		{"coalesce of three", "", "on click in [Save] { let $n: int = coalesce($rec.Qty, 2, \"x\"); let $t: text = coalesce($rec.Qty, 2, 3); }", "type.mismatch type.mismatch"},
		{"text plus number", "", "on click in [Save] { let $t = \"a\" + 5; }", "type.mismatch"},
		{"cast of a text as bool", "", "on click in [Save] { let $n = sql(select count(*) from Customers where cast(Name as bool) or cast(Count as bool) or cast(Id as bool)); }", "type.mismatch"},
		{"div of a decimal in where", "", "on click in [Save] { sql(delete from Lines where div(Price, 2) = 1 and mod(Qty, 2) = 0); let $n = sql(select count(*) from Orders where exists (select 1 from Lines where OrderId = Orders.Id and mod(Price, 2) = 1)); }", "type.mismatch type.mismatch"},
		{"div of a decimal in a grid query", "form [W] for @Orders as $rec;\ngrid [Lines] for sql(select Id, Price from Lines where div(Price, 2) = 1);\n", "", "type.mismatch"},
		{"coalesce of a number and a text in a query", "", "on click in [Save] { let $p = 2.5; let $j = sql(select upper(coalesce($p, 'x')) from Customers where coalesce(Name, 'a') = nullif(City, '') and coalesce(Count, 0, 1.5) > nullif(Id, 'x')); }", "type.mismatch type.mismatch"},
		{"window on a table without a key", "form [W] for @NoKey as $rec;\n", "", "name.key-count"},
	} {
		if got := typeCodes(t, typesProgram(c.header, c.body)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

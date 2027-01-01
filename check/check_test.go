package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/syntax"
)

// labels is the set of libraries of the examples.
func labels(t *testing.T) *library.Set {
	t.Helper()
	set, err := library.NewSet(label.Library)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// TestExamples: every program of examples/ passes the check without remarks.
// REQ: NAME-001
func TestExamples(t *testing.T) {
	dirs, _ := filepath.Glob("../examples/*")
	n := 0
	for _, d := range dirs {
		if info, err := os.Stat(d); err != nil || !info.IsDir() {
			continue
		}
		n++
		if b, _, _ := ReadBuild(os.DirFS(d)); slices.ContainsFunc(b.Libraries, LibrarySource.Included) {
			continue // these libraries are in a separate module; tools/slrun checks the program (TestIncludedLibrary)
		}
		problems, err := Program(os.DirFS(d), Options{Libraries: labels(t)})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			t.Errorf("%s%s", d, p)
		}
	}
	if n < 4 {
		t.Fatalf("only %d examples found", n)
	}
}

const testSchema = `schema for sqlite;
create table Customers (Id int primary key auto, Name text not null, City text);
create table Orders (Id int primary key auto, CustomerId int references Customers, Total decimal(12,2), Name text);
create table Counters (Series text, Period int, Value int not null, primary key (Series, Period));
create table Log (Line text);
`

// testProgram builds a program directory: a window Main with the given code, a window OrderForm on the table Orders, a
// window Report without a table, a shared file Pricing and a schema.
func testProgram(code string) fstest.MapFS {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		"app.slogic":            file("database \"x.db\" schema \"schema.sql\";\nstart [Main];\n"),
		"schema.sql":            file(testSchema),
		"Main.sform.xml":        file("<form/>"),
		"Main.slogic":           file("form [Main];\nfunction local($a: int, $b: int = 2): int { return $a; }\non click in [B] {\n" + code + "\n}\n"),
		"OrderForm.sform.xml":   file("<form/>"),
		"OrderForm.slogic":      file("form [OrderForm] for @Orders as $record;\n"),
		"CounterForm.sform.xml": file("<form/>"),
		"CounterForm.slogic":    file("form [CounterForm] for @Counters;\n"),
		"Report.sform.xml":      file("<form/>"),
		"Bare.sform.xml":        file("<form/>"),
		"Report.slogic":         file("form [Report];\n"),
		"Pricing.slogic":        file("function gross($net: decimal, $rate: decimal): decimal { return $net; }\n"),
	}
}

func run(t *testing.T, fsys fstest.MapFS) string {
	t.Helper()
	problems, err := Program(fsys, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range problems {
		out = append(out, p.File+" "+p.Code)
	}
	return strings.Join(out, "; ")
}

// TestNames: names from the database, windows and functions that do not exist give an error with a stable code; correct
// ones pass.
// REQ: NAME-002, NAME-003, NAME-004, NAME-005
func TestNames(t *testing.T) {
	cases := []struct{ name, code, want string }{
		{"correct", `let $c = @Customers(1); let $k = @Counters("FV", 2026);
			let $n = sql(select count(*) from Orders o join Customers c on c.Id = o.CustomerId where c.City = [City] and o.Total > 0);
			let $m = sql(select o.Name as Label, (select max(Total) from Orders x where x.CustomerId = c.Id) Top
				from Customers c left join Orders o on o.CustomerId = c.Id group by Label having Top > 1 order by Label, Top);
			open [OrderForm](1); open [CounterForm]("FV", 2026); open [Report]; open [Bare]; new [OrderForm];
			open [Report] as $r { $r.From = today(); }
			sql(insert into Log (Line) values ($c.Name));
			let $e = sql(select Name from Customers c where exists (select 1 from Orders o where o.CustomerId = c.Id));
			sql(update Orders set Total = Total + 1 where Id = 1); sql(delete from Log where true);
			let $g = Pricing.gross(1, 2) + local(1) + local(1, 2) + round(1.5, 1);`, ""},
		{"unknown table in code", `let $c = @Clients(1);`, "name.unknown-table"},
		{"unknown table in query", `let $n = sql(select count(*) from Clients where Id = 1);`, "name.unknown-table"},
		{"unknown column", `let $n = sql(select Surname from Customers);`, "name.unknown-column"},
		{"text in double quotes", `let $n = sql(select Name from Customers where Name = "Kowalski");`, "name.unknown-column"},
		{"unknown qualified column", `let $n = sql(select c.Total from Customers c);`, "name.unknown-column"},
		{"unknown alias", `let $n = sql(select x.Name from Customers c);`, "name.unknown-table"},
		{"table name hidden by alias", `let $n = sql(select Customers.Name from Customers c);`, "name.unknown-table"},
		{"ambiguous column", `let $n = sql(select Name from Orders o join Customers c on c.Id = o.CustomerId);`, "name.ambiguous-column"},
		{"ambiguous Id in join", `let $n = sql(select c.Name from Orders o join Customers c on Id = o.CustomerId);`, "name.ambiguous-column"},
		{"alias is not a column in where", `let $n = sql(select Name as Label from Customers where Label = 'x');`, "name.unknown-column"},
		{"outer column in subquery", `let $n = sql(select Name from Customers c where Id in (select CustomerId from Orders where Total > 0 and City = 'x'));`, ""},
		{"insert column", `sql(insert into Log (Text) values ('x'));`, "name.unknown-column"},
		{"insert value count", `sql(insert into Log (Line) values ('x', 'y'));`, "name.unknown-column"},
		{"column inside exists", `let $e = sql(select Name from Customers c where exists (select 1 from Orders o where o.Client = c.Id));`, "name.unknown-column"},
		{"update column", `sql(update Orders set Sum = 1 where Id = 1);`, "name.unknown-column"},
		{"delete column", `sql(delete from Log where Id = 1);`, "name.unknown-column"},
		{"one error for an unknown table", `let $n = sql(select a, b from Clients where c = 1);`, "name.unknown-table"},
		{"key count", `let $c = @Customers(1, 2);`, "name.key-count"},
		{"composite key count", `let $k = @Counters("FV");`, "name.key-count"},
		{"no primary key", `let $l = @Log(1);`, "name.key-count"},
		{"open key count", `open [CounterForm](1);`, "name.key-count"},
		{"open key on a window without a table", `open [Report](1);`, "name.key-count"},
		{"open key on a window without a script", `open [Bare](1);`, "name.key-count"},
		{"unknown window", `open [Missing];`, "program.unknown-window"},
		{"unknown window in new", `new [Missing];`, "program.unknown-window"},
		{"unknown function", `let $x = missing(1);`, "name.unknown-function"},
		{"sql-only function in code", `let $x = count(1);`, "name.unknown-function"},
		{"unknown shared file", `let $x = Tax.rate();`, "name.unknown-function"},
		{"unknown shared function", `let $x = Pricing.net(1);`, "name.unknown-function"},
		{"window file is not a shared file", `let $x = Report.total();`, "name.unknown-function"},
		{"argument count", `let $x = Pricing.gross(1);`, "name.arg-count"},
		{"local argument count", `let $x = local();`, "name.arg-count"},
		{"builtin argument count", `let $x = round(1, 2, 3);`, "name.arg-count"},
		{"row type", `let $c: @Clients = null;`, "name.unknown-table"},
		{"value inside a query", `let $n = sql(select Name from Customers where Id = missing(1));`, "sql.unknown-function"},
		{"script value inside a query", `let $n = sql(select Name from Customers where Id = @Clients(1).Id);`, "sql.unexpected"},
	}
	for _, c := range cases {
		want := c.want
		if want != "" {
			want = "Main.slogic " + want
		}
		if got := run(t, testProgram(c.code)); got != want {
			t.Errorf("%s: got %q, want %q", c.name, got, want)
		}
	}
}

// TestProgramRules: the rules of the program directory from ADR 0001 point 102.
// REQ: NAME-006, NAME-016
func TestProgramRules(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	cases := []struct {
		name string
		fsys fstest.MapFS
		want string
	}{
		{"one window, no app file", fstest.MapFS{
			"Calc.sform.xml": file("<form/>"), "Calc.slogic": file("form [Calc];\nrules { [A] = round([B], 2); }\n"),
		}, ""},
		{"two windows, no app file", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "A.slogic": file("form [A];\n"),
		}, "app.slogic program.start-required"},
		{"two windows, app file without start", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"),
			"app.slogic": file("database \"x\" schema \"schema.sql\";\n"), "schema.sql": file("schema for sqlite;\n"),
		}, "app.slogic program.start-required"},
		{"database named twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "schema.sql": file("schema for sqlite;\n"), "other.sql": file("schema for sqlite;\n"),
			"app.slogic": file("database \"x\" schema \"schema.sql\";\ndatabase \"y\" schema \"other.sql\";\n"),
		}, "app.slogic program.database"},
		{"program name composed", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("program \"A {1}\";\n"),
		}, "app.slogic program.name"},
		{"program named twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("program \"A\";\nprogram \"B\" version \"2\";\n"),
		}, "app.slogic program.name"},
		{"program without a name", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("program \"\" version \"1\";\n"),
		}, "app.slogic program.name"},
		{"runmode unknown", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("runmode desktop;\n"),
		}, "app.slogic program.runmode"},
		{"language unknown", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("language de;\n"),
		}, "app.slogic program.language"},
		{"language twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("language pl;\nlanguage en;\n"),
		}, "app.slogic program.language"},
		{"runmode twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "app.slogic": file("runmode window;\nrunmode server;\n"),
		}, "app.slogic program.runmode"},
		{"start twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "app.slogic": file("start [A];\nstart [B];\n"),
		}, "app.slogic program.start"},
		{"login twice", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "app.slogic": file("start [B];\nlogin [A];\nlogin [A];\n"),
		}, "app.slogic program.login"},
		{"login names the start window", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "app.slogic": file("start [A];\nlogin [A];\n"),
		}, "app.slogic program.login"},
		{"login names a missing window", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "app.slogic": file("start [A];\nlogin [C];\n"),
		}, "app.slogic program.unknown-window"},
		{"login in a window file", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "A.slogic": file("form [A];\nlogin [A];\n"),
		}, "A.slogic syntax.misplaced"},
		{"start names a missing window", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "B.sform.xml": file("<form/>"), "app.slogic": file("start [C];\n"),
		}, "app.slogic program.unknown-window"},
		{"table without a database", fstest.MapFS{
			"A.sform.xml": file("<form/>"),
			"A.slogic":    file("form [A] for @T;\non show { let $n = sql(select 1); let $m = sql(select 2); }\n"),
		}, "A.slogic program.no-database"},
		{"schema file missing", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "A.slogic": file("form [A] for @T;\n"),
			"app.slogic": file("database \"x\" schema \"missing.sql\";\n"),
		}, "app.slogic program.schema-file"},
		{"schema file with an error", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "A.slogic": file("form [A] for @T;\n"),
			"app.slogic": file("database \"x\" schema \"schema.sql\";\n"),
			"schema.sql": file("schema for sqlite;\ncreate table T (Id float);\n"),
		}, "schema.sql schema.unknown-type"},
		{"form name differs from the file", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "A.slogic": file("form [B];\n"),
		}, "A.slogic program.file-name"},
		{"window script without a form file", fstest.MapFS{
			"A.slogic": file("form [A];\n"),
		}, "A.slogic program.unknown-window"},
		{"syntax errors are reported too", fstest.MapFS{
			"A.sform.xml": file("<form/>"), "A.slogic": file("form [A];\non show { let x = 1; }\n"),
		}, "A.slogic syntax.dollar"},
	}
	for _, c := range cases {
		if got := run(t, c.fsys); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestLimitAndOrder: the errors of one file are ordered by place and bounded by the limit; two runs give the same.
// REQ: NAME-007, DET-001
func TestLimitAndOrder(t *testing.T) {
	code := strings.Repeat("let $a = @Clients(1);\n", 30)
	problems, _ := Program(testProgram(code), Options{MaxErrors: 5})
	if len(problems) != 6 || problems[5].Code != "syntax.too-many-errors" {
		t.Fatalf("%d problems: %v", len(problems), problems)
	}
	for i := 1; i < 5; i++ {
		if problems[i].Pos.Offset <= problems[i-1].Pos.Offset {
			t.Errorf("problems are not ordered: %v", problems)
		}
	}
	again, _ := Program(testProgram(code), Options{MaxErrors: 5})
	for i := range problems {
		if problems[i].String() != again[i].String() {
			t.Fatalf("two runs differ at %d", i)
		}
	}
}

// REQ: NAME-006, NAME-012
// TestAutosave: autosave stands only in a window of a table record.
// REQ: NAME-013
func TestAutosave(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	for decl, want := range map[string]string{
		"form [W] for @T autosave;":                    "",
		"form [W] for @T as $r autosave;":              "",
		"form [W] for sql(select Id from T) autosave;": ErrAutosave,
	} {
		problems, err := Program(fstest.MapFS{
			"app.slogic":  file("database \"x\" schema \"schema.sql\";\nstart [W];\n"),
			"schema.sql":  file("schema for sqlite;\ncreate table T (Id int primary key auto);\n"),
			"W.sform.xml": file("<form/>"), "W.slogic": file(decl + "\n"),
		}, Options{})
		got := ""
		for _, p := range problems {
			got += p.Code
		}
		if err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", decl, got, err, want)
		}
	}
}

func TestProgramName(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	dir := fstest.MapFS{
		"A.sform.xml": file("<form/>"),
		"app.slogic":  file("program \"Faktury\" version \"1.0\";\n"),
	}
	loaded, errs, err := Load(dir, Options{})
	if err != nil || len(errs) > 0 {
		t.Fatal(err, errs)
	}
	if loaded.Name != "Faktury" || loaded.Version != "1.0" {
		t.Errorf("name %q, version %q", loaded.Name, loaded.Version)
	}
	if loaded.RunMode != "browser" {
		t.Errorf("runmode of a program that does not say: %q", loaded.RunMode)
	}
	if loaded.Language != "en" {
		t.Errorf("language of a program that does not say: %q", loaded.Language)
	}
	dir["app.slogic"] = file("language PL;\nprogram \"Faktury\";\n")
	if loaded, errs, _ = Load(dir, Options{}); len(errs) > 0 || loaded.Language != "pl" {
		t.Errorf("language pl: %q %v", loaded.Language, errs)
	}
	dir["app.slogic"] = file("program \"Faktury\";\nrunmode Window;\n")
	if loaded, errs, _ = Load(dir, Options{}); len(errs) > 0 || loaded.RunMode != "window" {
		t.Errorf("runmode window: %q %v", loaded.RunMode, errs)
	}
	if loaded.Login != "" {
		t.Errorf("login window of a program that names none: %q", loaded.Login)
	}
	dir["B.sform.xml"] = file("<form/>")
	dir["app.slogic"] = file("program \"Faktury\";\nstart [A];\nlogin [B];\n")
	if loaded, errs, _ = Load(dir, Options{}); len(errs) > 0 || loaded.Login != "b" || !loaded.Sessions {
		t.Errorf("login window: %q, sessions %v, %v", loaded.Login, loaded.Sessions, errs)
	}
	delete(dir, "B.sform.xml")
	dir["app.slogic"] = file("program \"Faktury\";\n")
	if loaded, errs, _ = Load(dir, Options{}); len(errs) > 0 || loaded.Name != "Faktury" || loaded.Version != "" {
		t.Errorf("without a version: %q %q %v", loaded.Name, loaded.Version, errs)
	}
}

// REQ: API-006
func TestVocabularyFunctions(t *testing.T) {
	for _, f := range syntax.Vocab().Functions {
		if _, inCode := codeFunction(strings.ToLower(f.Name)); inCode != f.Code {
			t.Errorf("function %s: the vocabulary says Code is %v, the checker says %v", f.Name, f.Code, inCode)
		}
		if fn, ok := codeFunction(strings.ToLower(f.Name)); ok && (fn.MinArgs != f.MinArgs || fn.MaxArgs != f.MaxArgs) {
			t.Errorf("function %s: arguments %d–%d, the checker has %d–%d", f.Name, f.MinArgs, f.MaxArgs, fn.MinArgs, fn.MaxArgs)
		}
	}
}

// TestConnection: the database stands in one place, in app.slogic (SQLite) or in the connection file (a server).
// REQ: NAME-014
func TestConnection(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	program := func(dialect, line, ini string) fstest.MapFS {
		dir := fstest.MapFS{
			"A.sform.xml": file("<form/>"),
			"app.slogic":  file(line + "\n"),
			"schema.sql":  file("schema for " + dialect + ";\ncreate table T (Id int primary key);\n"),
		}
		if ini != "" {
			dir["connection.ini"] = file(ini)
		}
		return dir
	}
	const withName, noName = `database "t.db" schema "schema.sql";`, `database schema "schema.sql";`
	for _, c := range []struct{ dialect, line, ini, want string }{
		{"sqlite", withName, "", ""},
		{"mysql", noName, "[connection]\nbase = shop\nuser = u\npass = p\n", ""},
		{"postgresql", noName, "[connection]\nengine = postgresql\nbase = shop\n", ""},
		{"mysql", noName, "", ""}, // the file belongs to the machine: its absence shows up at start
		{"sqlite", noName, "", "names its database file"},
		{"mysql", withName, "[connection]\nbase = shop\n", "app.slogic names no database"},
		{"sqlite", noName, "[connection]\nbase = shop\n", "has no connection file"},
		{"mysql", noName, "[connection]\nengine = postgresql\nbase = shop\n", "the schema is for mysql"},
		{"mysql", noName, "[connection]\nbase = shop\ncolour = 1\n", "unknown name colour"},
	} {
		loaded, errs, err := Load(program(c.dialect, c.line, c.ini), Options{})
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case c.want == "" && len(errs) > 0:
			t.Errorf("%s, %s, %q: %v", c.dialect, c.line, c.ini, errs)
		case c.want == "":
			if (loaded.Connection != nil) != (c.ini != "") {
				t.Errorf("%s, %q: connection %v", c.dialect, c.ini, loaded.Connection)
			}
		case len(errs) != 1 || errs[0].Code != ErrConnection || !strings.Contains(errs[0].Msg, c.want):
			t.Errorf("%s, %s, %q: got %v, want %q", c.dialect, c.line, c.ini, errs, c.want)
		}
	}
}

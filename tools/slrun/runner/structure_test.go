package runner

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/goslogicgo/run"
)

// TestStructure: the example shows the tables of its schema and a table the schema does not know, on every engine.
// REQ: META-004, META-005, META-006
func TestStructure(t *testing.T) {
	a := load(t, "structure")
	alien := map[string]string{
		"sqlite":     `create table "Obca Tabela" (kod varchar(5) primary key, "Waga" double, zdjecie blob)`,
		"mysql":      "create table `Obca Tabela` (kod varchar(5) primary key, `Waga` double, zdjecie longblob)",
		"postgresql": `create table "Obca Tabela" (kod varchar(5) primary key, "Waga" double precision, zdjecie bytea)`,
	}[a.engine]
	if _, err := a.db.Exec(alien); err != nil {
		t.Fatal(err)
	}
	w, err := a.open("Structure", nil)
	if err != nil {
		t.Fatal(err)
	}
	show := func(grid string, q run.RowsQuery, columns ...string) string {
		t.Helper()
		rows, total, err := w.in.Rows(grid, q)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{fmt.Sprint(total)}
		for _, r := range rows {
			var cells []string
			for _, c := range columns {
				cells = append(cells, fmt.Sprint(r.Values[c]))
			}
			out = append(out, strings.Join(cells, " "))
		}
		return strings.Join(out, "; ")
	}
	sorted := run.RowsQuery{Limit: 3, Sort: []run.Sort{{Column: "Name", Desc: true}}}
	if got := show("Tables", sorted, "Name"); got != "4; Obca Tabela; Loans; Books" {
		t.Errorf("tables: %s", got)
	}
	if got := show("Tables", run.RowsQuery{Filters: []run.Filter{{Column: "Name", Op: "contains", Value: "obc"}}}, "Name"); got != "1; Obca Tabela" {
		t.Errorf("filtered tables: %s", got)
	}
	if got := show("Fields", run.RowsQuery{}, "Name"); got != "0" {
		t.Errorf("no table chosen: %s", got)
	}

	choose := func(grid, key string) {
		t.Helper()
		w.must(grid, "select", map[string]any{"row": key})
	}
	choose("Tables", "Books")
	if stale := w.in.Stale(); !slices.Equal(stale, []string{"Fields", "Indexes", "Rows"}) {
		t.Errorf("the variable refreshes %v", stale)
	}
	got := show("Fields", run.RowsQuery{}, "Name", "Required", "Key", "Auto", "RefTable")
	if got != "6; Id true true true <nil>; AuthorId true false false Authors; Title true false false <nil>; Isbn false false false <nil>; Price false false false <nil>; InStock true false false <nil>" {
		t.Errorf("fields: %s", got)
	}
	title := "<nil>"
	if a.engine == "mysql" {
		title = "255" // MySQL gets varchar(255) for a text without a length
	}
	if a.engine != "sqlite" { // SQLite keeps storage types: no length, no precision and no bool
		if got := show("Fields", run.RowsQuery{}, "Name", "Type", "Length", "Scale"); got != "6; Id int <nil> <nil>; AuthorId int <nil> <nil>; Title text "+title+" <nil>; Isbn text 17 <nil>; Price decimal 12 2; InStock bool <nil> <nil>" {
			t.Errorf("types: %s", got)
		}
	}
	if got := show("Indexes", run.RowsQuery{}, "Fields", "Unique"); got != "2; Isbn true; AuthorId, Title false" {
		t.Errorf("indexes: %s", got)
	}
	if w.props["info.text"] != "Tabela Books, klucz: Id." || w.props["go.enabled"] != false {
		t.Errorf("%v %v", w.props["info.text"], w.props["go.enabled"])
	}
	choose("Fields", "AuthorId")
	w.must("Go", "click", nil)
	if got := show("Fields", run.RowsQuery{}, "Name"); got != "3; Id; Name; Born" {
		t.Errorf("the table the field points to: %s", got)
	}
	choose("Tables", "Obca Tabela")
	if got := show("Fields", run.RowsQuery{}, "Name", "Type", "Key"); got != "3; kod text true; Waga decimal false; zdjecie <nil> false" {
		t.Errorf("a table the schema does not know: %s", got)
	}

	// the case of the letters counts as in the engine; a missing table is an answer and not an error
	for name, want := range map[string]bool{"Books": true, "books": a.engine == "sqlite", "nic": false, "x\"; drop table Books; --": false} {
		if name == "books" && a.engine == "mysql" {
			continue // it depends on the system of the server
		}
		w.props["wanted.value"] = name
		err := w.in.Handle("Show", "click", nil)
		if (err == nil) != want {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestStructureOfMissingTable: rows of a table that is not there stop the event with a code; tableExists and fieldExists
// never do.
// REQ: META-005
func TestStructureOfMissingTable(t *testing.T) {
	dir := programDir(t, map[string]string{
		"app.slogic":  "database \"x\" schema \"schema.sql\";\nlibrary sqlmeta;\n",
		"schema.sql":  "schema for sqlite;\ncreate table T (Id int primary key auto, Name text);\n",
		"W.sform.xml": `<form name="W"><edit name="Name"/><edit name="Out"/><button name="Ask" caption="Ask"/><button name="Go" caption="Go"/></form>`,
		"W.slogic": `form [W];
on click in [Ask] { [Out] = "{sqlmeta.tableExists([Name])} {sqlmeta.fieldExists([Name], "NAME")} {sqlmeta.fieldExists("T", [Name])}"; }
on click in [Go] { for $f in sqlmeta.fields([Name]) { [Out] = $f.Name; } }
`})
	a := loadDir(t, dir, "missing")
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	field := fmt.Sprint(a.engine != "postgresql") // PostgreSQL tells NAME from Name
	for name, want := range map[any]string{"T": "true " + field + " false", "Name": "false false true", "x": "false false false", nil: "false false false"} {
		w.props["name.value"] = name
		w.must("Ask", "click", nil)
		if w.props["out.value"] != want {
			t.Errorf("%v: %v, want %s", name, w.props["out.value"], want)
		}
	}
	w.props["name.value"] = nil
	w.must("Go", "click", nil) // no table, no rows
	w.props["name.value"] = "x"
	if err := w.in.Handle("Go", "click", nil); err == nil || !strings.Contains(err.Error(), "run.no-table") || !strings.Contains(err.Error(), "table x") {
		t.Errorf("a missing table: %v", err)
	}
}

// TestStructureOfManyTables says how long one look at a big database takes; it fails only when it is out of all measure.
func TestStructureOfManyTables(t *testing.T) {
	a := load(t, "structure")
	for i := range 300 {
		q := fmt.Sprintf("create table big_%d (id integer primary key, a varchar(20), b varchar(20), c numeric(10,2), d date)", i)
		if _, err := a.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	w, err := a.open("Structure", nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, total, err := w.in.Rows("Tables", run.RowsQuery{Limit: 10}); err != nil || total != 303 {
		t.Fatal(total, err)
	}
	took := time.Since(start)
	t.Logf("%s: 303 tables read in %v", a.engine, took)
	if took > 20*time.Second {
		t.Errorf("reading 303 tables took %v", took)
	}
}

// TestRowsOfUnknownTable: a grid shows the rows of a table the program does not know, whatever types it has.
// REQ: META-008
func TestRowsOfUnknownTable(t *testing.T) {
	a := load(t, "structure")
	long := strings.Repeat("ż", 1200)
	ddl := map[string][]string{
		"sqlite": {`create table odd (id integer primary key, "a ""b" text, "Żółw" double, pic blob, n integer, flag boolean)`,
			`insert into odd values (1, 'x%y', 1.5, x'00ff10', 'not a number', 1), (2, '` + long + `', null, null, 7, 0), (10, '', 2, x'', 5, null)`},
		"mysql": {"create table odd (id int primary key, `a \"b` text, `Żółw` double, pic blob, n decimal(30,2), flag tinyint(1), j json, g point, e enum('p','q'), y year)",
			`insert into odd values (1, 'x%y', 1.5, x'00ff10', 12345678901234567890123.50, 1, '{"k":1}', point(1,2), 'p', 2026), (2, '` + long + `', null, null, 7, 0, null, null, null, null), (10, '', 2, x'', 5, null, null, null, 'q', 1999)`},
		"postgresql": {`create table odd (id int primary key, "a ""b" text, "Żółw" double precision, pic bytea, n numeric, flag boolean, j json, u uuid, arr int[], d date, ts timestamptz, m interval)`,
			`insert into odd values (1, 'x%y', 1.5, '\x00ff10', 'NaN', true, '{"k":1}', '00000000-0000-0000-0000-000000000001', '{1,2}', 'infinity', '2026-01-02 03:04:05+00', '1 day')`,
			`insert into odd (id, "a ""b", "Żółw", pic, n, flag) values (2, '` + long + `', 'Infinity', null, 7, false), (10, '', 2, '', 5, null)`},
	}[a.engine]
	ddl = append(ddl, "create table nokey (a int, b varchar(10))", "insert into nokey values (1, 'x'), (1, 'x'), (null, null)",
		"create table empty_one (id int primary key)")
	for _, q := range ddl {
		if _, err := a.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	w, err := a.open("Structure", nil)
	if err != nil {
		t.Fatal(err)
	}
	rows := func(q run.RowsQuery) ([]run.GridRow, int) {
		t.Helper()
		out, total, err := w.in.Rows("Rows", q)
		if err != nil {
			t.Fatal(err)
		}
		return out, total
	}
	if out, total := rows(run.RowsQuery{Limit: 5}); len(out) != 0 || total != 0 || w.props["rows.columns"] != nil {
		t.Errorf("nothing chosen: %v %v", out, w.props["rows.columns"])
	}
	show := func(name string) {
		t.Helper()
		w.props["wanted.value"] = name
		w.must("Show", "click", nil)
	}
	show("odd")
	out, total := rows(run.RowsQuery{Limit: 2, Sort: []run.Sort{{Column: "id", Desc: true}}})
	if total != 3 || len(out) != 2 || out[0].Key != "10" || out[1].Key != "2" {
		t.Fatalf("sorted by number: %d %v", total, out)
	}
	out, _ = rows(run.RowsQuery{Limit: 10})
	first, second := out[0].Values, out[1].Values
	if first[`a "b`] != "x%y" || first["Żółw"] != "1.5" || first["pic"] != "3 B" || second["pic"] != nil || out[2].Values["pic"] != "0 B" {
		t.Errorf("the first row: %v", first)
	}
	if got := []rune(second[`a "b`].(string)); len(got) != 1001 || got[1000] != '…' {
		t.Errorf("a long text has %d characters", len(got))
	}
	switch a.engine {
	case "sqlite":
		if first["n"] != "not a number" || first["id"] != "1" {
			t.Errorf("a text in a number column: %v", first)
		}
	case "mysql":
		if first["n"] != "12345678901234567890123.50" || first["flag"] != true || first["j"] != `{"k": 1}` || first["g"] != "POINT(1 2)" || first["e"] != "p" || first["y"] != int64(2026) {
			t.Errorf("types of MySQL: %v", first)
		}
	case "postgresql":
		if first["n"] != "NaN" || first["flag"] != true || first["j"] != `{"k":1}` || first["arr"] != "{1,2}" || first["d"] != "infinity" || first["m"] != "1 day" {
			t.Errorf("types of PostgreSQL: %v", first)
		}
		rows(run.RowsQuery{Limit: 2, Sort: []run.Sort{{Column: "j"}, {Column: "id"}, {Column: "u", Desc: true}}})
	}
	for _, f := range []struct {
		column, op string
		value      any
		want       int
	}{{`a "b`, "contains", "X%", 1}, {"id", "contains", "1", 2}, {"Żółw", "contains", "1.5", 1}, {"pic", "contains", "3 B", 1},
		{`a"; drop table odd; --`, "contains", "x", 3}, {"id", "contains", "'", 0}} {
		if _, total := rows(run.RowsQuery{Limit: 5, Filters: []run.Filter{{Column: f.column, Op: f.op, Value: f.value}}}); total != f.want {
			t.Errorf("%v: %d rows", f, total)
		}
	}

	show("nokey")
	if out, total := rows(run.RowsQuery{Limit: 10}); total != 3 || out[0].Key != "" || out[2].Key != "" {
		t.Errorf("a table without a key: %d %v", total, out)
	}
	show("empty_one")
	if out, total := rows(run.RowsQuery{Limit: 10}); total != 0 || len(out) != 0 || !strings.HasPrefix(fmt.Sprint(w.props["rows.columns"]), "id:") {
		t.Errorf("an empty table: %d %v", total, w.props["rows.columns"])
	}
	show("Loans")
	if out, _ := rows(run.RowsQuery{Limit: 10}); len(out) != 3 || out[0].Key == out[1].Key || out[0].Key == "" {
		t.Errorf("a key of two columns: %v", out)
	}
}

// TestRowsOfMissingTable: a name of no table empties the grid and stops the event once; the next event works.
// REQ: META-008
func TestRowsOfMissingTable(t *testing.T) {
	dir := programDir(t, map[string]string{
		"app.slogic":  "database \"x\" schema \"schema.sql\";\nlibrary sqlmeta;\n",
		"schema.sql":  "schema for sqlite;\ncreate table T (Id int primary key auto, Name text);\n",
		"W.sform.xml": `<form name="W"><edit name="Name"/><button name="Go" caption="Go"/><grid name="Rows" columns="program"/></form>`,
		"W.slogic":    "form [W];\ngrid [Rows] for sqlmeta.rows([Name]);\non click in [Go] { log \"x\"; }\n",
	})
	a := loadDir(t, dir, "missingrows")
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.props["name.value"] = "T"
	w.must("Name", "change", nil)
	if w.props["rows.columns"] == nil || w.props["rows.columns"] == "" {
		t.Error("the field chooses the table")
	}
	w.props["name.value"] = "none"
	if err := w.in.Handle("Name", "change", nil); err == nil || !strings.Contains(err.Error(), "run.no-table") {
		t.Errorf("a missing table: %v", err)
	}
	w.must("Go", "click", nil)
	if w.props["rows.columns"] != "" {
		t.Errorf("the columns that stayed: %v", w.props["rows.columns"])
	}
}

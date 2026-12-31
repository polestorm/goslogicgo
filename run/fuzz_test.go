package run

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
)

// emptyBase is a database without rows: every query succeeds and finds nothing.
type emptyBase struct{}

func (emptyBase) Begin() (Tx, error)                             { return emptyBase{}, nil }
func (emptyBase) Query(string, []any) ([]string, [][]any, error) { return nil, nil, nil }
func (emptyBase) Exec(string, []any) (int64, error)              { return 1, nil }
func (emptyBase) Commit() error                                  { return nil }
func (emptyBase) Rollback() error                                { return nil }

// Structure: the database of the fuzzer has the tables of its schema and one the schema does not know.
func (emptyBase) Structure(string) (*DatabaseStructure, error) {
	return &DatabaseStructure{AnyCaseTables: true, AnyCaseFields: true, Tables: []TableStructure{
		{Name: "Customers", Fields: []FieldStructure{{Name: "Id", Type: "int", NativeType: "INTEGER", Required: true, Key: true, Auto: true}, {Name: "Name", Type: "text", Length: 40}}},
		{Name: "Alien", Fields: []FieldStructure{{Name: "CustomerId", Type: "int", RefTable: "Customers"}, {Name: "Shape", NativeType: "geometry"}, {Name: "Price", Type: "decimal", Length: 12}},
			Indexes: []IndexStructure{{Fields: []string{"CustomerId", "Shape"}, Unique: true}, {Name: "ByPrice", Fields: []string{"Price"}}}},
	}}, nil
}

// SetColumns: the window of the fuzzer takes any columns.
func (w *fakeWindow) SetColumns(grid string, columns []GridColumn) error {
	w.props[grid+".columns"] = fmt.Sprint(columns)
	return nil
}

const fuzzSchema = `schema for sqlite;
create table Customers (Id int primary key auto, Name text not null, City text);
create table Orders (Id int primary key auto, CustomerId int not null references Customers, Total decimal(12,2),
    Paid bool, Day date, Qty int);
`

func fuzzReader(name string, src []byte) (*form.Form, error) {
	f, err := testReader(name, src)
	f.Kinds["grid"] = form.Kind{Rows: true, Events: []string{"change", "open"}, Attributes: []string{"name", "editable"}}
	f.Kinds["lookup"] = form.Kind{Value: true, Rows: true, Events: []string{"change"}, Attributes: []string{"name", "visible"}}
	f.Controls = append(f.Controls, form.Control{Name: "Customer", Kind: "lookup", Set: map[string]string{"source": "Customers"}})
	f.Controls = append(f.Controls, form.Control{Name: "List", Kind: "grid", Columns: []form.Control{{Name: "Name", Kind: "edit"}, {Name: "Qty", Kind: "number"}}},
		form.Control{Name: "Any", Kind: "grid", Set: map[string]string{"columns": "program"}})
	return f, err
}

// FuzzRun: a program accepted by the check does not break the invariants of the machine. An event ends without an
// error, with a message for the user, or with an error with a code and a place, never run.internal ("the check should
// have rejected this"), and two runs give the same window and the same error.
//
// REQ: SAFE-004
func FuzzRun(f *testing.F) {
	for _, body := range []string{
		`on click in [Go] { let $n = 1; while $n < 10 { $n = $n * 3; } [A] = $n; [Out] = "n {$n}" + upper("ab"); }`,
		`on click in [Go] { [A] = 10.5 / 3; [B] = round([A] ?? 0, 2); [C] = div(7, 2) + mod(7, 2); [Name] = if [A] > 3 { "x" } else { "y" }; }`,
		`on click in [Go] { [Day] = addDays(today(), 3); [A] = daysBetween([Day], date(2026, 1, 31)); if [Day] > today() { fail [Day], "Later than {today()}"; } }`,
		`let $total: decimal = 0; rules { [Sum] = ([A] ?? 0) + ([B] ?? 0); [Name].visible = [Sum] > 0; } on click in [Go] { $total = $total + 1; [A] = $total; }`,
		`function f($a: int, $t: text): text { if $a <= 0 { return $t; } return f($a - 1, $t + "x"); } on click in [Go] { [Name] = f(5, ""); [A] = length([Name]); }`,
		`on click in [Go] { for $r in sql(select Id, Name from Customers where Id > 3) { [Name] = $r.Name; } let $c = sql(select count(*) from Orders); [A] = $c; }`,
		`on click in [Go] { sql(insert into Orders (CustomerId, Total) values (1, 2.5)); sql(update Orders set Qty = 1 where Id = 2); sql(delete from Orders where Paid); }`,
		`on click in [Go] { let $r = @Customers(1); if $r.isSet { [Name] = $r.Name; } let $a = [Name] ?? "none"; [Out] = $a; close; }`,
		`grid [List] for sql(select Id, Name from Customers); on click in [Go] { let $n = [List].count; [A] = $n; for $e in [Box].edit { $e.visible = false; } }`,
		`on click in [Go] { let $a = ask "Go {1 + 1}?" answers yesnocancel; if $a.isEmpty { message "none"; } else { message warning "Low" title "T" ok "OK"; } }`,
		`on change in [A] as $s { let $v = $s.value; [B] = $v; } on click in [Go] { if [A].isSet and not [Name].isEmpty or false { [A] = null; } log "x {[A]}"; }`,
		`on click in [Go] { let $n = 9223372036854775807; [A] = $n + 1; }`,
		`on click in [Go] { [A] = 1 / 0; }`,
		`let $sums = repeated(0.00, 12); on click in [Go] { for $i = 1 to $sums.count step 2 { if $i == 3 { continue; } if $i > 7 { break; } $sums[$i] = $sums[$i] + $i; } add 1 to $sums; for $s in $sums { [A] = $s; } [Out] = "{$sums.count}"; }`,
		`function f($t: text[]): text[] { add "x" to $t; return $t; } on click in [Go] { let $p: text[]; $p = split([Name] ?? "a;b", ";"); let $q = f($p); [Out] = join($q, ", ") + substring($q[1], 1, 2); [B] = position("abc", "c"); let $d: decimal[] = list(1, 2); $d[2] = $d[1] / 2; }`,
		`let $c = [Customer].City; on click in [Go] { [Customer] = 7; [Name] = [Customer]."Name"; [Out] = [Customer].[City]; }`,
		`let $t: text = null; grid [List] for sqlmeta.fields($t); on click in [Go] { for $x in sqlmeta.tables() { $t = $x.Name; for $f in sqlmeta.fields($t) { [Name] = $f.RefTable; [A] = $f.Length; } } for $i in sqlmeta.indexes("alien") { [Out] = $i.Fields; } }`,
		`let $t: text = null; grid [Any] for sqlmeta.rows($t); on click in [Go] { $t = "Alien"; [A] = [Any].count; for $r in [Any] { [B] = 1; } } on change in [A] { $t = "none"; }`,
		`grid [List] for sqlmeta.indexes([Name]); on click in [Go] { if sqlmeta.tableExists("alien") and not sqlmeta.fieldExists("Alien", [Name]) { [Name] = "Alien"; } else { [Name] = "none"; } } rules { [A].visible = sqlmeta.tableExists([Name]); }`,
	} {
		f.Add(body)
	}
	for _, body := range []string{
		`form [W] for @Customers as $rec; rules { [Out] = "{[Name].changed} {$rec.City.old}"; } on click in [Go] { if [Name].old.isEmpty { [Name] = "x"; } $rec.City = [Name].old; save; } on change in [A] { [Name] = ($rec).Name.old; }`,
		`form [W] for @Customers as $rec; grid [List] for @Customers; on click in [Go] { for $r in ([List]) { $r.Name = "y"; } let $n = [List].count; [A] = $n; } on change in [A] { delete; }`,
	} {
		f.Add(body)
	}
	f.Fuzz(func(t *testing.T, body string) {
		if !strings.HasPrefix(body, "form") {
			body = "form [W];\n" + body
		}
		file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
		loaded, problems, err := check.Load(fstest.MapFS{
			"app.slogic": file("database \"x\" schema \"schema.sql\";\nlibrary sqlmeta;\nstart [W];\n"), "schema.sql": file(fuzzSchema),
			"W.sform.xml": file("<form/>"), "W.slogic": file(body + "\n"),
		}, check.Options{Forms: fuzzReader})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				return
			}
		}
		all := func() string {
			out := ""
			m := New(loaded, Options{MaxSteps: 3000, Database: emptyBase{},
				Today:  func() time.Time { return time.Date(2026, 12, 20, 15, 4, 5, 0, time.UTC) },
				Random: func(b []byte) (int, error) { return len(b), nil }})
			w := &fakeWindow{props: map[string]any{}, answers: []Answer{Yes, Cancel}}
			in, err := m.Open("W", w)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range [][2]string{{"W", "create"}, {"Go", "click"}, {"A", "change"}} {
				err := in.Handle(e[0], e[1], nil)
				var user *UserError
				var fault *Error
				switch {
				case err == nil, errors.As(err, &user):
				case !errors.As(err, &fault):
					t.Fatalf("%s: an error without a code: %v", e, err)
				case fault.Code == ErrInternal || fault.Code == "" || fault.File == "" || fault.Pos.Line < 1:
					t.Fatalf("%s: %v", e, err)
				case fault.Code == ErrNotSupported && !strings.Contains(fault.Msg, "signed in"):
					// what the machine does not run is a mistake of the check, not of a running program (point 181)
					t.Fatalf("%s: the check let it through: %v", e, err)
				}
				out += fmt.Sprintf("%v; ", err)
			}
			for _, g := range in.Grids() {
				_, n, err := in.Rows(g, RowsQuery{Limit: 10})
				if errors.As(err, new(*Error)) && err.(*Error).Code == ErrInternal {
					t.Fatalf("rows of %s: %v", g, err)
				}
				out += fmt.Sprintf("%d %v; ", n, err)
			}
			return out + w.dump() + fmt.Sprint(w.asked, w.shown, w.closed, w.result)
		}
		if a, b := all(), all(); a != b {
			t.Fatalf("two runs differ:\n%s\n%s", a, b)
		}
	})
}

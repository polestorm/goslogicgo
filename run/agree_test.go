package run

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
)

// strictWindow refuses what the window of sform refuses: a control the form does not have, and the value of a button,
// a group or a grid. The plain fakeWindow takes everything, so it hides such mistakes of the check.
type strictWindow struct {
	*fakeWindow
	form *form.Form
}

func (w strictWindow) refuses(control, property string) error {
	ctl := w.form.Control(control)
	if ctl == nil {
		return fmt.Errorf("no control %s", control)
	}
	if k, _ := w.form.Kind(ctl.Kind); property == "value" && !k.Value {
		return fmt.Errorf("%s has no value", control)
	}
	return nil
}

func (w strictWindow) Get(control, property string) (any, error) {
	if err := w.refuses(control, property); err != nil {
		return nil, err
	}
	return w.fakeWindow.Get(control, property)
}

func (w strictWindow) Set(control, property string, value any) error {
	if err := w.refuses(control, property); err != nil {
		return err
	}
	return w.fakeWindow.Set(control, property, value)
}

// oneRowBase answers every query with one row of the columns it names; with missing set, a query for one record
// finds none.
type oneRowBase struct {
	emptyBase
	missing bool
}

func (b oneRowBase) Begin() (Tx, error) { return b, nil }
func (b oneRowBase) Query(query string, _ []any) ([]string, [][]any, error) {
	list, _, _ := strings.Cut(strings.ToUpper(query), "FROM")
	if strings.Contains(list, "COUNT(") {
		return []string{"n"}, [][]any{{int64(1)}}, nil
	}
	var names []string
	var row []any
	for _, c := range []struct {
		name  string
		value any
	}{{"Id", int64(7)}, {"Name", "Anna"}, {"City", nil}} {
		if strings.Contains(list, strings.ToUpper(c.name)) {
			names, row = append(names, c.name), append(row, c.value)
		}
	}
	if b.missing && strings.Contains(strings.ToUpper(query), "WHERE") {
		return names, nil, nil
	}
	return names, [][]any{row}, nil
}

// TestCheckAgreesWithMachine writes every name with every word after a dot in every place of a statement, and runs
// what the check accepts. A program the check accepts never stops with run.internal or run.not-supported, and the
// window refuses it only where the control is not known before the program runs ($any from [Group].*).
//
// REQ: SAFE-004, TYPE-026
func TestCheckAgreesWithMachine(t *testing.T) {
	const head = "form [W] for @Customers as $rec;\ngrid [List] for @Customers;\ngrid [Any] for sqlmeta.rows([Name]);\nfunction f($p: int): int { return 1; }\n"
	names := []string{"[W]", "[Box]", "[Go]", "[Name]", "[A]", "[Day]", "[Customer]", "[List]", "[Any]", "$rec", "@Customers(1)", "@Customers",
		"sql(select Id, Name from Customers)", "sql(select count(*) from Orders)", "null", "1", `"a"`, "user",
		"sqlmeta.tables()", `sqlmeta.fields("Customers")`, `sqlmeta.tableExists("Customers")`, "$field"}
	local := []string{"$texts", "$numbers", "$texts[1]", "$numbers[$n]", "$i", "list(1, 2)", `split("a;b", ";")`, "$line", "$found", "$one", "$any", "$edit", "$n", "$s", "$z"}
	places := []struct {
		names          []string
		before, after  string
		element, event string
	}{
		{append(local, names...), `on click in [Go] { let $n = 1; let $s = "a"; let $z: text = null; let $one = @Customers(1);
let $texts: text[]; add "a" to $texts; let $numbers = repeated(1.5, 3); for $i = 1 to 2 {
for $field in sqlmeta.fields("Customers") { for $line in [List] { for $found in sql(select Id, Name from Customers) { for $any in [Box].* { for $edit in [Box].edit { `, " } } } } } } }", "Go", "click"},
		{[]string{"$arg"}, "on change in [Name] as $arg { ", " }", "Name", "change"},
		{[]string{"$arg"}, "on change in [Customer] as $arg { ", " }", "Customer", "change"},
		{[]string{"$arg", "$any"}, "on click in [W].button as $arg { let $any = $arg; ", " }", "Go", "click"},
		{[]string{"$arg"}, "function g($arg: @Customers) { ", " } on click in [Go] { g(@Customers(1)); }", "Go", "click"},
	}
	words := []string{"", "isSet", "isEmpty", "old", "changed", "value", "count", "name", "caption", "visible", "kind", "size", "City", `"Name"`, `"isEmpty"`, "edit", "id"}
	second := []string{"", "isSet", "old", "changed", "value", "count", "Name"}
	statements := []string{"let $v = %s;", "if %s { }", "for $i in %s { }", "%s = null;", `%s = "x";`, "%s = 1;", `fail %s, "x";`, `log "{%s}";`,
		"fill matching [Box] from %s;", "fill matching %s from @Customers(1);", "let $v = %s == null;", "let $v = %s ?? null;", "let $v = %s == [Go];",
		"close %s;", "let $v = f(%s);", "let $v = sql(select Id from Customers where Id = %s);", "let $v = sqlmeta.tableExists(%s);", "for $r in sqlmeta.indexes(%s) { let $v = $r.Unique; }", "let $v = sqlmeta.fieldExists(%s, %s);",
		"let $v = %s; let $w = $v.Name;", "let $v = %s; let $w = $v.isSet;",
		"let $v = (%s) == [Go];", "let $v = %s == [Name];",
		"add %s to $texts;", "add 1 to %s;", `add "x" to %s;`, "let $v = %s[1];", "%s[1] = 2;", `%s[1] = "x";`, "let $v = $texts[%s];",
		"let $v: decimal[] = %s;", "let $v: text[] = %s;", "$numbers = %s;", "for $k = 1 to %s { break; }", "for $k = 3 to 1 step %s { continue; }",
		`let $v = join(%s, ",");`, `let $v = split(%s, ",");`, "let $v = list(%s, %s);", "let $v = repeated(%s, 2);", "let $v = repeated(1, %s);",
		"let $v = substring(%s, 1);", `let $v = substring("abc", %s, %s);`, `let $v = position(%s, "a");`, "let $v = if true { %s } else { $texts };"}

	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	accepted, failures := 0, 0
	try := func(place int, source, statement string) {
		loaded, problems, err := check.Load(fstest.MapFS{
			"app.slogic": file("database \"x\" schema \"schema.sql\";\nlibrary sqlmeta;\nstart [W];\n"), "schema.sql": file(fuzzSchema),
			"W.sform.xml": file("<form/>"), "W.slogic": file(source),
		}, check.Options{Forms: fuzzReader})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				return
			}
		}
		accepted++
		window, _ := fuzzReader("W", nil)
		for _, base := range []Database{oneRowBase{}, oneRowBase{missing: true}} {
			in, err := New(loaded, Options{Database: base}).Open("W", strictWindow{&fakeWindow{props: map[string]any{}}, window})
			if err != nil {
				t.Fatal(err)
			}
			if err := in.Handle("W", "create", nil); err != nil {
				t.Fatal(err)
			}
			if _, _, err := in.Rows("List", RowsQuery{Limit: 10}); err != nil {
				t.Fatal(err)
			}
			err = in.Handle(places[place].element, places[place].event, nil)
			var fault *Error
			if !errors.As(err, &fault) {
				continue
			}
			switch fault.Code {
			case ErrInternal, ErrNotSupported:
				if strings.Contains(fault.Msg, "signed in") {
					continue
				}
			case ErrHost:
				if strings.Contains(statement, "$any") || strings.Contains(statement, "$arg") {
					continue
				}
			default:
				continue
			}
			if failures++; failures <= 40 {
				t.Errorf("place %d: %s\n  %v", place, statement, err)
			}
		}
	}
	for i, p := range places {
		for _, name := range p.names {
			for _, word := range words {
				for _, next := range second {
					if word == "" && next != "" {
						continue
					}
					x := name
					for _, w := range []string{word, next} {
						if w != "" {
							x += "." + w
						}
					}
					for _, s := range statements {
						statement := strings.ReplaceAll(s, "%s", x)
						try(i, head+p.before+statement+p.after+"\n", statement)
					}
				}
			}
		}
	}
	for i, p := range places {
		for _, action := range []string{"save", "delete", "cancel", "close", "first", "prior", "next", "last", "new", "logout"} {
			try(i, head+p.before+action+";"+p.after+"\n", action)
		}
	}
	for _, action := range []string{"save", "new", "next"} { // a function meets a block that closes the window
		for _, block := range []string{"after save { close; }", "before save { if [A] == 1 { } else { cancel; } }", "after new { close; }", "after next { close; }"} {
			try(4, head+block+"\nfunction g() { [Name] = \"x\"; "+action+"; } on click in [Go] { g(); }\n", action+" with "+block)
		}
	}
	if accepted < 2000 {
		t.Errorf("only %d programs were accepted; the frame of the test is broken", accepted)
	}
	t.Logf("%d programs accepted and run", accepted)
}

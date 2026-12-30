package run

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// oneCustomer is a database with one row, which an update changes: Id, Name, City.
type oneCustomer struct {
	emptyBase
	row []any
}

func (b *oneCustomer) Begin() (Tx, error) { return b, nil }
func (b *oneCustomer) Query(string, []any) ([]string, [][]any, error) {
	return []string{"Id", "Name", "City"}, [][]any{append([]any{}, b.row...)}, nil
}
func (b *oneCustomer) Exec(query string, args []any) (int64, error) {
	if strings.HasPrefix(query, "UPDATE") {
		copy(b.row, args[:3])
	}
	return 1, nil
}

// TestOld: .old is the value last read or saved, .changed says whether the value differs from it, and a rule that
// reads them is counted again after a save, although no field has changed.
//
// REQ: RUN-051
func TestOld(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	loaded, problems, err := check.Load(fstest.MapFS{
		"app.slogic": file("database \"x\" schema \"schema.sql\";\nstart [W];\n"), "schema.sql": file(fuzzSchema),
		"W.sform.xml": file("<form/>"), "W.slogic": file(`form [W] for @Customers as $rec;
rules { [Out] = "{if [Name].changed { "changed" } else { "same" }} {[Name].old} {$rec.City.old} {if ($rec.City).changed { "city" } else { "-" }}"; }
on click in [Go] { save; }
on change in [A] { $rec.City = "Hel"; [Name] = [Name].old; }
`)}, check.Options{Forms: fuzzReader})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		if !p.Warning {
			t.Fatal(p)
		}
	}
	open := func(base Database, arg any) (*Instance, *fakeWindow) {
		t.Helper()
		w := &fakeWindow{props: map[string]any{}}
		in, err := New(loaded, Options{Database: base}).Open("W", w)
		if err != nil {
			t.Fatal(err)
		}
		if err := in.Handle("W", "create", map[string]any{"arg": arg}); err != nil {
			t.Fatal(err)
		}
		return in, w
	}
	in, w := open(&oneCustomer{row: []any{int64(7), "Anna", ""}}, []any{int64(7)})
	step := func(what, want string) {
		t.Helper()
		if got := w.props["out.value"]; got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}
	handle := func(control, event string) {
		t.Helper()
		if err := in.Handle(control, event, nil); err != nil {
			t.Fatal(err)
		}
	}
	step("as read; an empty text is no change", "same Anna  -")
	w.props["name.value"] = "Ewa"
	handle("Name", "change")
	step("typed", "changed Anna  -")
	w.props["name.value"] = "Anna"
	handle("Name", "change")
	step("typed back", "same Anna  -")
	w.props["name.value"] = "Ewa"
	handle("Go", "click")
	step("saved", "same Ewa  -")
	w.props["name.value"] = "Iza"
	handle("A", "change")
	step("the script takes the old value back", "same Ewa  city")
	// a new record has no earlier values, so a value in it is a change
	in, w = open(emptyBase{}, nil)
	w.props["name.value"] = "Ola"
	handle("Name", "change")
	step("new record", "changed   -")
}

// TestUntouched: a field that shows no difference between no value and an empty text, or between no value and false,
// changes nothing by being shown: the record is not changed, and a save writes back what was in the database.
//
// REQ: RUN-051, RUN-052
func TestUntouched(t *testing.T) {
	in := &Instance{unit: &check.Unit{Form: &form.Form{
		Kinds:    map[string]form.Kind{"check": {Value: true}, "edit": {Value: true}},
		Controls: []form.Control{{Name: "Paid", Kind: "check"}, {Name: "Note", Kind: "edit"}},
	}}}
	paid := &schema.Column{Name: syntax.Name{Text: "Paid"}, Type: schema.Type{Kind: schema.Bool}}
	hidden := &schema.Column{Name: syntax.Name{Text: "Hidden"}, Type: schema.Type{Kind: schema.Bool}}
	note := &schema.Column{Name: syntax.Name{Text: "Note"}, Type: schema.Type{Kind: schema.Text}}
	for _, c := range []struct {
		column   *schema.Column
		old, now any
		want     bool
	}{
		{paid, nil, false, true}, {paid, nil, true, false}, {paid, true, false, false}, {paid, true, true, true},
		{hidden, nil, false, false}, {note, "", nil, true}, {note, nil, nil, true}, {note, "a", nil, false}, {note, nil, "a", false},
	} {
		if got := in.untouched(c.column, c.old, c.now); got != c.want {
			t.Errorf("%s: %v and then %v: untouched %v", c.column.Name.Text, c.old, c.now, got)
		}
	}
}

// TestNoProperty: a control of [Group].* without the property is named in the error.
// REQ: RUN-053
func TestNoProperty(t *testing.T) {
	in, _, _ := start(t, `on click in [Go] { for $c in [Box].* { let $x = $c.enabled; } }`, Options{})
	err := in.Handle("Go", "click", nil)
	if err == nil || !strings.Contains(err.Error(), ErrNoProperty) || !strings.Contains(err.Error(), "[A] (number) has no enabled") {
		t.Errorf("got %v", err)
	}
}

// TestNoRecord: a row that was not found takes no value, and the record of the window is always there.
// REQ: RUN-054
func TestNoRecord(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	handle := func(body string) (*fakeWindow, error) {
		loaded, problems, err := check.Load(fstest.MapFS{
			"app.slogic": file("database \"x\" schema \"schema.sql\";\nstart [W];\n"), "schema.sql": file(fuzzSchema),
			"W.sform.xml": file("<form/>"),
			"W.slogic":    file("form [W] for @Customers as $rec;\non click in [Go] { let $c = @Customers(1); " + body + " }\n"),
		}, check.Options{Forms: fuzzReader})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				t.Fatal(p)
			}
		}
		w := &fakeWindow{props: map[string]any{}}
		in, err := New(loaded, Options{Database: emptyBase{}}).Open("W", w)
		if err != nil {
			t.Fatal(err)
		}
		return w, in.Handle("Go", "click", nil)
	}
	for _, body := range []string{`$c.Name = "x";`, `fill matching $c from sql(select Id, Name from Customers);`} {
		if _, err := handle(body); err == nil || !strings.Contains(err.Error(), ErrNoRecord) {
			t.Errorf("%s: %v", body, err)
		}
	}
	if w, err := handle(`[Out] = "{$rec.isSet} {$rec.isEmpty}";`); err != nil || w.props["out.value"] != "true false" {
		t.Errorf("the record of the window: %v, %v", w.props["out.value"], err)
	}
}

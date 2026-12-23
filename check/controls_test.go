package check

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/form"
)

// testForm to formularz zbudowany ręcznie: jądro nie zna biblioteki formularzy, więc test też jej nie używa.
func testForm(name string, src []byte) (*form.Form, error) {
	if strings.Contains(string(src), "broken") {
		return nil, errors.New("line 1: not a form")
	}
	input := []string{"change", "click", "enter", "exit"}
	return &form.Form{
		Name: "W",
		Kinds: map[string]form.Kind{
			"form":   {Window: true, Events: []string{"create", "show"}},
			"edit":   {Value: true, Events: input, Attributes: []string{"name", "caption", "visible", "readonly"}},
			"number": {Value: true, Events: input, Attributes: []string{"name", "caption", "visible", "readonly"}},
			"button": {Clickable: true, Events: []string{"click"}, Attributes: []string{"name", "caption", "visible", "enabled", "type", "result"}},
			"group":  {Events: []string{"enter", "exit"}, Attributes: []string{"name", "caption", "visible"}},
			"grid":   {Rows: true, Events: []string{"change", "open"}, Attributes: []string{"name", "editable"}},
			"lookup": {Value: true, Rows: true, Events: input, Attributes: []string{"name", "visible"}},
		},
		Controls: []form.Control{
			{Name: "Box", Kind: "group"},
			{Name: "Name", Kind: "edit", Parent: "Box", Variable: []string{"visible"}},
			{Name: "Net", Kind: "number", Parent: "Box", Set: map[string]string{"readonly": "true"}},
			{Name: "CustomerId", Kind: "lookup"},
			{Name: "Lines", Kind: "grid", Variable: []string{"editable"}, Columns: []form.Control{{Name: "A", Kind: "number", Set: map[string]string{"readonly": "true"}}, {Name: "Note", Kind: "edit"}}},
			{Name: "Save", Kind: "button", Set: map[string]string{"type": "save"}},
		},
	}, nil
}

// TestControls: nazwy kontrolek, zdarzeń i właściwości są porównywane z formularzem okna.
// REQ: NAME-008, NAME-009, NAME-010, NAME-011, WARN-001, WARN-002
func TestControls(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	check := func(fsys fstest.MapFS, read form.Reader) string {
		t.Helper()
		problems, err := Program(fsys, Options{Forms: read})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range problems {
			out = append(out, p.Code)
		}
		return strings.Join(out, " ")
	}
	window := func(body string) fstest.MapFS {
		return fstest.MapFS{"W.sform.xml": file("<form/>"), "W.slogic": file("form [W];\n" + body + "\n")}
	}
	cases := []struct{ name, body, want string }{
		{"known names", `on click in [Save] { [Name] = "x"; [Name].visible = false; [Lines].editable = [Net].isSet; let $n = [Lines].count + [Net].value; }`, ""},
		{"window events", `on show { } on create { }`, ""},
		{"spelling of a control", `on click in [save] { [NAME] = "x"; }`, "warn.spelling warn.spelling"},
		{"the window as a container", `on click in [W].button { } on change in [Box].* { } on click in [Save] { for $e in [W].edit { } for $c in [Box].* { } }`, ""},
		{"grid declarations", `grid [Lines] for sql(select 1); rules in [Lines] as $row { $row.A = 1; } before delete in [Lines] as $row { } on open in [Lines] as $row { }`, "program.no-database"},
		{"quoted name and lookup column", `on click in [Save] { let $a = [Net]."Colour"; let $b = [CustomerId].City; }`, ""},
		{"unknown control", `on click in [Save] { [Nam] = "x"; }`, "name.unknown-control"},
		{"unknown control in on", `on click in [Sav] { }`, "name.unknown-control"},
		{"unknown container in a loop", `on click in [Save] { for $e in [Bx].edit { } }`, "name.unknown-control"},
		{"event the control lacks", `on change in [Save] { }`, "name.unknown-event"},
		{"event the kind lacks", `on change in [Box].button { }`, "name.unknown-event"},
		{"event the window lacks", `on resize { }`, "name.unknown-event"},
		{"unknown kind", `on click in [Box].buton { }`, "name.unknown-kind"},
		{"grid that is not one", `grid [Name] for sql(select 1);`, "name.not-a-grid program.no-database"},
		{"rows of a field", `before save in [Net] as $row { }`, "name.not-a-grid"},
		{"unknown property", `on click in [Save] { let $a = [Net].colour; }`, "name.unknown-property"},
		{"count of a field", `on click in [Save] { let $a = [Net].count; }`, "name.unknown-property"},
		{"value of a button", `on click in [Save] { let $a = [Save].value; }`, "name.unknown-property"},
		{"property outside var", `rules { [Net].visible = [Name].isSet; }`, "name.not-variable"},
		{"property outside var in a block", `on click in [Save] { [Save].enabled = false; }`, "name.not-variable"},
	}
	for _, c := range cases {
		if got := check(window(c.body), testForm); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q", c.name, got, c.want)
		}
	}
	// przycisk bez type, bez result i bez obsługi click daje ostrzeżenie (pkt 121); obsługa zbiorcza się liczy
	idle := func(name string, src []byte) (*form.Form, error) {
		f, err := testForm(name, src)
		f.Controls[len(f.Controls)-1].Set = nil
		return f, err
	}
	for body, want := range map[string]string{
		`on change in [Name] { }`:      "warn.idle-button",
		`on click in [Save] { }`:       "",
		`on click in [W].button { }`:   "",
		`on click in [W].* { }`:        "",
		`on click in [Box].button { }`: "warn.idle-button",
	} {
		if got := check(window(body), idle); got != want {
			t.Errorf("idle button, %s: got %q, want %q", body, got, want)
		}
	}
	// bez czytnika zawartość formularza nie jest sprawdzana
	if got := check(window(`on resize in [Nope] { [Nam].colour = 1; }`), nil); got != "" {
		t.Errorf("without a reader: %q", got)
	}
	// plik wspólny nie ma formularza; zgłoszenie jest jedno na plik
	shared := window(``)
	shared["Shared.slogic"] = file("function f(): int { return [Net] + [Name]; }\n")
	if got := check(shared, testForm); got != "name.unknown-control" {
		t.Errorf("shared file: %q", got)
	}
	// formularz odrzucony przez czytnik
	broken := fstest.MapFS{"W.sform.xml": file("broken"), "W.slogic": file("form [W];\non click in [Save] { }\n")}
	if got := check(broken, testForm); got != "program.form-file" {
		t.Errorf("broken form: %q", got)
	}
}

// TestFormFill: formularz, który trzyma wartości w sobie, jest wskazany w programie, który ich tam nie trzyma.
// REQ: NAME-015
func TestFormFill(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	filled := func(name string, src []byte) (*form.Form, error) {
		f, err := testForm(name, src)
		f.Filled = true
		return f, err
	}
	for _, c := range []struct{ name, app, want string }{
		{"no line", "", "W.sform.xml program.formfill"},
		{"sdata", "formfillfile sdata;\n", "W.sform.xml program.formfill"},
		{"sform", "formfillfile sform;\n", ""},
	} {
		fsys := fstest.MapFS{"W.sform.xml": file("<form/>"), "W.slogic": file("form [W];\n")}
		if c.app != "" {
			fsys["app.slogic"] = file(c.app)
		}
		problems, err := Program(fsys, Options{Forms: filled})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range problems {
			out = append(out, p.File+" "+p.Code)
		}
		if got := strings.Join(out, " "); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
)

func libraryProgram(app, script string) fstest.MapFS {
	return fstest.MapFS{
		"app.slogic":  &fstest.MapFile{Data: []byte(app)},
		"W.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
		"W.slogic":    &fstest.MapFile{Data: []byte("form [W];\n" + script)},
	}
}

func libraryForm(string, []byte) (*form.Form, error) {
	value := form.Kind{Value: true, Events: []string{"change"}, Attributes: []string{"name"}}
	return &form.Form{Name: "W",
		Kinds: map[string]form.Kind{"form": {Window: true, Events: []string{"create"}}, "edit": value, "number": value, "file": value, "viewer": value},
		Controls: []form.Control{{Name: "Name", Kind: "edit"}, {Name: "N", Kind: "number"}, {Name: "Up", Kind: "file"},
			{Name: "View", Kind: "viewer"}, {Name: "Same", Kind: "viewer", Set: map[string]string{"from": "Up"}}},
	}, nil
}

// REQ: LIB-004, LIB-005
func TestLibraries(t *testing.T) {
	set, err := library.NewSet(
		library.Library{Name: "doc", Version: "v1", Functions: []library.Function{
			{Name: "sign", Params: []string{"text", "copies"}, Func: func(string, int64) (library.File, error) { return library.File{}, nil }},
			{Name: "note", Params: []string{"text"}, Func: func(*string) {}},
			{Name: "sum", Params: []string{"file"}, Func: func(library.File) string { return "" }},
		}},
		library.Library{Name: "spare", Version: "v1"},
	)
	if err != nil {
		t.Fatal(err)
	}
	const app = "library doc;\nstart [W];\n"
	block := func(s string) string { return "on create { " + s + " }" }
	for _, c := range []struct{ name, app, script, want string }{
		{"used", app, block(`let $f: file = doc.sign([Name], 2); [View] = $f; [Up] = null; doc.note(null); [Name] = doc.sum([Up]) + " {$f.name} {$f.size}"; if $f == [Up] and $f.isSet { [N] = $f.size; }`), ""},
		{"file through a function", app, "function pass($f: file): file { return $f; }\n" + block(`[View] = pass(doc.sign("a", 1));`), ""},
		{"rule", app, "rules { [View] = doc.sign(\"a\", 1); }\n", ""},
		{"unknown library", "library doc;\nlibrary other;\nstart [W];", block(`other.f(1);`), "program.library"},
		{"library twice", "library doc;\nlibrary Doc;\nstart [W];", "", "program.library"},
		{"not named", "start [W];", block(`doc.note("a");`), "name.unknown-function"},
		{"unknown function", app, block(`doc.missing(1);`), "name.unknown-function"},
		{"count of values", app, block(`doc.note();`), "name.arg-count"},
		{"type of a value", app, block(`let $f = doc.sign([Name], "2");`), "type.mismatch"},
		{"decimal for int", app, block(`let $f = doc.sign([Name], 1.5);`), "type.narrowing"},
		{"null for a needed value", app, block(`let $f = doc.sign(null, 1);`), "type.mismatch"},
		{"no result", app, block(`let $x = doc.note("a");`), "type.mismatch"},
		{"file into a text field", app, block(`[Name] = doc.sign("a", 1);`), "type.mismatch"},
		{"file in a text", app, block(`let $f = doc.sign("a", 1); [Name] = "{$f}";`), "type.mismatch"},
		{"files in order", app, block(`let $b = [Up] < [View];`), "type.mismatch"},
		{"word of a file", app, block(`let $f = doc.sign("a", 1); let $x = $f.path;`), "type.mismatch"},
		{"viewer with from", app, block(`[Same] = doc.sign("a", 1);`), "name.not-variable"},
	} {
		problems, err := Program(libraryProgram(c.app, c.script), Options{Forms: libraryForm, Libraries: set})
		if err != nil {
			t.Fatal(err)
		}
		var codes []string
		for _, p := range problems {
			if !p.Warning {
				codes = append(codes, p.Code)
			}
		}
		if got := strings.Join(codes, " "); got != c.want {
			t.Errorf("%s: %q, want %q\n%v", c.name, got, c.want, problems)
		}
	}
	// a shared file with the name of a library; a library the program did not name does not get in the way of files
	files := libraryProgram(app, "")
	files["Doc.slogic"] = &fstest.MapFile{Data: []byte("function f() { }")}
	if problems, _ := Program(files, Options{Forms: libraryForm, Libraries: set}); len(problems) != 1 || problems[0].Code != ErrLibrary {
		t.Errorf("a file with the name of a library: %v", problems)
	}
	files = libraryProgram("start [W];", block("spare.f();"))
	files["spare.slogic"] = &fstest.MapFile{Data: []byte("function f() { }")}
	if problems, _ := Program(files, Options{Forms: libraryForm, Libraries: set}); len(problems) != 0 {
		t.Errorf("a file with the name of a library the program does not use: %v", problems)
	}
	// a program sees only the libraries it named
	loaded, _, _ := Load(libraryProgram(app, ""), Options{Forms: libraryForm, Libraries: set})
	if len(loaded.Libraries) != 1 || loaded.Libraries[0].Name != "doc" {
		t.Errorf("libraries of the program: %v", loaded.Libraries)
	}
	// a file does not go into a query
	files = libraryProgram("database \"d.db\" schema \"s.sql\";\n"+app, block(`sql(insert into T (A) values ([Up]));`))
	files["s.sql"] = &fstest.MapFile{Data: []byte("schema for sqlite;\ncreate table T (Id int primary key auto, A text);")}
	if problems, _ := Program(files, Options{Forms: libraryForm, Libraries: set}); len(problems) == 0 || problems[0].Code != ErrTypeMismatch {
		t.Errorf("a file in a query: %v", problems)
	}
}

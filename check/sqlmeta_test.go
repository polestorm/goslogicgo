package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/form"
)

// REQ: META-001, META-002, META-008
func TestSQLMeta(t *testing.T) {
	reader := func(string, []byte) (*form.Form, error) {
		value := form.Kind{Value: true, Events: []string{"change"}, Attributes: []string{"name"}}
		return &form.Form{Name: "W",
			Kinds: map[string]form.Kind{"form": {Window: true, Events: []string{"create"}}, "edit": value, "grid": {Rows: true, Attributes: []string{"name", "editable"}}},
			Controls: []form.Control{{Name: "Name", Kind: "edit"}, {Name: "List", Kind: "grid"}, {Name: "Edited", Kind: "grid", Set: map[string]string{"editable": "true"}},
				{Name: "Any", Kind: "grid", Set: map[string]string{"columns": "program"}}}}, nil
	}
	const app = "database \"x\" schema \"schema.sql\";\nlibrary sqlmeta;\n"
	block := func(s string) string { return "on create { " + s + " }" }
	for _, c := range []struct{ name, app, script, want string }{
		{"grids", app, "let $t: text = null;\ngrid [List] for sqlmeta.fields($t);\n", ""},
		{"a grid that reads a field", app, "grid [List] for SQLMeta.Indexes([Name]);\n", "warn.spelling"},
		{"loop", app, block(`for $f in sqlmeta.fields("T") { let $n: int = $f.Length ?? 0; [Name] = $f.NativeType; if $f.Key { [Name] = $f.RefTable; } }`), ""},
		{"values", app, block(`if sqlmeta.tableExists([Name]) and not sqlmeta.fieldExists("T", "Id") { [Name] = "x"; }`), ""},
		{"rule", app, "rules { [Name] = if sqlmeta.tableExists(\"T\") { \"a\" } else { \"b\" }; }\n", ""},
		{"without the line", strings.Replace(app, "library sqlmeta;", "", 1), block(`if sqlmeta.tableExists("T") { }`), "name.unknown-function"},
		{"a grid without the line", strings.Replace(app, "library sqlmeta;", "", 1), "grid [List] for sqlmeta.tables();\n", "name.unknown-function"},
		{"without a database", "library sqlmeta;", "grid [List] for sqlmeta.tables();\n", "program.no-database"},
		{"the line twice", app + "library SQLMeta;", "", "program.library"},
		{"a column that is not there", app, block(`for $f in sqlmeta.fields("T") { [Name] = $f.Size; }`), "name.unknown-column"},
		{"a column of another type", app, block(`for $f in sqlmeta.fields("T") { let $n: int = $f.Name; }`), "type.mismatch"},
		{"a number as a name", app, block(`if sqlmeta.tableExists(7) { }`), "type.mismatch"},
		{"a number as a name in a grid", app, "grid [List] for sqlmeta.fields(7);\n", "type.mismatch"},
		{"too many values", app, block(`for $t in sqlmeta.tables("T") { }`), "name.arg-count"},
		{"no such function", app, "grid [List] for sqlmeta.views();\n", "name.unknown-function"},
		{"rows of a table", app, "grid [Any] for sqlmeta.rows([Name]);\non create { [Name] = \"T\"; let $n = [Any].count; }\n", ""},
		{"rows in a grid with columns", app, "grid [List] for sqlmeta.rows([Name]);\n", "grid.columns"},
		{"another source in a grid without columns", app, "grid [Any] for sqlmeta.tables();\n", "grid.columns"},
		{"rows in a loop", app, block(`for $r in sqlmeta.rows("T") { }`), "type.mismatch"},
		{"a value of a row", app, "grid [Any] for sqlmeta.rows(\"T\");\n" + block(`for $r in [Any] { [Name] = $r.Name; }`), "name.unknown-column"},
		{"rows in a variable", app, block(`let $t = sqlmeta.tables();`), "type.mismatch"},
		{"a value in a grid", app, "grid [List] for sqlmeta.tableExists(\"T\");\n", "type.mismatch"},
		{"another function in a grid", app, "grid [List] for other.rows();\n", "type.mismatch name.unknown-function"},
		{"a loop over a value", app, block(`for $t in sqlmeta.tableExists("T") { }`), "type.mismatch"},
		{"editing", app, "grid [Edited] for sqlmeta.tables();\n", "grid.read-only"},
		{"detail", app, "detail [List] for sqlmeta.tables();\n", "name.no-link"},
		{"a window over it", app, "", "form"},
	} {
		head := "form [W];\n"
		if c.want == "form" {
			head, c.want = "form [W] for sqlmeta.tables();\n", "name.no-record"
		}
		problems, err := Program(fstest.MapFS{
			"app.slogic":  &fstest.MapFile{Data: []byte(c.app)},
			"schema.sql":  &fstest.MapFile{Data: []byte("schema for sqlite;\n")},
			"W.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
			"W.slogic":    &fstest.MapFile{Data: []byte(head + c.script)},
		}, Options{Forms: reader})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, p := range problems {
			got[p.Code] = true
		}
		want := strings.Fields(c.want)
		ok := len(got) == len(want)
		for _, code := range want {
			ok = ok && got[code]
		}
		if !ok {
			t.Errorf("%s: want %q, got %v", c.name, c.want, problems)
		}
	}

	b, problems, err := ReadBuild(fstest.MapFS{"app.slogic": {Data: []byte("library sqlmeta;\n")}})
	if err != nil || len(problems) != 0 || len(b.Libraries) != 0 {
		t.Error("sqlmeta needs no compiling:", b, problems, err)
	}
	_, problems, _ = ReadBuild(fstest.MapFS{"app.slogic": {Data: []byte("library sqlmeta from \"./x\";\n")}})
	if len(problems) != 1 || problems[0].Code != ErrLibrarySource {
		t.Error("the name is taken:", problems)
	}
}

// REQ: META-007
func TestRowOfAnEvent(t *testing.T) {
	reader := func(string, []byte) (*form.Form, error) {
		return &form.Form{Name: "W", Kinds: map[string]form.Kind{"form": {Window: true, Events: []string{"create"}},
			"grid": {Rows: true, Events: []string{"click", "select"}, RowEvents: []string{"select"}, Attributes: []string{"name"}}},
			Controls: []form.Control{{Name: "List", Kind: "grid"}}}, nil
	}
	for script, want := range map[string]string{
		"on select in [List] as $row { let $x = $row.Name; }": "",
		"on click in [List] { }":                              "",
		"on click in [List] as $row { }":                      "name.no-row",
	} {
		problems, err := Program(libraryProgram("start [W];", script), Options{Forms: reader})
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, p := range problems {
			got += p.Code
		}
		if got != want {
			t.Errorf("%s: %v", script, problems)
		}
	}
}

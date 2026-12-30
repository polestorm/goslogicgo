package deploy

import (
	"errors"
	"slices"
	"testing"
	"testing/fstest"
)

func files(extra map[string]string) fstest.MapFS {
	m := fstest.MapFS{
		"app.slogic":      {Data: []byte("program \"Notes\" version \"2\";\nrunmode window;\n")},
		"seed.sql":        {Data: []byte("")},
		"migration.sql":   {Data: []byte("-- slogic migration: x\n")},
		"notes.db":        {Data: []byte("rows")},
		"Form.sdata.xml":  {Data: []byte("<data/>")},
		"README.md":       {Data: []byte("# notes")},
		".hidden":         {Data: []byte("x")},
		"migrations/a":    {Data: []byte("x")},
		"dist/notes/a.db": {Data: []byte("x")},
	}
	for name, text := range extra {
		m[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return m
}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// REQ: DEP-001
func TestPlanFiles(t *testing.T) {
	pkg, problems, err := Plan(files(map[string]string{"Tools.slogic": "function twice($n: int): int {\n  return $n * 2;\n}\n"}), Options{})
	if err != nil {
		t.Fatalf("%v %v", err, problems)
	}
	if want := []string{"Tools.slogic", "app.slogic", "seed.sql"}; !slices.Equal(pkg.Files, want) {
		t.Errorf("files: %v", pkg.Files)
	}
	if want := []string{"Form.sdata.xml", "README.md", "migration.sql", "migrations/", "notes.db"}; !slices.Equal(pkg.Left, want) {
		t.Errorf("left: %v", pkg.Left)
	}
	if pkg.Name != "Notes" || pkg.Version != "2" || pkg.RunMode != "window" || pkg.Engine != "" {
		t.Errorf("program: %+v", pkg)
	}
	if pkg.RunnerSource != "" || pkg.RunnerName != "" || pkg.Dir != "" || pkg.NeedsConnection {
		t.Errorf("a package without a system: %+v", pkg)
	}

	// an error in a file that travels stops the package; an error in a file that stays does not exist for the recipient
	_, problems, err = Plan(files(map[string]string{"Broken.slogic": "function ( {"}), Options{})
	if code(err) != CodeProgram || len(problems) == 0 {
		t.Fatalf("a program with errors: %v, %d problems", err, len(problems))
	}
}

// REQ: DEP-002
func TestPlanRunner(t *testing.T) {
	for _, c := range []struct{ system, proc, source, name string }{
		{"windows", "", "slrun-windows-amd64.exe", "slrun.exe"},
		{"macos", "", "slrun-macos-arm64", "slrun"},
		{"macos", "amd64", "slrun-macos-amd64", "slrun"},
		{"linux", "arm64", "slrun-linux-arm64", "slrun"},
	} {
		pkg, _, err := Plan(files(nil), Options{System: c.system, Processor: c.proc})
		if err != nil || pkg.RunnerSource != c.source || pkg.RunnerName != c.name || pkg.Dir != c.system {
			t.Errorf("%s %s: %+v, %v", c.system, c.proc, pkg, err)
		}
	}
	if _, _, err := Plan(files(nil), Options{System: "amiga"}); code(err) != CodeSystem {
		t.Errorf("an unknown system: %v", err)
	}
	if _, _, err := Plan(files(nil), Options{System: "linux", Processor: "386"}); code(err) != CodeProcessor {
		t.Errorf("an unknown processor: %v", err)
	}
	if _, _, err := Plan(files(nil), Options{Processor: "arm64"}); code(err) != CodeProcessor {
		t.Errorf("a processor without a system: %v", err)
	}
	if got := Processors("macos")[0] + Processors("windows")[0] + Systems()[0]; got != "arm64amd64windows" {
		t.Errorf("lists for a tool: %s", got)
	}
}

// REQ: DEP-003
func TestPlanConnection(t *testing.T) {
	server := map[string]string{
		"app.slogic":     "program \"Notes\" version \"2\";\ndatabase schema \"schema.sql\";\n",
		"schema.sql":     "schema for postgresql;\ncreate table Note (\n  Id integer primary key auto,\n  Text text not null\n);\n",
		"connection.ini": "[connection]\nuser = author\npass = secret\nbase = dev\n",
	}
	pkg, problems, err := Plan(files(server), Options{})
	if err != nil {
		t.Fatalf("%v %v", err, problems)
	}
	if !pkg.NeedsConnection || pkg.Engine != "postgresql" || pkg.Connection != nil || !slices.Contains(pkg.Left, "connection.ini") {
		t.Errorf("a server program without a connection file: %+v", pkg)
	}
	client := []byte("[connection]\nhost = db.example\nuser = notes\npass = open\nbase = notes\n")
	pkg, problems, err = Plan(files(server), Options{Connection: client})
	if err != nil {
		t.Fatalf("%v %v", err, problems)
	}
	if pkg.NeedsConnection || string(pkg.Connection) != string(client) {
		t.Errorf("a server program with a connection file: %+v", pkg)
	}
	// also when the author has no connection file of their own
	delete(server, "connection.ini")
	if _, _, err := Plan(files(server), Options{Connection: client}); err != nil {
		t.Errorf("no connection file at the author's: %v", err)
	}

	if _, _, err := Plan(files(server), Options{Connection: []byte("[connection]\nwho = me\n")}); code(err) != CodeConnection {
		t.Errorf("a wrong connection file: %v", err)
	}
	if _, _, err := Plan(files(server), Options{Connection: []byte("[connection]\nuser = a\npass = sealed:1:AAAA\nbase = b\n")}); code(err) != CodeSealed {
		t.Errorf("a sealed password: %v", err)
	}
	// a program with its database in a file does not accept a connection file: the package would not pass the check at the recipient
	local := map[string]string{
		"app.slogic": "program \"Notes\" version \"2\";\ndatabase \"notes.db\" schema \"schema.sql\";\n",
		"schema.sql": "schema for sqlite;\ncreate table Note (\n  Id integer primary key auto,\n  Text text not null\n);\n",
	}
	if _, problems, err := Plan(files(local), Options{Connection: client}); code(err) != CodeProgram || len(problems) == 0 {
		t.Errorf("a connection file for a program on SQLite: %v", err)
	}
	if pkg, _, err := Plan(files(local), Options{}); err != nil || pkg.Engine != "sqlite" || pkg.NeedsConnection {
		t.Errorf("a program on SQLite: %+v, %v", pkg, err)
	}
}

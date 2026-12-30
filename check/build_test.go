package check

import (
	"testing"
	"testing/fstest"
)

// Library lines with from, and the binary line: what may be written and what follows from it.
//
// REQ: LIB-011
func TestReadBuild(t *testing.T) {
	read := func(app string) (Build, []Problem) {
		t.Helper()
		b, problems, err := ReadBuild(fstest.MapFS{"App.slogic": {Data: []byte(app)}})
		if err != nil {
			t.Fatal(err)
		}
		return b, problems
	}
	b, problems := read("library barcode from \"example.com/go/barcode\" version \"v1.2.0\";\nlibrary qms from \"../go/qms\";\nlibrary other;\nbinary \"qms\";\nstart [W];")
	if len(problems) != 0 || b.Binary != "qms" || len(b.Libraries) != 3 ||
		b.Libraries[0] != (LibrarySource{"barcode", "example.com/go/barcode", "v1.2.0"}) || b.Libraries[0].Local() ||
		b.Libraries[1] != (LibrarySource{"qms", "../go/qms", ""}) || !b.Libraries[1].Local() || b.Libraries[2].From != "" {
		t.Errorf("%+v %v", b, problems)
	}
	for _, c := range []struct{ line, code string }{
		{`library a from "example.com/a";`, ErrLibrarySource},
		{`library a from "example.com/a" version "latest";`, ErrLibrarySource},
		{`library a version "v1.0.0";`, ErrLibrarySource},
		{`library a from "./a" version "v1.0.0";`, ErrLibrarySource},
		{`library a from "/usr/a";`, ErrLibrarySource},
		{`library a from "..\\a";`, ErrLibrarySource},
		{`library a from "a";`, ErrLibrarySource},
		{`library a from "-toolexec=x.com/a" version "v1.0.0";`, ErrLibrarySource},
		{`library a from "example.com/../a" version "v1.0.0";`, ErrLibrarySource},
		{`library a from "";`, ErrLibrarySource},
		{`binary "qms.exe";`, ErrBinary},
		{`binary "../qms";`, ErrBinary},
		{`binary "";`, ErrBinary},
	} {
		if _, problems := read("start [W];\n" + c.line); len(problems) != 1 || problems[0].Code != c.code || problems[0].Pos.Line != 2 {
			t.Errorf("%s: %v", c.line, problems)
		}
	}
	// the ordinary check shows the same, and binary may be written once
	problems, err := Program(libraryProgram("start [W];\nbinary \"a\";\nbinary \"b/\";", ""), Options{Forms: libraryForm})
	if err != nil || len(problems) != 2 || problems[0].Code != ErrBinary || problems[1].Code != ErrBinary {
		t.Errorf("%v %v", problems, err)
	}
	loaded, problems, _ := Load(libraryProgram("binary \"a\";\nstart [W];", ""), Options{Forms: libraryForm})
	if len(problems) != 0 || loaded.Binary != "a" {
		t.Errorf("%v", problems)
	}
	// a library that belongs to slogic does not need from, and from names another one with the same name
	b, _ = read("library Barcode;\nlibrary other;\nlibrary barcode from \"./b\";")
	if !b.Libraries[0].Included() || b.Libraries[1].Included() || b.Libraries[2].Included() {
		t.Errorf("%+v", b.Libraries)
	}
	if b, problems, err := ReadBuild(fstest.MapFS{}); err != nil || problems != nil || b.Binary != "" || b.Libraries != nil {
		t.Error("a program without app.slogic")
	}
}

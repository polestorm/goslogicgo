package deploy

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/library"
)

// REQ: LIB-008
func TestLibraryVersions(t *testing.T) {
	set := func(version string) *library.Set {
		s, err := library.NewSet(library.Library{Name: "doc", Version: version}, library.Library{Name: "spare", Version: "v9"})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	program := fstest.MapFS{
		"app.slogic":  &fstest.MapFile{Data: []byte("library doc;\nstart [W];")},
		"W.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
		"W.slogic":    &fstest.MapFile{Data: []byte("form [W];")},
	}
	pkg, problems, err := Plan(program, Options{Libraries: set("v1.2.0")})
	if err != nil {
		t.Fatal(err, problems)
	}
	if !strings.HasSuffix(string(pkg.Libraries), "\ndoc v1.2.0\n") || strings.Contains(string(pkg.Libraries), "spare") {
		t.Fatalf("%q", pkg.Libraries)
	}
	if _, _, err := Plan(program, Options{}); err == nil {
		t.Error("a program was packed without its library")
	}
	dir := fstest.MapFS{LibrariesFile: &fstest.MapFile{Data: pkg.Libraries}}
	if err := CheckLibraries(dir, set("v1.2.0").Libraries()[:1]); err != nil {
		t.Error(err)
	}
	if err := CheckLibraries(fstest.MapFS{}, set("v2").Libraries()); err != nil {
		t.Error("a directory that is not a package:", err)
	}
	var e *Error
	for name, c := range map[string]struct {
		text string
		used []*library.Entry
		want string
	}{
		"other version": {string(pkg.Libraries), set("v1.3.0").Libraries()[:1], "built with v1.2.0, this slrun has v1.3.0"},
		"added later":   {string(pkg.Libraries), set("v1.2.0").Libraries(), "library spare: the package was built without it"},
		"broken file":   {"doc", set("v1").Libraries()[:1], "libraries.txt:1"},
	} {
		err := CheckLibraries(fstest.MapFS{LibrariesFile: &fstest.MapFile{Data: []byte(c.text)}}, c.used)
		if !errors.As(err, &e) || e.Code != CodeLibraries || !strings.Contains(e.Msg, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

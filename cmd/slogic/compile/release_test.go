package compile

import (
	"runtime/debug"
	"testing"
)

// TestRelease: the source of slogic comes from a release only, whether the program is slogic itself or, like Studio, uses
// it; a build from a directory or from a commit has none.
//
// REQ: LIB-013
func TestRelease(t *testing.T) {
	slogic := func(version string) debug.Module { return debug.Module{Path: mainModule, Version: version} }
	replaced := slogic("v0.1.0")
	replaced.Replace = &debug.Module{Path: "../goslogicgo"}
	studio := debug.Module{Path: "example.test/studio", Version: "v3.0.0"}
	dep := slogic("v0.2.1")
	for _, c := range []struct {
		name string
		info debug.BuildInfo
		want string
	}{
		{"slogic from a release", debug.BuildInfo{Main: slogic("v0.1.0")}, "v0.1.0"},
		{"slogic from a directory", debug.BuildInfo{Main: slogic("(devel)")}, ""},
		{"slogic from a changed directory", debug.BuildInfo{Main: slogic("v0.1.0+dirty")}, ""},
		{"slogic from a commit", debug.BuildInfo{Main: slogic("v0.1.1-0.20261230113700-7162ab9691b0")}, ""},
		{"a program that uses slogic", debug.BuildInfo{Main: studio, Deps: []*debug.Module{&dep}}, "v0.2.1"},
		{"a program that uses a directory", debug.BuildInfo{Main: studio, Deps: []*debug.Module{&replaced}}, ""},
	} {
		if got := releaseIn(&c.info); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	const want = "module slogic.local/binary\n\ngo 1.26\n\nrequire " + mainModule + " v0.1.0\nrequire example.test/lib v0.0.0\nreplace example.test/lib => \"/x/lib\"\n"
	if got := moduleFile([]string{mainModule, "example.test/lib"}, map[string]string{"example.test/lib": "/x/lib"}, "v0.1.0"); got != want {
		t.Errorf("go.mod:\n%s\nwant:\n%s", got, want)
	}
}

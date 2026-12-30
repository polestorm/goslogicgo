package runner

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/cmd/slogic/command"
	"github.com/polestorm/goslogicgo/deploy"
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// labels is a set with the library of the example in the given version.
func labels(t *testing.T, version string) *library.Set {
	t.Helper()
	l := label.Library
	l.Version = version
	set, err := library.NewSet(l)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// The package of a program with a library starts only in an slrun with the same version of the library.
//
// REQ: LIB-008
func TestPackageWithLibrary(t *testing.T) {
	out := t.TempDir()
	src := filepath.Join("..", "..", "..", "examples", "labels")
	var stdout, stderr bytes.Buffer
	if code := command.Build([]string{"-o", out, src}, labels(t, "v1.0.0"), &stdout, &stderr); code != 0 {
		t.Fatalf("build: %d\n%s%s", code, &stdout, &stderr)
	}
	dir := filepath.Join(out, "labels")
	manifest, err := os.ReadFile(filepath.Join(dir, deploy.LibrariesFile))
	if err != nil || !strings.Contains(string(manifest), "\nlabel v1.0.0\n") {
		t.Fatalf("%q %v", manifest, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "label")); err == nil {
		t.Error("the Go code of the library travels with the program")
	}
	start := func(dir string, set *library.Set) error {
		var log []string
		p := &program.Program{Dir: dir, Libraries: set, Log: func(line string) { log = append(log, line) }}
		defer p.Close()
		h, err := p.Build()
		if err != nil {
			return errors.New(err.Error() + "\n" + strings.Join(log, "\n"))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1/", nil))
		if rec.Code >= 400 {
			return errors.New(rec.Body.String())
		}
		return nil
	}
	if err := start(dir, labels(t, "v1.0.0")); err != nil {
		t.Error(err)
	}
	if err := start(dir, labels(t, "v1.1.0")); err == nil || !strings.Contains(err.Error(), "built with v1.0.0, this slrun has v1.1.0") {
		t.Errorf("another version: %v", err)
	}
	if err := start(dir, nil); err == nil || !strings.Contains(err.Error(), "program.library") {
		t.Errorf("no library: %v", err)
	}
	if err := start(src, labels(t, "v1.1.0")); err != nil {
		t.Errorf("a directory that is not a package: %v", err)
	}
	// building a program that no longer uses libraries removes the old list
	hello := filepath.Join(t.TempDir(), "labels")
	if err := os.CopyFS(hello, os.DirFS(filepath.Join("..", "..", "..", "examples", "hello"))); err != nil {
		t.Fatal(err)
	}
	if code := command.Build([]string{"-o", out, hello}, nil, &stdout, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, deploy.LibrariesFile)); !os.IsNotExist(err) {
		t.Errorf("the old list of libraries stays: %v", err)
	}
}

// The application's own slrun (../labels) checks and packs a program with a library that the plain one does not have.
//
// REQ: LIB-009
func TestOwnRunner(t *testing.T) {
	bin := t.TempDir()
	built := map[string]string{}
	for name, dir := range map[string]string{"plain": "..", "labels": "../labels"} {
		built[name] = filepath.Join(bin, name+".exe")
		if out, err := exec.Command("go", "build", "-tags", "sform", "-o", built[name], dir).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	src := filepath.Join("..", "..", "..", "examples", "labels")
	if out, err := exec.Command(built["labels"], "check", src).CombinedOutput(); err != nil || len(out) != 0 {
		t.Errorf("check: %v\n%s", err, out)
	}
	if out, err := exec.Command(built["labels"], "build", "-o", filepath.Join(bin, "pack"), src).CombinedOutput(); err != nil || !strings.Contains(string(out), deploy.LibrariesFile) {
		t.Errorf("build: %v\n%s", err, out)
	}
	// an editor that disappeared: the input is empty, so the program gives its address and ends
	if out, err := exec.Command(built["labels"], "embed", src).Output(); err != nil || !strings.HasPrefix(string(out), `{"type":"ready"`) {
		t.Errorf("embed: %v\n%s", err, out)
	}
	if out, err := exec.Command(built["plain"], "check", src).CombinedOutput(); err == nil || !strings.Contains(string(out), "program.library") {
		t.Errorf("check without the library: %v\n%s", err, out)
	}
}

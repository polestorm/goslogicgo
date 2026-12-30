package runner

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/cmd/slogic/command"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/sformbind"
)

const compiledLibrary = `package %NAME%

import "github.com/polestorm/goslogicgo/library"

var Library = library.Library{Name: "%NAME%", Version: "v1.0.0", Functions: []library.Function{
	{Name: "twice", Params: []string{"text"}, Func: func(s string) string { return s + s }},
}}
`

func write(t *testing.T, files map[string]string) {
	t.Helper()
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// slogic itself compiles the file with the libraries of a program: one from a directory, the other from a module in
// the given version.
//
// REQ: LIB-013
func TestCompile(t *testing.T) {
	root := t.TempDir()
	source, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLOGIC_SOURCE", source)

	// the module example.test/remote comes from a directory that acts as a module server; the rest comes from the cache
	// of this machine
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	fileURL := func(dir string) string { return "file:///" + strings.TrimPrefix(filepath.ToSlash(dir), "/") }
	proxy := filepath.Join(root, "proxy")
	t.Setenv("GOPROXY", fileURL(proxy)+","+fileURL(filepath.Join(strings.TrimSpace(string(out)), "cache", "download")))
	t.Setenv("GOMODCACHE", filepath.Join(root, "modcache"))
	t.Setenv("GOPRIVATE", "")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOFLAGS", "-modcacherw")
	publish := func(body string) {
		mod := "module example.test/remote\n\ngo 1.26\n"
		var z bytes.Buffer
		w := zip.NewWriter(&z)
		for name, text := range map[string]string{"go.mod": mod, "remote.go": body} {
			f, _ := w.Create("example.test/remote@v1.0.0/" + name)
			f.Write([]byte(text))
		}
		w.Close()
		at := filepath.Join(proxy, "example.test", "remote", "@v")
		write(t, map[string]string{filepath.Join(at, "list"): "v1.0.0\n", filepath.Join(at, "v1.0.0.info"): `{"Version":"v1.0.0"}`,
			filepath.Join(at, "v1.0.0.mod"): mod, filepath.Join(at, "v1.0.0.zip"): z.String()})
	}
	remote := strings.ReplaceAll(compiledLibrary, "%NAME%", "remote")
	publish(remote)

	dir := filepath.Join(root, "my program", "demo")
	app := "library remote from \"example.test/remote\" version \"v1.0.0\";\nlibrary near from \"../go/near\";\nbinary \"demo-app\";\n"
	write(t, map[string]string{
		filepath.Join(root, "my program", "go", "go.mod"):         "module example.test/near\n\ngo 1.26\n",
		filepath.Join(root, "my program", "go", "near", "lib.go"): strings.ReplaceAll(compiledLibrary, "%NAME%", "near"),
		filepath.Join(dir, "app.slogic"):                          app,
		filepath.Join(dir, "W.sform.xml"):                         `<form name="W"><edit name="Text"/><button name="Go" caption="Go"/></form>`,
		filepath.Join(dir, "W.slogic"):                            "form [W];\n\non click in [Go] {\n  [Text] = remote.twice(near.twice(\"a\"));\n}\n",
	})
	var stdout, stderr bytes.Buffer
	call := func(f func() int) (int, string) {
		stdout.Reset()
		stderr.Reset()
		code := f()
		return code, stdout.String() + stderr.String()
	}

	file := filepath.Join(root, "own.exe")
	if code, text := call(func() int { return command.Compile([]string{"-o", file, dir}, &stdout, &stderr) }); code != 0 {
		t.Fatalf("compile: %d\n%s", code, text)
	}
	described, err := exec.Command(file, "describe").Output()
	if err != nil {
		t.Fatal(err)
	}
	set, err := library.FromDescription(described)
	if err != nil || set.Library("near") == nil || set.Library("remote").Function("twice") == nil {
		t.Errorf("describe: %v\n%s", err, described)
	}
	// the description is enough to check the program without compiling
	if code, text := call(func() int { return command.Check([]string{dir}, nil, set, &stdout, &stderr) }); code != 0 {
		t.Errorf("check with the description: %d\n%s", code, text)
	}
	sum, err := os.ReadFile(filepath.Join(dir, "go.sum"))
	if err != nil || !strings.Contains(string(sum), "example.test/remote v1.0.0 h1:") || strings.Contains(string(sum), "modernc.org") {
		t.Errorf("go.sum: %v\n%s", err, sum)
	}

	build := func(args ...string) (int, string) {
		return call(func() int { return command.Build(append(args, dir), nil, &stdout, &stderr) })
	}
	if code, text := build("-os", "windows,linux"); code != 0 {
		t.Fatalf("build: %d\n%s", code, text)
	}
	for _, name := range []string{"windows/demo-app.exe", "linux/demo-app", "linux/demo/libraries.txt", "windows/LICENSES.txt", "linux/demo/app.slogic"} {
		if _, err := os.Stat(filepath.Join(dir, "dist", filepath.FromSlash(name))); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dist", "linux", "demo", "go.sum")); err == nil {
		t.Error("go.sum travels with the program")
	}

	write(t, map[string]string{filepath.Join(dir, "app.slogic"): strings.Replace(app, "demo-app", "Demo", 1)})
	if code, text := build("-os", "linux"); code == 0 || !strings.Contains(text, "are both called") {
		t.Errorf("the name of the directory: %d\n%s", code, text)
	}
	write(t, map[string]string{filepath.Join(dir, "app.slogic"): app + "library other;\n"})
	if code, text := build(); code == 0 || !strings.Contains(text, "library other does not say from") {
		t.Errorf("a line without from: %d\n%s", code, text)
	}

	// the same version with other content does not pass
	write(t, map[string]string{filepath.Join(dir, "app.slogic"): app})
	publish(remote + "\n// changed\n")
	t.Setenv("GOMODCACHE", filepath.Join(root, "modcache2"))
	if code, text := build(); code == 0 || !strings.Contains(text, "checksum mismatch") {
		t.Errorf("a changed module: %d\n%s", code, text)
	}

	// without a directory the source comes from the release this test was built from; in a workspace there is none
	if !builtFromRelease() {
		t.Setenv("SLOGIC_SOURCE", "")
		if code, text := build(); code == 0 || !strings.Contains(text, "SLOGIC_SOURCE") {
			t.Errorf("without the source: %d\n%s", code, text)
		}
	}
	t.Setenv("PATH", "")
	if code, text := build(); code == 0 || !strings.Contains(text, "go.dev/dl") {
		t.Errorf("without the compiler: %d\n%s", code, text)
	}
}

// builtFromRelease: slogic is here a dependency in a version, not the directory of a workspace.
func builtFromRelease() bool {
	info, ok := debug.ReadBuildInfo()
	return ok && slices.ContainsFunc(info.Deps, func(m *debug.Module) bool {
		return m.Path == "github.com/polestorm/goslogicgo" && m.Replace == nil && strings.HasPrefix(m.Version, "v")
	})
}

// A library that belongs to slogic needs neither from nor a go.sum next to the program; a plain slrun says how to add it.
//
// REQ: LIB-015
func TestIncludedLibrary(t *testing.T) {
	source, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLOGIC_SOURCE", source)
	dir := filepath.Join(t.TempDir(), "barcodes")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(source, "examples", "barcodes"))); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, "dist"))
	var stdout, stderr bytes.Buffer
	if code := command.Check([]string{dir}, sformbind.Read, nil, &stdout, &stderr); code != 0 || stdout.Len() != 0 {
		t.Fatalf("check: %d\n%s%s", code, &stdout, &stderr)
	}
	if code := command.Compile([]string{dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("compile: %d\n%s%s", code, &stdout, &stderr)
	}
	described, err := exec.Command(strings.TrimSpace(stdout.String()), "describe").Output()
	if err != nil {
		t.Fatal(err)
	}
	set, err := library.FromDescription(described)
	if err != nil || set.Library("barcode").Function("ean13") == nil {
		t.Errorf("describe: %v\n%s", err, described)
	}
	if _, err := os.Stat(filepath.Join(dir, "go.sum")); err == nil {
		t.Error("a library of slogic leaves go.sum in the program")
	}
	empty, err := library.NewSet()
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := command.Check([]string{dir}, sformbind.Read, empty, &stdout, &stderr); code == 0 || !strings.Contains(stdout.String()+stderr.String(), "names a library of slogic: barcode") {
		t.Errorf("an slrun without the library: %d\n%s%s", code, &stdout, &stderr)
	}
}

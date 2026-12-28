package project

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/check"
)

// TestRootFiles: w katalogu głównym leżą najwyżej LICENSE, NOTICE, README.md i go.mod (go.sum tylko przy
// zależnościach); pliki ukryte się nie liczą. Szkielet docs/ i requirements/ jest na miejscu.
// REQ: API-002
func TestRootFiles(t *testing.T) {
	allowed := []string{"LICENSE", "NOTICE", "README.md", "go.mod"}
	if strings.Contains(readFile(t, "go.mod"), "require") {
		allowed = append(allowed, "go.sum")
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !slices.Contains(allowed, e.Name()) {
			t.Errorf("file %s does not belong in the repository root (allowed: %v)", e.Name(), allowed)
		}
	}
	for _, p := range []string{
		"LICENSE", "NOTICE", "README.md", "go.mod",
		"docs/adr/0001-scope-and-language.md", "docs/adr/0002-readiness-criteria.md", "docs/adr/open-questions.md",
		"docs/spec.md", "docs/roadmap.md", "docs/testing.md", "docs/test-log.md", "docs/provenance.md",
		"docs/CHANGELOG.md", "docs/errors.md", "requirements/README.md", ".github/workflows/test.yml",
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	license := readFile(t, "LICENSE")
	if !strings.Contains(license, "Apache License") || !strings.Contains(license, "Version 2.0") {
		t.Error("LICENSE is not the Apache License 2.0")
	}
}

// TestGoVersion: każdy go.mod w repozytorium (moduł główny, cmd/, tools/) ma „go 1.26”; CI testuje na 1.26
// i bieżącym wydaniu.
// REQ: API-003
func TestGoVersion(t *testing.T) {
	var mods []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (p == "out" || (strings.HasPrefix(d.Name(), ".") && p != ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "go.mod" {
			mods = append(mods, p)
		}
		return nil
	})
	if len(mods) == 0 {
		t.Fatal("no go.mod found")
	}
	for _, m := range mods {
		if !slices.Contains(strings.Split(readFile(t, m), "\n"), "go 1.26") {
			t.Errorf("%s: want the line \"go 1.26\"", m)
		}
	}
	if !strings.Contains(readFile(t, ".github/workflows/test.yml"), `go: ["1.26", "stable"]`) {
		t.Error(`CI does not test on ["1.26", "stable"]`)
	}
}

// TestDependencies: moduł zależy tylko od wydanych tagów wymienionych modułów rodziny (ADR 0002 pkt 2 i 3, ADR
// 0001 pkt 163 i 176). Sterowniki baz nie są zależnością modułu.
// REQ: SAFE-001
func TestDependencies(t *testing.T) {
	allowed := map[string]bool{"github.com/polestorm/gosformgo": true, "github.com/polestorm/gosqldiffgo": true,
		"github.com/polestorm/godecimalgo": true}
	for _, line := range strings.Split(readFile(t, "go.mod"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "require" && f[1] != "(" {
			f = f[1:]
		}
		if len(f) < 2 || !strings.Contains(f[0], "/") || f[0] == "github.com/polestorm/goslogicgo" {
			continue
		}
		if !allowed[f[0]] {
			t.Errorf("go.mod requires %s, which is not allowed", f[0])
		}
		if strings.Contains(f[1], "-0.") || strings.Count(f[1], "-") >= 2 {
			t.Errorf("go.mod requires %s at %s; only a released tag is allowed", f[0], f[1])
		}
	}
}

// TestImports: pakiety biblioteki (pliki bez _test.go, poza internal/project, cmd/ i tools/) importują tylko
// bibliotekę standardową i własny moduł (wiązanie sformbind także gosformgo, a jądro nie importuje wiązania; moduł libraries także rodzinę go*go);
// nie importują cgo, sieci, procesów, unsafe ani os. Skrypt nie ma więc
// jak sięgnąć do plików ani sieci inaczej niż przez wiązania (ADR 0002 pkt 6).
// REQ: SAFE-002
func TestImports(t *testing.T) {
	forbidden := map[string]bool{
		"C": true, "net": true, "os": true, "os/exec": true, "syscall": true, "unsafe": true, "plugin": true,
	}
	fset := token.NewFileSet()
	n := 0
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "out" || p == "tools" || p == "cmd" || p == "examples" || p == "testdata" ||
				strings.HasSuffix(p, "/testdata") || p == filepath.Join("internal", "project") ||
				(strings.HasPrefix(d.Name(), ".") && p != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			t.Error(err)
			return nil
		}
		n++
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			switch {
			case forbidden[path] || strings.HasPrefix(path, "net/"):
				t.Errorf("%s imports %s", p, path)
			case strings.HasPrefix(path, "github.com/polestorm/gosformgo/") && strings.HasPrefix(p, "sformbind"+string(filepath.Separator)):
				// wiązanie z sform to jedyny pakiet, który zna bibliotekę formularzy (ADR 0001 pkt 11)
			case strings.HasPrefix(p, "libraries"+string(filepath.Separator)) && strings.HasPrefix(path, "github.com/polestorm/"):
				// warstwy między bibliotekami go*go a slogic: osobny moduł (ADR 0001 pkt 176)
			case strings.HasPrefix(path, "github.com/polestorm/gosqldiffgo/") &&
				(strings.HasPrefix(p, "sqldb"+string(filepath.Separator)) || strings.HasPrefix(p, "sqlimport"+string(filepath.Separator))):
				// schemat bazy czyta, porównuje i zapisuje gosqldiffgo (ADR 0001 pkt 163)
			case path == "github.com/polestorm/godecimalgo/decimal" &&
				(strings.HasPrefix(p, "run"+string(filepath.Separator)) || strings.HasPrefix(p, "library"+string(filepath.Separator))):
				// rachunek dziesiętny maszyny i liczby w bibliotekach (ADR 0001 pkt 176)
			case strings.HasSuffix(path, "/sformbind"):
				t.Errorf("%s imports the binding %s; the kernel does not know the form library", p, path)
			case strings.Contains(first, ".") && !strings.HasPrefix(path, "github.com/polestorm/goslogicgo/"):
				t.Errorf("%s imports %s, outside the module", p, path)
			}
		}
		return nil
	})
	if n == 0 {
		t.Error("no library files found")
	}
}

// TestErrorCodesDocumented: kody błędów w kodzie i w docs/errors.md są te same.
// REQ: API-005
func TestErrorCodesDocumented(t *testing.T) {
	code := regexp.MustCompile("= \"((?:syntax|sql|schema|program|name|type|rule|grid|warn|run|sqltext|migration|deploy)\\.[a-z-]+)\"")
	doc := regexp.MustCompile("`((?:syntax|sql|schema|program|name|type|rule|grid|warn|run|sqltext|migration|deploy)\\.[a-z-]+)`")
	inCode, inDoc := map[string]bool{}, map[string]bool{}
	for _, f := range []string{"syntax/errors.go", "schema/schema.go", "check/check.go", "run/machine.go", "run/db.go", "sqltext/sqltext.go", "sqldb/migration.go", "deploy/deploy.go"} {
		for _, m := range code.FindAllStringSubmatch(readFile(t, f), -1) {
			inCode[m[1]] = true
		}
	}
	for _, m := range doc.FindAllStringSubmatch(readFile(t, "docs/errors.md"), -1) {
		inDoc[m[1]] = true
	}
	if len(inCode) < 30 {
		t.Fatalf("only %d error codes found in the code", len(inCode))
	}
	for c := range inCode {
		if !inDoc[c] {
			t.Errorf("%s is not described in docs/errors.md", c)
		}
	}
	for c := range inDoc {
		if !inCode[c] {
			t.Errorf("docs/errors.md describes %s, which the code does not have", c)
		}
	}
}

// TestIncludedLibraries: lista bibliotek należących do slogic zgadza się z katalogami modułu libraries, każda jest
// opisana w libraries/README.md, a kody jej błędów w docs/errors.md. Moduł zależy tylko od wydanych tagów rodziny.
// REQ: LIB-015
func TestIncludedLibraries(t *testing.T) {
	entries, err := os.ReadDir("libraries")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if !slices.Equal(dirs, check.IncludedLibraries) {
		t.Errorf("libraries/ has %v, check.IncludedLibraries %v", dirs, check.IncludedLibraries)
	}
	readme, codes := readFile(t, "libraries/README.md"), readFile(t, "docs/errors.md")
	for _, name := range dirs {
		if !strings.Contains(readme, "\n## "+name+"\n") {
			t.Errorf("libraries/README.md has no section %s", name)
		}
		files, _ := filepath.Glob("libraries/" + name + "/*.go")
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			for _, m := range regexp.MustCompile(`"(`+name+`\.[a-z-]+)[:"]`).FindAllStringSubmatch(readFile(t, f), -1) {
				if !strings.Contains(codes, "`"+m[1]+"`") {
					t.Errorf("%s is not described in docs/errors.md", m[1])
				}
			}
		}
	}
	mod := readFile(t, "libraries/go.mod")
	released := regexp.MustCompile(`^github\.com/polestorm/\S+ v\d+\.\d+\.\d+$`)
	_, rest, _ := strings.Cut(mod, "require (")
	rest, _, _ = strings.Cut(rest, ")")
	for _, line := range strings.Split(strings.TrimSpace(rest), "\n") {
		if !released.MatchString(strings.TrimSpace(line)) {
			t.Errorf("libraries/go.mod: %q is not a released module of the family", line)
		}
	}
	if strings.Contains(mod, "replace") {
		t.Error("libraries/go.mod has a replace line")
	}
}

// TestSharedToolFiles: pliki, które cmd/slogic i tools/slrun mają każde u siebie (to dwa moduły, a biblioteka
// nie importuje os ani os/exec), są takie same od wiersza „package”.
func TestSharedToolFiles(t *testing.T) {
	// treść pliku od wiersza „package”, bez niego: pakiety nazywają się różnie
	body := func(path string) string {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(src), "\npackage ")
		if strings.HasPrefix(string(src), "package ") {
			rest = strings.TrimPrefix(string(src), "package ")
		}
		_, rest, _ = strings.Cut(rest, "\n")
		return rest
	}
	for _, pair := range [][2]string{
		{filepath.Join("cmd", "slogic", "show.go"), filepath.Join("tools", "slrun", "runner", "show.go")},
		{filepath.Join("cmd", "slogic", "session.go"), filepath.Join("tools", "slrun", "program", "session.go")},
		{filepath.Join("cmd", "slogic", "markdown.go"), filepath.Join("tools", "slrun", "program", "markdown.go")},
		{filepath.Join("cmd", "slogic", "restart_unix.go"), filepath.Join("tools", "slrun", "runner", "restart_unix.go")},
		{filepath.Join("cmd", "slogic", "restart_windows.go"), filepath.Join("tools", "slrun", "runner", "restart_windows.go")},
	} {
		if body(pair[0]) != body(pair[1]) {
			t.Errorf("%s and %s differ", pair[0], pair[1])
		}
	}
}

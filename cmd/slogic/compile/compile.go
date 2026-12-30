// Package compile makes the file that runs a program with libraries written in Go: slrun with the libraries that
// app.slogic names (ADR 0001, decision 176). It writes a Go program of a few lines in a temporary directory and
// calls the Go compiler, which has to be on the machine; the person who uses the program does not need it.
package compile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/check"
)

// SourceVariable is the environment variable with the directory of the source of slogic.
const SourceVariable = "SLOGIC_SOURCE"

// SumFile is the file with the checksums of the Go modules, kept in the directory of the program. Compiling writes it
// when a library comes from a module; a module whose content has changed under the same version is then refused.
const SumFile = "go.sum"

const (
	mainModule   = "github.com/polestorm/goslogicgo"
	runnerModule = mainModule + "/tools/slrun"
	libsModule   = mainModule + "/libraries" // the libraries that belong to slogic
)

// ErrNoCompiler says that the Go compiler is not on this machine.
var ErrNoCompiler = errors.New("the program uses libraries written in Go, and compiling them needs the Go compiler, which was not found; it comes from https://go.dev/dl")

// Target is a system and a processor in the names of slogic: "windows", "macos" or "linux" and "amd64" or "arm64".
// The zero Target is this machine.
type Target struct{ System, Processor string }

// Needed reports whether the libraries can be compiled in: every library line says from or names a library of slogic. A
// program without libraries, or with other library lines only, uses an slrun made by hand. A mixture is an error.
func Needed(b check.Build) (bool, error) {
	with := 0
	missing := ""
	for _, l := range b.Libraries {
		if l.From != "" || l.Included() {
			with++
		} else {
			missing = l.Name
		}
	}
	if with > 0 && missing != "" {
		return false, fmt.Errorf("the line of library %s does not say from \"…\", and it is not a library of slogic (%s), so it cannot be compiled in with the others", missing, strings.Join(check.IncludedLibraries, ", "))
	}
	return with > 0, nil
}

// Compiler compiles for one program.
type Compiler struct {
	dir     string // the directory of the program
	work    string // the temporary directory with the Go program
	base    []byte // the module checksums of slogic itself
	modules bool   // some library comes from a module, so its checksum belongs to the program
	log     io.Writer
}

// New prepares the Go program for the program in dir. source is the directory with the source of slogic; empty means
// the variable SourceVariable, and without it the release of slogic this program was built from. What the Go compiler
// says goes to log. Close removes the temporary files.
func New(dir string, b check.Build, source string, log io.Writer) (*Compiler, error) {
	if _, err := exec.LookPath("go"); err != nil {
		return nil, ErrNoCompiler
	}
	if source == "" {
		source = os.Getenv(SourceVariable)
	}
	version := ""
	if source == "" {
		if version = release(); version == "" {
			return nil, fmt.Errorf("the source of slogic is needed to compile libraries in, because this program was not built from a release of slogic: name its directory with -source or in %s", SourceVariable)
		}
	}
	dir, err := real(dir)
	if err != nil {
		return nil, err
	}
	c := &Compiler{dir: dir, log: log}
	order := []string{mainModule, runnerModule}
	if slices.ContainsFunc(b.Libraries, check.LibrarySource.Included) {
		order = append(order, libsModule)
	}
	replaced := map[string]string{}
	var sums [][]byte
	if version == "" {
		if source, err = real(source); err != nil {
			return nil, err
		}
		for _, m := range order {
			root := filepath.Join(source, filepath.FromSlash(strings.TrimPrefix(m, mainModule)))
			if name, err := moduleName(root); err != nil {
				return nil, fmt.Errorf("the source of slogic: %w", err)
			} else if name != m {
				return nil, fmt.Errorf("the source of slogic: %s holds the module %s, not %s", root, name, m)
			}
			replaced[m] = root
			sums = append(sums, readSum(root))
		}
	}
	c.base = bytes.Join(sums, nil)

	var imports, values strings.Builder
	var get []string
	for i, l := range b.Libraries {
		from := l.From
		if l.Included() {
			from = path.Join(libsModule, strings.ToLower(l.Name))
		} else if l.Local() {
			lib, err := real(filepath.Join(dir, filepath.FromSlash(l.From)))
			if err != nil {
				return nil, fmt.Errorf("library %s: %w", l.Name, err)
			}
			root, module, err := findModule(lib)
			if err != nil {
				return nil, fmt.Errorf("library %s: %w", l.Name, err)
			}
			if was, ok := replaced[module]; ok && was != root {
				return nil, fmt.Errorf("library %s: the module %s is used from two directories, %s and %s", l.Name, module, was, root)
			} else if !ok {
				replaced[module] = root
				order = append(order, module)
				sums = append(sums, readSum(root))
			}
			rel, err := filepath.Rel(root, lib)
			if err != nil {
				return nil, err
			}
			from = path.Join(module, filepath.ToSlash(rel))
		} else {
			c.modules = true
			get = append(get, l.From+"@"+l.Version)
		}
		fmt.Fprintf(&imports, "\tlib%d %s\n", i, strconv.Quote(from))
		fmt.Fprintf(&values, "lib%d.Library, ", i)
	}

	mod := moduleFile(order, replaced, version)
	main := "// Written by slogic compile.\npackage main\n\nimport (\n" + imports.String() + "\t\"" + runnerModule + "/runner\"\n)\n\nfunc main() { runner.Main(" + strings.TrimSuffix(values.String(), ", ") + ") }\n"
	if c.work, err = os.MkdirTemp("", "slogic-compile-"); err != nil {
		return nil, err
	}
	sum := bytes.Join(append(sums, readSum(dir)), nil)
	for name, text := range map[string][]byte{"go.mod": []byte(mod), "main.go": []byte(main), SumFile: sum} {
		if err := os.WriteFile(filepath.Join(c.work, name), text, 0o644); err != nil {
			c.Close()
			return nil, err
		}
	}
	for _, g := range get {
		if err := c.run(nil, "get", g); err != nil {
			c.Close()
			return nil, fmt.Errorf("%s cannot be fetched: %w", g, err)
		}
	}
	return c, nil
}

// moduleFile writes the go.mod of the Go program: a module with a directory is taken from it, any other in the given
// version. All modules of slogic are released together under one version.
func moduleFile(order []string, replaced map[string]string, version string) string {
	mod := "module slogic.local/binary\n\ngo 1.26\n\n"
	for _, m := range order {
		if root, ok := replaced[m]; ok {
			mod += fmt.Sprintf("require %s v0.0.0\nreplace %s => %s\n", m, m, strconv.Quote(filepath.ToSlash(root)))
		} else {
			mod += fmt.Sprintf("require %s %s\n", m, version)
		}
	}
	return mod
}

// release is the version of slogic this program was built from; empty when it was built from a directory.
func release() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return releaseIn(info)
}

var released = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func releaseIn(info *debug.BuildInfo) string {
	for _, m := range append([]*debug.Module{&info.Main}, info.Deps...) {
		if m.Path == mainModule && m.Replace == nil && released.MatchString(m.Version) {
			return m.Version
		}
	}
	return ""
}

// Close removes the temporary files.
func (c *Compiler) Close() { os.RemoveAll(c.work) }

// Build writes the file that runs the program on the target.
func (c *Compiler) Build(out string, t Target) error {
	out, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	var env []string
	if t != (Target{}) {
		system, ok := map[string]string{"windows": "windows", "macos": "darwin", "linux": "linux"}[t.System]
		if !ok {
			return fmt.Errorf("the system is windows, macos or linux, not %q", t.System)
		}
		if t.Processor != "amd64" && t.Processor != "arm64" {
			return fmt.Errorf("the processor is amd64 or arm64, not %q", t.Processor)
		}
		env = []string{"GOOS=" + system, "GOARCH=" + t.Processor}
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := c.run(env, "build", "-mod=mod", "-trimpath", "-ldflags=-s -w", "-o", out, "."); err != nil {
		return fmt.Errorf("the libraries were not compiled in: %w", err)
	}
	return c.keepSum()
}

func (c *Compiler) run(env []string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Dir = c.work
	// a workspace somebody stands in would change the modules; without cgo one machine builds for every system
	cmd.Env = append(append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0"), env...)
	cmd.Stdout, cmd.Stderr = c.log, c.log
	return cmd.Run()
}

// keepSum saves next to the program the checksums of the modules that are not in the checksums of slogic itself.
func (c *Compiler) keepSum() error {
	if !c.modules {
		return nil
	}
	now, err := os.ReadFile(filepath.Join(c.work, SumFile))
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for line := range strings.Lines(string(c.base)) {
		known[strings.TrimSpace(line)] = true
	}
	var own strings.Builder
	for line := range strings.Lines(string(now)) {
		if line = strings.TrimSpace(line); line != "" && !known[line] {
			known[line] = true
			own.WriteString(line + "\n")
		}
	}
	if own.String() == string(readSum(c.dir)) {
		return nil
	}
	return os.WriteFile(filepath.Join(c.dir, SumFile), []byte(own.String()), 0o644)
}

func readSum(dir string) []byte {
	src, err := os.ReadFile(filepath.Join(dir, SumFile))
	if err != nil {
		return nil
	}
	return append(bytes.TrimRight(src, "\r\n"), '\n')
}

func real(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(dir)
}

// findModule: the Go module the directory belongs to.
func findModule(dir string) (root, module string, err error) {
	for root = dir; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			module, err = moduleName(root)
			return root, module, err
		}
		if root == filepath.Dir(root) {
			return "", "", fmt.Errorf("%s is not in a Go module: neither it nor a directory above it has a go.mod", dir)
		}
	}
}

var moduleLine = regexp.MustCompile(`(?m)^module[ \t]+("[^"\r\n]+"|[^ \t\r\n]+)`)

func moduleName(root string) (string, error) {
	src, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	m := moduleLine.FindSubmatch(src)
	if m == nil {
		return "", fmt.Errorf("%s has no module line", filepath.Join(root, "go.mod"))
	}
	name := strings.Trim(string(m[1]), `"`)
	if strings.ContainsAny(name, "`\\ ") {
		return "", fmt.Errorf("%s names the module %q", filepath.Join(root, "go.mod"), name)
	}
	return name, nil
}

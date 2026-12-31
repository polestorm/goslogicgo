package check

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// Build is what app.slogic says about the file that runs the program (ADR 0001, decision 176).
type Build struct {
	// Binary is the name of the file, without .exe, or empty.
	Binary string
	// Libraries are the libraries the program names, in the order of their lines, without sqlmeta, which is built in.
	Libraries []LibrarySource
}

// IncludedLibraries are the libraries that come with slogic, in lower case: library barcode; needs no from. Their
// packages are in the module github.com/polestorm/goslogicgo/libraries, each in the directory of its name.
var IncludedLibraries = []string{"barcode"}

// LibrarySource says where the Go package of a library is.
type LibrarySource struct {
	Name string // as the program writes it
	// From is a path of a Go package, a directory that starts with "./" or "../", or empty when the line has no from.
	From string
	// Version is the version of the Go module; empty for a directory.
	Version string
}

// Local reports whether the library comes from a directory next to the program.
func (s LibrarySource) Local() bool { return strings.HasPrefix(s.From, ".") }

// Included reports whether the library comes with slogic: the line has no from and names one of IncludedLibraries.
func (s LibrarySource) Included() bool {
	return s.From == "" && slices.Contains(IncludedLibraries, strings.ToLower(s.Name))
}

// ReadBuild reads app.slogic only: a tool needs it before it has the libraries that Load asks for. A program
// without app.slogic gives an empty Build. With a problem among the results the Build is not complete.
func ReadBuild(dir fs.FS) (Build, []Problem, error) {
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return Build{}, nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(e.Name(), "app.slogic") {
			continue
		}
		src, err := fs.ReadFile(dir, e.Name())
		if err != nil {
			return Build{}, nil, err
		}
		tree, errs := syntax.Parse(src, syntax.Options{})
		b, more := readBuild(tree)
		var problems []Problem
		for _, e2 := range append(errs, more...) {
			problems = append(problems, Problem{File: e.Name(), Error: e2})
		}
		return b, problems, nil
	}
	return Build{}, nil, nil
}

var (
	// the paths go into a Go file and into the go command, so only what a real module path has is allowed
	packagePath   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(\.[a-z0-9][a-z0-9-]*)+(/[A-Za-z0-9_~-][A-Za-z0-9._~-]*)+$`)
	moduleVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)
	binaryName    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

func readBuild(tree *syntax.File) (Build, []*syntax.Error) {
	var b Build
	var errs []*syntax.Error
	report := func(pos syntax.Pos, code, msg string) {
		errs = append(errs, &syntax.Error{Code: code, Msg: msg, Pos: pos})
	}
	for _, d := range tree.Decls {
		switch d := d.(type) {
		case *syntax.BinaryDecl:
			b.Binary = literal(d.Name)
			if !binaryName.MatchString(b.Binary) || strings.HasSuffix(b.Binary, ".") || strings.HasSuffix(strings.ToLower(b.Binary), ".exe") {
				report(d.Name.Pos, ErrBinary, "the name of the binary has letters, digits, dots, hyphens and underscores, and no .exe: Windows gets it by itself")
			}
		case *syntax.LibraryDecl:
			s := LibrarySource{Name: d.Name.Text, From: literal(d.From), Version: literal(d.Version)}
			if strings.EqualFold(s.Name, syntax.SQLMeta) { // built in: there is nothing to compile
				if d.From != nil || d.Version != nil {
					report(d.Name.Pos, ErrLibrarySource, "sqlmeta is built into slogic, so its line has no from and no version: library sqlmeta;")
				}
				continue
			}
			b.Libraries = append(b.Libraries, s)
			local := strings.HasPrefix(s.From, "./") || strings.HasPrefix(s.From, "../")
			switch {
			case d.From == nil && d.Version != nil:
				report(d.Version.Pos, ErrLibrarySource, "a version needs from: library "+s.Name+" from \"…\" version \"v1.0.0\";")
			case d.From == nil:
			case local && strings.ContainsAny(s.From, "\\\n\r"), !local && !packagePath.MatchString(s.From):
				report(d.From.Pos, ErrLibrarySource, "from holds the path of a Go package (example.com/go/barcode) or a directory that starts with ./ or ../, with forward slashes")
			case local && d.Version != nil:
				report(d.Version.Pos, ErrLibrarySource, "a library from a directory has no version here")
			case !local && d.Version == nil:
				report(d.From.Pos, ErrLibrarySource, "a library from a Go module needs its version: from \"…\" version \"v1.0.0\"")
			case !local && !moduleVersion.MatchString(s.Version):
				report(d.Version.Pos, ErrLibrarySource, "the version is that of a Go module, such as v1.0.0")
			}
		}
	}
	return b, errs
}

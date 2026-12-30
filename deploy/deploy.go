// Package deploy works out the package of a slogic program for the person who will use it: which files of the
// program travel, which stay with the author, and which file runs the program on the target system. It reads
// the program and writes nothing; the tool that calls it copies the files (the command slogic build does, and
// an editor can do the same behind a window).
package deploy

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/connection"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
)

// Runner is the name of the file that runs programs where they are used (the module tools/slrun).
const Runner = "slrun"

// LicensesFile holds the licences of the software inside a runner. It stands next to the file it speaks of, both in the
// directory runners and in a package.
const LicensesFile = "LICENSES.txt"

// Error codes of the package. The texts may change; the codes do not.
const (
	CodeSystem     = "deploy.system"     // the target system is not windows, macos or linux
	CodeProcessor  = "deploy.processor"  // the processor is not amd64 or arm64, or is given without a system
	CodeProgram    = "deploy.program"    // the program has errors
	CodeConnection = "deploy.connection" // the connection file cannot be read
	CodeLibraries  = "deploy.libraries"  // the libraries of the package are not those of the tool that runs it
	CodeSealed     = "deploy.sealed"     // the password of the connection file is sealed with the key of this machine
)

// Error is an error of this package with its stable code.
type Error struct {
	Code string
	Msg  string
}

func (e *Error) Error() string { return e.Code + ": " + e.Msg }

// Systems lists the target systems in the order a tool should offer them.
func Systems() []string { return []string{"windows", "macos", "linux"} }

// Processors lists the processors of a target system, the usual one first.
func Processors(system string) []string {
	if system == "macos" {
		return []string{"arm64", "amd64"}
	}
	return []string{"amd64", "arm64"}
}

// Options says what the package is for.
type Options struct {
	// System is the system of the person who gets the package: "windows", "macos" or "linux". Empty: the
	// package holds the program only, to be put next to a runner that is already there.
	System string
	// Processor is "amd64" or "arm64"; empty means the usual one of the system (Processors).
	Processor string
	// Connection is the text of a connection file to put in the package as connection.ini, or nil.
	Connection []byte
	// Forms reads form files, as in check.Options; without it the forms are not checked.
	Forms form.Reader
	// Libraries holds the libraries the tool was built with, as in check.Options.
	Libraries *library.Set
}

// Package is the result of Plan: what to copy and what to tell the author.
type Package struct {
	// Name and Version are what app.slogic says about the program, or empty.
	Name, Version string
	// RunMode is how the program asks to be shown ("browser", "window", "server"), or empty.
	RunMode string
	// Engine is the database engine of the program: "sqlite", "mysql", "postgresql", or empty without a database.
	Engine string
	// Files are the names of the files of the program that travel, in the order of their names.
	Files []string
	// Left are the names of what stays with the author (a directory ends with a slash).
	Left []string
	// Connection is the text for connection.ini in the package, or nil.
	Connection []byte
	// Libraries is the text of LibrariesFile in the package, or nil for a program that uses no libraries.
	Libraries []byte
	// NeedsConnection says that the program works on a database server and the package has no connection
	// file: one has to be written where the program will run.
	NeedsConnection bool
	// RunnerSource is the name of the file to take the runner from, such as "slrun-windows-amd64.exe", and
	// RunnerName its name in the package, such as "slrun.exe", or the name app.slogic gives (binary "qms";). Both are empty without Options.System.
	RunnerSource, RunnerName string
	// Dir is the directory of the package inside the directory "dist" of the program: the system, or empty.
	Dir string
}

// Travels says whether a file of a program directory goes to the person who uses the program: scripts, forms,
// the schema and the first rows. The database, the connection file, the file of database changes, the sample
// data of forms and everything else stay.
func Travels(name string) bool {
	if strings.EqualFold(name, "migration.sql") {
		return false
	}
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".slogic") || strings.HasSuffix(lower, ".sform.xml") || strings.HasSuffix(lower, ".sql")
}

// Plan checks the program in dir and says what its package holds. The problems are those of check.Load; with
// an error among them, or with wrong options, the package is nil and the error has a code of this package.
// A connection file is checked together with the program, as the machine that runs the package will read it:
// a program with its database in a file takes none.
func Plan(dir fs.FS, opts Options) (*Package, []check.Problem, error) {
	p := &Package{Dir: opts.System}
	switch opts.System {
	case "":
		if opts.Processor != "" {
			return nil, nil, &Error{CodeProcessor, "a processor needs a system"}
		}
	case "windows", "macos", "linux":
		proc := opts.Processor
		if proc == "" {
			proc = Processors(opts.System)[0]
		}
		if proc != "amd64" && proc != "arm64" {
			return nil, nil, &Error{CodeProcessor, "the processor is amd64 or arm64"}
		}
		ext := ""
		if opts.System == "windows" {
			ext = ".exe"
		}
		p.RunnerSource = Runner + "-" + opts.System + "-" + proc + ext
		p.RunnerName = Runner + ext
	default:
		return nil, nil, &Error{CodeSystem, "the system is windows, macos or linux"}
	}
	if opts.Connection != nil {
		cfg, errs := connection.Parse(opts.Connection)
		if len(errs) > 0 {
			return nil, nil, &Error{CodeConnection, errs[0].Error()}
		}
		if cfg.Sealed() {
			return nil, nil, &Error{CodeSealed, "the password of the connection file is sealed with the key of this machine and cannot be read on another; write it in the open, it is sealed again on the first start there"}
		}
		p.Connection = opts.Connection
	}
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return nil, nil, err
	}
	// the program as the recipient will see it: only the files that travel, and the connection file from the options
	view := packed{FS: dir, conn: opts.Connection}
	for _, e := range entries {
		name := e.Name()
		switch {
		case strings.HasPrefix(name, "."):
		case e.IsDir():
			if name != "dist" {
				p.Left = append(p.Left, name+"/")
			}
		case Travels(name):
			p.Files = append(p.Files, name)
		default:
			p.Left = append(p.Left, name)
		}
	}
	sort.Strings(p.Files)
	sort.Strings(p.Left)
	loaded, problems, err := check.Load(view, check.Options{Forms: opts.Forms, Libraries: opts.Libraries})
	if err != nil {
		return nil, problems, err
	}
	for _, pr := range problems {
		if !pr.Warning {
			return nil, problems, &Error{CodeProgram, "the program has errors"}
		}
	}
	p.Name, p.Version, p.RunMode = loaded.Name, loaded.Version, loaded.RunMode
	if p.RunnerName != "" && loaded.Binary != "" {
		p.RunnerName = loaded.Binary + strings.TrimPrefix(p.RunnerName, Runner)
	}
	p.Libraries = libraries(loaded.Libraries)
	if loaded.Schema != nil {
		p.Engine = loaded.Schema.Dialect
		p.NeedsConnection = p.Engine != "sqlite" && opts.Connection == nil
	}
	return p, problems, nil
}

// packed shows the directory of the program as it will look in the package: without the files that stay, and with the
// connection file from the options instead of the author's file.
type packed struct {
	fs.FS
	conn []byte
}

func (v packed) keeps(name string) bool {
	return Travels(name) || name == connection.File && v.conn != nil
}

func (v packed) Open(name string) (fs.File, error) {
	if name == "." {
		return v.FS.Open(name)
	}
	if !v.keeps(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	if name == connection.File {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid} // read by ReadFile
	}
	return v.FS.Open(name)
}

func (v packed) ReadFile(name string) ([]byte, error) {
	if name == connection.File && v.conn != nil {
		return v.conn, nil
	}
	if !v.keeps(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return fs.ReadFile(v.FS, name)
}

func (v packed) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(v.FS, name)
	if err != nil || name != "." {
		return entries, err
	}
	var out []fs.DirEntry
	hasConn := false
	for _, e := range entries {
		if e.IsDir() || !v.keeps(e.Name()) {
			continue
		}
		hasConn = hasConn || e.Name() == connection.File
		out = append(out, e)
	}
	if v.conn != nil && !hasConn {
		out = append(out, connEntry{})
		sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	}
	return out, nil
}

// connEntry is the directory entry for a connection file that is not in the source.
type connEntry struct{}

func (connEntry) Name() string               { return connection.File }
func (connEntry) IsDir() bool                { return false }
func (connEntry) Type() fs.FileMode          { return 0 }
func (connEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

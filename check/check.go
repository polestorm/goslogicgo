// Package check looks at a whole slogic program, a directory with its .slogic files, form files and schema
// file, and reports what the parsers of single files cannot see: names that do not exist in the database
// schema, windows and functions that do not exist, and a program directory that is not complete.
//
// It does not check types yet, and it does not read the contents of form files: a window exists when its
// .sform.xml file does.
package check

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Error codes of the program check.
const (
	ErrStartRequired   = "program.start-required" // several windows and no start [Window]; in app.slogic
	ErrUnknownWindow   = "program.unknown-window" // a window without its .sform.xml file
	ErrNoDatabase      = "program.no-database"    // a table or a query in a program without database …;
	ErrSchemaFile      = "program.schema-file"    // the schema file named in app.slogic cannot be read
	ErrFileName        = "program.file-name"      // form [Name] in a file with another name
	ErrUnknownTable    = "name.unknown-table"     // a table, or a table or alias of a query, that does not exist
	ErrUnknownColumn   = "name.unknown-column"    // a column that the tables of the query do not have
	ErrAmbiguousColumn = "name.ambiguous-column"  // a column that several tables of the query have
	ErrKeyCount        = "name.key-count"         // the wrong number of key values in @Table(…) or open [Window](…)
	ErrUnknownFunction = "name.unknown-function"  // a function, or a file of shared functions, that does not exist
	ErrArgCount        = "name.arg-count"         // a function called with the wrong number of values
)

// Problem is an error together with the file it was found in.
type Problem struct {
	File string // the name of the file inside the program directory
	*syntax.Error
}

// String returns "file:line:col: code: message".
func (p Problem) String() string { return p.File + ":" + p.Error.Error() }

// Options changes how a program is checked.
type Options struct {
	// MaxErrors is the number of errors reported for one file; zero means syntax.DefaultMaxErrors.
	MaxErrors int
}

// Program checks the program in the given directory. The problems are ordered by file name and by place.
// The second result is an error of reading the directory itself.
func Program(dir fs.FS, opts Options) ([]Problem, error) {
	max := opts.MaxErrors
	if max <= 0 {
		max = syntax.DefaultMaxErrors
	}
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return nil, err
	}
	p := &program{dir: dir, max: max, windows: map[string]string{}, files: map[string]*sourceFile{}, errs: map[string][]*syntax.Error{}}
	var names []string
	for _, e := range entries {
		name := e.Name()
		lower := strings.ToLower(name)
		switch {
		case e.IsDir():
		case strings.HasSuffix(lower, ".sform.xml"):
			p.windows[strings.TrimSuffix(lower, ".sform.xml")] = name
		case strings.HasSuffix(lower, ".slogic"):
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		src, err := fs.ReadFile(dir, name)
		if err != nil {
			return nil, err
		}
		tree, errs := syntax.Parse(src, syntax.Options{MaxErrors: max})
		f := &sourceFile{name: name, tree: tree, funcs: map[string]*syntax.FuncDecl{}}
		for _, d := range tree.Decls {
			if fn, ok := d.(*syntax.FuncDecl); ok {
				f.funcs[strings.ToLower(fn.Name.Text)] = fn
			}
		}
		p.files[strings.ToLower(strings.TrimSuffix(name, name[len(name)-len(".slogic"):]))] = f
		p.order = append(p.order, f)
		p.errs[name] = errs
	}
	p.readApp()
	for _, f := range p.order {
		(&fileCheck{p: p, f: f}).run()
	}

	var out []Problem
	var fileNames []string
	for name := range p.errs {
		fileNames = append(fileNames, name)
	}
	sort.Strings(fileNames)
	for _, name := range fileNames {
		errs := p.errs[name]
		sort.SliceStable(errs, func(i, j int) bool { return errs[i].Pos.Offset < errs[j].Pos.Offset })
		limited := len(errs) > 0 && errs[len(errs)-1].Code == syntax.ErrTooManyErrors
		if len(errs) > max && !limited {
			errs = append(errs[:max:max], &syntax.Error{
				Code: syntax.ErrTooManyErrors,
				Msg:  fmt.Sprintf("too many errors; the first %d are shown", max),
				Pos:  errs[max-1].Pos,
			})
		}
		for _, e := range errs {
			out = append(out, Problem{File: name, Error: e})
		}
	}
	return out, nil
}

type sourceFile struct {
	name  string
	tree  *syntax.File
	funcs map[string]*syntax.FuncDecl
}

// form zwraca wiersz form pliku okna albo nil.
func (f *sourceFile) form() *syntax.FormDecl {
	for _, d := range f.tree.Decls {
		if form, ok := d.(*syntax.FormDecl); ok {
			return form
		}
	}
	return nil
}

type program struct {
	dir     fs.FS
	max     int
	windows map[string]string      // nazwa okna małymi literami → plik .sform.xml
	files   map[string]*sourceFile // nazwa pliku bez rozszerzenia, małymi literami
	order   []*sourceFile
	errs    map[string][]*syntax.Error

	schema      *schema.Schema
	hasDatabase bool // app.slogic ma wiersz database
}

func (p *program) report(file string, pos syntax.Pos, code, format string, args ...any) {
	p.errs[file] = append(p.errs[file], &syntax.Error{Code: code, Msg: fmt.Sprintf(format, args...), Pos: pos})
}

// readApp czyta app.slogic: bazę ze schematem i okno startowe, i pilnuje reguł z ADR 0001 pkt 102.
func (p *program) readApp() {
	app := p.files["app"]
	hasStart := false
	if app != nil {
		for _, d := range app.tree.Decls {
			switch d := d.(type) {
			case *syntax.StartDecl:
				hasStart = true
			case *syntax.DatabaseDecl:
				p.hasDatabase = true
				path := literal(d.Schema)
				src, err := fs.ReadFile(p.dir, path)
				if path == "" || err != nil {
					p.report(app.name, d.Schema.Pos, ErrSchemaFile, "the schema file %q cannot be read", path)
					continue
				}
				s, errs := schema.Parse(src, schema.Options{MaxErrors: p.max})
				p.schema = s
				p.errs[path] = append(p.errs[path], errs...)
			}
		}
	}
	if len(p.windows) > 1 && !hasStart {
		file, pos := "app.slogic", syntax.Pos{Line: 1, Col: 1}
		if app != nil {
			file = app.name
		}
		p.report(file, pos, ErrStartRequired,
			"the program has %d windows; name the first one in app.slogic: start [Window];", len(p.windows))
	}
}

// literal zwraca tekst napisu bez wstawek albo pusty tekst.
func literal(s *syntax.StringLit) string {
	if s == nil || len(s.Parts) != 1 || s.Parts[0].Expr != nil {
		return ""
	}
	return s.Parts[0].Text
}

// codeFunctions to funkcje wbudowane dostępne w kodzie: lista zapytań bez funkcji zbiorczych i bez zapisów
// istniejących tylko w SQL (docs/spec.md, rozdział 14).
func codeFunction(name string) (syntax.SQLFunction, bool) {
	fn, ok := syntax.SQLFunctions[name]
	if !ok || fn.Aggregate || name == "substring" || name == "current_date" || name == "current_timestamp" {
		return fn, false
	}
	return fn, true
}

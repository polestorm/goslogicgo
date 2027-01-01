// Package check looks at a whole slogic program, a directory with its .slogic files, form files and schema
// file, and reports what the parsers of single files cannot see: names that do not exist in the database
// schema, windows and functions that do not exist, and a program directory that is not complete.
//
// With Options.Forms it also compares the names of controls, their events and properties with the form
// files. It checks types, variables and rules as far as it is certain: a value whose type it does not know
// gives no error.
package check

import (
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/connection"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Error codes of the program check.
const (
	ErrStartRequired     = "program.start-required"  // several windows and no start [Window]; in app.slogic
	ErrStartTwice        = "program.start"           // start [Window] in app.slogic stands twice
	ErrUnknownWindow     = "program.unknown-window"  // a window without its .sform.xml file
	ErrNoDatabase        = "program.no-database"     // a table or a query in a program without database …;
	ErrSchemaFile        = "program.schema-file"     // the schema file named in app.slogic cannot be read
	ErrConnection        = "program.connection"      // connection.ini is wrong, or disagrees with app.slogic or the schema
	ErrDatabaseTwice     = "program.database"        // database …; stands twice in app.slogic
	ErrRunMode           = "program.runmode"         // runmode in app.slogic names an unknown mode or stands twice
	ErrLanguage          = "program.language"        // language in app.slogic names an unknown language or stands twice
	ErrProgramName       = "program.name"            // the name or version in app.slogic is empty, composed or repeated
	ErrLibrary           = "program.library"         // library in app.slogic names a library this tool does not have, one named twice, or a file of the program
	ErrLogin             = "program.login"           // login [Window] in app.slogic stands twice or names the start window
	ErrNoLogin           = "type.no-login"           // user.id in a program where no login statement gives it a type
	ErrLogout            = "type.logout"             // login or logout inside a function
	ErrFill              = "type.fill"               // fill without a list of columns, with a column that has no field, or into one control
	ErrFileName          = "program.file-name"       // form [Name] in a file with another name
	ErrLibrarySource     = "program.library-source"  // from or version in a library line cannot be used
	ErrBinary            = "program.binary"          // binary in app.slogic is not a file name, or stands twice
	ErrFormFile          = "program.form-file"       // a form file that the form library does not accept
	ErrUnknownTable      = "name.unknown-table"      // a table, or a table or alias of a query, that does not exist
	ErrUnknownColumn     = "name.unknown-column"     // a column that the tables of the query do not have
	ErrAmbiguousColumn   = "name.ambiguous-column"   // a column that several tables of the query have
	ErrAutosave          = "name.autosave"           // autosave in a window that shows no record of a table
	ErrNoRecord          = "name.no-record"          // save, delete, new or a move in a window that shows no record of a table
	ErrKeyCount          = "name.key-count"          // the wrong number of key values in @Table(…) or open [Window](…)
	ErrUnknownFunction   = "name.unknown-function"   // a function, or a file of shared functions, that does not exist
	ErrArgCount          = "name.arg-count"          // a function called with the wrong number of values
	ErrUnknownControl    = "name.unknown-control"    // a control that the form of the window does not have
	ErrUnknownEvent      = "name.unknown-event"      // an event that the control does not raise
	ErrNoRow             = "name.no-row"             // as $row for an event that concerns the whole grid
	ErrUnknownKind       = "name.unknown-kind"       // a kind of control that the form library does not have
	ErrNotAGrid          = "name.not-a-grid"         // rows asked of a control that is not a grid
	ErrUnknownProperty   = "name.unknown-property"   // a word after a control that is not one of its properties
	ErrNotVariable       = "name.not-variable"       // a property set by the script that the form file does not let change
	ErrUnknownVariable   = "name.unknown-variable"   // a variable that is not declared where it is used
	ErrDuplicateVariable = "name.duplicate-variable" // a variable declared twice in one block
	ErrNoLink            = "name.no-link"            // detail rows of a table with no single foreign key to the window's table
	ErrTypeMismatch      = "type.mismatch"           // a value of one type where another is needed
	ErrNarrowing         = "type.narrowing"          // a decimal where an int is needed
	ErrNumber            = "type.number"             // a number in the script that the machine cannot hold
	ErrRowNumber         = "type.row-number"         // a row taken by its number: [Lines][0]
	ErrCondition         = "type.condition"          // a condition that is not true or false
	ErrNullNeedsType     = "type.null-needs-type"    // let $x = null; without a type
	ErrReturn            = "type.return"             // return that does not fit the function, or a function that may end without one
	ErrClose             = "type.close"              // a window that closes with values of different types
	ErrRuleDuplicate     = "rule.duplicate"          // two rules for one property
	ErrRuleAssigned      = "rule.assigned"           // a command that sets a property a rule sets
	ErrRuleCycle         = "rule.cycle"              // rules that depend on each other in a circle
	ErrStep              = "type.step"               // a counting loop with a step of 0
	ErrIndex             = "type.index"              // a number of an element that no array has
	ErrRuleQuery         = "rule.query"              // a rule that changes the database, opens a window or asks
	ErrWriteBeforeWindow = "run.write-before-window" // a block that changes data and then waits for a window
	ErrReadOnlyGrid      = "grid.read-only"          // a grid the form lets edit over a query that cannot be edited
	ErrGridColumns       = "grid.columns"            // columns="program" in the form file and the source of the grid do not fit
	ErrGridNotSupported  = "grid.not-supported"      // a grid filled from a variable, or with rows of a row of another grid
	ErrRuleNotReadonly   = "rule.not-readonly"       // a rule for the value of a field the user can change
	ErrSourceMismatch    = "name.source-mismatch"    // source of a lookup that differs from the foreign key
	ErrNoList            = "name.no-list"            // a lookup with neither a foreign key nor source
	WarnUnreachable      = "warn.unreachable"        // a statement right after break or continue
	WarnIdleButton       = "warn.idle-button"        // a button with no type, no result and no click handler
	WarnSpelling         = "warn.spelling"           // a name written in other letter case than its declaration
)

// Problem is an error together with the file it was found in.
type Problem struct {
	File string // the name of the file inside the program directory
	// Warning is set for a remark that does not stop the program from being built; its code starts with "warn.".
	Warning bool
	*syntax.Error
}

// String returns "file:line:col: code: message".
func (p Problem) String() string { return p.File + ":" + p.Error.Error() }

// MaxNumberDigits is the longest number, in digits, that a program may write or compute.
const MaxNumberDigits = 200

// Options changes how a program is checked.
type Options struct {
	// MaxErrors is the number of errors reported for one file; zero means syntax.DefaultMaxErrors.
	MaxErrors int
	// Forms reads a form file. When it is nil the contents of form files are not checked: a window exists
	// when its form file does.
	Forms form.Reader
	// Libraries holds the libraries the tool was built with; nil: none. A program that names another one in
	// app.slogic has an error.
	Libraries *library.Set
}

// Program checks the program in the given directory. The problems are ordered by file name and by place.
// The second result is an error of reading the directory itself.
func Program(dir fs.FS, opts Options) ([]Problem, error) {
	_, problems, err := Load(dir, opts)
	return problems, err
}

// Unit is one source file of a checked program.
type Unit struct {
	File  string                      // the name of the file inside the program directory
	Name  string                      // the name of the window or of the shared file, as the file spells it
	Tree  *syntax.File                // the parsed file
	Form  *form.Form                  // the form of a window; nil for another file and without a form reader
	Funcs map[string]*syntax.FuncDecl // the functions of the file by name in lower case
}

// Loaded is a program read from its directory, for the machine that runs it. A program with errors must not
// be run: Load returns it only so that tools can look at what was read.
type Loaded struct {
	Units  []*Unit        // the source files in the order of their names
	Schema *schema.Schema // nil for a program without a database
	// Connection is what the connection file of the program says about its database server, or nil: a program
	// without a database, a program on SQLite, or a server program on a machine that has no such file yet.
	Connection *connection.Config
	Start      string // the name of the start window in lower case, or empty
	// Name and Version are what app.slogic says about the program (program "…" version "…";), or empty.
	Name, Version string
	// RunMode is how the program wants to be shown (runmode …; in app.slogic): "browser", "window" or
	// "server". A program that does not say is shown in the browser. The tool that starts the program acts on
	// it; the machine does not.
	RunMode string
	// Language is the language of the texts that come from the form library and from the machine (language …; in
	// app.slogic), one of Languages. A program that does not say is in English.
	Language string
	// Login is the name of the window where a person signs in (login [Window]; in app.slogic), in lower case,
	// or empty: then the program shows its windows to everybody.
	Login string
	// Sessions says that the program signs people in (it has a login window or a login statement), so its host
	// has to tell browsers apart.
	Sessions bool
	// Binary is the name of the file that runs the program (binary "…"; in app.slogic), without .exe, or empty.
	Binary string
	// Libraries are the libraries the program names in app.slogic, in the order of their names.
	Libraries []*library.Entry
	// SQLMeta says that the program reads the structure of its database (library sqlmeta; in app.slogic).
	SQLMeta bool
	// Columns gives the columns of the result of every select of the program whose types the check worked
	// out, in the order of the query. A column without a name of its own, such as count(*), has an empty Name.
	Columns map[*syntax.SelectQuery][]Column
	// Rules says what every rule of a window depends on, so that the machine counts a rule again only when
	// something it reads may have changed.
	Rules map[*syntax.AssignStmt]Rule
}

// Rule is what one rule of a window writes and reads. A property is written as "[control].property" in lower
// case; the value of a field is "[control].value".
type Rule struct {
	Target   string
	Reads    []string
	Database bool // the rule reads the database
	// Always is set when the check cannot name everything the rule reads: a variable, the record of the
	// window, a function of the program. Such a rule is counted after every event.
	Always bool
}

// Column is one column of the result of a select.
type Column struct {
	Name  string
	Kind  schema.Kind
	Known bool // false when the type does not follow from the schema and the query
}

// Unit returns the window or the shared file of that name, whatever the case of its letters, or nil.
func (l *Loaded) Unit(name string) *Unit {
	for _, u := range l.Units {
		if strings.EqualFold(u.Name, name) {
			return u
		}
	}
	return nil
}

// Load reads and checks the program in dir like Program and also returns what it read.
func Load(dir fs.FS, opts Options) (*Loaded, []Problem, error) {
	max := opts.MaxErrors
	if max <= 0 {
		max = syntax.DefaultMaxErrors
	}
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return nil, nil, err
	}
	p := &program{dir: dir, max: max, available: opts.Libraries, windows: map[string]string{}, files: map[string]*sourceFile{}, errs: map[string][]*syntax.Error{}}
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
			return nil, nil, err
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
	p.loadForms(opts.Forms)
	for _, f := range p.order {
		(&fileCheck{p: p, f: f}).run()
	}
	for _, f := range p.order {
		(&typeCheck{c: p.newFileCheck(f)}).run()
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
		// the parser may have reached the limit itself; its note about that is replaced by a common one, after the
		// errors of all passes
		found := len(errs)
		errs = slices.DeleteFunc(errs, func(e *syntax.Error) bool { return e.Code == syntax.ErrTooManyErrors })
		if len(errs) >= max && (len(errs) > max || len(errs) < found) {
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
	for name, warns := range p.warns {
		for _, w := range warns {
			out = append(out, Problem{File: name, Warning: true, Error: w})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		if out[i].Pos.Offset != out[j].Pos.Offset {
			return out[i].Pos.Offset < out[j].Pos.Offset
		}
		if out[i].Warning != out[j].Warning {
			return !out[i].Warning
		}
		return out[i].Warning && out[i].Msg < out[j].Msg
	})
	loaded := &Loaded{Libraries: p.libraries, SQLMeta: p.meta, Schema: p.schema, Connection: p.connection, Columns: p.columns, Rules: p.rules, RunMode: "browser", Language: Languages[0]}
	windows := 0
	for _, f := range p.order {
		u := &Unit{File: f.name, Name: strings.TrimSuffix(f.name, f.name[len(f.name)-len(".slogic"):]), Tree: f.tree, Funcs: f.funcs}
		if d := f.form(); d != nil {
			u.Name = d.Name.Text
			u.Form = p.forms[strings.ToLower(d.Name.Text)]
			windows++
			if loaded.Start == "" {
				loaded.Start = strings.ToLower(d.Name.Text)
			}
		}
		loaded.Units = append(loaded.Units, u)
	}
	if windows != 1 {
		loaded.Start = "" // with several windows app.slogic names the start window (point 102)
	}
	for _, f := range p.order {
		for _, d := range f.tree.Decls {
			switch d := d.(type) {
			case *syntax.StartDecl:
				loaded.Start = strings.ToLower(d.Window.Text)
			case *syntax.ProgramDecl:
				loaded.Name, loaded.Version = literal(d.Name), literal(d.Version)
			case *syntax.RunModeDecl:
				loaded.RunMode = strings.ToLower(d.Mode.Text)
			case *syntax.LanguageDecl:
				loaded.Language = strings.ToLower(d.Lang.Text)
			case *syntax.BinaryDecl:
				loaded.Binary = literal(d.Name)
			case *syntax.LoginDecl:
				loaded.Login = strings.ToLower(d.Window.Text)
			}
		}
	}
	loaded.Sessions = loaded.Login != ""
	for _, f := range p.order {
		loaded.Sessions = loaded.Sessions || hasLogin(f.tree)
	}
	return loaded, out, nil
}

type sourceFile struct {
	name  string
	tree  *syntax.File
	funcs map[string]*syntax.FuncDecl
}

// form returns the form line of a window file, or nil.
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
	windows map[string]string      // name of the window in lower case → .sform.xml file
	files   map[string]*sourceFile // name of the file without its extension, in lower case
	order   []*sourceFile
	errs    map[string][]*syntax.Error
	warns   map[string][]*syntax.Error // warnings; they do not count towards the limit of errors

	forms       map[string]*form.Form // name of the window in lower case; nil when we do not read forms
	available   *library.Set          // the libraries the tool was built with
	libraries   []*library.Entry      // the libraries of app.slogic that the tool has
	meta        bool                  // library sqlmeta; is in app.slogic
	declared    map[string]bool       // names from library lines, in lower case, also unknown ones
	schema      *schema.Schema
	schemaBad   bool                             // the schema file has errors: the tables may lack something written in it
	effectOf    map[*syntax.FuncDecl]effect      // effects of functions (point 133)
	results     map[string]typ                   // window in lower case → type of the result
	userKeyDone bool                             // userKey already worked out, or being worked out now
	userKeyType typ                              // type of the key of the person signed in (point 150)
	hasDatabase bool                             // app.slogic has a database line
	connection  *connection.Config               // the connection file without errors
	columns     map[*syntax.SelectQuery][]Column // types of the result columns of every select (point 138)
	rules       map[*syntax.AssignStmt]Rule      // what the rules of the windows depend on
}

// warn records a warning; it reports the same thing once.
func (p *program) warn(file string, pos syntax.Pos, code, format string, args ...any) {
	if p.warns == nil {
		p.warns = map[string][]*syntax.Error{}
	}
	msg := fmt.Sprintf(format, args...)
	for _, w := range p.warns[file] {
		if w.Pos == pos && w.Code == code && w.Msg == msg {
			return
		}
	}
	p.warns[file] = append(p.warns[file], &syntax.Error{Code: code, Msg: msg, Pos: pos})
}

// spelling warns when a name is written differently than in its declaration (ADR 0001 point 67).
func (p *program) spelling(file string, used syntax.Name, declared, mark string) {
	if used.Text != declared && strings.EqualFold(used.Text, declared) {
		p.warn(file, used.Pos, WarnSpelling, "written %s%s, the name is %s%s", mark, used.Text, mark, declared)
	}
}

func (p *program) report(file string, pos syntax.Pos, code, format string, args ...any) {
	p.errs[file] = append(p.errs[file], &syntax.Error{Code: code, Msg: fmt.Sprintf(format, args...), Pos: pos})
}

// Languages are the languages a program can name in app.slogic; the first one is that of a program that names none.
var Languages = []string{"en", "pl"}

// readApp reads app.slogic: the database with the schema and the start window, and keeps the rules of ADR 0001 point
// 102.
func (p *program) readApp() {
	app := p.files["app"]
	hasStart, hasProgram, hasRunMode, hasLanguage, hasLogin, hasBinary := false, false, false, false, false, false
	if app != nil {
		_, errs := readBuild(app.tree)
		p.errs[app.name] = append(p.errs[app.name], errs...)
		for _, d := range app.tree.Decls {
			switch d := d.(type) {
			case *syntax.StartDecl:
				if hasStart {
					// a second window would silently replace the first
					p.report(app.name, d.Pos, ErrStartTwice, "the program file names the start window once")
				}
				hasStart = true
			case *syntax.ProgramDecl:
				// the name and the version are constant texts: the program does not yet have data to compose them from
				for _, text := range []*syntax.StringLit{d.Name, d.Version} {
					if text != nil && literal(text) == "" {
						p.report(app.name, text.Pos, ErrProgramName, "the name and the version of a program are plain texts, not empty and without {…}")
					}
				}
				if hasProgram {
					p.report(app.name, d.Pos, ErrProgramName, "the program file names the program once")
				}
				hasProgram = true
			case *syntax.RunModeDecl:
				switch strings.ToLower(d.Mode.Text) {
				case "browser", "window", "server":
				default:
					p.report(app.name, d.Mode.Pos, ErrRunMode, "runmode is browser, window or server, found %q", d.Mode.Text)
				}
				if hasRunMode {
					p.report(app.name, d.Pos, ErrRunMode, "the program file says runmode once")
				}
				hasRunMode = true
			case *syntax.LanguageDecl:
				if !slices.Contains(Languages, strings.ToLower(d.Lang.Text)) {
					p.report(app.name, d.Lang.Pos, ErrLanguage, "language is %s, found %q", strings.Join(Languages, " or "), d.Lang.Text)
				}
				if hasLanguage {
					p.report(app.name, d.Pos, ErrLanguage, "the program file says language once")
				}
				hasLanguage = true
			case *syntax.LibraryDecl:
				p.readLibrary(app.name, d)
			case *syntax.BinaryDecl:
				if hasBinary {
					p.report(app.name, d.Pos, ErrBinary, "the program file names the binary once")
				}
				hasBinary = true
			case *syntax.LoginDecl:
				if hasLogin {
					p.report(app.name, d.Pos, ErrLogin, "the program file names the login window once")
				}
				hasLogin = true
			case *syntax.DatabaseDecl:
				if p.hasDatabase {
					// a second schema would silently replace the first
					p.report(app.name, d.Pos, ErrDatabaseTwice, "the program file names the database once")
					continue
				}
				p.hasDatabase = true
				path := literal(d.Schema)
				src, err := fs.ReadFile(p.dir, path)
				if path == "" || err != nil {
					p.report(app.name, d.Schema.Pos, ErrSchemaFile, "the schema file %q cannot be read", path)
					continue
				}
				s, errs := schema.Parse(src, schema.Options{MaxErrors: p.max})
				p.schema = s
				p.schemaBad = len(errs) > 0
				p.errs[path] = append(p.errs[path], errs...)
				p.readConnection(app.name, d, s)
			}
		}
	}
	if app != nil {
		// the login window cannot be the start window: after signing in the program begins with the start window
		var start, login *syntax.Name
		for _, d := range app.tree.Decls {
			switch d := d.(type) {
			case *syntax.StartDecl:
				start = &d.Window
			case *syntax.LoginDecl:
				login = &d.Window
			}
		}
		if login != nil && (start != nil && strings.EqualFold(start.Text, login.Text) || start == nil && len(p.windows) == 1) {
			p.report(app.name, login.Pos, ErrLogin, "the login window is not the start window: after login the program opens the start window")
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

// readLibrary adds to the program the library from a line library …; (ADR 0001 point 176).
func (p *program) readLibrary(app string, d *syntax.LibraryDecl) {
	key := strings.ToLower(d.Name.Text)
	if p.declared[key] {
		p.report(app, d.Name.Pos, ErrLibrary, "the program file names the library %s once", d.Name.Text)
		return
	}
	if p.declared == nil {
		p.declared = map[string]bool{}
	}
	p.declared[key] = true
	if f := p.files[key]; f != nil {
		p.report(app, d.Name.Pos, ErrLibrary, "the program has the file %s, so %s.… would mean both the file and the library; rename the file", f.name, d.Name.Text)
	}
	if key == syntax.SQLMeta { // built in (point 193); from and version are reported by ReadBuild
		p.meta = true
		p.spelling(app, d.Name, syntax.SQLMeta, "")
		return
	}
	lib := p.available.Library(key)
	if lib == nil {
		p.report(app, d.Name.Pos, ErrLibrary, "this tool was built without the library %s; use the slrun of the application, which has it (slogic compile makes one when the line says from \"…\" or names a library of slogic: %s)", d.Name.Text, strings.Join(IncludedLibraries, ", "))
		return
	}
	p.spelling(app, d.Name, lib.Name, "")
	p.libraries = append(p.libraries, lib)
	sort.Slice(p.libraries, func(i, j int) bool { return p.libraries[i].Name < p.libraries[j].Name })
}

// library gives the library that the program named in app.slogic, or nil.
func (p *program) library(name string) *library.Entry {
	for _, l := range p.libraries {
		if strings.EqualFold(l.Name, name) {
			return l
		}
	}
	return nil
}

// libraryFunction gives the library function that the expression calls, or nil.
func (p *program) libraryFunction(x *syntax.CallExpr) *library.Signature {
	if x.File == nil {
		return nil
	}
	if l := p.library(x.File.Text); l != nil {
		return l.Function(x.Name.Text)
	}
	return nil
}

// readConnection reads the connection file and makes sure that the same thing does not stand in two places (ADR 0001
// point 159): a program on SQLite names the database file in app.slogic and has no connection file, a program on a
// server the other way round. A missing connection file is not reported here: the file belongs to the machine and does
// not travel with the program.
func (p *program) readConnection(app string, d *syntax.DatabaseDecl, s *schema.Schema) {
	src, err := fs.ReadFile(p.dir, connection.File)
	if err != nil {
		if d.Path == nil && s != nil && s.Dialect == "sqlite" {
			p.report(app, d.Pos, ErrConnection, "a program on SQLite names its database file: database \"name.db\" schema \"…\";")
		}
		return
	}
	cfg, errs := connection.Parse(src)
	for _, e := range errs {
		p.report(connection.File, syntax.Pos{Line: e.Line, Col: 1}, ErrConnection, "%s", e.Msg)
	}
	top := syntax.Pos{Line: 1, Col: 1}
	switch {
	case d.Path != nil:
		p.report(app, d.Path.Pos, ErrConnection,
			"the program has %s, so app.slogic names no database: write database schema \"…\"; or remove the file", connection.File)
	case s == nil:
	case s.Dialect == "sqlite":
		p.report(connection.File, top, ErrConnection, "the schema is for SQLite, and a program on SQLite has no connection file")
	case cfg.Engine != "" && s.Dialect != "" && cfg.Engine != s.Dialect:
		p.report(connection.File, top, ErrConnection, "the file says engine = %s, and the schema is for %s", cfg.Engine, s.Dialect)
	}
	if len(errs) == 0 {
		p.connection = cfg
	}
}

// literal returns the text of a string without insertions, or an empty text.
func literal(s *syntax.StringLit) string {
	if s == nil || len(s.Parts) != 1 || s.Parts[0].Expr != nil {
		return ""
	}
	return s.Parts[0].Text
}

// codeFunctions are the built-in functions available in code: the list for queries without the aggregate functions and
// without the notations that exist only in SQL (docs/spec.md, chapter 14).
func codeFunction(name string) (syntax.SQLFunction, bool) {
	// hashes exist only in code: the database does not compute them the same way on every engine
	switch name {
	case "sha256", "md5", "passwordhash":
		return syntax.SQLFunction{MinArgs: 1, MaxArgs: 1}, true
	case "passwordverify":
		return syntax.SQLFunction{MinArgs: 2, MaxArgs: 2}, true
	case "split", "join", "repeated": // a query has no arrays
		return syntax.SQLFunction{MinArgs: 2, MaxArgs: 2}, true
	case "list":
		return syntax.SQLFunction{MinArgs: 0, MaxArgs: -1}, true
	}
	fn, ok := syntax.SQLFunctions[name]
	if !ok || fn.Aggregate || name == "current_date" || name == "current_timestamp" {
		return fn, false
	}
	return fn, true
}

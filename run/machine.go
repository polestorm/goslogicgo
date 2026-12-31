// Package run executes a checked slogic program. It knows neither the form library nor a database driver:
// the windows it works on come through the Window interface, and it counts its own steps, so a program stops
// at the same place on every machine (ADR 0002, K7).
package run

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sqltext"
	"github.com/polestorm/goslogicgo/syntax"
)

// DefaultMaxSteps is the number of steps one event may take before the machine stops it.
const DefaultMaxSteps = 1_000_000

// Stable codes of the errors of a running program.
const (
	ErrLimit        = "run.limit"          // the event took more steps or more memory than allowed
	ErrDivideByZero = "run.divide-by-zero" // division by zero
	ErrOverflow     = "run.overflow"       // a whole number that does not fit
	ErrHost         = "run.window"         // the window refused to read or to set something
	ErrNotSupported = "run.not-supported"  // a part of the language this machine does not run yet
	ErrNoProperty   = "run.no-property"    // a control taken from [Group].* has no such property
	ErrNoTable      = "run.no-table"       // sqlmeta was asked about a table the database does not have
	ErrIndex        = "run.index"          // an element of an array that is not there
	ErrLoop         = "run.loop"           // a counting loop without a bound, or with a step of 0
	ErrNoRecord     = "run.no-record"      // a value put into a row that was not found
	ErrLogin        = "run.login"          // login with an empty key
	ErrLibrary      = "run.library"        // a function of a library failed
	ErrNoValue      = "run.no-value"       // an empty value where a function of a library needs one; the user sees it
	ErrInternal     = "run.internal"       // a program the check should have rejected
)

// Error is an error of a running program, with a stable code and the place in the source.
type Error struct {
	Code string
	Msg  string
	File string
	Pos  syntax.Pos
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s: %s", e.File, e.Pos.Line, e.Pos.Col, e.Code, e.Msg)
}

// UserError is what fail gives: a message for the user, with the control it belongs to or without one.
type UserError struct {
	Text    string
	Control string
	// Code is set for a message of the machine itself, such as ErrConflict, so that the program that runs
	// the script can show it in the user's language; a message of fail has no code. Detail then names what
	// the message is about: for ErrConflict the fields someone else changed.
	Code   string
	Detail []string
	// Texts gives the message in other languages, by the code of the language, when a function of a library
	// refused its data; Code is then the library's own.
	Texts map[string]string
	// File and Line name the fail statement that gave the message; a message of the machine has none.
	File string
	Line int
}

func (e *UserError) Error() string { return e.Text }

// Window is one open window of the form library, as the machine sees it. Values pass as nil (empty), string,
// int64, Decimal, bool, time.Time and library.File.
type Window interface {
	// Get reads a property of a control; the value of a field is the property "value".
	Get(control, property string) (any, error)
	// Set changes a property of a control.
	Set(control, property string, value any) error
	// Close closes the window; value is nil when it closes without a result.
	Close(value any) error
	// Open creates another window of the program with the argument arg (the key of its record, or nil), lets
	// prepare change it before it shows, and shows it. With wait it returns what the window closed with.
	Open(window string, arg []any, prepare func(Window) error, wait bool) (any, error)
	// Refresh makes a grid ask for its rows again.
	Refresh(grid string) error
	// Ask shows the question and waits for the answer: Yes, No or, for a question with three answers, Cancel.
	Ask(q Question) (Answer, error)
	// Message shows a message with one button and waits until the user closes it.
	Message(m Message) error
}

// Logger is what a window offers on top of Window when its host keeps a debugging log: log writes there. A
// host without it runs log as a statement that shows nothing.
type Logger interface {
	// Log takes the text of one log statement, with the file and the line where the statement stands.
	Log(file string, line int, text string)
}

// Session is what a window offers on top of Window when its host knows who is signed in. A host without it
// runs programs that do not use login, logout and user.
type Session interface {
	// Login makes the person with the key (an int64 or a string) and the name the user of this session. The
	// host closes the windows of the session and starts the program again for that person.
	Login(key any, name string) error
	// Logout signs the person out; the host closes the windows of the session and starts the program again.
	Logout() error
	// User returns the key and the name of the person who is signed in; the key is nil when nobody is.
	User() (key any, name string)
}

// Answer is what the user chose in a question.
type Answer int

// The answers of a question. Cancel comes only from a question with three answers.
const (
	No Answer = iota
	Yes
	Cancel
)

// Message is what the statement message shows to the user: a modal window with one button.
type Message struct {
	// Kind is "info", "warning", "error" or "question".
	Kind string
	// Text is the message with its values filled in. Title is the title of the window, or empty for the
	// default one. OK is the script's own text of the button, or empty.
	Text, Title, OK string
	// Skip is not empty when the message offers not to be shown again: it is the key under which the window
	// keeps the consent.
	Skip string
}

// Question is what the expression ask shows to the user.
type Question struct {
	// Kind is "info", "warning", "error" or "question".
	Kind string
	// Text is the question with its values filled in. Title is the title of the window, or empty for the
	// default one.
	Text, Title string
	// Answers names the set of answers: "yesno", "okcancel" or "yesnocancel".
	Answers string
	// Yes and No are the script's own texts of the two answers, and Cancel of the third; an empty one comes
	// from Answers.
	Yes, No, Cancel string
	// Skip is not empty when the question offers not to be asked again: it is the key under which the window
	// keeps the consent. A question the user agreed to for good gives true without being shown.
	Skip string
}

// Listen names one event of a control the program wants to hear about.
type Listen struct {
	Element, Event string
}

// Options sets the limits of a Machine.
type Options struct {
	// MaxSteps is the number of steps one event may take; 0 means DefaultMaxSteps.
	MaxSteps int
	// Today gives the current date for today(). The machine never reads a clock itself; without Today a
	// program that calls today() stops with an error.
	Today func() time.Time
	// Database is the database of the program; nil for a program that asks none.
	Database Database
	// Random fills the slice with random bytes, for the salt of passwordHash; crypto/rand.Read does. The
	// machine draws nothing itself; without Random a program that calls passwordHash stops with an error.
	Random func([]byte) (int, error)
}

// Machine runs the windows of one program.
type Machine struct {
	prog    *check.Loaded
	opts    Options
	dialect sqltext.Dialect
}

// New makes a machine for a program that Load returned without errors, read with a form reader.
func New(prog *check.Loaded, opts Options) *Machine {
	if opts.MaxSteps <= 0 {
		opts.MaxSteps = DefaultMaxSteps
	}
	m := &Machine{prog: prog, opts: opts}
	if prog.Schema != nil {
		m.dialect, _ = sqltext.DialectOf(prog.Schema.Dialect)
	}
	return m
}

// Start returns the name of the start window in lower case, or "" when the program names none.
func (m *Machine) Start() string { return m.prog.Start }

// window: the file of a window, or nil.
func (m *Machine) window(name string) *check.Unit {
	u := m.prog.Unit(name)
	if u == nil || u.Tree.Kind != syntax.WindowFile {
		return nil
	}
	return u
}

// Listens lists the events of a window the program handles: those with a handler, and "change" of every
// field a rule reads, because the rule has to be counted again.
func (m *Machine) Listens(window string) []Listen {
	u := m.window(window)
	if u == nil || u.Form == nil {
		return nil
	}
	var out []Listen
	seen := map[Listen]bool{}
	add := func(element, event string) {
		l := Listen{element, strings.ToLower(event)}
		if !seen[Listen{strings.ToLower(element), l.Event}] {
			seen[Listen{strings.ToLower(element), l.Event}] = true
			out = append(out, l)
		}
	}
	for _, d := range u.Tree.Decls {
		switch d := d.(type) {
		case *syntax.HandlerDecl:
			if d.When != "on" {
				continue
			}
			if d.In == nil {
				add(u.Form.Name, d.Event.Text)
				continue
			}
			for _, ctl := range targets(u.Form, d.In) {
				if k, _ := u.Form.Kind(ctl.Kind); form.Has(k.Events, d.Event.Text) {
					add(ctl.Name, d.Event.Text)
				}
			}
		case *syntax.BindDecl:
			// the rows of a grid that can be saved go through the machine: the detail buffer or the database
			if ctl := u.Form.Control(d.Name.Text); ctl != nil && m.bindTable(d) != nil {
				k, _ := u.Form.Kind(ctl.Kind)
				for _, event := range []string{"newrow", "change", "post", "delete"} {
					if form.Has(k.Events, event) {
						add(ctl.Name, event)
					}
				}
			}
			// a grid with a query shows new rows when a field used in the query changes (point 118)
			for _, name := range append(fieldsRead(d.Source.SQL), fieldsRead(d.Source.Call)...) {
				if ctl := u.Form.Control(name); ctl != nil {
					if k, _ := u.Form.Kind(ctl.Kind); form.Has(k.Events, "change") {
						add(ctl.Name, "change")
					}
				}
			}
		case *syntax.RulesDecl:
			// also the rules of a grid row: the rows are shown again after the event, with their rules counted anew
			for _, r := range d.Rules {
				for _, name := range fieldsRead(r.Value) {
					if ctl := u.Form.Control(name); ctl != nil {
						if k, _ := u.Form.Kind(ctl.Kind); form.Has(k.Events, "change") {
							add(ctl.Name, "change")
						}
					}
				}
			}
		}
	}
	return out
}

// targets: the controls that "in [X]", "in [X].*" or "in [X].kind" concerns.
func targets(f *form.Form, t *syntax.Target) []*form.Control {
	if !t.All && t.Kind == nil {
		if ctl := f.Control(t.Name.Text); ctl != nil {
			return []*form.Control{ctl}
		}
		return nil
	}
	kind := ""
	if t.Kind != nil {
		kind = t.Kind.Text
	}
	return inside(f, t.Name.Text, kind)
}

// inside: the controls in a container (also nested ones, point 128), all or of one kind, in the order of the form file.
func inside(f *form.Form, box, kind string) []*form.Control {
	var out []*form.Control
	for i := range f.Controls {
		ctl := &f.Controls[i]
		if kind != "" && !strings.EqualFold(ctl.Kind, kind) {
			continue
		}
		in := strings.EqualFold(box, f.Name)
		for at, n := ctl.Parent, 0; !in && at != "" && n < 1000; n++ {
			if strings.EqualFold(at, box) {
				in = true
				break
			}
			parent := f.Control(at)
			if parent == nil {
				break
			}
			at = parent.Parent
		}
		if in {
			out = append(out, ctl)
		}
	}
	return out
}

// fieldsRead: the names of the form fields an expression reads.
func fieldsRead(x syntax.Expr) []string {
	var out []string
	var walk func(x syntax.Expr)
	walk = func(x syntax.Expr) {
		switch x := x.(type) {
		case *syntax.FormRef:
			out = append(out, x.Name.Text)
		case *syntax.SQLExpr:
			if x == nil {
				return
			}
			for _, ref := range x.Refs {
				if ref.Form {
					out = append(out, ref.Name.Text)
				}
			}
		case *syntax.MemberExpr:
			walk(x.X)
		case *syntax.ParenExpr:
			walk(x.X)
		case *syntax.UnaryExpr:
			walk(x.X)
		case *syntax.BinaryExpr:
			walk(x.X)
			walk(x.Y)
		case *syntax.CondExpr:
			walk(x.Cond)
			walk(x.Then)
			walk(x.Else)
		case *syntax.CallExpr:
			if x == nil {
				return
			}
			for _, a := range x.Args {
				walk(a)
			}
		case *syntax.StringLit:
			for _, p := range x.Parts {
				if p.Expr != nil {
					walk(p.Expr)
				}
			}
		case *syntax.IndexExpr:
			walk(x.X)
			walk(x.Index)
		}
	}
	walk(x)
	return out
}

// Instance is one open window: its variables and the window of the form library behind it.
type Instance struct {
	loaded    map[string]any  // the record of the window as it came from the database (point 142)
	ruleOrder []*rule         // rules of the window in the order of their dependencies
	ordered   bool            // ruleOrder has been worked out
	dirty     map[string]bool // controls changed since the rules were last counted
	allDirty  bool            // all rules are to be counted
	dbDirty   bool            // the database may have changed: a save, or a return from a window the block waited for
	m         *Machine
	unit      *check.Unit
	host      Window
	vars      map[string]*variable // variables of the window, names in lower case
	closed    bool
	mu        sync.Mutex // one event of the window at a time

	tx         Tx                   // transaction of the current event, or nil
	wrote      bool                 // the event changed data
	varsSet    map[string]bool      // variables of the window set by the event, names in lower case
	structure  *DatabaseStructure   // read by sqlmeta in this transaction
	tableGrids map[string]tableGrid // what the grids of sqlmeta.rows show, by name in lower case

	table    *schema.Table               // table of the window's record, or nil
	autosave bool                        // form … autosave: navigation saves a changed record
	recName  string                      // name of the record in lower case ("" without a name)
	rec      *row                        // values of the record, also of columns without a field
	isNew    bool                        // the record is not in the database yet
	grids    map[string]*syntax.BindDecl // grids of the window, names in lower case
	shown    map[string]map[string]*row  // grid → key → row of the page shown last
	pageKeys map[string][]string         // grid → keys of that page in the order it was shown in
	details  map[string]*detail          // row buffers of the detail grids
	nextRow  int                         // counter of the temporary keys of new rows
	ran      []Block                     // blocks run by the last event
	messages []Message                   // messages of the event: they are shown after the data is saved
}

// Block names one block of the script that an event ran: a handler ("on click [Save]", "before save") or a
// rules block ("rules", "rules in [Lines]"), with the file and the line where the block starts.
type Block struct {
	Name string
	File string
	Line int
}

// Ran lists the blocks of the script the last event ran, in the order they started; a block counts once.
func (in *Instance) Ran() []Block {
	in.mu.Lock()
	defer in.mu.Unlock()
	return append([]Block(nil), in.ran...)
}

// note records a block run by the current event; a block run several times (row rules) once.
func (in *Instance) note(name string, pos syntax.Pos) {
	for _, b := range in.ran {
		if b.Line == pos.Line && b.Name == name {
			return
		}
	}
	in.ran = append(in.ran, Block{Name: name, File: in.unit.File, Line: pos.Line})
}

// handlerName: the header of a block as it stands in the script, without the name of the argument.
func handlerName(h *syntax.HandlerDecl) string {
	name := h.When + " " + h.Event.Text
	if h.In == nil {
		return name
	}
	name += " [" + h.In.Name.Text + "]"
	switch {
	case h.In.All:
		name += ".*"
	case h.In.Kind != nil:
		name += "." + h.In.Kind.Text
	}
	return name
}

type variable struct{ v any }

// Open makes the instance of a window the form library has just created. The caller then sends the events,
// starting with "create".
func (m *Machine) Open(window string, host Window) (*Instance, error) {
	u := m.window(window)
	if u == nil {
		return nil, &Error{Code: ErrInternal, Msg: "the program has no window " + window}
	}
	if u.Form == nil {
		return nil, &Error{Code: ErrInternal, File: u.File, Msg: "the program was read without its form files"}
	}
	in := &Instance{m: m, unit: u, host: host, vars: map[string]*variable{}, grids: map[string]*syntax.BindDecl{}, shown: map[string]map[string]*row{}, details: map[string]*detail{}}
	for _, d := range u.Tree.Decls {
		switch d := d.(type) {
		case *syntax.FormDecl:
			if d.Source != nil && d.Source.Table != nil && m.prog.Schema != nil {
				in.table = m.prog.Schema.Table(d.Source.Table.Text)
			}
			in.autosave = d.Autosave
			if d.Record != nil {
				in.recName = strings.ToLower(d.Record.Text)
			}
		case *syntax.BindDecl:
			in.grids[strings.ToLower(d.Name.Text)] = d
		}
	}
	return in, nil
}

// Handle runs one event of the window: the handlers the script has for it, and then the rules. The element
// is the name of a control or of the form. A *UserError comes from fail; any other error is an *Error.
func (in *Instance) Handle(element, event string, args map[string]any) (err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return nil
	}
	in.wrote, in.ran, in.messages, in.varsSet = false, nil, nil, nil
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	defer func() {
		if r := recover(); r != nil {
			stop, ok := r.(stopped)
			if !ok {
				in.end(false)
				panic(r)
			}
			err = stop.err
			in.end(false)
			in.wrote = false
			// fail keeps what the block managed to change in the window, so the rules have to be counted again; an
			// error of the rules does not hide the message for the user
			if _, user := err.(*UserError); user {
				in.settle()
			}
		}
	}()
	if in.unit.Form != nil && strings.EqualFold(element, in.unit.Form.Name) && strings.EqualFold(event, "create") {
		in.allDirty = true
	}
	flow := x.event(element, strings.ToLower(event), args)
	if flow != flowClose {
		x.rules()
		x.tableGrids()
	}
	if err := in.end(true); err != nil {
		in.wrote = false
		return &Error{Code: ErrDatabase, Msg: err.Error(), File: in.unit.File}
	}
	// the messages only now: the data is saved, and after fail there would be nothing to announce (point 162)
	for _, m := range in.messages {
		if err := in.host.Message(m); err != nil {
			return x.host(x.pos, err)
		}
	}
	in.messages = nil
	if flow == flowClose {
		in.closed = true
		if x.gone {
			return nil // after login and logout the host closes the windows
		}
		return x.host(x.pos, in.host.Close(x.result))
	}
	return nil
}

// Wrote reports whether the last event changed data, so that the caller can refresh what other windows show.
func (in *Instance) Wrote() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.wrote
}

// Grids lists the grids of the window the script binds to data.
func (in *Instance) Grids() []string {
	var out []string
	for _, d := range in.unit.Tree.Decls {
		if b, ok := d.(*syntax.BindDecl); ok {
			out = append(out, b.Name.Text)
		}
	}
	return out
}

// Settle counts the rules again, after something outside an event changed the window.
func (in *Instance) Settle() {
	in.mu.Lock()
	defer in.mu.Unlock()
	if !in.closed {
		in.settle()
	}
}

// event runs one event: the state of the window at create, an action or the "on" blocks.
func (x *exec) event(element, event string, args map[string]any) flow {
	in := x.in
	window := strings.EqualFold(element, in.unit.Form.Name)
	if window && event == "create" {
		// the variables exist before the first value is computed: a window whose create failed may get the next event,
		// and a function called in a value may read a variable declared below
		for _, d := range in.unit.Tree.Decls {
			if let, ok := d.(*syntax.LetStmt); ok {
				var v any
				if let.Type != nil && strings.HasSuffix(let.Type.Text, "[]") {
					v = &array{elem: strings.TrimSuffix(let.Type.Text, "[]")} // an array is never null
				}
				in.vars[strings.ToLower(let.Name.Text)] = &variable{v}
			}
		}
		for _, d := range in.unit.Tree.Decls {
			if let, ok := d.(*syntax.LetStmt); ok {
				x.pos = let.Pos
				v := x.eval(let.Value)
				in.vars[strings.ToLower(let.Name.Text)] = &variable{x.typed(v, let.Type)}
			}
		}
		if f := x.load(keyOf(args["arg"])); f != flowNext {
			return f
		}
	}
	if event == "action" {
		name, _ := args["action"].(string)
		return x.action(strings.ToLower(name))
	}
	var arg any = control{element}
	grid, column, inGrid := strings.Cut(element, ".")
	if _, bound := in.grids[strings.ToLower(element)]; bound || inGrid {
		if !inGrid {
			grid = element
		}
		_ = column
		return x.rowEvent(grid, event, args)
	}
	return x.handlers("on", event, element, arg)
}

// handlers runs the blocks of the script for an event: when is "on", "before" or "after"; the element is empty for the
// blocks of the window.
func (x *exec) handlers(when, event, element string, arg any) flow {
	in := x.in
	window := element == "" || strings.EqualFold(element, in.unit.Form.Name)
	for _, d := range in.unit.Tree.Decls {
		h, ok := d.(*syntax.HandlerDecl)
		if !ok || h.When != when || !strings.EqualFold(h.Event.Text, event) {
			continue
		}
		if h.In == nil {
			if !window {
				continue
			}
		} else {
			hit := false
			for _, ctl := range targets(in.unit.Form, h.In) {
				hit = hit || strings.EqualFold(ctl.Name, element)
			}
			if !hit {
				continue
			}
		}
		in.note(handlerName(h), h.Pos)
		saved := x.scopes
		x.scopes = []map[string]*variable{{}}
		if h.Arg != nil {
			x.scopes[0][strings.ToLower(h.Arg.Text)] = &variable{arg}
		}
		flow := x.block(h.Body)
		x.scopes = saved
		if flow == flowClose {
			return flow
		}
	}
	return flowNext
}

// settle counts the rules after a stopped event, with its own limit of steps.
func (in *Instance) settle() {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(stopped); !ok {
				panic(r)
			}
		}
	}()
	// a rule may read the database (point 136); outside an event its transaction ends at once
	defer in.end(false)
	in.allDirty = true
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	x.rules()
	x.tableGrids()
}

// rule is one rule of the window with what it depends on.
type rule struct {
	decl     *syntax.RulesDecl
	stmt     *syntax.AssignStmt
	target   string   // name of the control the rule sets, in lower case
	reads    []string // names of the controls it reads, in lower case
	inputs   []input  // properties it reads
	seen     []any    // their values when the rule was last counted
	database bool     // it reads the database
	always   bool     // it reads something the check cannot name
	last     any
	counted  bool
}

// input is a property of a control that a rule reads.
type input struct{ control, property string }

// control takes the name of the control out of the notation "[name].property".
func controlOf(key string) string {
	if end := strings.Index(key, "]"); strings.HasPrefix(key, "[") && end > 0 {
		return key[1:end]
	}
	return ""
}

// order arranges the rules of the window so that each is counted after those whose result it reads. The check rejects
// circular dependencies, so such an order exists and one pass is enough.
func (in *Instance) order() []*rule {
	var all []*rule
	for _, d := range in.unit.Tree.Decls {
		decl, ok := d.(*syntax.RulesDecl)
		if !ok || decl.In != nil {
			continue
		}
		for _, stmt := range decl.Rules {
			r := &rule{decl: decl, stmt: stmt, always: true}
			if info, known := in.m.prog.Rules[stmt]; known {
				r.target, r.database, r.always = controlOf(info.Target), info.Database, info.Always
				for _, read := range info.Reads {
					name := controlOf(read)
					if name == "" {
						r.always = true
						continue
					}
					r.reads = append(r.reads, name)
					property := read[strings.Index(read, "].")+2:]
					// [Field].Column of a lookup field reads the record the field points to, that is the database
					if property != "value" && in.lookupTable(name) != nil {
						r.database, property = true, "value"
					}
					r.inputs = append(r.inputs, input{name, property})
				}
			}
			all = append(all, r)
		}
	}
	var out []*rule
	done := map[*rule]bool{}
	for len(out) < len(all) {
		progress := false
		for _, r := range all {
			if done[r] {
				continue
			}
			ready := true
			for _, other := range all {
				if other == r || done[other] || other.target == "" {
					continue
				}
				for _, read := range r.reads {
					if read == other.target {
						ready = false
					}
				}
			}
			if ready {
				done[r], progress = true, true
				out = append(out, r)
			}
		}
		if !progress {
			// a circle the check did not see: the rest in the order they are written in, always counted
			for _, r := range all {
				if !done[r] {
					r.always = true
					out = append(out, r)
				}
			}
			break
		}
	}
	return out
}

// touch records that a property of a control has changed: the rules that read it are counted again.
func (in *Instance) touch(control string) {
	if in.dirty == nil {
		in.dirty = map[string]bool{}
	}
	in.dirty[strings.ToLower(control)] = true
}

// rules counts the rules of the window whose input may have changed since they were last counted: a control they read
// was changed by the user, a block or another rule; a rule that reads the database is also counted after a save to the
// database and after a return from a window the block waited for. After the window opens and after fail all are
// counted.
func (x *exec) rules() {
	in := x.in
	if !in.ordered {
		in.ruleOrder, in.ordered = in.order(), true
		in.allDirty = true
	}
	if len(in.ruleOrder) == 0 {
		in.dirty, in.allDirty, in.dbDirty = nil, false, false
		return
	}
	if in.wrote {
		in.dbDirty = true
	}
	x.scopes = []map[string]*variable{{}}
	for _, r := range in.ruleOrder {
		// we compare the input of a rule with what it saw last: a change of a field by the user can be seen in the
		// window also when the window sent no event about it
		now := make([]any, len(r.inputs))
		due := in.allDirty || r.always || !r.counted || r.database && in.dbDirty
		for i, in2 := range r.inputs {
			v, err := in.host.Get(in2.control, in2.property)
			if err != nil {
				due = true
				continue
			}
			now[i] = v
			due = due || i >= len(r.seen) || !reflect.DeepEqual(r.seen[i], v)
		}
		r.seen = now
		// a target set by someone else (for example by loading a record) has to be set again
		touched := r.target != "" && in.dirty[r.target]
		if !due && !touched {
			continue
		}
		in.note("rules", r.decl.Pos)
		x.pos = r.stmt.Pos
		v := x.eval(r.stmt.Value)
		changed := !r.counted || !same(r.last, v)
		r.last, r.counted = v, true
		x.pos = r.stmt.Pos
		x.assign(r.stmt.Target, v)
		if !changed && !touched && r.target != "" {
			delete(in.dirty, r.target) // the value is the same: the rules further on still have nothing to count
		}
	}
	x.scopes = nil
	in.dirty, in.allDirty, in.dbDirty = nil, false, false
}

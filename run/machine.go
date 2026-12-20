// Package run executes a checked slogic program. It knows neither the form library nor a database driver:
// the windows it works on come through the Window interface, and it counts its own steps, so a program stops
// at the same place on every machine (ADR 0002, K7).
package run

import (
	"fmt"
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
}

func (e *UserError) Error() string { return e.Text }

// Window is one open window of the form library, as the machine sees it. Values pass as nil (empty), string,
// int64, Decimal, bool and time.Time.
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

// window: plik okna albo nil.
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
			// siatka z zapytaniem pokazuje nowe wiersze, gdy zmieni się pole użyte w zapytaniu (pkt 118)
			if d.Source.SQL == nil {
				continue
			}
			for _, ref := range d.Source.SQL.Refs {
				if ctl := u.Form.Control(ref.Name.Text); ref.Form && ctl != nil {
					if k, _ := u.Form.Kind(ctl.Kind); form.Has(k.Events, "change") {
						add(ctl.Name, "change")
					}
				}
			}
		case *syntax.RulesDecl:
			if d.In != nil {
				continue
			}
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

// targets: kontrolki, których dotyczy „in [X]”, „in [X].*” albo „in [X].rodzaj”.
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

// inside: kontrolki w pojemniku (także zagnieżdżone, pkt 128), wszystkie albo jednego rodzaju, w kolejności
// pliku formularza.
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

// fieldsRead: nazwy pól formularza czytanych przez wyrażenie.
func fieldsRead(x syntax.Expr) []string {
	var out []string
	var walk func(x syntax.Expr)
	walk = func(x syntax.Expr) {
		switch x := x.(type) {
		case *syntax.FormRef:
			out = append(out, x.Name.Text)
		case *syntax.SQLExpr:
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
	m      *Machine
	unit   *check.Unit
	host   Window
	vars   map[string]*variable // zmienne okna, nazwy małymi literami
	closed bool
	mu     sync.Mutex // jedno zdarzenie okna naraz

	tx    Tx   // transakcja bieżącego zdarzenia albo nil
	wrote bool // zdarzenie zmieniło dane

	table   *schema.Table               // tabela rekordu okna albo nil
	recName string                      // nazwa rekordu małymi literami ("" bez nazwy)
	rec     *row                        // wartości rekordu, także kolumn bez pola
	isNew   bool                        // rekordu nie ma jeszcze w bazie
	grids   map[string]*syntax.BindDecl // siatki okna, nazwy małymi literami
	shown   map[string]map[string]*row  // siatka → klucz → wiersz ostatnio pokazanej strony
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
	in := &Instance{m: m, unit: u, host: host, vars: map[string]*variable{}, grids: map[string]*syntax.BindDecl{}, shown: map[string]map[string]*row{}}
	for _, d := range u.Tree.Decls {
		switch d := d.(type) {
		case *syntax.FormDecl:
			if d.Source != nil && d.Source.Table != nil && m.prog.Schema != nil {
				in.table = m.prog.Schema.Table(d.Source.Table.Text)
			}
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
	in.wrote = false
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
			// fail zostawia to, co blok zdążył zmienić w oknie, więc reguły muszą policzyć się od nowa;
			// błąd reguł nie zasłania komunikatu dla użytkownika
			if _, user := err.(*UserError); user {
				in.settle()
			}
		}
	}()
	flow := x.event(element, strings.ToLower(event), args)
	if flow != flowClose {
		x.rules()
	}
	if err := in.end(true); err != nil {
		in.wrote = false
		return &Error{Code: ErrDatabase, Msg: err.Error(), File: in.unit.File}
	}
	if flow == flowClose {
		in.closed = true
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

// event wykonuje jedno zdarzenie: stan okna przy create, czynność albo bloki „on”.
func (x *exec) event(element, event string, args map[string]any) flow {
	in := x.in
	window := strings.EqualFold(element, in.unit.Form.Name)
	if window && event == "create" {
		for _, d := range in.unit.Tree.Decls {
			if let, ok := d.(*syntax.LetStmt); ok {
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
		arg = x.gridRow(grid, args)
		element = grid
	}
	return x.handlers("on", event, element, arg)
}

// handlers wykonuje bloki skryptu dla zdarzenia: when to „on”, „before” albo „after”; element jest pusty
// dla bloków okna.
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

// settle liczy reguły po przerwanym zdarzeniu, z własnym limitem kroków.
func (in *Instance) settle() {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(stopped); !ok {
				panic(r)
			}
		}
	}()
	// reguła może czytać bazę (pkt 136); poza zdarzeniem jej transakcja kończy się od razu
	defer in.end(false)
	(&exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}).rules()
}

// rules liczy reguły okna. Sprawdzanie odrzuca zależności w kółko, więc wystarczy powtarzać przebieg, aż nic
// się nie zmieni; liczba przebiegów nie przekroczy liczby reguł.
func (x *exec) rules() {
	var rules []*syntax.AssignStmt
	for _, d := range x.in.unit.Tree.Decls {
		if r, ok := d.(*syntax.RulesDecl); ok && r.In == nil {
			rules = append(rules, r.Rules...)
		}
	}
	if len(rules) == 0 {
		return
	}
	x.scopes = []map[string]*variable{{}}
	last := make([]any, len(rules))
	for pass := 0; pass <= len(rules); pass++ {
		changed := false
		for i, r := range rules {
			v := x.eval(r.Value)
			if pass > 0 && same(last[i], v) {
				continue
			}
			last[i] = v
			changed = true
			x.assign(r.Target, v)
		}
		if !changed {
			break
		}
	}
	x.scopes = nil
}

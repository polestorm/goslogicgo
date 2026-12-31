package sformbind

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/gosformgo/sform/styles"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/schema"
)

// Program runs a slogic program as the program of sform forms: it passes every event to the machine and
// lets the machine read and change the window.
type Program struct {
	m    *run.Machine
	mu   sync.Mutex
	open map[*sform.Window]*run.Instance
	// touched holds the windows whose controls a script has set since the end of the last event
	touched map[*sform.Window]bool
	// debug writes events in the log of the window; nil when debugging is off
	debug *Debug
	intro func(w *sform.Window)
}

// NewProgram wraps a machine for sform.
func NewProgram(m *run.Machine) *Program {
	return &Program{m: m, open: map[*sform.Window]*run.Instance{}, touched: map[*sform.Window]bool{}}
}

// Listens lists the events the script handles, and "create" of the form, where the window gets its state.
func (p *Program) Listens(form string) []sform.Listen {
	out := []sform.Listen{{Element: form, Event: "create"}}
	for _, l := range p.m.Listens(form) {
		if strings.EqualFold(l.Element, form) && l.Event == "create" {
			continue
		}
		out = append(out, sform.Listen{Element: l.Element, Event: l.Event})
	}
	return out
}

// Handle runs one event in the machine. What fail says goes to the user as it is.
func (p *Program) Handle(w *sform.Window, element, event string, args sform.Args) error {
	if event == "destroy" {
		p.forget(w)
		return nil
	}
	p.mu.Lock()
	in := p.open[w]
	if in == nil {
		if event != "create" {
			p.mu.Unlock()
			return fmt.Errorf("run.window: an event of a window the program did not open: %s %s", element, event)
		}
		var err error
		if in, err = p.m.Open(element, &window{w: w, p: p}); err != nil {
			p.mu.Unlock()
			return err
		}
		p.open[w] = in
	}
	p.mu.Unlock()
	if p.debug != nil && event == "create" && p.intro != nil && strings.EqualFold(element, p.m.Start()) {
		p.intro(w)
	}
	err := in.Handle(element, event, fromArgs(args))
	if p.debug != nil {
		p.debug.event(w, in.Window(), element, event, args, in.Ran(), err)
	}
	p.mu.Lock()
	touched := p.touched[w]
	delete(p.touched, w)
	p.mu.Unlock()
	switch {
	case in.Wrote():
		p.refresh()
	case event == "change" || touched:
		for _, grid := range in.Grids() {
			w.Refresh(grid) // the query of a grid or a rule of its rows may have read the changed field (points 118, 77)
		}
	default:
		for _, grid := range in.Stale() {
			w.Refresh(grid) // the same for a variable of the window that the event set (point 199)
		}
	}
	return userError(err)
}

// userError passes what fail said to sform as a message for the user.
func userError(err error) error {
	var user *run.UserError
	if errors.As(err, &user) {
		return &sform.UserError{Text: userText(user), Element: user.Control}
	}
	return err
}

// Messages holds the texts of the machine's own messages for the user, by language and code. A text may end
// with a colon: the names the message is about follow it. A program can add a language or change a text
// before it starts.
var Messages = map[string]map[string]string{
	"pl": {
		run.ErrConflict:   "Ten rekord zmienił w międzyczasie ktoś inny. Otwórz go ponownie, żeby zobaczyć aktualne dane. Zmienione pola:",
		run.ErrRecordGone: "Tego rekordu już nie ma: ktoś go usunął.",
		run.ErrNoValue:    "Brakuje wartości:",
		run.ErrUnsaved:    "Okno ma niezapisane zmiany. Zapisz je albo anuluj, zanim przejdziesz do innego rekordu.",
	},
	"en": {
		run.ErrConflict:   "Someone else has changed this record in the meantime. Open it again to see the current data. Changed fields:",
		run.ErrRecordGone: "This record is no longer there: someone deleted it.",
		run.ErrNoValue:    "A value is missing:",
		run.ErrUnsaved:    "The window has changes that were not saved. Save or cancel them before you go to another record.",
	},
}

// Language chooses the language of the machine's messages; App sets it.
var Language = "en"

// Markdown, when set, turns the Markdown text of a note into HTML: App hands it to sform, which also sends it
// the notes with format="mermaid" as a block of that language. A program with such a note needs it; this
// package depends on no converter, so the tool that runs programs sets one before the first App.
var Markdown func(src []byte) []byte

// notesCSS: a drawing from the converter of the tool (figure.slogic-diagram) fits in the note.
const notesCSS = `.slogic-diagram { margin: 0.75rem 0; }
.slogic-diagram svg { display: block; max-width: 100%; height: auto; border-radius: var(--sf-radius); }
.slogic-diagram-error p { color: var(--sf-err); }
`

// userText gives the text of a message for the user: the script's own for fail, a translated one for a
// message of the machine.
func userText(user *run.UserError) string {
	text, ok := Messages[Language][user.Code]
	if own := user.Texts[Language]; own != "" {
		return own // the library brought a translation of its message
	}
	if !ok {
		return user.Text
	}
	if strings.HasSuffix(text, ":") {
		if len(user.Detail) == 0 {
			return strings.TrimSuffix(text, ":") + "."
		}
		return text + " " + strings.Join(user.Detail, ", ") + "."
	}
	return text
}

// fromArgs turns the values of an event into values of the machine.
func fromArgs(args sform.Args) map[string]any {
	out := make(map[string]any, len(args))
	for k, v := range args {
		if values, ok := v.(map[string]any); ok {
			row := make(map[string]any, len(values))
			for name, cell := range values {
				row[name] = fromSform(cell)
			}
			v = row
		} else if list, ok := v.([]any); ok {
			key := make([]any, len(list))
			for i, item := range list {
				key[i] = fromSform(item)
			}
			v = key
		} else {
			v = fromSform(v)
		}
		out[k] = v
	}
	return out
}

// refresh makes every grid of every open window ask for its rows again, after an event changed data.
func (p *Program) refresh() {
	p.mu.Lock()
	type shown struct {
		w  *sform.Window
		in *run.Instance
	}
	var all []shown
	for w, in := range p.open {
		all = append(all, shown{w, in})
	}
	p.mu.Unlock()
	for _, s := range all {
		for _, grid := range s.in.Grids() {
			s.w.Refresh(grid)
		}
	}
}

// instance returns the machine's side of an open window.
func (p *Program) instance(w *sform.Window) *run.Instance {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open[w]
}

// Columns gives sform the types of the columns of a grid: from the schema where it knows them, text otherwise.
func (p *Program) Columns(formName, grid string) map[string]sform.Type {
	out := map[string]sform.Type{}
	kinds := p.m.GridKinds(formName, grid)
	for _, column := range p.m.GridColumns(formName, grid) {
		out[column] = sform.TypeText
		if kind, ok := kinds[strings.ToLower(column)]; ok {
			out[column] = sformTypes[kind]
		}
	}
	return out
}

var sformTypes = map[schema.Kind]sform.Type{
	schema.Text: sform.TypeText, schema.Int: sform.TypeInt, schema.Decimal: sform.TypeDecimal,
	schema.Bool: sform.TypeBool, schema.Date: sform.TypeDate, schema.DateTime: sform.TypeDateTime,
}

// Rows gives sform one page of the rows of a grid.
func (p *Program) Rows(w *sform.Window, grid string, q sform.Query) ([]sform.Row, int, error) {
	in := p.instance(w)
	if in == nil {
		return nil, 0, nil
	}
	query := run.RowsQuery{Offset: q.Offset, Limit: q.Limit}
	for _, s := range q.Sort {
		query.Sort = append(query.Sort, run.Sort{Column: s.Field, Desc: s.Desc})
	}
	for _, f := range q.Filters {
		op := ""
		switch f.Op {
		case sform.FilterContains:
			op = "contains"
		case sform.FilterEquals:
			op = "equals"
		default:
			continue // the other kinds of conditions are not supported yet
		}
		query.Filters = append(query.Filters, run.Filter{Column: f.Field, Op: op, Value: fromSform(f.Value)})
	}
	rows, total, err := in.Rows(grid, query)
	if err != nil {
		return nil, 0, userError(err)
	}
	out := make([]sform.Row, len(rows))
	for i, r := range rows {
		if in.ShowsTable(grid) { // the values already have the types SetColumns said
			out[i] = sform.Row{Key: r.Key, Values: r.Values}
			continue
		}
		values, err := p.cells(in.Window(), grid, r.Values)
		if err != nil {
			return nil, 0, err
		}
		out[i] = sform.Row{Key: r.Key, Values: values}
	}
	return out, total, nil
}

// cells turns the values of a row into what the columns of the grid take: every column of the form, in the
// type of its editor or the type Columns gives.
func (p *Program) cells(formName, grid string, row map[string]any) (map[string]any, error) {
	types := p.Columns(formName, grid)
	lower := make(map[string]any, len(row))
	for name, v := range row {
		lower[strings.ToLower(name)] = v
	}
	values := make(map[string]any, len(types))
	for column := range types {
		v, err := p.cell(formName, grid, column, lower[strings.ToLower(column)])
		if err != nil {
			return nil, err
		}
		values[column] = v
	}
	return values, nil
}

// cell turns one value into what its column takes.
func (p *Program) cell(formName, grid, column string, v any) (any, error) {
	editor := ""
	for name, e := range p.m.GridEditors(formName, grid) {
		if strings.EqualFold(name, column) {
			editor, column = e, name
		}
	}
	typ := p.Columns(formName, grid)[column]
	if editor == "column" && typ == sform.TypeText && v != nil {
		if _, isText := v.(string); !isText {
			v = fmt.Sprint(v) // a column of an unknown type goes to the grid as text
		}
	}
	v, err := toSform(v)
	if err != nil {
		return nil, err
	}
	if n, isInt := v.(int64); isInt && (editor == "number" || editor == "column" && typ == sform.TypeDecimal) {
		v = sform.NewDecimal(n, 0)
	}
	return v, nil
}

// form is the name of the form of the window.
func (a *window) form() string {
	if in := a.p.instance(a.w); in != nil {
		return in.Window()
	}
	return ""
}

// SetRow replaces a row of a grid, its key included.
func (a *window) SetRow(grid, key, newKey string, values map[string]any) error {
	cells, err := a.p.cells(a.form(), grid, values)
	if err != nil {
		return err
	}
	for column := range cells {
		if _, given := values[column]; !given {
			delete(cells, column) // a column the machine did not give stays empty
		}
	}
	return a.w.SetRow(grid, key, sform.Row{Key: newKey, Values: cells})
}

// SetCell changes one cell of a row of a grid.
func (a *window) SetCell(grid, key, column string, value any) error {
	v, err := a.p.cell(a.form(), grid, column, value)
	if err != nil {
		return err
	}
	return a.w.SetCell(grid, key, column, v)
}

func (p *Program) forget(w *sform.Window) {
	p.mu.Lock()
	delete(p.touched, w)
	delete(p.open, w)
	p.mu.Unlock()
}

// window is a sform window as the machine sees it.
type window struct {
	w *sform.Window
	p *Program
}

// fromSform turns a value sform gives into a value of the machine.
func fromSform(v any) any {
	switch v := v.(type) {
	case sform.Decimal:
		d, _ := run.ParseDecimal(v.String())
		return d
	case *sform.Decimal:
		if v == nil {
			return nil
		}
		d, _ := run.ParseDecimal(v.String())
		return d
	case int:
		return int64(v)
	case sform.Attachment:
		if f := (library.File{Name: v.Name, Data: v.Data}); !f.Empty() {
			return f
		}
		return nil
	case sform.Row:
		return run.Lookup{Key: v.Key, Values: v.Values}
	case *sform.Row:
		if v == nil {
			return nil
		}
		return run.Lookup{Key: v.Key, Values: v.Values}
	}
	return v
}

// SetColumns gives a grid the columns of a table the program did not know.
func (a *window) SetColumns(grid string, columns []run.GridColumn) error {
	out := make([]sform.Column, len(columns))
	for i, c := range columns {
		out[i] = sform.Column{Name: c.Name, Type: sformTypes[c.Kind]}
	}
	return a.w.SetColumns(grid, out)
}

func (a *window) Refresh(grid string) error { return a.w.Refresh(grid) }

// Ask shows the question in the window of sform that the attribute confirm uses.
func (a *window) Ask(q run.Question) (run.Answer, error) {
	reply := a.w.Ask(sform.Question{Text: q.Text, Title: q.Title, Kind: q.Kind, Answers: q.Answers,
		Yes: q.Yes, No: q.No, Cancel: q.Cancel, Skip: q.Skip}).Reply
	switch reply {
	case sform.ReplyYes:
		return run.Yes, nil
	case sform.ReplyCancel:
		return run.Cancel, nil
	}
	return run.No, nil
}

// Message shows the message in the same window, with one button.
func (a *window) Message(m run.Message) error {
	a.w.Ask(sform.Question{Text: m.Text, Title: m.Title, Kind: m.Kind, Answers: "ok", Yes: m.OK, Skip: m.Skip})
	return nil
}

// Open creates another window, lets the machine prepare it and shows it.
func (a *window) Open(name string, arg []any, prepare func(run.Window) error, wait bool) (any, error) {
	var key any
	if arg != nil {
		list := make([]any, len(arg))
		for i, v := range arg {
			var err error
			if list[i], err = toSform(v); err != nil {
				return nil, err
			}
		}
		key = list
	}
	child, err := a.w.Create(name, key)
	if err != nil {
		return nil, err
	}
	if err := prepare(&window{w: child, p: a.p}); err != nil {
		return nil, err
	}
	if in := a.p.instance(child); in != nil {
		in.Settle()
	}
	if !wait {
		return nil, child.Show()
	}
	result, err := child.ShowAndWait()
	if err != nil {
		return nil, err
	}
	a.p.refresh()
	return fromSform(result), nil
}

func (a *window) Get(control, property string) (any, error) {
	v, err := a.w.Get(control, property)
	if err != nil {
		return nil, err
	}
	if f, ok := v.(sform.Attachment); ok && f.Data == nil && f.Load != nil {
		if f.Data, err = f.Load(); err != nil {
			return nil, err
		}
		v = f
	}
	return fromSform(v), nil
}

func (a *window) Set(control, property string, value any) error {
	v, err := toSform(value)
	if err != nil {
		return err
	}
	a.p.mu.Lock()
	a.p.touched[a.w] = true
	a.p.mu.Unlock()
	return a.w.Set(control, property, v)
}

func (a *window) Close(value any) error {
	defer a.p.forget(a.w)
	if value == nil {
		a.w.Close()
		return nil
	}
	v, err := toSform(value)
	if err != nil {
		return err
	}
	a.w.CloseWithValue(v)
	return nil
}

// Fields gives sform the types of the fields a lookup shows.
func (p *Program) Fields(formName, finder string) map[string]sform.Type {
	out := map[string]sform.Type{}
	for name, kind := range p.m.FinderKinds(formName, finder) {
		out[name] = sformTypes[kind]
	}
	return out
}

// Find gives sform the records a lookup offers for the typed text.
func (p *Program) Find(w *sform.Window, finder, text string) ([]sform.Row, error) {
	in := p.instance(w)
	if in == nil {
		return nil, nil
	}
	found, err := in.Find(finder, text)
	if err != nil {
		return nil, userError(err)
	}
	out := make([]sform.Row, len(found))
	for i, f := range found {
		v, err := toSform(f)
		if err != nil {
			return nil, err
		}
		out[i] = v.(sform.Row)
	}
	return out, nil
}

// toSform turns a value of the machine into a value sform takes.
func toSform(value any) (any, error) {
	if chosen, ok := value.(run.Lookup); ok {
		row := sform.Row{Key: chosen.Key, Values: make(map[string]any, len(chosen.Values))}
		for name, v := range chosen.Values {
			cell, err := toSform(v)
			if err != nil {
				return nil, err
			}
			row.Values[name] = cell
		}
		return row, nil
	}
	if d, ok := value.(run.Decimal); ok {
		out, err := sform.ParseDecimal(d.String())
		if err != nil {
			return nil, fmt.Errorf("the number %s does not fit a field: %w", d, err)
		}
		return out, nil
	}
	if f, ok := value.(library.File); ok {
		return sform.Attachment{Name: f.Name, Data: f.Data}, nil
	}
	return value, nil
}

// App builds the sform application of a loaded program: every window file with its form, all handled by the
// machine. The start window is added first, so "/" opens it. With debug the application shows its debugging
// log: one line for every event, in the windows whose forms have a <debug> element. An empty lang is the language
// that app.slogic names; another one replaces it.
func App(dir fs.FS, loaded *check.Loaded, m *run.Machine, lang string, debug ...*Debug) (*sform.App, error) {
	var forms []*sform.Form
	for _, u := range loaded.Units {
		if u.Form == nil {
			continue
		}
		name := strings.TrimSuffix(u.File, u.File[len(u.File)-len(".slogic"):]) + ".sform.xml"
		src, err := fs.ReadFile(dir, name)
		if err != nil {
			return nil, err
		}
		f, err := sform.Parse(bytes.NewReader(src))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if strings.EqualFold(u.Name, loaded.Start) {
			forms = append([]*sform.Form{f}, forms...)
		} else {
			forms = append(forms, f)
		}
	}
	if lang == "" {
		lang = loaded.Language
	}
	Language = lang // a language without texts in Messages, also "en", leaves the English texts of the machine
	app := sform.NewApp(lang)
	app.CSS = FiguresCSS + notesCSS
	app.Markdown = Markdown
	// All named styles of sform (colours and typefaces) are in every program (ADR 0066 of sform, Michał's decision
	// of 2026-12-25).
	styles.Install(app)
	// The name and the version on the application bar: from app.slogic (program "…" version "…";), and without this line the
	// name is the title of the start window.
	app.Name, app.Version = loaded.Name, loaded.Version
	if app.Name == "" && len(forms) > 0 {
		if caption, ok := forms[0].Root.Attr("caption"); ok && !caption.Ref {
			app.Name = caption.Raw
		}
	}
	program := NewProgram(m)
	if len(debug) > 0 && debug[0] != nil {
		d := debug[0]
		app.Debug, program.debug = !d.Quiet, d
		database := ""
		if loaded.Schema != nil {
			database = loaded.Schema.Dialect
		}
		start := loaded.Start
		if len(forms) > 0 {
			start = forms[0].Contract.FormName // the start window stands first; the name as the file writes it
		}
		program.intro = func(w *sform.Window) { d.intro(w, dir, start, len(forms), database) }
	}
	if err := app.AddProgram(program, forms...); err != nil {
		return nil, err
	}
	if loaded.Sessions && len(forms) > 0 {
		login := ""
		for _, f := range forms {
			if strings.EqualFold(f.Contract.FormName, loaded.Login) {
				login = f.Contract.FormName
			}
		}
		signIn(app, loaded, forms[0].Contract.FormName, login)
	}
	return app, nil
}

// Log passes a log statement of the script to the debugging log; without debugging it is dropped.
func (w *window) Log(file string, line int, text string) {
	d := w.p.debug
	if d == nil {
		return
	}
	w.p.mu.Lock()
	in := w.p.open[w.w]
	w.p.mu.Unlock()
	name := ""
	if in != nil {
		name = in.Window()
	}
	d.log(w.w, name, file, line, text)
}

package run

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// maxText limits the length of one text; a longer one stops the run with the error run.limit.
const maxText = 1 << 20

// maxDepth limits the nesting of function calls.
const maxDepth = 200

// control is the value "a control": the sender of an event or an element of a loop over controls.
type control struct{ name string }

// stopped carries an error through a panic to Handle; nothing else is caught there.
type stopped struct{ err error }

type flow int

const (
	flowNext flow = iota
	flowReturn
	flowClose
	flowBreak    // break: the nearest loop ends
	flowContinue // continue: the nearest loop goes to its next turn
)

// exec is one run: the handling of one event together with the rules.
type exec struct {
	in     *Instance
	unit   *check.Unit // the file whose code is running now
	left   int         // the steps left
	depth  int
	pos    syntax.Pos
	scopes []map[string]*variable
	result any // the value of return or close
	// gone: the block ended with login or logout, so the host closes the window, not the machine
	gone bool
}

// leave ends a block with a change of the person (login, logout): it saves the data changed in the block, because the
// window is gone afterwards, and hands over to the host, which starts the program from the beginning.
func (x *exec) leave(pos syntax.Pos, change func(Session) error) {
	if x.depth > 0 {
		x.fail(ErrInternal, "login or logout inside a function")
	}
	h := x.session()
	if err := x.in.end(true); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	if err := change(h); err != nil {
		panic(stopped{x.host(pos, err)})
	}
	x.result, x.gone = nil, true
}

// session gives the host that knows who is signed in; without it login, logout and user do not work.
func (x *exec) session() Session {
	s, ok := x.in.host.(Session)
	if !ok {
		x.fail(ErrNotSupported, "this host does not know who is signed in, so it runs no login, logout or user")
	}
	return s
}

func (x *exec) fail(code, format string, args ...any) {
	panic(stopped{&Error{Code: code, Msg: fmt.Sprintf(format, args...), File: x.unit.File, Pos: x.pos}})
}

// host turns an error of the window into an error of the program.
func (x *exec) host(pos syntax.Pos, err error) error {
	if err == nil {
		return nil
	}
	return &Error{Code: ErrHost, Msg: err.Error(), File: x.unit.File, Pos: pos}
}

func (x *exec) step() {
	if x.left--; x.left < 0 {
		x.fail(ErrLimit, "the event took more than %d steps", x.in.m.opts.MaxSteps)
	}
}

// spend takes from the limit of the event the cost of an operation more expensive than one step.
func (x *exec) spend(steps int) {
	if x.left -= steps; x.left < 0 {
		x.fail(ErrLimit, "the event took more than %d steps", x.in.m.opts.MaxSteps)
	}
}

func (x *exec) lookup(name string) *variable {
	key := strings.ToLower(name)
	for i := len(x.scopes) - 1; i >= 0; i-- {
		if v, ok := x.scopes[i][key]; ok {
			return v
		}
	}
	if v, ok := x.in.vars[key]; ok && x.unit == x.in.unit {
		return v
	}
	if x.in.table != nil && x.in.recName != "" && key == x.in.recName && x.unit == x.in.unit {
		return &variable{record{}}
	}
	x.fail(ErrInternal, "variable %s is not declared", name)
	return nil
}

// typed fits a value to the declared type: a whole number in the place of a decimal becomes a decimal.
func (x *exec) typed(v any, typ *syntax.Name) any {
	if a, ok := v.(*array); ok {
		elem := ""
		if typ != nil {
			elem = strings.TrimSuffix(typ.Text, "[]")
		}
		return x.kept(a, elem)
	}
	if n, ok := v.(int64); ok && typ != nil && typ.Text == "decimal" {
		return NewDecimal(n, 0)
	}
	// a number field gives a decimal number also when the form gives it no decimal places
	if d, ok := v.(Decimal); ok && typ != nil && typ.Text == "int" {
		if n, whole := d.Int64(); whole {
			return n
		}
	}
	return v
}

func (x *exec) block(b *syntax.Block) flow {
	if b == nil {
		return flowNext
	}
	// without defer: an error breaks the whole run through a panic, and the scopes are lost then anyway
	x.scopes = append(x.scopes, map[string]*variable{})
	f := flowNext
	for _, s := range b.Stmts {
		if f = x.stmt(s); f != flowNext {
			break
		}
	}
	x.scopes = x.scopes[:len(x.scopes)-1]
	return f
}

func (x *exec) stmt(s syntax.Stmt) flow {
	x.step()
	switch s := s.(type) {
	case *syntax.Block:
		return x.block(s)
	case *syntax.LetStmt:
		x.pos = s.Pos
		v := x.typed(x.eval(s.Value), s.Type)
		x.scopes[len(x.scopes)-1][strings.ToLower(s.Name.Text)] = &variable{v}
	case *syntax.AssignStmt:
		x.pos = s.Pos
		x.assign(s.Target, x.eval(s.Value))
	case *syntax.IfStmt:
		x.pos = s.Pos
		if truth(x.eval(s.Cond)) {
			return x.block(s.Then)
		}
		if s.Else != nil {
			return x.stmt(s.Else)
		}
	case *syntax.WhileStmt:
		for {
			x.step()
			x.pos = s.Pos
			if !truth(x.eval(s.Cond)) {
				break
			}
			if f := x.block(s.Body); f == flowBreak {
				break
			} else if f != flowNext && f != flowContinue {
				return f
			}
		}
	case *syntax.CountStmt:
		return x.count(s)
	case *syntax.BreakStmt:
		return flowBreak
	case *syntax.ContinueStmt:
		return flowContinue
	case *syntax.AddStmt:
		x.pos = s.Pos
		x.add(s)
	case *syntax.ForStmt:
		x.pos = s.Pos
		for _, item := range x.items(s.In) {
			x.step()
			x.scopes = append(x.scopes, map[string]*variable{strings.ToLower(s.Var.Text): {item}})
			f := x.block(s.Body)
			x.scopes = x.scopes[:len(x.scopes)-1]
			if f == flowBreak {
				break
			}
			if f != flowNext && f != flowContinue {
				return f
			}
		}
	case *syntax.ReturnStmt:
		x.pos = s.Pos
		x.result = nil
		if s.Value != nil {
			x.result = x.eval(s.Value)
		}
		return flowReturn
	case *syntax.CloseStmt:
		x.pos = s.Pos
		x.result = nil
		if s.Value != nil {
			x.result = x.eval(s.Value)
		}
		return flowClose
	case *syntax.LoginStmt:
		x.pos = s.Pos
		key, name := x.eval(s.Key), x.eval(s.Name)
		switch key.(type) {
		case int64, string:
		default:
			x.fail(ErrLogin, "login needs the key of the person, and it is empty")
		}
		x.leave(s.Pos, func(h Session) error { return h.Login(key, text(name)) })
		return flowClose
	case *syntax.LogoutStmt:
		x.pos = s.Pos
		x.leave(s.Pos, Session.Logout)
		return flowClose
	case *syntax.LogStmt:
		x.pos = s.Pos
		// we always compute the text: the program runs the same with a log and without one
		if msg := text(x.eval(s.Message)); x.in.host != nil {
			if l, ok := x.in.host.(Logger); ok {
				l.Log(x.unit.File, s.Pos.Line, msg)
			}
		}
	case *syntax.MessageStmt:
		x.pos = s.Pos
		m := Message{Kind: s.Kind.Text, Text: text(x.eval(s.Text))}
		if m.Kind == "" {
			m.Kind = "info"
		}
		if s.Title != nil {
			m.Title = text(x.eval(s.Title))
		}
		if s.OK != nil {
			m.OK = text(x.eval(s.OK))
		}
		if s.Skip {
			m.Skip = x.in.unit.Form.Name + ": " + askKey(s.Text)
		}
		x.in.messages = append(x.in.messages, m)
	case *syntax.FailStmt:
		x.pos = s.Pos
		e := &UserError{Text: text(x.eval(s.Message)), File: x.unit.File, Line: s.Pos.Line}
		if s.Field != nil {
			if c, ok := x.ref(s.Field); ok {
				e.Control = c.name
			}
		}
		panic(stopped{e})
	case *syntax.ExprStmt:
		x.pos = s.Pos
		// the statement open or new waits for the window to close, the same as when used as a value (point 134)
		x.eval(s.X)
	case *syntax.ActionStmt:
		x.pos = s.Pos
		return x.action(strings.ToLower(s.Action))
	case *syntax.FillStmt:
		x.pos = s.Pos
		x.fill(s)
	}
	return flowNext
}

// ref: the control the expression names ([Field] or a variable with a control), without reading its value.
func (x *exec) ref(e syntax.Expr) (control, bool) {
	switch e := e.(type) {
	case *syntax.ParenExpr:
		return x.ref(e.X)
	case *syntax.FormRef:
		if ctl := x.in.unit.Form.Control(e.Name.Text); ctl != nil {
			return control{ctl.Name}, true
		}
		return control{e.Name.Text}, true
	case *syntax.VarRef:
		c, ok := x.lookup(e.Name.Text).v.(control)
		return c, ok
	}
	return control{}, false
}

// items: the elements of a for loop. For now the loop goes over the controls of a container.
func (x *exec) items(in syntax.Expr) []any {
	in = bare(in)
	if m, ok := in.(*syntax.MemberExpr); ok && m.Origin == "" && !m.Name.Quoted {
		if box, isForm := m.X.(*syntax.FormRef); isForm {
			kind := m.Name.Text
			_, known := x.in.unit.Form.Kind(kind)
			if kind == "*" {
				kind, known = "", true
			}
			if known {
				var out []any
				for _, ctl := range inside(x.in.unit.Form, box.Name.Text, kind) {
					out = append(out, control{ctl.Name})
				}
				return out
			}
		}
	}
	if e, ok := in.(*syntax.SQLExpr); ok {
		if sel, isSelect := e.Query.(*syntax.SelectQuery); isSelect {
			x.pos = e.Pos
			var out []any
			for _, r := range x.selectRows(sel) {
				out = append(out, r)
			}
			return out
		}
	}
	if call, ok := in.(*syntax.CallExpr); ok && x.in.m.isMeta(call) {
		var out []any
		for _, r := range x.metaRows(call) {
			out = append(out, r)
		}
		return out
	}
	if grid, ok := in.(*syntax.FormRef); ok {
		if rows, bound := x.gridRows(grid.Name.Text); bound {
			var out []any
			for _, r := range rows {
				out = append(out, r)
			}
			return out
		}
	}
	if a, ok := x.eval(in).(*array); ok {
		a.shared = true // the loop goes over the elements as they are now, also when its block adds more
		return a.items
	}
	x.fail(ErrNotSupported, "this machine does not run a loop over the rows of a grid yet")
	return nil
}

func (x *exec) get(c control, property string) any {
	v, err := x.in.host.Get(c.name, property)
	if err != nil {
		panic(stopped{x.host(x.pos, err)})
	}
	// a lookup field is the key of the record it points to in the script
	if chosen, ok := v.(Lookup); ok {
		if t := x.in.lookupTable(c.name); t != nil && len(t.PrimaryKey) == 1 {
			return fromDB(chosen.Key, t.PrimaryKey[0].Type.Kind, true)
		}
		return chosen.Key
	}
	return fromHost(v)
}

func (x *exec) set(c control, property string, v any) {
	if property == "value" {
		if t := x.in.lookupTable(c.name); t != nil {
			v = x.lookupValue(t, v)
		}
	}
	x.in.touch(c.name)
	if err := x.in.host.Set(c.name, property, v); err != nil {
		panic(stopped{x.host(x.pos, err)})
	}
}

// fromHost: an empty text from a field is an empty value, whole numbers have one type.
func fromHost(v any) any {
	switch v := v.(type) {
	case string:
		if v == "" {
			return nil
		}
	case int:
		return int64(v)
	case time.Time:
		// an empty date field is sometimes given as the zero date
		if v.IsZero() {
			return nil
		}
	case *time.Time:
		if v == nil || v.IsZero() {
			return nil
		}
		return *v
	}
	return v
}

func (x *exec) assign(target syntax.Expr, v any) {
	switch t := target.(type) {
	case *syntax.ParenExpr:
		x.assign(t.X, v)
		return
	case *syntax.IndexExpr:
		x.setElement(t, v)
		return
	case *syntax.VarRef:
		slot := x.lookup(t.Name.Text)
		x.varChanged(t.Name.Text, slot)
		if a, ok := v.(*array); ok {
			elem := ""
			if was, isArray := slot.v.(*array); isArray {
				elem = was.elem
			}
			slot.v = x.kept(a, elem)
			return
		}
		if c, ok := slot.v.(control); ok {
			x.set(c, "value", v)
			return
		}
		if _, dec := slot.v.(Decimal); dec {
			if n, ok := v.(int64); ok {
				v = NewDecimal(n, 0)
			}
		}
		slot.v = v
		return
	case *syntax.FormRef:
		c, _ := x.ref(t)
		x.set(c, "value", v)
		return
	case *syntax.MemberExpr:
		if base, isVar := bare(t.X).(*syntax.VarRef); isVar {
			switch target := x.lookup(base.Name.Text).v.(type) {
			case record:
				x.recordSet(t.Name.Text, v)
				return
			case windowRef:
				if err := target.host.Set(t.Name.Text, "value", v); err != nil {
					panic(stopped{x.host(t.Name.Pos, err)})
				}
				return
			case *row:
				x.varChanged(base.Name.Text, x.lookup(base.Name.Text))
				target.vals[strings.ToLower(t.Name.Text)] = v
				return
			case nil:
				x.pos = t.Name.Pos
				x.fail(ErrNoRecord, "$%s holds no record, so %s cannot be set", base.Name.Text, t.Name.Text)
			}
		}
		if c, ok := x.ref(t.X); ok && !t.Name.Quoted {
			x.set(c, strings.ToLower(t.Name.Text), v)
			return
		}
	}
	x.fail(ErrNotSupported, "this machine cannot set this yet")
}

func (x *exec) eval(e syntax.Expr) any {
	x.step()
	switch e := e.(type) {
	case nil:
		return nil
	case *syntax.ParenExpr:
		return x.eval(e.X)
	case *syntax.NullLit:
		return nil
	case *syntax.BoolLit:
		return e.Value
	case *syntax.NumberLit:
		x.pos = e.Pos
		if !e.Decimal {
			n, err := strconv.ParseInt(e.Text, 10, 64)
			if err != nil {
				x.fail(ErrOverflow, "%s does not fit a whole number", e.Text)
			}
			return n
		}
		d, ok := ParseDecimal(e.Text)
		if !ok {
			x.fail(ErrLimit, "the number %s is too long", e.Text)
		}
		return d
	case *syntax.StringLit:
		var b strings.Builder
		for _, p := range e.Parts {
			if p.Expr == nil {
				b.WriteString(p.Text)
			} else {
				b.WriteString(text(x.eval(p.Expr)))
			}
			if b.Len() > maxText {
				x.pos = e.Pos
				x.fail(ErrLimit, "a text longer than %d bytes", maxText)
			}
		}
		return b.String()
	case *syntax.VarRef:
		v := x.lookup(e.Name.Text).v
		return v
	case *syntax.FormRef:
		c, _ := x.ref(e)
		return x.get(c, "value")
	case *syntax.MemberExpr:
		return x.member(e)
	case *syntax.IndexExpr:
		a, ok := x.eval(e.X).(*array)
		if !ok {
			x.fail(ErrInternal, "only an array has numbered elements")
		}
		return a.items[x.place(e, a)]
	case *syntax.UnaryExpr:
		v := x.eval(e.X)
		x.pos = e.Pos
		if e.Op == "not" {
			return !truth(v)
		}
		switch v := v.(type) {
		case int64:
			if v == math.MinInt64 {
				x.fail(ErrOverflow, "the number does not fit a whole number")
			}
			return -v
		case Decimal:
			return v.Neg()
		}
		return nil
	case *syntax.BinaryExpr:
		return x.binary(e)
	case *syntax.CondExpr:
		if truth(x.eval(e.Cond)) {
			return x.eval(e.Then)
		}
		return x.eval(e.Else)
	case *syntax.CallExpr:
		return x.call(e)
	case *syntax.SQLExpr:
		return x.sql(e)
	case *syntax.UserExpr:
		key, name := x.session().User()
		switch e.Field.Text {
		case "id":
			return key
		case "name":
			if key == nil {
				return nil
			}
			return name
		case "isset":
			return key != nil
		}
		return key == nil
	case *syntax.AskExpr:
		return x.ask(e)
	case *syntax.OpenExpr:
		return x.open(e.Window, e.Args, false, e.As, e.Body, true)
	case *syntax.NewExpr:
		return x.open(e.Window, nil, true, e.As, e.Body, true)
	case *syntax.TableRef:
		return x.tableRow(e)
	}
	x.fail(ErrNotSupported, "this machine does not run this expression yet")
	return nil
}

// bare removes the parentheses around an expression; they never change what it is.
func bare(e syntax.Expr) syntax.Expr {
	for {
		p, ok := e.(*syntax.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// savedColumn gives the column of the record behind a field, or behind a column of the record variable.
func (x *exec) savedColumn(e syntax.Expr) *schema.Column {
	in := x.in
	name := ""
	if m, ok := e.(*syntax.MemberExpr); ok {
		if base, isVar := bare(m.X).(*syntax.VarRef); isVar {
			if _, ok := x.lookup(base.Name.Text).v.(record); ok {
				name = m.Name.Text
			}
		}
	} else if c, ok := x.ref(e); ok {
		name = c.name
	}
	if in.table == nil || in.table.Column(name) == nil {
		x.fail(ErrInternal, "this value has no column in the record of the window, so it has no earlier value")
	}
	return in.table.Column(name)
}

// before gives the value a field, or a column of the record, had when it was last read from the database or saved
// there; in a new record it is empty (ADR 0001 point 57).
func (x *exec) before(e syntax.Expr) any {
	in := x.in
	c := x.savedColumn(e)
	if in.isNew {
		return nil
	}
	old := in.loaded[strings.ToLower(c.Name.Text)]
	if in.field(c.Name.Text) != nil && empty(old) {
		return nil // an empty text comes back from a field as an empty value
	}
	return old
}

// untouched says whether a value is the one the record had. A field cannot show every difference: an empty text comes
// back from it as no value, and a check box shows no value as false.
func (in *Instance) untouched(c *schema.Column, old, now any) bool {
	if empty(old) && empty(now) {
		return true
	}
	if c.Type.Kind == schema.Bool && in.field(c.Name.Text) != nil {
		return truth(old) == truth(now)
	}
	return same(old, now)
}

func (x *exec) member(e *syntax.MemberExpr) any {
	if p, ok := e.X.(*syntax.ParenExpr); ok {
		m := *e
		m.X = bare(p)
		return x.member(&m)
	}
	x.pos = e.Name.Pos
	word := strings.ToLower(e.Name.Text)
	if !e.Name.Quoted && e.Origin == "" && (word == "old" || word == "changed") {
		old := x.before(e.X)
		if word == "old" {
			return old
		}
		return !x.in.untouched(x.savedColumn(e.X), old, x.eval(e.X))
	}
	if base, isVar := e.X.(*syntax.VarRef); isVar {
		switch target := x.lookup(base.Name.Text).v.(type) {
		case record:
			if !e.Name.Quoted && e.Origin == "" && (word == "isset" || word == "isempty") {
				return word == "isset" // the window always has its record, also a new one
			}
			return x.recordGet(e.Name.Text)
		case windowRef:
			v, err := target.host.Get(e.Name.Text, "value")
			if err != nil {
				panic(stopped{x.host(e.Name.Pos, err)})
			}
			return fromHost(v)
		}
	}
	if _, isForm := e.X.(*syntax.FormRef); !isForm {
		if _, isVar := e.X.(*syntax.VarRef); !isVar || !isControl(x, e.X) {
			if !e.Name.Quoted && (word == "isset" || word == "isempty") {
				return empty(x.eval(e.X)) == (word == "isempty")
			}
			switch target := x.eval(e.X).(type) {
			case *row:
				v, _ := target.get(e.Name.Text)
				return v
			case *array:
				if word == "count" {
					return int64(len(target.items))
				}
			case library.File:
				switch word {
				case "name":
					return target.Name
				case "size":
					return int64(len(target.Data))
				}
			case nil:
				return nil // a column of a record that does not exist is empty
			}
			x.fail(ErrNotSupported, "this machine cannot read .%s of this value yet", e.Name.Text)
		}
	}
	if c, ok := x.ref(e.X); ok {
		// a name in quotes or with a source sign is always a column, never a word of the language (point 131)
		plain := !e.Name.Quoted && e.Origin == ""
		if !plain {
			word = ""
		}
		switch word {
		case "value":
			return x.get(c, "value")
		case "name":
			return c.name // the program knows the name, we do not ask the window for it
		case "isset":
			return !empty(x.get(c, "value"))
		case "isempty":
			return empty(x.get(c, "value"))
		case "count":
			if rows, bound := x.gridRows(c.name); bound {
				return int64(len(rows))
			}
			x.fail(ErrNotSupported, "this machine does not give .%s yet", e.Name.Text)
		}
		if ctl := x.in.unit.Form.Control(c.name); ctl != nil && plain {
			k, _ := x.in.unit.Form.Kind(ctl.Kind)
			if form.Has(k.Attributes, word) {
				return x.get(c, word)
			}
			if _, isVar := bare(e.X).(*syntax.VarRef); isVar && !(k.Rows && k.Value) {
				// one of the controls of [Group].*: the check cannot know which one it is
				x.pos = e.Name.Pos
				x.fail(ErrNoProperty, "[%s] (%s) has no %s", c.name, ctl.Kind, e.Name.Text)
			}
		}
		// a column of the record a lookup field points to: [CustomerId].City
		if t := x.in.lookupTable(c.name); t != nil && len(t.PrimaryKey) == 1 {
			key := x.get(c, "value")
			if key == nil {
				return nil
			}
			if r := x.byKey(t, []any{key}); r != nil {
				v, _ := r.get(e.Name.Text)
				return v
			}
			return nil
		}
		x.fail(ErrNotSupported, "this machine cannot read .%s of [%s]", e.Name.Text, c.name)
	}
	if !e.Name.Quoted && (word == "isset" || word == "isempty") {
		return empty(x.eval(e.X)) == (word == "isempty")
	}
	x.fail(ErrNotSupported, "this machine does not read rows yet")
	return nil
}

func (x *exec) binary(e *syntax.BinaryExpr) any {
	switch e.Op {
	case "and":
		return truth(x.eval(e.X)) && truth(x.eval(e.Y))
	case "or":
		return truth(x.eval(e.X)) || truth(x.eval(e.Y))
	case "??":
		if v := x.eval(e.X); v != nil {
			return v
		}
		return x.eval(e.Y)
	case "==", "!=":
		// [Field] next to a variable with a control means the control, not its value
		if a, ok := x.ref(e.X); ok {
			if b, ok := x.ref(e.Y); ok {
				_, av := bare(e.X).(*syntax.VarRef)
				_, bv := bare(e.Y).(*syntax.VarRef)
				if av || bv {
					return strings.EqualFold(a.name, b.name) == (e.Op == "==")
				}
			}
		}
		return same(x.eval(e.X), x.eval(e.Y)) == (e.Op == "==")
	}
	a, b := x.eval(e.X), x.eval(e.Y)
	x.pos = e.Pos
	switch e.Op {
	case "<", "<=", ">", ">=":
		c, ok := compare(a, b)
		if !ok {
			return false
		}
		switch e.Op {
		case "<":
			return c < 0
		case "<=":
			return c <= 0
		case ">":
			return c > 0
		}
		return c >= 0
	}
	if a == nil || b == nil {
		return nil // arithmetic with an empty value gives an empty value (point 68)
	}
	if s, ok := a.(string); ok && e.Op == "+" {
		t, ok := b.(string)
		if !ok {
			// the check rejects text + number; only a value whose type is not known before the run gets here
			x.fail(ErrInternal, "a text and a value of type %T cannot be added", b)
		}
		if len(s)+len(t) > maxText {
			x.fail(ErrLimit, "a text longer than %d bytes", maxText)
		}
		return s + t
	}
	if e.Op == "/" {
		p, q := toDecimal(a), toDecimal(b)
		if q.Sign() == 0 {
			x.fail(ErrDivideByZero, "division by zero")
		}
		return x.sized(divide(p, q))
	}
	m, mi := a.(int64)
	n, ni := b.(int64)
	if mi && ni {
		var r int64
		ok := true
		switch e.Op {
		case "+":
			r = m + n
			ok = (r > m) == (n > 0)
		case "-":
			r = m - n
			ok = (r < m) == (n > 0)
		case "*":
			if m != 0 && n != 0 {
				r = m * n
				ok = r/n == m && !(m == -1 && n == math.MinInt64) && !(n == -1 && m == math.MinInt64)
			}
		}
		if !ok {
			x.fail(ErrOverflow, "the result of %s does not fit a whole number", e.Op)
		}
		return r
	}
	p, q := toDecimal(a), toDecimal(b)
	switch e.Op {
	case "+":
		return x.sized(p.Add(q))
	case "-":
		return x.sized(p.Sub(q))
	case "*":
		return x.sized(p.Mul(q))
	}
	x.fail(ErrInternal, "operator %s", e.Op)
	return nil
}

// sized removes the trailing zeros of a result and keeps the memory limit for numbers.
func (x *exec) sized(d Decimal) Decimal {
	d = d.Normalize()
	if d.Precision()+d.Scale() > maxDigits {
		x.fail(ErrLimit, "a number longer than %d digits", maxDigits)
	}
	return d
}

func toDecimal(v any) Decimal {
	switch v := v.(type) {
	case int64:
		return NewDecimal(v, 0)
	case Decimal:
		return v
	}
	return Decimal{}
}

// truth: a value as a condition; an empty one counts as false (point 115).
func truth(v any) bool {
	b, _ := v.(bool)
	return b
}

// empty: "empty in any form" (point 88).
func empty(v any) bool {
	if a, isArray := v.(*array); isArray {
		return len(a.items) == 0
	}
	s, isText := v.(string)
	return v == nil || isText && s == ""
}

// same: equality; empty equals only empty, numbers are compared by value.
func same(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if c, ok := compare(a, b); ok {
		return c == 0
	}
	if p, ok := a.(library.File); ok {
		q, ok := b.(library.File)
		return ok && p.Equal(q)
	}
	if p, ok := a.(control); ok {
		q, ok := b.(control)
		return ok && strings.EqualFold(p.name, q.name)
	}
	return false
}

// compare orders two values of the same kind that are not empty; ok is false when it cannot be done.
func compare(a, b any) (int, bool) {
	switch p := a.(type) {
	case int64, Decimal:
		switch b.(type) {
		case int64, Decimal:
			return toDecimal(p).Cmp(toDecimal(b)), true
		}
	case string:
		if q, ok := b.(string); ok {
			return strings.Compare(p, q), true
		}
	case bool:
		if q, ok := b.(bool); ok {
			switch {
			case p == q:
				return 0, true
			case q:
				return -1, true
			}
			return 1, true
		}
	case time.Time:
		if q, ok := b.(time.Time); ok {
			return p.Compare(q), true
		}
	}
	return 0, false
}

// text: a value inserted into a text with {…}.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case Decimal:
		return v.String()
	case bool:
		if v {
			return "true"
		}
		return "false"
	case time.Time:
		return formatTime(v)
	case control:
		return v.name
	}
	return ""
}

func (x *exec) call(e *syntax.CallExpr) any {
	if x.in.m.isMeta(e) {
		return x.metaValue(e)
	}
	args := make([]any, len(e.Args))
	for i, a := range e.Args {
		args[i] = x.eval(a)
	}
	x.pos = e.Name.Pos
	unit := x.unit
	if e.File != nil {
		for _, l := range x.in.m.prog.Libraries {
			if strings.EqualFold(l.Name, e.File.Text) {
				return x.library(e, l.Function(e.Name.Text), args)
			}
		}
		unit = x.in.m.prog.Unit(e.File.Text)
	}
	if unit != nil {
		if fn := unit.Funcs[strings.ToLower(e.Name.Text)]; fn != nil {
			return x.function(unit, fn, args)
		}
	}
	return x.builtin(e, args)
}

func (x *exec) function(unit *check.Unit, fn *syntax.FuncDecl, args []any) any {
	if x.depth >= maxDepth {
		x.fail(ErrLimit, "functions call each other more than %d deep", maxDepth)
	}
	scope := map[string]*variable{}
	for i, p := range fn.Params {
		var v any
		switch {
		case i < len(args):
			v = args[i]
		case p.Default != nil:
			v = x.eval(p.Default)
		}
		typ := p.Type
		scope[strings.ToLower(p.Name.Text)] = &variable{x.typed(v, &typ)}
	}
	saved, savedUnit, savedPos := x.scopes, x.unit, x.pos
	x.scopes, x.unit = []map[string]*variable{scope}, unit
	x.depth++
	x.result = nil
	f := x.block(fn.Body)
	x.depth--
	x.scopes, x.unit, x.pos = saved, savedUnit, savedPos
	if f == flowClose {
		x.fail(ErrInternal, "close inside a function")
	}
	v := x.result
	x.result = nil
	if fn.Result != nil {
		return x.typed(v, fn.Result)
	}
	return nil
}

// isControl: whether the variable holds a control.
func isControl(x *exec, e syntax.Expr) bool {
	v, ok := e.(*syntax.VarRef)
	if !ok {
		return false
	}
	_, is := x.lookup(v.Name.Text).v.(control)
	return is
}

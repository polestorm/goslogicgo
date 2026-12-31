package check

import (
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// kind is the kind of a value in the check of types. kUnknown means "not known" and never gives an error: the check
// reports only what it is certain of.
type kind int

const (
	kUnknown kind = iota
	kText
	kInt
	kDecimal
	kNumber // a number from a form without a column in the database: int or decimal
	kBool
	kDate
	kDateTime
	kFile // a document or an image: name and contents (point 176)
	kNull
	kRow
	kRows
	kControl // a control without a value, or the sender of an event
	kWindow  // a window named in the block as $w { … }
	kArray   // an array; the type of its elements is in elem (point 186)
	kNone    // a call of a function without a result
)

var kindNames = map[kind]string{
	kText: "text", kInt: "int", kDecimal: "decimal", kNumber: "number", kBool: "bool", kDate: "date",
	kDateTime: "datetime", kFile: "file", kNull: "null", kRow: "row", kRows: "rows", kControl: "control", kWindow: "window",
	kNone: "nothing",
}

type column struct {
	name string
	t    typ
}

type typ struct {
	k     kind
	table *schema.Table // a row or rows of a table
	cols  []column      // columns from outside the table: the result of a query, columns of a grid from the form
	open  bool          // the list of columns may be incomplete
	ctl   *form.Control // the field or control the value comes from
	elem  kind          // kArray: the type of the elements; kUnknown in list() without values
	fixed bool          // the variable of a counting loop, which the loop alone changes (point 184)
	win   string        // kWindow: name of the window in lower case
	name  string        // a variable: the spelling of its declaration
	plain bool          // a property of a control: its type may be unknown, but it is one value and has no columns
	saved bool          // the record of the window, one of its columns or a field of such a column: has .old and .changed
}

func (t typ) String() string {
	if t.k == kRow && t.table != nil {
		return "a row of " + t.table.Name.Text
	}
	if t.k == kArray {
		if t.elem == kUnknown {
			return "an empty array"
		}
		return "an array " + kindNames[t.elem] + "[]"
	}
	switch n := kindNames[t.k]; {
	case t.k == kNone, t.k == kRows, t.k == kNull:
		return n
	case n != "":
		return article(n)
	}
	return "a value"
}

// article puts "a" or "an" before the name of a type.
func article(name string) string {
	if strings.HasPrefix(name, "i") {
		return "an " + name
	}
	return "a " + name
}

func (t typ) numeric() bool { return t.k == kInt || t.k == kDecimal || t.k == kNumber }
func (t typ) loose() bool   { return t.k == kUnknown || t.k == kNull }
func (t typ) scalar() bool {
	switch t.k {
	case kText, kInt, kDecimal, kNumber, kBool, kDate, kDateTime, kFile:
		return true
	}
	return false
}

func schemaType(t schema.Type) typ {
	switch t.Kind {
	case schema.Text:
		return typ{k: kText}
	case schema.Int:
		return typ{k: kInt}
	case schema.Decimal:
		return typ{k: kDecimal}
	case schema.Bool:
		return typ{k: kBool}
	case schema.Date:
		return typ{k: kDate}
	case schema.DateTime:
		return typ{k: kDateTime}
	}
	return typ{}
}

var simpleTypes = map[string]kind{
	"text": kText, "int": kInt, "decimal": kDecimal, "bool": kBool, "date": kDate, "datetime": kDateTime, "file": kFile,
}

// elementType: the type of the value of a control when there is no column in the database for it.
func elementType(element string) typ {
	switch strings.ToLower(element) {
	case "edit":
		return typ{k: kText}
	case "number":
		return typ{k: kNumber}
	case "check":
		return typ{k: kBool}
	case "date":
		return typ{k: kDate}
	case "file", "viewer":
		return typ{k: kFile}
	}
	return typ{}
}

// widen: the common type of two numbers (ADR 0001 point 111).
func widen(a, b typ) typ {
	switch {
	case a.k == kDecimal || b.k == kDecimal:
		return typ{k: kDecimal}
	case a.k == kNumber || b.k == kNumber:
		return typ{k: kNumber}
	}
	return typ{k: kInt}
}

// comparable: two values can be compared or joined into one type.
func comparable(a, b typ) bool {
	switch {
	case a.k == kArray || b.k == kArray:
		// only the branches of a conditional expression put two arrays side by side
		return a.k == b.k && (a.elem == b.elem || a.elem == kUnknown || b.elem == kUnknown)
	case a.loose() || b.loose():
		return true
	case a.numeric() && b.numeric():
		return true
	case (a.k == kDate || a.k == kDateTime) && (b.k == kDate || b.k == kDateTime):
		return true
	case a.k == kControl || b.k == kControl:
		return a.k == kControl && (b.k == kControl || b.ctl != nil) || b.k == kControl && a.ctl != nil
	case a.k == kRow && b.k == kRow:
		return a.table == nil || b.table == nil || a.table == b.table
	}
	return a.k == b.k
}

// assignable says whether a value from goes into a place of type to; narrowing: decimal to int.
func assignable(to, from typ) (ok, narrowing bool) {
	switch {
	case to.k == kArray && from.k == kArray:
		ok, _ = assignable(typ{k: to.elem}, typ{k: from.elem})
		return ok, false
	case to.k == kArray || from.k == kArray:
		return false, false // an array is never null (point 191), and nothing else holds one
	case to.loose() || from.loose():
		return true, false
	case to.k == kInt && from.k == kDecimal:
		return false, true
	case to.numeric() && from.numeric():
		return true, false
	case to.k == kDateTime && from.k == kDate:
		return true, false
	case to.k == kRow && from.k == kRow:
		return to.table == nil || from.table == nil || to.table == from.table, false
	}
	return to.k == from.k, false
}

// findColumn looks for a column of a row: first in the table, then among the additional columns.
func (t typ) findColumn(name string) (typ, bool) {
	if t.table != nil {
		if c := t.table.Column(name); c != nil {
			v := schemaType(c.Type)
			v.name = c.Name.Text
			return v, true
		}
	}
	for _, c := range t.cols {
		if strings.EqualFold(c.name, name) {
			v := c.t
			v.name = c.name
			return v, true
		}
	}
	return typ{}, false
}

// typeCheck checks the types of one file (ADR 0001 points 3, 54, 61, 68, 111, 116, 127, 132, 133).
type typeCheck struct {
	c       *fileCheck
	silent  bool                  // a helper pass: it only collects the types of close and reports nothing
	quiet   bool                  // the second turn of a loop: it reports only waiting for a window after a change of data
	ruled   map[syntax.Query]bool // queries that have already gone through sqlRules
	scopes  []map[string]typ
	table   *schema.Table  // the table of the window
	record  typ            // the record of the window
	grids   map[string]typ // grid in lower case → its rows
	fn      *syntax.FuncDecl
	closes  []typ
	logins  []typ                      // types of the keys of the login statements of this file
	written bool                       // the block has already changed data (point 133)
	inRule  bool                       // the value of a rule is being checked (point 136)
	waited  map[syntax.Pos]bool        // waits for a window already reported
	rules   map[string]syntax.Pos      // properties set by rules
	reads   map[string]map[string]bool // rule → the properties it reads
	shown   map[string]string          // rule → its notation for the message
}

func (t *typeCheck) report(pos syntax.Pos, code, format string, args ...any) {
	if !t.quiet && !t.silent {
		t.c.report(pos, code, format, args...)
	}
}

func (t *typeCheck) push() { t.scopes = append(t.scopes, map[string]typ{}) }
func (t *typeCheck) pop()  { t.scopes = t.scopes[:len(t.scopes)-1] }

func (t *typeCheck) declare(name syntax.Name, v typ) {
	top := t.scopes[len(t.scopes)-1]
	key := strings.ToLower(name.Text)
	if _, dup := top[key]; dup {
		t.report(name.Pos, ErrDuplicateVariable, "$%s is declared twice", name.Text)
	}
	v.name = name.Text
	top[key] = v
}

func (t *typeCheck) lookup(name syntax.Name) typ {
	key := strings.ToLower(name.Text)
	for i := len(t.scopes) - 1; i >= 0; i-- {
		if v, ok := t.scopes[i][key]; ok {
			if v.name != "" && !t.quiet && !t.silent {
				t.c.p.spelling(t.c.f.name, name, v.name, "$")
			}
			v.name = ""
			return v
		}
	}
	t.report(name.Pos, ErrUnknownVariable, "there is no variable $%s here", name.Text)
	if !t.quiet && !t.silent {
		// one report for a name; a silent pass reported nothing, so it does not leave a trace either, which a later
		// declaration would take for a second one
		t.scopes[len(t.scopes)-1][key] = typ{}
	}
	return typ{}
}

// named turns a written type into a type of the check: text, int, … or @Table.
func (t *typeCheck) named(name syntax.Name) typ {
	if strings.HasPrefix(name.Text, "@") {
		if s := t.c.p.schema; s != nil {
			if table := s.Table(name.Text[1:]); table != nil {
				return typ{k: kRow, table: table}
			}
		}
		return typ{k: kRow, open: true}
	}
	if elem, isArray := strings.CutSuffix(name.Text, "[]"); isArray {
		return typ{k: kArray, elem: simpleTypes[strings.ToLower(elem)]}
	}
	return typ{k: simpleTypes[strings.ToLower(name.Text)]}
}

func (t *typeCheck) tableOf(name *syntax.Name) *schema.Table {
	if name == nil || t.c.p.schema == nil {
		return nil
	}
	return t.c.p.schema.Table(name.Text)
}

// sourceRows: the rows a binding gives.
func (t *typeCheck) sourceRows(s *syntax.Source) typ {
	switch {
	case s == nil:
		return typ{k: kRows, open: true}
	case s.Table != nil:
		if table := t.tableOf(s.Table); table != nil {
			return typ{k: kRows, table: table}
		}
	case s.SQL != nil:
		if sel, ok := s.SQL.Query.(*syntax.SelectQuery); ok {
			cols, open := t.selectColumns(sel)
			return typ{k: kRows, cols: cols, open: open}
		}
	case s.Call != nil:
		if rows, ok := t.c.p.metaRows(s.Call); ok {
			return rows
		}
	}
	return typ{k: kRows, open: true}
}

func (t *typeCheck) run() {
	f := t.c.f
	t.grids = map[string]typ{}
	t.waited = map[syntax.Pos]bool{}
	t.rules = map[string]syntax.Pos{}
	t.push()
	t.record = typ{k: kRow, open: true}
	if d := f.form(); d != nil {
		if d.Source != nil {
			t.table = t.tableOf(d.Source.Table)
			rows := t.sourceRows(d.Source)
			t.record = typ{k: kRow, table: rows.table, cols: rows.cols, open: rows.open, saved: t.table != nil}
		}
		if d.Record != nil {
			t.declare(*d.Record, t.record)
		}
	}
	for _, d := range f.tree.Decls {
		if b, ok := d.(*syntax.BindDecl); ok {
			rows := t.sourceRows(&b.Source)
			if ctl := t.formControl(b.Name.Text); ctl != nil {
				for _, col := range ctl.Columns {
					if _, known := rows.findColumn(col.Name); !known {
						rows.cols = append(rows.cols, column{col.Name, controlType(&col)})
					}
				}
			} else {
				rows.open = true
			}
			t.grids[strings.ToLower(b.Name.Text)] = rows
			t.link(b)
			t.editable(b)
			t.programColumns(b)
		}
	}
	// the variables of the window are visible in the whole file, also in functions and rules
	for _, d := range f.tree.Decls {
		if let, ok := d.(*syntax.LetStmt); ok {
			t.let(let)
		}
	}
	t.lookups()
	t.collectRules()
	for _, d := range f.tree.Decls {
		switch d := d.(type) {
		case *syntax.FormDecl:
			if d.Source != nil {
				t.sqlValues(d.Source.SQL)
			}
		case *syntax.BindDecl:
			t.sqlValues(d.Source.SQL)
			t.metaSource(d.Source.Call)
		case *syntax.FuncDecl:
			t.function(d)
		case *syntax.RulesDecl:
			t.push()
			if d.Row != nil {
				row := typ{k: kRow, open: true}
				if d.In != nil {
					row = t.rowOf(d.In.Text)
				}
				t.declare(*d.Row, row)
			}
			for _, r := range d.Rules {
				t.rule(d, r)
			}
			t.pop()
		case *syntax.HandlerDecl:
			t.push()
			if d.Arg != nil {
				t.declare(*d.Arg, t.handlerArg(d))
			}
			t.written = false
			t.block(d.Body)
			t.pop()
		}
	}
	t.ruleCycles()

}

func (t *typeCheck) formControl(name string) *form.Control {
	if t.c.form == nil {
		return nil
	}
	return t.c.form.Control(name)
}

// rowOf: a row of the grid with the given name.
func (t *typeCheck) rowOf(grid string) typ {
	rows, ok := t.grids[strings.ToLower(grid)]
	if !ok {
		rows = typ{k: kRows, open: true}
		if ctl := t.formControl(grid); ctl != nil {
			for _, col := range ctl.Columns {
				rows.cols = append(rows.cols, column{col.Name, controlType(&col)})
			}
		}
	}
	rows.k = kRow
	return rows
}

func (t *typeCheck) handlerArg(d *syntax.HandlerDecl) typ {
	if d.In == nil {
		return typ{}
	}
	if d.In.All || d.In.Kind != nil {
		return typ{k: kControl}
	}
	if d.When != "on" {
		return t.rowOf(d.In.Name.Text)
	}
	ctl := t.formControl(d.In.Name.Text)
	if ctl == nil {
		return typ{}
	}
	if k, _ := t.c.form.Kind(ctl.Kind); k.Rows && !k.Value {
		return t.rowOf(ctl.Name)
	}
	return t.field(ctl)
}

// field: the type of a control used as a value.
func (t *typeCheck) field(ctl *form.Control) typ {
	k, _ := t.c.form.Kind(ctl.Kind)
	switch {
	case k.Rows && !k.Value:
		rows := t.rowOf(ctl.Name)
		rows.k, rows.ctl = kRows, ctl
		return rows
	case !k.Value:
		return typ{k: kControl, ctl: ctl}
	}
	if t.table != nil {
		if col := t.table.Column(ctl.Name); col != nil {
			v := schemaType(col.Type)
			v.ctl, v.saved = ctl, true
			return v
		}
	}
	v := controlType(ctl)
	v.ctl = ctl
	return v
}

// controlType: the type of the value of a control without a column in the database; a number field says with the
// attribute decimals whether it is whole.
func controlType(ctl *form.Control) typ {
	v := elementType(ctl.Kind)
	if v.k == kNumber {
		switch d := ctl.Set["decimals"]; {
		case d == "0":
			return typ{k: kInt}
		case d != "":
			return typ{k: kDecimal}
		}
	}
	if v.k == kDate && strings.EqualFold(ctl.Set["as"], "datetime") {
		return typ{k: kDateTime} // a date field that shows the time too
	}
	return v
}

// link checks that a detail grid can be linked to the record of the window by a foreign key (point 48).
func (t *typeCheck) link(b *syntax.BindDecl) {
	if !b.Detail || b.By != nil || b.Of != nil || t.table == nil {
		return
	}
	child := t.tableOf(b.Source.Table)
	if child == nil {
		return
	}
	var links []string
	for _, col := range child.Columns {
		if col.References != nil && strings.EqualFold(col.References.Table.Text, t.table.Name.Text) {
			links = append(links, col.Name.Text)
		}
	}
	switch len(links) {
	case 0:
		t.report(b.Source.Table.Pos, ErrNoLink, "table %s has no foreign key to %s, so its rows cannot belong to the record of the window",
			child.Name.Text, t.table.Name.Text)
	case 1:
	default:
		t.report(b.Source.Table.Pos, ErrNoLink, "table %s points to %s through %s; name the column: detail [%s] for @%s by %s",
			child.Name.Text, t.table.Name.Text, strings.Join(links, " and "), b.Name.Text, child.Name.Text, links[0])
	}
}

func (t *typeCheck) function(d *syntax.FuncDecl) {
	t.push()
	defer t.pop()
	for _, p := range d.Params {
		v := t.named(p.Type)
		if p.Default != nil {
			t.assign(exprPos(p.Default), v, t.expr(p.Default), "the default value of $"+p.Name.Text)
		}
		t.declare(p.Name, v)
	}
	t.fn = d
	t.written = false
	t.block(d.Body)
	t.fn = nil
	if d.Result != nil && !returns(d.Body) {
		t.report(d.Name.Pos, ErrReturn, "function %s must end with return on every path: it gives %s", d.Name.Text, article(d.Result.Text))
	}
}

// returns: the block ends with return or fail on every path.
func returns(b *syntax.Block) bool {
	if b == nil || len(b.Stmts) == 0 {
		return false
	}
	switch s := b.Stmts[len(b.Stmts)-1].(type) {
	case *syntax.ReturnStmt, *syntax.FailStmt:
		return true
	case *syntax.Block:
		return returns(s)
	case *syntax.IfStmt:
		return returns(s.Then) && elseReturns(s.Else)
	}
	return false
}

// actionInFunction reports an action that closes the window, because a function cannot end the event of a window:
// delete and cancel always do, the others when a block before or after an action does.
func (t *typeCheck) actionInFunction(s *syntax.ActionStmt) {
	if s.Action == "delete" || s.Action == "cancel" {
		t.report(s.Pos, ErrClose, "%s closes the window, so it does not stand in a function", s.Action)
		return
	}
	for _, d := range t.c.f.tree.Decls {
		if h, ok := d.(*syntax.HandlerDecl); ok && h.When != "on" && ends(h.Body) {
			t.report(s.Pos, ErrClose, "%s does not stand in a function here, because the block %s %s closes the window or ends its event", s.Action, h.When, h.Event.Text)
			return
		}
	}
}

// ends: the statement can end the event of the window: close, delete, cancel, login or logout.
func ends(s syntax.Stmt) bool {
	switch s := s.(type) {
	case *syntax.CloseStmt, *syntax.LoginStmt, *syntax.LogoutStmt:
		return true
	case *syntax.ActionStmt:
		return s.Action == "delete" || s.Action == "cancel"
	case *syntax.Block:
		if s == nil {
			return false
		}
		for _, one := range s.Stmts {
			if ends(one) {
				return true
			}
		}
	case *syntax.IfStmt:
		return ends(s.Then) || ends(s.Else)
	case *syntax.ForStmt:
		return ends(s.Body)
	case *syntax.CountStmt:
		return ends(s.Body)
	case *syntax.WhileStmt:
		return ends(s.Body)
	}
	return false
}

func elseReturns(s syntax.Stmt) bool {
	switch s := s.(type) {
	case *syntax.Block:
		return returns(s)
	case *syntax.IfStmt:
		return returns(s.Then) && elseReturns(s.Else)
	}
	return false
}

func (t *typeCheck) block(b *syntax.Block) {
	if b == nil {
		return
	}
	t.push()
	for _, s := range b.Stmts {
		t.stmt(s)
	}
	t.pop()
}

func (t *typeCheck) let(s *syntax.LetStmt) {
	v := t.any(s.Value)
	if s.Type != nil {
		declared := t.named(*s.Type)
		t.assign(exprPos(s.Value), declared, v, "$"+s.Name.Text)
		v = declared
	} else if v.k == kNull {
		t.report(s.Name.Pos, ErrNullNeedsType, "an empty variable needs its type: let $%s: text = null;", s.Name.Text)
		v = typ{}
	} else if v.k == kArray && v.elem == kUnknown && !v.open {
		t.report(s.Name.Pos, ErrNullNeedsType, "an empty array needs its type: let $%s: text[];", s.Name.Text)
		v = typ{}
	} else if v.k == kNone {
		t.report(exprPos(s.Value), ErrTypeMismatch, "the function gives no value")
		v = typ{}
	}
	v.ctl, v.saved, v.fixed = nil, false, false
	t.declare(s.Name, v)
}

// value: the type of an expression used as one value; an array is not one.
func (t *typeCheck) value(x syntax.Expr) typ {
	v := t.any(x)
	if v.k == kArray {
		t.report(exprPos(x), ErrTypeMismatch, "%s cannot stand here; take an element ($a[1]), .count or join(…)", v)
		return typ{}
	}
	return v
}

// any: the type of an expression used as a value or an array; a query with one column gives that column, another one a row.
func (t *typeCheck) any(x syntax.Expr) typ {
	v := t.expr(x)
	if _, ok := unparen(x).(*syntax.SQLExpr); ok && v.k == kRows {
		if len(v.cols) == 1 && !v.open {
			return v.cols[0].t
		}
		if len(v.cols) > 1 {
			v.k = kRow
			return v
		}
		return typ{}
	}
	if ref, ok := unparen(x).(*syntax.FormRef); ok && (v.k == kControl || v.k == kRows) {
		// the machine asks the window for the value of the control, and a button, a group and a grid have none
		t.report(ref.Name.Pos, ErrTypeMismatch, "[%s] holds no value", ref.Name.Text)
		return typ{}
	}
	return v
}

func unparen(x syntax.Expr) syntax.Expr {
	for {
		p, ok := x.(*syntax.ParenExpr)
		if !ok {
			return x
		}
		x = p.X
	}
}

// assign reports a value that does not go into a place of the given type.
func (t *typeCheck) assign(pos syntax.Pos, to, from typ, what string) {
	if from.k == kNone {
		t.report(pos, ErrTypeMismatch, "the function gives no value")
		return
	}
	ok, narrowing := assignable(to, from)
	switch {
	case !ok && to.k == kArray && from.k == kNull:
		t.report(pos, ErrTypeMismatch, "%s is an array, and an array is never null; an empty one is list()", what)
	case narrowing:
		t.report(pos, ErrNarrowing, "%s is an int and the value is a decimal; write round(…) or div(…, …)", what)
	case !ok && to.numeric() && from.k == kText, !ok && to.k == kText && from.numeric():
		t.report(pos, ErrTypeMismatch, "%s is %s and the value is %s; a number goes into a text as \"{…}\"", what, to, from)
	case !ok:
		t.report(pos, ErrTypeMismatch, "%s is %s and the value is %s", what, to, from)
	}
}

func (t *typeCheck) condition(x syntax.Expr) {
	if x == nil {
		return
	}
	if v := t.value(x); !v.loose() && v.k != kBool {
		t.report(exprPos(x), ErrCondition, "a condition must be true or false, and this is %s; write a comparison or .isSet", v)
	}
}

func (t *typeCheck) stmt(s syntax.Stmt) {
	switch s := s.(type) {
	case *syntax.Block:
		t.block(s)
	case *syntax.LetStmt:
		t.let(s)
	case *syntax.AssignStmt:
		to, what := t.target(s.Target)
		t.assign(exprPos(s.Value), to, t.any(s.Value), what)
		if key := ruleKey(s.Target); key != "" {
			if _, ruled := t.rules[key]; ruled {
				t.report(exprPos(s.Target), ErrRuleAssigned, "%s is set by a rule, so a command cannot set it", what)
			}
		}
	case *syntax.IfStmt:
		t.condition(s.Cond)
		before := t.written
		t.block(s.Then)
		after := t.written
		t.written = before
		if s.Else != nil {
			t.stmt(s.Else)
		}
		t.written = t.written || after
	case *syntax.ForStmt:
		item := t.loopItem(s.In)
		t.loop(func() {
			t.push()
			t.declare(s.Var, item)
			t.block(s.Body)
			t.pop()
		})
	case *syntax.CountStmt:
		for _, bound := range []syntax.Expr{s.From, s.To, s.Step} {
			if bound == nil {
				continue
			}
			if v := t.value(bound); v.k == kNull || !v.loose() && (!v.numeric() || v.k == kDecimal) {
				t.report(exprPos(bound), ErrTypeMismatch, "a counting loop takes whole numbers, and this is %s", v)
			}
		}
		if n, constant := wholeConstant(s.Step); constant && n == 0 {
			t.report(exprPos(s.Step), ErrStep, "a step of 0 would never reach the end")
		}
		t.loop(func() {
			t.push()
			t.declare(s.Var, typ{k: kInt, fixed: true})
			t.block(s.Body)
			t.pop()
		})
	case *syntax.AddStmt:
		v := t.any(s.Value)
		if ref, ok := unparen(s.Target).(*syntax.VarRef); !ok {
			t.expr(s.Target)
			t.report(exprPos(s.Target), ErrTypeMismatch, "add takes an array kept in a variable: add … to $names;")
		} else if to := t.lookup(ref.Name); to.k == kArray {
			t.assign(exprPos(s.Value), typ{k: to.elem}, v, "an element of $"+ref.Name.Text)
		} else {
			t.report(ref.Name.Pos, ErrTypeMismatch, "add takes an array, and $%s is %s", ref.Name.Text, to)
		}
	case *syntax.WhileStmt:
		t.loop(func() {
			t.condition(s.Cond)
			t.block(s.Body)
		})
	case *syntax.ReturnStmt:
		t.returned(s)
	case *syntax.FailStmt:
		if s.Field != nil {
			if v := t.expr(s.Field); v.ctl == nil && v.k != kUnknown {
				t.report(exprPos(s.Field), ErrTypeMismatch, "fail takes a field of the form before the message")
			}
		}
		if v := t.value(s.Message); !v.loose() && v.k != kText {
			t.report(exprPos(s.Message), ErrTypeMismatch, "the message of fail is a text, and this is %s; write \"{…}\"", v)
		}
	case *syntax.LogStmt:
		if v := t.value(s.Message); !v.loose() && v.k != kText {
			t.report(exprPos(s.Message), ErrTypeMismatch, "the message of log is a text, and this is %s; write \"{…}\"", v)
		}
	case *syntax.MessageStmt:
		for _, text := range []*syntax.StringLit{s.Text, s.Title, s.OK} {
			if text != nil {
				t.expr(text)
			}
		}
	case *syntax.LoginStmt:
		if t.fn != nil {
			t.report(s.Pos, ErrLogout, "login ends the event of a window, so it does not stand in a function")
		}
		key := t.value(s.Key)
		key.ctl = nil
		if !key.loose() && key.k != kInt && key.k != kText {
			t.report(exprPos(s.Key), ErrTypeMismatch, "the key of the person in login is an int or a text, and this is %s", key)
		} else if !key.loose() {
			t.logins = append(t.logins, key)
			if all := t.c.p.userKey(); !all.loose() && all.k != key.k {
				t.report(exprPos(s.Key), ErrTypeMismatch, "login gives the person a key of the type %s here and %s elsewhere; every login gives the same type", key, all)
			}
		}
		if v := t.value(s.Name); !v.loose() && v.k != kText {
			t.report(exprPos(s.Name), ErrTypeMismatch, "the name of the person in login is a text, and this is %s; write \"{…}\"", v)
		}
	case *syntax.LogoutStmt:
		if t.fn != nil {
			t.report(s.Pos, ErrLogout, "logout ends the event of a window, so it does not stand in a function")
		}
	case *syntax.CloseStmt:
		if t.fn != nil {
			t.report(s.Pos, ErrClose, "close ends the event of a window, so it does not stand in a function")
		}
		if s.Value != nil {
			v := t.value(s.Value)
			v.ctl = nil
			if !t.quiet {
				t.closes = append(t.closes, v)
			}
			if len(t.closes) == 0 {
				return
			}
			if first := t.closes[0]; !comparable(first, v) || first.numeric() != v.numeric() && !first.loose() && !v.loose() {
				t.report(exprPos(s.Value), ErrClose, "the window closes with %s here and with %s elsewhere; every close gives the same type", v, first)
			}
		}
	case *syntax.ActionStmt:
		if t.fn != nil {
			t.actionInFunction(s)
		}
		if s.Action == "save" || s.Action == "delete" {
			t.written = true
		}
	case *syntax.FillStmt:
		t.fill(s)
	case *syntax.ExprStmt:
		t.expr(s.X)
	}
}

// loop checks the body of a loop twice: the second turn starts after the changes of the first, so a loop that changes
// data and waits for a window is reported (point 133). Other reports of the second pass are silenced.
func (t *typeCheck) loop(body func()) {
	body()
	if t.written {
		quiet := t.quiet
		t.quiet = true
		body()
		t.quiet = quiet
	}
}

func (t *typeCheck) returned(s *syntax.ReturnStmt) {
	switch {
	case t.fn == nil:
		if s.Value != nil {
			t.expr(s.Value)
		}
	case t.fn.Result == nil && s.Value != nil:
		t.expr(s.Value)
		t.report(exprPos(s.Value), ErrReturn, "function %s gives no value; name its type after the parameters: ): type", t.fn.Name.Text)
	case t.fn.Result != nil && s.Value == nil:
		t.report(s.Pos, ErrReturn, "function %s gives %s; return needs a value", t.fn.Name.Text, article(t.fn.Result.Text))
	case s.Value != nil:
		t.assign(exprPos(s.Value), t.named(*t.fn.Result), t.any(s.Value), "the result of "+t.fn.Name.Text)
	}
}

// loopItem: what the variable of a for loop is.
func (t *typeCheck) loopItem(in syntax.Expr) typ {
	if m, ok := in.(*syntax.MemberExpr); ok && m.Origin == "" && !m.Name.Quoted {
		if _, isForm := m.X.(*syntax.FormRef); isForm {
			if m.Name.Text == "*" {
				return typ{k: kControl}
			}
			if t.c.form != nil {
				if k, known := t.c.form.Kind(m.Name.Text); known {
					v := elementType(m.Name.Text)
					if !k.Value {
						v = typ{k: kControl}
					}
					v.ctl = &form.Control{Name: "$", Kind: strings.ToLower(m.Name.Text)}
					return v
				}
			}
		}
	}
	const inPlace = "for needs the rows or the controls named in place: [Grid], [Group].kind or sql(select …)"
	if m, ok := unparen(in).(*syntax.MemberExpr); ok && t.c.form != nil && m.Origin == "" && !m.Name.Quoted {
		if base, isVar := unparen(m.X).(*syntax.VarRef); isVar && t.lookup(base.Name).k == kControl {
			if _, known := t.c.form.Kind(m.Name.Text); known {
				t.report(exprPos(in), ErrTypeMismatch, inPlace)
				return typ{}
			}
		}
	}
	if call, ok := unparen(in).(*syntax.CallExpr); ok {
		if rows, isRows := t.c.p.metaRows(call); isRows && !t.c.p.isTableRows(call) {
			t.metaSource(call)
			rows.k = kRow
			return rows
		}
	}
	v := t.expr(in)
	if v.k == kArray {
		return typ{k: v.elem}
	}
	switch x := unparen(in).(type) {
	case *syntax.FormRef:
		t.bound(x)
		if ctl := t.formControl(x.Name.Text); ctl != nil && v.k != kRows {
			t.report(exprPos(in), ErrTypeMismatch, "for goes over rows or over the controls of a container, and [%s] has none", ctl.Name)
			return typ{}
		}
	case *syntax.SQLExpr:
		if x.Verb != "" && x.Verb != "select" {
			t.report(exprPos(in), ErrTypeMismatch, "for goes over the rows of a select, and %s gives none", x.Verb)
			return typ{}
		}
	default:
		member, isMember := x.(*syntax.MemberExpr)
		direct := false
		if isMember {
			// a wrong kind of controls is reported with the names, a property is not
			ref, isRef := member.X.(*syntax.FormRef)
			direct = isRef && !t.hasProperty(ref, member)
		}
		if (v.k == kRows || v.k == kControl || v.k == kUnknown) && !direct {
			t.report(exprPos(in), ErrTypeMismatch, inPlace)
			return typ{}
		}
	}
	switch v.k {
	case kRows:
		v.k, v.ctl = kRow, nil
		return v
	case kUnknown:
		return typ{}
	}
	t.report(exprPos(in), ErrTypeMismatch, "for goes over rows or over the controls of a container, and this is %s", v)
	return typ{}
}

// target: the type of the place a value goes to, and its description for the message.
func (t *typeCheck) target(x syntax.Expr) (typ, string) {
	switch x := x.(type) {
	case *syntax.VarRef:
		v := t.lookup(x.Name)
		if v.fixed {
			t.report(x.Name.Pos, ErrTypeMismatch, "$%s counts the turns of its loop and cannot be changed; use break or continue, or while", x.Name.Text)
			return typ{}, "$" + x.Name.Text
		}
		if v.k == kRow && v.saved {
			t.report(x.Name.Pos, ErrTypeMismatch, "$%s is the record of the window and cannot be replaced; set its columns: $%s.Name = …", x.Name.Text, x.Name.Text)
			return typ{}, "$" + x.Name.Text
		}
		return v, "$" + x.Name.Text
	case *syntax.FormRef:
		v := t.expr(x)
		if v.k == kControl || v.k == kRows {
			t.report(x.Name.Pos, ErrTypeMismatch, "[%s] holds no value that could be set", x.Name.Text)
			return typ{}, "[" + x.Name.Text + "]"
		}
		if v.ctl != nil && v.k == kFile && v.ctl.Set["from"] != "" {
			t.report(x.Name.Pos, ErrNotVariable, "[%s] shows the file of [%s], so the script does not set it; set [%s]", x.Name.Text, v.ctl.Set["from"], v.ctl.Set["from"])
		}
		return v, "[" + x.Name.Text + "]"
	case *syntax.MemberExpr:
		if word := strings.ToLower(x.Name.Text); languageWords[word] && word != "value" && !x.Name.Quoted && x.Origin == "" {
			t.expr(x.X)
			t.report(x.Name.Pos, ErrTypeMismatch, ".%s is only read; it cannot be set", x.Name.Text)
			return typ{}, describeTarget(x)
		}
		v := t.expr(x)
		if !t.settable(x) {
			return typ{}, describeTarget(x)
		}
		return v, describeTarget(x)
	case *syntax.IndexExpr:
		if base, isVar := unparen(x.X).(*syntax.VarRef); isVar {
			return t.expr(x), "an element of $" + base.Name.Text
		}
		if v := t.expr(x); v.k != kUnknown {
			t.report(exprPos(x.X), ErrTypeMismatch, "only an element of an array kept in a variable can be set")
		}
		return typ{}, "an element"
	}
	return t.expr(x), "the target"
}

// settable reports a name after a dot that cannot be given a value: only the columns of a row or record held in a
// variable, the fields of a window named by as, and the attributes of a control can (ADR 0001 point 181).
func (t *typeCheck) settable(m *syntax.MemberExpr) bool {
	word := strings.ToLower(m.Name.Text)
	plain := !m.Name.Quoted && m.Origin == ""
	var base typ
	quiet := t.quiet
	t.quiet = true // t.expr has already said what is wrong with it
	switch x := unparen(m.X).(type) {
	case *syntax.VarRef:
		base = t.lookup(x.Name)
	case *syntax.FormRef:
		base = t.expr(x)
		if base.ctl == nil {
			base.ctl = t.formControl(x.Name.Text)
		}
	case *syntax.IndexExpr:
		t.quiet = quiet
		return false // the number of a row is already a mistake
	default:
		t.quiet = quiet
		t.report(m.Name.Pos, ErrTypeMismatch, "a value cannot be put here; keep the row in a variable, or write it with sql(update …)")
		return false
	}
	t.quiet = quiet
	switch {
	case base.k == kFile && base.ctl == nil:
		t.report(m.Name.Pos, ErrTypeMismatch, "the %s of a file is only read", m.Name.Text)
		return false
	case base.ctl != nil && t.c.form != nil && word != "value":
		if k, known := t.c.form.Kind(base.ctl.Kind); known && (!plain || k.Rows && k.Value && !form.Has(k.Attributes, word)) {
			t.report(m.Name.Pos, ErrTypeMismatch, "a column of the record that a field points to is only read; write it with sql(update …)")
			return false
		}
	}
	return true
}

func describeTarget(m *syntax.MemberExpr) string {
	switch x := m.X.(type) {
	case *syntax.VarRef:
		return "$" + x.Name.Text + "." + m.Name.Text
	case *syntax.FormRef:
		return "[" + x.Name.Text + "]." + m.Name.Text
	}
	return m.Name.Text
}

func exprPos(x syntax.Expr) syntax.Pos {
	switch x := x.(type) {
	case *syntax.NumberLit:
		return x.Pos
	case *syntax.StringLit:
		return x.Pos
	case *syntax.BoolLit:
		return x.Pos
	case *syntax.NullLit:
		return x.Pos
	case *syntax.VarRef:
		return x.Name.Pos
	case *syntax.FormRef:
		return x.Name.Pos
	case *syntax.TableRef:
		return x.Name.Pos
	case *syntax.CallExpr:
		if x.File != nil {
			return x.File.Pos
		}
		return x.Name.Pos
	case *syntax.SQLExpr:
		return x.Pos
	case *syntax.AskExpr:
		return x.Pos
	case *syntax.UserExpr:
		return x.Pos
	case *syntax.OpenExpr:
		return x.Pos
	case *syntax.NewExpr:
		return x.Pos
	case *syntax.CondExpr:
		return x.Pos
	case *syntax.UnaryExpr:
		return x.Pos
	case *syntax.BinaryExpr:
		return exprPos(x.X)
	case *syntax.MemberExpr:
		return exprPos(x.X)
	case *syntax.IndexExpr:
		return exprPos(x.X)
	case *syntax.ParenExpr:
		return x.Pos
	}
	return syntax.Pos{}
}

// editable: a grid with a query can be edited only when the query reads one table and returns its primary key (ADR 0001
// point 119).
func (t *typeCheck) editable(b *syntax.BindDecl) {
	ctl := t.formControl(b.Name.Text)
	if ctl == nil || b.Source.SQL == nil && b.Source.Call == nil {
		return
	}
	var sel *syntax.SelectQuery
	if b.Source.SQL != nil {
		var ok bool
		if sel, ok = b.Source.SQL.Query.(*syntax.SelectQuery); !ok {
			return
		}
	}
	var wants []string
	for _, attr := range []string{"editable", "insertable", "deletable"} {
		if ctl.Set[attr] == "true" {
			wants = append(wants, attr)
		}
	}
	if len(wants) == 0 {
		return
	}
	why := ""
	switch {
	case sel == nil:
		why = "sqlmeta only reads"
	case sel.From == nil:
		why = "the query reads no table"
	case len(sel.Joins) > 0:
		why = "the query joins tables"
	default:
		table := t.tableOf(&sel.From.Table)
		if table == nil {
			return
		}
		cols, open := t.selectColumns(sel)
		if open {
			return
		}
		for _, key := range table.PrimaryKey {
			found := false
			for _, c := range cols {
				found = found || strings.EqualFold(c.name, key.Name.Text)
			}
			if !found {
				why = "the query does not give the key " + key.Name.Text + " of " + table.Name.Text
			}
		}
		if len(table.PrimaryKey) == 0 {
			why = "table " + table.Name.Text + " has no primary key"
		}
	}
	if why != "" {
		t.report(b.Name.Pos, ErrReadOnlyGrid, "the form lets [%s] change rows (%s), but %s, so the grid can only show them",
			ctl.Name, strings.Join(wants, ", "), why)
	}
}

// lookups: a lookup field takes its list from the foreign key or from the attribute source; the two have to agree (ADR
// 0001 point 117).
func (t *typeCheck) lookups() {
	d := t.c.f.form()
	if d == nil || t.c.form == nil || t.c.p.schema == nil {
		return
	}
	one := func(ctl *form.Control, table *schema.Table, where string) {
		source := ctl.Set["source"]
		var target *schema.Table
		if source != "" {
			if target = t.c.p.schema.Table(source); target == nil {
				t.report(d.Name.Pos, ErrUnknownTable, "%s has source=\"%s\", and the schema has no such table", where, source)
				return
			}
		}
		var col *schema.Column
		if table != nil {
			col = table.Column(ctl.Name)
		}
		switch {
		case col != nil && col.References != nil && target != nil && !strings.EqualFold(col.References.Table.Text, target.Name.Text):
			t.report(d.Name.Pos, ErrSourceMismatch, "%s has source=\"%s\", but the foreign key of %s.%s points to %s",
				where, source, table.Name.Text, col.Name.Text, col.References.Table.Text)
		case col != nil && col.References == nil && target == nil:
			t.report(d.Name.Pos, ErrNoList, "%s has no list to choose from: %s has no foreign key for it; name the table in the form file: source=\"Table\"",
				where, table.Name.Text)
		}
	}
	for i := range t.c.form.Controls {
		ctl := &t.c.form.Controls[i]
		k, _ := t.c.form.Kind(ctl.Kind)
		if k.Rows && k.Value {
			one(ctl, t.table, "["+ctl.Name+"]")
			continue
		}
		if !k.Rows {
			continue
		}
		rows, bound := t.grids[strings.ToLower(ctl.Name)]
		if !bound {
			continue
		}
		for j := range ctl.Columns {
			col := &ctl.Columns[j]
			if ck, _ := t.c.form.Kind(col.Kind); ck.Rows && ck.Value && (rows.table != nil || col.Set["source"] != "") {
				one(col, rows.table, "column "+col.Name+" of ["+ctl.Name+"]")
			}
		}
	}
}

// readonlyTarget: a field or a column with a rule for its value has to be read-only, otherwise the user's entry would
// be overwritten (ADR 0001 point 58).
func (t *typeCheck) readonlyTarget(d *syntax.RulesDecl, r *syntax.AssignStmt) {
	if t.c.form == nil {
		return
	}
	switch target := r.Target.(type) {
	case *syntax.FormRef:
		ctl := t.formControl(target.Name.Text)
		if ctl == nil {
			return
		}
		if k, _ := t.c.form.Kind(ctl.Kind); !k.Value || k.Rows || !form.Has(k.Attributes, "readonly") {
			return // a file preview has no readonly, because the user does not change it anyway
		}
		for at, n := ctl, 0; at != nil && n < 1000; n++ {
			if at.Set["readonly"] == "true" || at.Set["enabled"] == "false" {
				return
			}
			at = t.formControl(at.Parent)
			if at == nil {
				break
			}
		}
		t.report(target.Name.Pos, ErrRuleNotReadonly, "[%s] has a rule for its value, so the user must not change it; add readonly=\"true\" in the form file", ctl.Name)
	case *syntax.MemberExpr:
		v, isVar := target.X.(*syntax.VarRef)
		if !isVar || d.In == nil || d.Row == nil || !strings.EqualFold(v.Name.Text, d.Row.Text) {
			return
		}
		grid := t.formControl(d.In.Text)
		if grid == nil || grid.Set["editable"] != "true" {
			return
		}
		for i := range grid.Columns {
			if col := &grid.Columns[i]; strings.EqualFold(col.Name, target.Name.Text) && col.Set["readonly"] != "true" {
				t.report(target.Name.Pos, ErrRuleNotReadonly, "column %s of [%s] has a rule for its value, so the user must not change it; add readonly=\"true\" in the form file", col.Name, grid.Name)
			}
		}
	}
}

// fill checks copying by names (point 71): the target is a row, a container or a window; without matching the source
// has a list of columns and each of them has a field in the target.
func (t *typeCheck) fill(s *syntax.FillStmt) {
	source := t.expr(s.Source)
	if _, ok := unparen(s.Source).(*syntax.FormRef); ok && source.k == kRows {
		t.report(s.Pos, ErrFill, "fill takes one row: sql(select …), @Table(key) or a row of the grid held in a variable")
		return
	}
	if source.k != kRow && source.k != kRows && !source.loose() {
		t.report(s.Pos, ErrFill, "fill takes a row: sql(select …) or @Table(key), not %s", source)
	}
	// field: the type of the target's field with the name of the column; known says whether the target knows all its
	// fields
	var field func(name string) (typ, bool)
	known, where := false, "the row"
	if ref, isRef := unparen(s.Target).(*syntax.FormRef); isRef {
		if t.c.form == nil {
			return
		}
		box := t.formControl(ref.Name.Text)
		if box == nil && !strings.EqualFold(ref.Name.Text, t.c.form.Name) {
			return // the check of names reports an unknown control
		}
		if box != nil {
			if k, _ := t.c.form.Kind(box.Kind); k.Value || k.Rows || k.Clickable {
				t.report(ref.Name.Pos, ErrFill, "fill needs a row, a group or the window to fill; [%s] is one control", box.Name)
				return
			}
		}
		known, where = true, "["+ref.Name.Text+"]"
		field = func(name string) (typ, bool) {
			ctl := t.formControl(name)
			if ctl == nil {
				return typ{}, false
			}
			if k, _ := t.c.form.Kind(ctl.Kind); !k.Value {
				return typ{}, false
			}
			for at, n := ctl.Parent, 0; box != nil && n < 1000; n++ {
				if at == "" {
					return typ{}, false
				}
				if strings.EqualFold(at, box.Name) {
					break
				}
				parent := t.formControl(at)
				if parent == nil {
					return typ{}, false
				}
				at = parent.Parent
			}
			return t.field(ctl), true
		}
	} else {
		target := t.expr(s.Target)
		_, isVar := unparen(s.Target).(*syntax.VarRef)
		switch {
		case target.k == kRow && target.saved:
			t.report(s.Pos, ErrFill, "to fill the record of the window, fill its fields: fill [%s] from …", t.c.f.form().Name.Text)
			return
		case !isVar && !target.loose(), !isVar && target.plain, target.loose() && target.ctl != nil:
			t.report(s.Pos, ErrFill, "fill needs a row in a variable, a group or the window to fill")
			return
		case target.k == kRow:
			known, field = !target.open, target.findColumn
			if target.table != nil {
				where = "table " + target.table.Name.Text
			}
		case target.loose():
			return
		default:
			t.report(s.Pos, ErrFill, "fill needs a row, a group or the window to fill, not %s", target)
			return
		}
	}
	if s.Matching {
		return
	}
	sel, _ := unparen(s.Source).(*syntax.SQLExpr)
	var query *syntax.SelectQuery
	if sel != nil {
		query, _ = sel.Query.(*syntax.SelectQuery)
	}
	if query == nil {
		if !source.loose() {
			t.report(s.Pos, ErrFill, "fill needs a list of columns: sql(select A, B …); to take every column whose name fits, write fill matching")
		}
		return
	}
	for _, item := range query.Items {
		if item.Star {
			t.report(s.Pos, ErrFill, "fill needs a list of columns, not *; to take every column whose name fits, write fill matching")
			return
		}
	}
	for _, c := range source.cols {
		if c.name == "" {
			t.report(s.Pos, ErrFill, "a counted column in fill needs a name: … as Name")
			continue
		}
		to, has := field(c.name)
		switch {
		case has:
			t.assign(s.Pos, to, c.t, c.name)
		case known:
			t.report(s.Pos, ErrFill, "%s has no field %s; fill matching skips such columns", where, c.name)
		}
	}
}

// wholeConstant: the value of a whole number written in the script, also with a minus.
func wholeConstant(x syntax.Expr) (int64, bool) {
	switch x := x.(type) {
	case *syntax.ParenExpr:
		return wholeConstant(x.X)
	case *syntax.UnaryExpr:
		n, ok := wholeConstant(x.X)
		return -n, ok && x.Op == "-"
	case *syntax.NumberLit:
		n, err := strconv.ParseInt(x.Text, 10, 64)
		return n, err == nil && !x.Decimal
	}
	return 0, false
}

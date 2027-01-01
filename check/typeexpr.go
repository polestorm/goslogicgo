package check

import (
	"math"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

func (t *typeCheck) expr(x syntax.Expr) typ {
	switch x := x.(type) {
	case *syntax.NumberLit:
		if x.Decimal {
			if len(x.Text)-1 > MaxNumberDigits {
				t.report(x.Pos, ErrNumber, "the number is longer than %d digits", MaxNumberDigits)
			}
			return typ{k: kDecimal}
		}
		if _, err := strconv.ParseInt(x.Text, 10, 64); err != nil {
			t.report(x.Pos, ErrNumber, "a whole number goes up to %d; a larger one is a decimal, written with .0", int64(math.MaxInt64))
		}
		return typ{k: kInt}
	case *syntax.StringLit:
		if x == nil {
			return typ{}
		}
		for _, part := range x.Parts {
			if part.Expr != nil {
				if v := t.value(part.Expr); v.k == kFile {
					t.report(exprPos(part.Expr), ErrTypeMismatch, "a file cannot stand in a text; write its name: {$file.name}")
				}
			}
		}
		return typ{k: kText}
	case *syntax.BoolLit:
		return typ{k: kBool}
	case *syntax.NullLit:
		return typ{k: kNull}
	case *syntax.VarRef:
		return t.lookup(x.Name)
	case *syntax.FormRef:
		if ctl := t.formControl(x.Name.Text); ctl != nil {
			return t.field(ctl)
		}
		if t.c.form != nil && strings.EqualFold(x.Name.Text, t.c.form.Name) {
			// the window holds controls; the machine reads and sets nothing on it (ADR 0001 point 181)
			t.report(x.Name.Pos, ErrTypeMismatch, "[%s] is the window itself: it has no value and no properties; name one of its controls", x.Name.Text)
		}
		return typ{}
	case *syntax.TableRef:
		for _, k := range x.Key {
			t.value(k)
		}
		table := t.tableOf(&x.Name)
		if table == nil {
			return typ{}
		}
		if x.Key == nil {
			return typ{k: kRows, table: table}
		}
		return typ{k: kRow, table: table}
	case *syntax.CallExpr:
		return t.call(x)
	case *syntax.SQLExpr:
		t.sqlValues(x)
		if x.Verb != "" && x.Verb != "select" {
			t.written = true // also as a value: let $n = sql(delete …)
		}
		if sel, ok := x.Query.(*syntax.SelectQuery); ok {
			cols, open := t.selectColumns(sel)
			return typ{k: kRows, cols: cols, open: open}
		}
		return typ{}
	case *syntax.OpenExpr:
		t.wait(x.Pos, x.Window)
		t.open(x.Window, x.Args, x.As, x.Body)
		return t.c.p.windowResult(x.Window.Text)
	case *syntax.UserExpr:
		switch x.Field.Text {
		case "id":
			v := t.c.p.userKey()
			if v.loose() {
				t.report(x.Pos, ErrNoLogin, "user.id has no type: no login in the program says what the key of a person is")
			}
			return v
		case "name":
			return typ{k: kText}
		}
		return typ{k: kBool}
	case *syntax.AskExpr:
		t.asks(x.Pos)
		for _, s := range []*syntax.StringLit{x.Text, x.Title, x.Yes, x.No, x.Cancel} {
			if s != nil {
				t.expr(s)
			}
		}
		return typ{k: kBool}
	case *syntax.NewExpr:
		t.wait(x.Pos, x.Window)
		t.open(x.Window, nil, x.As, x.Body)
		return t.c.p.windowResult(x.Window.Text)
	case *syntax.CondExpr:
		t.condition(x.Cond)
		a, b := t.any(x.Then), t.any(x.Else)
		if !comparable(a, b) {
			t.report(exprPos(x.Else), ErrTypeMismatch, "the branches of if give %s and %s; both must give the same type", a, b)
			return typ{}
		}
		if a.k == kArray && a.elem == kUnknown {
			return b
		}
		return join(a, b)
	case *syntax.UnaryExpr:
		v := t.value(x.X)
		if x.Op == "not" {
			if !v.loose() && v.k != kBool {
				t.report(exprPos(x.X), ErrTypeMismatch, "not takes true or false, and this is %s", v)
			}
			return typ{k: kBool}
		}
		if !v.loose() && !v.numeric() {
			t.report(exprPos(x.X), ErrTypeMismatch, "- takes a number, and this is %s", v)
			return typ{}
		}
		v.ctl = nil
		return v
	case *syntax.BinaryExpr:
		return t.binary(x)
	case *syntax.MemberExpr:
		return t.member(x)
	case *syntax.IndexExpr:
		v := t.expr(x.X)
		index := t.value(x.Index)
		if v.k == kArray {
			if n, constant := wholeConstant(x.Index); constant && n < 1 {
				t.report(exprPos(x.Index), ErrIndex, "the elements of an array are numbered from 1, so there is no element %d", n)
			} else if index.k == kNull || !index.loose() && (!index.numeric() || index.k == kDecimal) {
				t.report(exprPos(x.Index), ErrTypeMismatch, "the number of an element is a whole number, and this is %s", index)
			}
			return typ{k: v.elem}
		}
		if v.k == kRows || v.loose() {
			// the machine takes no row by its number (ADR 0001 point 179), so nothing here may pass in silence
			t.report(exprPos(x.X), ErrRowNumber, "a row cannot be taken by its number; walk the rows with for $row in … { … }")
		} else {
			t.report(exprPos(x.X), ErrTypeMismatch, "[…] after a value takes a row by its number, and this is %s", v)
		}
		return typ{}
	case *syntax.ParenExpr:
		return t.expr(x.X) // parentheses do not change what an expression is: a query in parentheses is still rows
	}
	return typ{}
}

// join: the common type of two compatible values.
func join(a, b typ) typ {
	a.ctl, b.ctl = nil, nil
	switch {
	case a.loose():
		return b
	case b.loose():
		return a
	case a.numeric() && b.numeric():
		return widen(a, b)
	case b.k == kDateTime:
		return b // a date or a datetime may come: a variable of type date would keep the time
	}
	return a
}

func (t *typeCheck) binary(x *syntax.BinaryExpr) typ {
	operand := t.value
	if x.Op == "==" || x.Op == "!=" {
		// $b == [Save] asks which control it is, so there the name of a control is not its value (point 82)
		_, av := unparen(x.X).(*syntax.VarRef)
		_, bv := unparen(x.Y).(*syntax.VarRef)
		if (av || bv) && t.isControl(x.X) && t.isControl(x.Y) {
			operand = t.expr
		}
	}
	a, b := operand(x.X), operand(x.Y)
	mismatch := func(what string) typ {
		t.report(x.Pos, ErrTypeMismatch, "%s cannot take %s and %s%s", x.Op, a, b, what)
		return typ{}
	}
	hint := ""
	if a.k == kText && b.numeric() || a.numeric() && b.k == kText {
		hint = "; a number goes into a text as \"{…}\""
	}
	switch x.Op {
	case "and", "or":
		if !a.loose() && a.k != kBool || !b.loose() && b.k != kBool {
			return mismatch("; both sides must be true or false")
		}
		return typ{k: kBool}
	case "==", "!=":
		if !comparable(a, b) {
			return mismatch(hint)
		}
		return typ{k: kBool}
	case "<", "<=", ">", ">=":
		if !comparable(a, b) || a.k == kBool || b.k == kBool || a.k == kFile || b.k == kFile || a.k == kRow || b.k == kRow || a.k == kRows || b.k == kRows || a.k == kControl || b.k == kControl {
			return mismatch(hint)
		}
		return typ{k: kBool}
	case "??":
		if !comparable(a, b) {
			return mismatch("; both sides must have the same type")
		}
		return join(a, b)
	case "/":
		if !a.loose() && !a.numeric() || !b.loose() && !b.numeric() {
			return mismatch(hint)
		}
		return typ{k: kDecimal} // point 112
	case "+", "-", "*":
		switch {
		case a.loose() && b.loose():
			return typ{}
		case a.numeric() && (b.numeric() || b.loose()), b.numeric() && a.loose():
			if a.loose() || b.loose() {
				return typ{}
			}
			return widen(a, b)
		case x.Op == "+" && a.k == kText && (b.k == kText || b.loose()), x.Op == "+" && b.k == kText && a.loose():
			return typ{k: kText}
		case a.k == kDate || a.k == kDateTime || b.k == kDate || b.k == kDateTime:
			return mismatch("; dates are moved with addDays, addMonths and addYears and compared with daysBetween")
		}
		return mismatch(hint)
	}
	return typ{}
}

// isControl: the expression names a control or is a variable that holds one.
func (t *typeCheck) isControl(x syntax.Expr) bool {
	switch x := unparen(x).(type) {
	case *syntax.FormRef:
		return true
	case *syntax.VarRef:
		v := t.lookup(x.Name)
		return v.k == kControl || v.ctl != nil
	}
	return false
}

// hasProperty: the word after a control is a property, a word of the language or a column of the record it points to.
func (t *typeCheck) hasProperty(ref *syntax.FormRef, m *syntax.MemberExpr) bool {
	ctl := t.formControl(ref.Name.Text)
	if ctl == nil {
		return false
	}
	k, _ := t.c.form.Kind(ctl.Kind)
	word := strings.ToLower(m.Name.Text)
	return m.Name.Quoted || m.Origin != "" || languageWords[word] || form.Has(k.Attributes, word) || k.Rows && k.Value
}

// member: the type of the word after a dot (ADR 0001 point 131).
func (t *typeCheck) member(m *syntax.MemberExpr) typ {
	x := t.expr(m.X)
	if _, isQuery := unparen(m.X).(*syntax.SQLExpr); isQuery {
		x = t.value(m.X) // a query is its one row, or the value of its one column
	}
	word := strings.ToLower(m.Name.Text)
	plain := !m.Name.Quoted && m.Origin == ""
	if plain && languageWords[word] {
		switch {
		case x.k == kRow && (word == "isset" || word == "isempty"):
			return typ{k: kBool}
		case x.k == kRow:
			if _, column := x.findColumn(m.Name.Text); column {
				t.report(m.Name.Pos, ErrUnknownProperty, "a row has no %s; the column %s is written %s", word, m.Name.Text,
					describeTarget(&syntax.MemberExpr{X: m.X, Name: syntax.Name{Text: `"` + m.Name.Text + `"`}}))
			} else {
				t.report(m.Name.Pos, ErrUnknownProperty, "a row has no %s", word)
			}
			return typ{}
		case word == "isset" || word == "isempty":
			return typ{k: kBool}
		}
		if x.k == kArray && word != "count" {
			t.report(m.Name.Pos, ErrUnknownProperty, "an array has no %s; it has count, isSet and isEmpty", m.Name.Text)
			return typ{}
		}
		// the other words work on a field, or on a variable that stands for one, not on any value
		ref, named := false, true
		switch base := unparen(m.X).(type) {
		case *syntax.FormRef:
			ref, named = true, t.formControl(base.Name.Text) != nil
		case *syntax.VarRef:
			ref = true
		case *syntax.MemberExpr:
		default:
			x.saved = false
		}
		switch word {
		case "old", "changed":
			// a missing control, table or schema is reported on its own
			d := t.c.f.form()
			missing := !named || t.table == nil && d != nil && d.Source != nil && d.Source.Table != nil
			if !x.saved && !missing {
				t.report(m.Name.Pos, ErrUnknownProperty, ".%s works on a field of the record of the window and on its columns ($record.Name), not here", m.Name.Text)
			}
			if word == "changed" {
				return typ{k: kBool}
			}
			if !x.saved {
				return typ{}
			}
			return typ{k: x.k}
		case "count":
			if x.k == kArray {
				return typ{k: kInt}
			}
			_, direct := unparen(m.X).(*syntax.FormRef) // a control without rows is reported with the names
			if !direct || x.k != kRows && named && !(x.ctl != nil && !t.hasRows(x.ctl)) {
				t.report(m.Name.Pos, ErrUnknownProperty, ".count is the number of rows of a grid, and this is %s", x)
			}
			t.bound(m.X)
			return typ{k: kInt}
		}
		if named && t.c.form != nil && (!ref || x.ctl == nil && x.k != kControl) {
			t.report(m.Name.Pos, ErrUnknownProperty, ".value works on a control; this is already a value")
			return typ{}
		}
		if x.k == kControl || x.k == kRows {
			return typ{plain: true}
		}
		x.ctl, x.saved, x.plain = nil, false, true
		return x // value
	}
	if x.plain && x.k == kUnknown {
		t.report(m.Name.Pos, ErrTypeMismatch, "a property of a control has no %s", m.Name.Text)
		return typ{}
	}
	if !plain && (x.k == kControl || x.k == kRows && x.ctl != nil) {
		// a name in quotes is always a column, and only a field that points to a record has columns
		t.report(m.Name.Pos, ErrTypeMismatch, "this control does not point to a record, so it has no column %s", m.Name.Text)
		return typ{}
	}
	if plain && x.ctl != nil && t.c.form != nil {
		if k, ok := t.c.form.Kind(x.ctl.Kind); ok {
			if name, known := k.Types[word]; known {
				return typ{k: simpleTypes[name]}
			}
			for _, a := range k.Attributes {
				if strings.EqualFold(a, word) {
					return typ{plain: true}
				}
			}
			if k.Rows && k.Value {
				return t.lookupColumn(x, m)
			}
			// the word after [Control] was already checked by the name stage; after a variable that points to a
			// control, by nobody
			if _, direct := m.X.(*syntax.FormRef); !direct {
				t.report(m.Name.Pos, ErrUnknownProperty, "[%s] (%s) has no %s", x.ctl.Name, x.ctl.Kind, m.Name.Text)
			}
		}
		return typ{}
	}
	switch x.k {
	case kRow:
		if v, ok := x.findColumn(m.Name.Text); ok {
			if !t.quiet && !t.silent {
				t.c.p.spelling(t.c.f.name, m.Name, v.name, ".")
			}
			v.name, v.saved = "", x.saved
			return v
		}
		if !x.open {
			owner := "the row"
			if x.table != nil {
				owner = "table " + x.table.Name.Text
			}
			t.report(m.Name.Pos, ErrUnknownColumn, "%s has no column %s", owner, m.Name.Text)
		}
	case kWindow:
		return t.c.p.windowField(t, x.win, m.Name)
	case kControl:
		// one of the controls of [Group].*: which one it is only the running program knows
		if t.c.form != nil && !t.anyHas(word) {
			t.report(m.Name.Pos, ErrUnknownProperty, "no control of the form has %s", m.Name.Text)
			return typ{}
		}
		if word == "name" || word == "caption" {
			return typ{k: kText}
		}
		return typ{plain: true}
	case kFile:
		switch {
		case plain && word == "name":
			return typ{k: kText}
		case plain && word == "size":
			return typ{k: kInt}
		}
		t.report(m.Name.Pos, ErrTypeMismatch, "a file has no %s; it has name, size, isSet and isEmpty", m.Name.Text)
	case kArray:
		t.report(m.Name.Pos, ErrTypeMismatch, "an array has no %s; it has count, isSet and isEmpty, and its elements are $a[1], $a[2] …", m.Name.Text)
	case kRows:
		t.report(m.Name.Pos, ErrTypeMismatch, "rows have no %s; walk them with for $row in … { … }", m.Name.Text)
	case kText, kInt, kDecimal, kNumber, kBool, kDate, kDateTime:
		if x.ctl != nil && t.c.form != nil {
			if k, known := t.c.form.Kind(x.ctl.Kind); !known || k.Rows && k.Value {
				return t.lookupColumn(x, m) // only the record a lookup field points to has columns
			}
		}
		t.report(m.Name.Pos, ErrTypeMismatch, "%s has no %s", x, m.Name.Text)
	}
	return typ{}
}

// anyHas: some kind of control has the attribute.
func (t *typeCheck) anyHas(word string) bool {
	if word == "name" {
		return true
	}
	for _, k := range t.c.form.Kinds {
		if !k.Window && form.Has(k.Attributes, word) {
			return true
		}
	}
	return false
}

// bound reports a grid whose rows the script asks for although it never says where they come from.
func (t *typeCheck) bound(x syntax.Expr) {
	ref, ok := unparen(x).(*syntax.FormRef)
	if !ok {
		return
	}
	ctl := t.formControl(ref.Name.Text)
	if ctl == nil {
		return
	}
	k, known := t.c.form.Kind(ctl.Kind)
	if _, has := t.grids[strings.ToLower(ctl.Name)]; known && k.Rows && !k.Value && !has {
		t.report(ref.Name.Pos, ErrNotAGrid, "the script does not say where the rows of [%s] come from: grid [%s] for @Table;", ctl.Name, ctl.Name)
	}
}

// hasRows: the control shows rows of its own.
func (t *typeCheck) hasRows(ctl *form.Control) bool {
	if t.c.form == nil {
		return true
	}
	k, known := t.c.form.Kind(ctl.Kind)
	return !known || k.Rows
}

// lookupColumn: a column of the record a lookup field points to; the table comes from the foreign key (point 117), and
// without one from the attribute source.
func (t *typeCheck) lookupColumn(x typ, m *syntax.MemberExpr) typ {
	if t.c.p.schema == nil {
		return typ{}
	}
	name := x.ctl.Set["source"]
	if t.table != nil {
		if col := t.table.Column(x.ctl.Name); col != nil && col.References != nil {
			name = col.References.Table.Text
		}
	}
	target := t.c.p.schema.Table(name)
	if target == nil {
		return typ{}
	}
	if c := target.Column(m.Name.Text); c != nil {
		return schemaType(c.Type)
	}
	t.report(m.Name.Pos, ErrUnknownColumn, "[%s] points to table %s, which has no column %s", x.ctl.Name, target.Name.Text, m.Name.Text)
	return typ{}
}

// open checks the block as $w { … } of open and new.
func (t *typeCheck) open(window syntax.Name, args []syntax.Expr, as *syntax.Name, body *syntax.Block) {
	for _, a := range args {
		t.value(a)
	}
	if as == nil || body == nil {
		return
	}
	t.push()
	t.declare(*as, typ{k: kWindow, win: strings.ToLower(window.Text)})
	t.block(body)
	t.pop()
}

// wait: the expression waits for a window to close; after a change of data in the same run it is an error (point 133).
func (t *typeCheck) wait(pos syntax.Pos, window syntax.Name) {
	if !t.written || t.silent || t.waited[pos] {
		return
	}
	t.waited[pos] = true
	t.c.report(pos, ErrWriteBeforeWindow,
		"the block has changed data and now waits for window %s; open the window before changing data", window.Text)
}

// asks: the expression waits for the user's answer; after a change of data it is the same error as waiting for a
// window, because a transaction must not stay open while a person is thinking (points 133 and 146).
func (t *typeCheck) asks(pos syntax.Pos) {
	if !t.written || t.silent || t.waited[pos] {
		return
	}
	t.waited[pos] = true
	t.c.report(pos, ErrWriteBeforeWindow,
		"the block has changed data and now waits for an answer; ask before changing data")
}

// builtinResult: the type of the result of a built-in function, and the check of its arguments.
func (t *typeCheck) builtin(x *syntax.CallExpr, args []typ) typ {
	name := strings.ToLower(x.Name.Text)
	for i, v := range args {
		if v.k == kArray && !(name == "join" && i == 0) {
			t.report(exprPos(x.Args[i]), ErrTypeMismatch, "%s takes no array here, and this is %s", x.Name.Text, v)
			args[i] = typ{}
		}
	}
	arg := func(i int) typ {
		if i < len(args) {
			return args[i]
		}
		return typ{}
	}
	need := func(i int, what string, ok func(typ) bool) {
		if v := arg(i); i < len(args) && !v.loose() && !ok(v) {
			t.report(exprPos(x.Args[i]), ErrTypeMismatch, "%s takes %s here, and this is %s", x.Name.Text, what, v)
		}
	}
	text := func(v typ) bool { return v.k == kText }
	number := func(v typ) bool { return v.numeric() }
	day := func(v typ) bool { return v.k == kDate || v.k == kDateTime }
	plain := func(v typ) typ { v.ctl = nil; return v }
	// a number field of the form may be whole; whether it is, the machine checks when it computes
	whole := func(v typ) bool { return number(v) && v.k != kDecimal }
	switch name {
	case "split":
		need(0, "a text", text)
		need(1, "a text", text)
		if arg(1).k == kNull {
			t.report(exprPos(x.Args[1]), ErrTypeMismatch, "split needs a separator")
		}
		return typ{k: kArray, elem: kText}
	case "join":
		if v := arg(0); len(args) > 0 && !(v.k == kArray && (v.elem == kText || v.elem == kUnknown)) {
			t.report(exprPos(x.Args[0]), ErrTypeMismatch, "join takes an array of texts, text[], and this is %s", v)
		}
		need(1, "a text", text)
		return typ{k: kText}
	case "list":
		out := typ{}
		for i, v := range args {
			if !v.loose() && !v.scalar() {
				t.report(exprPos(x.Args[i]), ErrTypeMismatch, "an array holds simple values, and this is %s", v)
				return typ{k: kArray, open: true}
			}
			if !comparable(out, v) {
				t.report(exprPos(x.Args[i]), ErrTypeMismatch, "the values of an array have one type, and these are %s and %s", out, v)
				return typ{k: kArray, elem: out.k}
			}
			out = join(out, v)
		}
		return arrayOf(out, args)
	case "repeated":
		if v := arg(0); !v.loose() && !v.scalar() {
			t.report(exprPos(x.Args[0]), ErrTypeMismatch, "an array holds simple values, and this is %s", v)
			return typ{k: kArray, open: true}
		}
		need(1, "a whole number", whole)
		if arg(1).k == kNull {
			t.report(exprPos(x.Args[1]), ErrTypeMismatch, "repeated needs to know how many times")
		}
		if len(args) < 2 {
			return arrayOf(arg(0), args[:min(1, len(args))])
		}
		if n, constant := wholeConstant(x.Args[1]); constant && n < 0 {
			t.report(exprPos(x.Args[1]), ErrTypeMismatch, "a value cannot be repeated %d times", n)
		}
		return arrayOf(arg(0), args[:min(1, len(args))])
	case "passwordverify":
		need(0, "a text", text)
		need(1, "a text", text)
		return typ{k: kBool}
	case "upper", "lower", "trim", "sha256", "md5", "passwordhash":
		need(0, "a text", text)
		return typ{k: kText}
	case "replace":
		need(0, "a text", text)
		need(1, "a text", text)
		need(2, "a text", text)
		return typ{k: kText}
	case "substring":
		need(0, "a text", text)
		need(1, "a whole number", whole)
		need(2, "a whole number", whole)
		return typ{k: kText}
	case "position":
		need(0, "a text", text)
		need(1, "a text", text)
		return typ{k: kInt}
	case "length":
		need(0, "a text", text)
		return typ{k: kInt}
	case "abs":
		need(0, "a number", number)
		return plain(arg(0))
	case "round":
		need(0, "a number", number)
		need(1, "a number", number)
		if len(args) > 1 {
			return typ{k: kDecimal}
		}
		return typ{k: kInt}
	case "div", "mod":
		// only whole numbers (point 175): every database engine converts a fraction differently, so the author writes
		// the conversion
		need(0, "a whole number (round(…) makes one of a decimal)", whole)
		need(1, "a whole number (round(…) makes one of a decimal)", whole)
		return typ{k: kInt}
	case "today":
		return typ{k: kDate}
	case "year", "month", "day", "weekday":
		need(0, "a date", day)
		return typ{k: kInt}
	case "date":
		need(0, "a number", number)
		need(1, "a number", number)
		need(2, "a number", number)
		return typ{k: kDate}
	case "adddays", "addmonths", "addyears":
		need(0, "a date", day)
		need(1, "a number", number)
		if arg(0).loose() {
			return typ{}
		}
		return plain(arg(0))
	case "daysbetween":
		need(0, "a date", day)
		need(1, "a date", day)
		return typ{k: kInt}
	case "coalesce", "nullif":
		// coalesce takes two values or more; every next one has to fit the previous ones
		if len(args) < 2 {
			return typ{}
		}
		out := args[0]
		for i := 1; i < len(args); i++ {
			if !comparable(out, args[i]) {
				t.report(exprPos(x.Args[i]), ErrTypeMismatch, "%s takes values of the same type, and these are %s and %s", x.Name.Text, out, args[i])
				return typ{}
			}
			out = join(out, args[i])
		}
		return out
	}
	return typ{}
}

// arrayOf: an array made of the given values, whose common type is v. The type of the elements stays not known when all
// values are null; open says that it is a value the check cannot name.
func arrayOf(v typ, values []typ) typ {
	out := typ{k: kArray, elem: v.k}
	if v.k == kNull {
		out.elem = kUnknown
	}
	for _, value := range values {
		out.open = out.open || out.elem == kUnknown && value.k == kUnknown
	}
	return out
}

func (t *typeCheck) call(x *syntax.CallExpr) typ {
	var args []typ
	for _, a := range x.Args {
		args = append(args, t.any(a))
	}
	if sig := t.c.p.libraryFunction(x); sig != nil {
		for i, p := range sig.Params {
			if i < len(args) {
				t.assign(exprPos(x.Args[i]), typ{k: simpleTypes[p.Type]}, args[i], p.Name+" of "+sig.Library+"."+sig.Name)
				if args[i].k == kNull && !p.Optional {
					t.report(exprPos(x.Args[i]), ErrTypeMismatch, "%s of %s.%s needs a value", p.Name, sig.Library, sig.Name)
				}
			}
		}
		if sig.Result == "" {
			return typ{k: kNone}
		}
		return typ{k: simpleTypes[sig.Result]}
	}
	if t.c.p.isMeta(x) {
		return t.metaType(x, args)
	}
	file, fn := t.c.p.function(t.c.f, x)
	if fn == nil {
		if x.File == nil {
			return t.builtin(x, args)
		}
		return typ{}
	}
	for i, param := range fn.Params {
		if i < len(args) {
			t.assign(exprPos(x.Args[i]), t.named(param.Type), args[i], "$"+param.Name.Text+" of "+fn.Name.Text)
		}
	}
	eff := t.c.p.effects(file, fn)
	if eff.waits && t.written && !t.silent && !t.waited[x.Name.Pos] {
		t.waited[x.Name.Pos] = true
		t.c.report(x.Name.Pos, ErrWriteBeforeWindow,
			"the block has changed data and %s waits for a window; call it before changing data", fn.Name.Text)
	}
	if t.inRule && (eff.writes || eff.waits) {
		t.report(x.Name.Pos, ErrRuleQuery, "a rule cannot call %s: the function changes the database or opens a window", fn.Name.Text)
	}
	if eff.writes {
		t.written = true
	}
	if fn.Result == nil {
		return typ{k: kNone}
	}
	return t.named(*fn.Result)
}

// sqlValues checks the values of the script used in a query: the variables must exist.
func (t *typeCheck) sqlValues(x *syntax.SQLExpr) {
	if x == nil {
		return
	}
	for _, v := range sqlValues(x.Query) {
		if t.value(v).k == kFile {
			t.report(exprPos(v), ErrTypeMismatch, "a file cannot go into a query")
		}
	}
	t.writtenValues(x.Query)
	t.sqlRules(x.Query)
}

// sourcesOf: the tables of a query under the names the query sees them by.
func (t *typeCheck) sourcesOf(q *syntax.SelectQuery) []sqlSource {
	var sources []sqlSource
	add := func(src syntax.TableSource) {
		s := sqlSource{name: src.Table.Text, table: t.tableOf(&src.Table)}
		if src.Alias != nil {
			s.name = src.Alias.Text
		}
		sources = append(sources, s)
	}
	if q.From != nil {
		add(*q.From)
	}
	for _, j := range q.Joins {
		add(j.Source)
	}
	return sources
}

// sqlRules checks the types of arguments where the database engines understand them differently (point 175), in every
// place of a query: div and mod take whole numbers, and cast to bool takes a number or a boolean value.
func (t *typeCheck) sqlRules(query syntax.Query) {
	if t.quiet || t.silent || query == nil || t.ruled[query] {
		return
	}
	if t.ruled == nil {
		t.ruled = map[syntax.Query]bool{}
	}
	t.ruled[query] = true
	var node func(sources []sqlSource, n syntax.SQLNode)
	var sel func(q *syntax.SelectQuery)
	list := func(sources []sqlSource, l []syntax.SQLNode) {
		for _, n := range l {
			node(sources, n)
		}
	}
	node = func(sources []sqlSource, n syntax.SQLNode) {
		nodes, subs := sqlParts(n)
		list(sources, nodes)
		for _, sub := range subs {
			sel(sub)
		}
		switch n := n.(type) {
		case *syntax.SQLCall:
			if n.Func == "coalesce" || n.Func == "nullif" {
				// values of one type, as in the script: a number next to a text gives something else on every engine
				var out typ
				for i, a := range n.Args {
					v := t.sqlNode(sources, a)
					if i > 0 && !comparable(out, v) {
						t.report(n.Name.Pos, ErrTypeMismatch, "%s takes values of the same type, and these are %s and %s", n.Func, out, v)
						break
					}
					if i == 0 || out.loose() {
						out = v
					}
				}
			}
			if n.Func == "div" || n.Func == "mod" {
				for i, a := range n.Args {
					if t.sqlNode(sources, a).k == kDecimal {
						t.report(n.Name.Pos, ErrTypeMismatch, "%s takes whole numbers, and value %d is a decimal; round(…) makes a whole number of it", n.Func, i+1)
					}
				}
			}
		case *syntax.SQLCast:
			if castTypes[strings.ToLower(n.Type.Text)] == "bool" {
				// every engine read a text differently
				if from := t.sqlNode(sources, n.X); !from.loose() && !from.numeric() && from.k != kBool {
					t.report(n.Type.Pos, ErrTypeMismatch, "cast as bool takes a number, and this is %s; compare the value instead, as in Name = 'yes'", from)
				}
			}
		}
	}
	sel = func(q *syntax.SelectQuery) {
		if q == nil {
			return
		}
		sources := t.sourcesOf(q)
		for _, item := range q.Items {
			node(sources, item.Expr)
		}
		for _, j := range q.Joins {
			node(sources, j.On)
		}
		node(sources, q.Where)
		list(sources, q.GroupBy)
		node(sources, q.Having)
		for _, o := range q.OrderBy {
			node(sources, o.Expr)
		}
	}
	switch q := query.(type) {
	case *syntax.SelectQuery:
		sel(q)
	case *syntax.InsertQuery:
		list(nil, q.Values)
	case *syntax.UpdateQuery:
		sources := []sqlSource{{name: q.Table.Text, table: t.tableOf(&q.Table)}}
		for _, a := range q.Set {
			node(sources, a.Value)
		}
		node(sources, q.Where)
	case *syntax.DeleteQuery:
		node([]sqlSource{{name: q.Table.Text, table: t.tableOf(&q.Table)}}, q.Where)
	}
}

// writtenValues: a value written by insert and update has to fit the type of the column.
func (t *typeCheck) writtenValues(q syntax.Query) {
	var table *schema.Table
	var sources []sqlSource
	one := func(col syntax.Name, value syntax.SQLNode) {
		c := table.Column(col.Text)
		if c == nil || value == nil {
			return
		}
		to, from := schemaType(c.Type), t.sqlNode(sources, value)
		if lit, ok := value.(*syntax.SQLLiteral); ok && lit.Kind == "text" && (to.k == kDate || to.k == kDateTime) {
			return // a date written as a text: the database will check it
		}
		if from.loose() || from.k == kNull || from.k == kNone {
			return
		}
		t.assign(col.Pos, to, from, "column "+c.Name.Text)
	}
	switch q := q.(type) {
	case *syntax.InsertQuery:
		if table = t.tableOf(&q.Table); table == nil || len(q.Columns) != len(q.Values) {
			return
		}
		for i, col := range q.Columns {
			one(col, q.Values[i])
		}
	case *syntax.UpdateQuery:
		if table = t.tableOf(&q.Table); table == nil {
			return
		}
		sources = []sqlSource{{name: q.Table.Text, table: table}}
		for _, set := range q.Set {
			one(set.Column, set.Value)
		}
	}
}

// selectColumns: the names and types of the result columns of a query; open when the list may be incomplete.
func (t *typeCheck) selectColumns(q *syntax.SelectQuery) ([]column, bool) {
	sources := t.sourcesOf(q)
	node := func(n syntax.SQLNode) typ { return t.sqlNode(sources, n) }
	var cols []column
	open := false
	for _, item := range q.Items {
		switch {
		case item.Star:
			for _, s := range sources {
				if item.Table != nil && !strings.EqualFold(item.Table.Text, s.name) {
					continue
				}
				if s.table == nil {
					open = true
					continue
				}
				for _, c := range s.table.Columns {
					cols = append(cols, column{c.Name.Text, schemaType(c.Type)})
				}
			}
		case item.Alias != nil:
			cols = append(cols, column{item.Alias.Text, node(item.Expr)})
		default:
			if c, ok := item.Expr.(*syntax.SQLColumn); ok {
				cols = append(cols, column{c.Name.Text, node(item.Expr)})
			} else {
				cols = append(cols, column{"", node(item.Expr)})
			}
		}
	}
	if !open {
		if t.c.p.columns == nil {
			t.c.p.columns = map[*syntax.SelectQuery][]Column{}
		}
		out := make([]Column, len(cols))
		for i, c := range cols {
			out[i].Name = c.name
			out[i].Kind, out[i].Known = schemaKind(c.t)
		}
		t.c.p.columns[q] = out
	}
	return cols, open
}

// schemaKind: the type of a result column as a type of the schema; false when the check does not know it.
func schemaKind(v typ) (schema.Kind, bool) {
	switch v.k {
	case kText:
		return schema.Text, true
	case kInt:
		return schema.Int, true
	case kDecimal, kNumber:
		return schema.Decimal, true
	case kBool:
		return schema.Bool, true
	case kDate:
		return schema.Date, true
	case kDateTime:
		return schema.DateTime, true
	}
	return 0, false
}

var castTypes = map[string]string{
	"text": "text", "varchar": "text", "int": "int", "integer": "int", "decimal": "decimal", "numeric": "decimal",
	"bool": "bool", "boolean": "bool", "date": "date", "datetime": "datetime", "timestamp": "datetime",
}

// sqlSource: a table of the query under the name the query sees it by.
type sqlSource struct {
	name  string
	table *schema.Table
}

// sqlNode: the type of an expression inside a query; unknown when it cannot be told for certain.
func (t *typeCheck) sqlNode(sources []sqlSource, n syntax.SQLNode) typ {
	node := func(n syntax.SQLNode) typ { return t.sqlNode(sources, n) }
	switch n := n.(type) {
	case *syntax.SQLColumn:
		for _, s := range sources {
			if s.table == nil || n.Table != nil && !strings.EqualFold(n.Table.Text, s.name) {
				continue
			}
			if c := s.table.Column(n.Name.Text); c != nil {
				return schemaType(c.Type)
			}
		}
	case *syntax.SQLLiteral:
		switch n.Kind {
		case "number":
			if strings.Contains(n.Text, ".") {
				return typ{k: kDecimal}
			}
			return typ{k: kInt}
		case "text":
			return typ{k: kText}
		case "bool":
			return typ{k: kBool}
		}
	case *syntax.SQLParen:
		return node(n.X)
	case *syntax.SQLUnary:
		if n.Op == "not" {
			return typ{k: kBool}
		}
		return node(n.X)
	case *syntax.SQLBinary:
		switch n.Op {
		case "||":
			return typ{k: kText}
		case "/":
			return typ{k: kDecimal}
		case "+", "-", "*":
			a, b := node(n.X), node(n.Y)
			if a.numeric() && b.numeric() {
				return widen(a, b)
			}
			return typ{}
		}
		return typ{k: kBool}
	case *syntax.SQLIsNull, *syntax.SQLEmpty, *syntax.SQLIn, *syntax.SQLBetween, *syntax.SQLLike, *syntax.SQLExists:
		return typ{k: kBool}
	case *syntax.SQLCase:
		if len(n.Whens) > 0 {
			return node(n.Whens[0].Then)
		}
	case *syntax.SQLCast:
		return typ{k: simpleTypes[castTypes[strings.ToLower(n.Type.Text)]]}
	case *syntax.SQLSubquery:
		if cols, open := t.selectColumns(n.Query); len(cols) == 1 && !open {
			return cols[0].t
		}
	case *syntax.SQLCall:
		first := typ{}
		if len(n.Args) > 0 {
			first = node(n.Args[0])
		}
		switch n.Func {
		case "div", "mod":
			return typ{k: kInt}
		case "date":
			return typ{k: kDate}
		case "count", "length", "position", "year", "month", "day", "weekday", "daysbetween":
			return typ{k: kInt}
		case "avg":
			return typ{k: kDecimal}
		case "upper", "lower", "trim", "replace", "substring":
			return typ{k: kText}
		case "today", "current_date":
			return typ{k: kDate}
		case "current_timestamp":
			return typ{k: kDateTime}
		case "round":
			if len(n.Args) > 1 {
				return typ{k: kDecimal}
			}
			return typ{k: kInt}
		case "sum", "min", "max", "abs", "coalesce", "nullif", "adddays", "addmonths", "addyears":
			return first
		}
	case *syntax.SQLValue:
		quiet := t.quiet
		t.quiet = true
		v := t.value(n.Expr)
		t.quiet = quiet
		return v
	}
	return typ{}
}

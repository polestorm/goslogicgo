package run

import (
	"fmt"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sqltext"
	"github.com/polestorm/goslogicgo/syntax"
)

// record is the value "the record of the window": $record from the form line.
type record struct{}

// windowRef is another window, named by the block "as $w { … }".
type windowRef struct {
	host Window
}

// keyOf turns the argument a window is opened with into the values of the key.
func keyOf(arg any) []any {
	switch a := arg.(type) {
	case nil:
		return nil
	case []any:
		out := make([]any, len(a))
		for i, v := range a {
			out[i] = fromHost(v)
		}
		return out
	}
	return []any{fromHost(arg)}
}

// field: the control with a value that has the name of the column, or nil.
func (in *Instance) field(column string) *form.Control {
	ctl := in.unit.Form.Control(column)
	if ctl == nil {
		return nil
	}
	if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value {
		return nil
	}
	return ctl
}

// load sets the record of the window when it opens: loaded by its key, or new (point 129).
func (x *exec) load(key []any) flow {
	in := x.in
	if in.table == nil {
		return flowNext
	}
	if key == nil {
		return x.blank()
	}
	r := x.byKey(in.table, key)
	if r == nil {
		panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
	}
	in.rec, in.isNew = r, false
	in.remember()
	x.show()
	return flowNext
}

// remember keeps the record as it came from the database, to compare it when saving (point 142).
func (in *Instance) remember() {
	in.allDirty = true // a rule may read .old or .changed, and no field says that they are different now
	in.loaded = make(map[string]any, len(in.rec.vals))
	for name, v := range in.rec.vals {
		in.loaded[name] = v
	}
}

// unchanged checks before a save or a delete that nobody has changed the record since it was loaded: it reads the
// record again in the transaction of the event and compares column by column (point 142). It gives false when the
// record is gone; when it differs, it stops the event with a message that names the changed fields.
func (x *exec) unchanged() bool {
	in := x.in
	return x.unchangedSince(in.table, x.key(),
		func(name string) (any, bool) { return in.loaded[strings.ToLower(name)], true },
		func(name string) string {
			if ctl := in.field(name); ctl != nil && ctl.Set["caption"] != "" {
				return ctl.Set["caption"]
			}
			return name
		})
}

// reading ends reading data for the window (a page of a grid, suggestions of a lookup field); called by defer. It
// closes the transaction without saving, and turns a stop of the machine into an error: clear then resets the results.
func (in *Instance) reading(err *error, clear func()) {
	in.end(false)
	if r := recover(); r != nil {
		stop, ok := r.(stopped)
		if !ok {
			panic(r)
		}
		clear()
		*err = stop.err
	}
}

// unchangedSince reads a row again by its key, with a lock, and compares it with what the window knows about it: read
// gives the value of a column and whether the window knows it, label the name of the column for the user. A difference
// stops the event with a conflict that names the columns; false means that the row is gone.
func (x *exec) unchangedSince(t *schema.Table, key []any, read func(name string) (any, bool), label func(name string) string) bool {
	now := x.byKeyLocked(t, key, true)
	if now == nil {
		return false
	}
	var changed []string
	for _, c := range t.Columns {
		old, known := read(c.Name.Text)
		if b, _ := now.get(c.Name.Text); known && !same(old, b) {
			changed = append(changed, label(c.Name.Text))
		}
	}
	if len(changed) > 0 {
		panic(stopped{&UserError{Code: ErrConflict, Detail: changed,
			Text: "someone else changed the record since it was read: " + strings.Join(changed, ", ")}})
	}
	return true
}

// blank starts a new record and calls "after new".
func (x *exec) blank() flow {
	in := x.in
	in.rec, in.isNew = &row{vals: map[string]any{}}, true
	for _, c := range in.table.Columns {
		in.rec.names = append(in.rec.names, c.Name.Text)
	}
	x.show()
	f := x.handlers("after", "new", "", nil)
	// the state after "after new" is the reference point for the question whether the window has unsaved changes
	in.loaded, in.allDirty = map[string]any{}, true
	for _, c := range in.table.Columns {
		in.loaded[strings.ToLower(c.Name.Text)] = x.recordGet(c.Name.Text)
	}
	return f
}

// show puts the values of the record into the fields of the window.
func (x *exec) show() {
	in := x.in
	for _, c := range in.table.Columns {
		if ctl := in.field(c.Name.Text); ctl != nil {
			x.set(control{ctl.Name}, "value", in.rec.vals[strings.ToLower(c.Name.Text)])
		}
	}
}

// recordGet reads a column of the window's record: from the field when the column has one, otherwise from the values of
// the record (point 130).
func (x *exec) recordGet(name string) any {
	in := x.in
	c := in.table.Column(name)
	if c == nil {
		x.fail(ErrInternal, "table %s has no column %s", in.table.Name.Text, name)
	}
	if ctl := in.field(c.Name.Text); ctl != nil {
		return toColumn(x.get(control{ctl.Name}, "value"), c)
	}
	return in.rec.vals[strings.ToLower(c.Name.Text)]
}

func (x *exec) recordSet(name string, v any) {
	in := x.in
	c := in.table.Column(name)
	if c == nil {
		x.fail(ErrInternal, "table %s has no column %s", in.table.Name.Text, name)
	}
	if ctl := in.field(c.Name.Text); ctl != nil {
		x.set(control{ctl.Name}, "value", v)
		return
	}
	in.rec.vals[strings.ToLower(c.Name.Text)] = v
}

// toColumn fits a value from a field to the type of the column: a number field gives a decimal number also for a
// whole-number column, and a decimal column gets at most as many places as it has (point 114).
func toColumn(v any, c *schema.Column) any {
	if d, ok := v.(Decimal); ok && c.Type.Kind == schema.Decimal && d.Scale() > c.Type.Scale {
		return round(d, c.Type.Scale)
	}
	if d, ok := v.(Decimal); ok && c.Type.Kind == schema.Int {
		if n, whole := d.Int64(); whole {
			return n
		}
	}
	if n, ok := v.(int64); ok && c.Type.Kind == schema.Decimal {
		return NewDecimal(n, 0)
	}
	return v
}

// key: the values of the primary key of the window's record.
func (x *exec) key() []any {
	in := x.in
	out := make([]any, len(in.table.PrimaryKey))
	for i, c := range in.table.PrimaryKey {
		out[i] = in.rec.vals[strings.ToLower(c.Name.Text)]
	}
	return out
}

// action runs a standard action with its before and after blocks.
func (x *exec) action(name string) flow {
	in := x.in
	if name == "cancel" {
		x.result = nil
		return flowClose
	}
	if in.table == nil {
		x.fail(ErrInternal, "%s in a window without a record", name)
	}
	m := in.m
	switch name {
	case "save":
		if f := x.handlers("before", "save", "", nil); f != flowNext {
			return f
		}
		if !in.isNew && !x.unchanged() {
			panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
		}
		var id int64
		if in.isNew {
			query, args := m.insertText(in.table, func(c *schema.Column) any { return x.recordGet(c.Name.Text) })
			id = x.insert(in.table, query, args)
		} else {
			var sets []string
			var args []any
			for _, c := range in.table.Columns {
				v := x.recordGet(c.Name.Text)
				if old := in.loaded[strings.ToLower(c.Name.Text)]; in.untouched(c, old, v) {
					v = old // an untouched field leaves NULL, '' and false in the database as they were (point 56)
				}
				if v == nil && c.NotNull && c.Type.Kind == schema.Text {
					v = "" // an empty text in a not null column goes to the database as '' (spec, chapter 12)
				}
				args = append(args, m.toDB(toColumn(v, c)))
				sets = append(sets, m.quote(c.Name.Text)+" = "+m.hole(len(args)))
			}
			where, key := m.keyWhere(in.table, in.rec.key(in.table), len(args))
			query := "UPDATE " + m.quote(in.table.Name.Text) + " SET " + strings.Join(sets, ", ") + " WHERE " + where
			if _, err := x.tx().Exec(query, append(args, key...)); err != nil {
				x.fail(ErrDatabase, "%v", err)
			}
		}
		in.wrote = true
		// after saving we read the record from the database: the key given by the database and the default values
		key := make([]any, len(in.table.PrimaryKey))
		for i, c := range in.table.PrimaryKey {
			key[i] = x.recordGet(c.Name.Text)
			if key[i] == nil && c.Auto {
				key[i] = x.newKey(id)
			}
		}
		if r := x.byKey(in.table, key); r != nil {
			in.rec, in.isNew = r, false
			in.remember()
			x.show()
		}
		x.saveDetails()
		return x.handlers("after", "save", "", nil)
	case "delete":
		if f := x.handlers("before", "delete", "", nil); f != flowNext {
			return f
		}
		// with a record someone has already deleted there is nothing to delete; one changed by someone else stops the
		// event
		if !in.isNew && x.unchanged() {
			where, args := m.keyWhere(in.table, in.rec.key(in.table), 0)
			if _, err := x.tx().Exec("DELETE FROM "+m.quote(in.table.Name.Text)+" WHERE "+where, args); err != nil {
				x.fail(ErrDatabase, "%v", err)
			}
			in.wrote = true
		}
		if f := x.handlers("after", "delete", "", nil); f != flowNext {
			return f
		}
		x.result = nil
		return flowClose // the record is gone, so the window has nothing to show
	case "new":
		return x.blank()
	case "first", "prior", "next", "last":
		return x.move(name)
	}
	x.fail(ErrInternal, "%s is not an action", name)
	return flowNext
}

// move goes to another record of the window's table in the order of the primary key (point 154). At the end of the
// table the window stays on its record; with unsaved changes the action is refused.
func (x *exec) move(name string) flow {
	in, m := x.in, x.in.m
	if f := x.handlers("before", name, "", nil); f != flowNext {
		return f
	}
	if x.changed() && in.autosave {
		// an ordinary save, with before and after: a refusal, or a close from after save, ends the move too
		if f := x.action("save"); f != flowNext {
			return f
		}
	}
	if x.changed() {
		panic(stopped{&UserError{Code: ErrUnsaved, Text: "the window has changes that were not saved; save or cancel them first"}})
	}
	// a new record has no place in the table: "prior" goes from the end, "next" has nowhere to go
	if in.isNew {
		switch name {
		case "next":
			return flowNext
		case "prior":
			name = "last"
		}
	}
	var b strings.Builder
	var args []any
	b.WriteString("SELECT * FROM " + m.quote(in.table.Name.Text))
	down := name == "prior" || name == "last"
	if name == "prior" || name == "next" {
		// we compare a key of several columns column by column: (a > ?) or (a = ? and b > ?) …
		op, key := " > ", x.key()
		if down {
			op = " < "
		}
		b.WriteString(" WHERE ")
		for i, c := range in.table.PrimaryKey {
			if i > 0 {
				b.WriteString(" OR ")
			}
			b.WriteString("(")
			for j := 0; j < i; j++ {
				args = append(args, m.toDB(key[j]))
				b.WriteString(m.quote(in.table.PrimaryKey[j].Name.Text) + " = " + m.hole(len(args)) + " AND ")
			}
			args = append(args, m.toDB(key[i]))
			b.WriteString(m.quote(c.Name.Text) + op + m.hole(len(args)) + ")")
		}
	}
	for i, c := range in.table.PrimaryKey {
		if i == 0 {
			b.WriteString(" ORDER BY ")
		} else {
			b.WriteString(", ")
		}
		b.WriteString(m.quote(c.Name.Text))
		if down {
			b.WriteString(" DESC")
		}
	}
	b.WriteString(" LIMIT 1")
	rows := x.queryRows(b.String(), args, tableKinds(in.table))
	if len(rows) == 0 {
		return flowNext
	}
	in.rec, in.isNew = rows[0], false
	in.remember()
	x.show()
	// the detail grids read the rows of the new record
	for _, d := range in.unit.Tree.Decls {
		if bind, ok := d.(*syntax.BindDecl); ok && bind.Detail {
			delete(in.details, strings.ToLower(bind.Name.Text))
			if err := in.host.Refresh(bind.Name.Text); err != nil {
				panic(stopped{x.host(x.pos, err)})
			}
		}
	}
	return x.handlers("after", name, "", nil)
}

// changed says whether the window has unsaved changes: a field of the record other than loaded, or changed rows of a
// detail grid. A new record counts as changed when it has rows, or a field other than after "after new".
func (x *exec) changed() bool {
	in := x.in
	for _, c := range in.table.Columns {
		if !in.untouched(c, in.loaded[strings.ToLower(c.Name.Text)], x.recordGet(c.Name.Text)) {
			return true
		}
	}
	for _, d := range in.details {
		if !d.loaded {
			continue
		}
		if len(d.removed) > 0 {
			return true
		}
		for _, g := range d.rows {
			if g.orig == nil {
				return true
			}
			for name, v := range g.orig.vals {
				if !same(v, g.r.vals[name]) {
					return true
				}
			}
		}
	}
	return false
}

// open opens another window of the program; with wait it waits for its result.
func (x *exec) open(window syntax.Name, key []syntax.Expr, isNew bool, as *syntax.Name, body *syntax.Block, wait bool) any {
	in := x.in
	unit := in.m.window(window.Text)
	if unit == nil {
		x.fail(ErrInternal, "the program has no window %s", window.Text)
	}
	var arg []any
	if !isNew && len(key) > 0 {
		arg = make([]any, len(key))
		for i, k := range key {
			arg[i] = x.eval(k)
		}
	}
	x.pos = window.Pos
	// the other window has its own transaction, so this one ends before it opens; the check does not allow changing
	// data before a window the block waits for (point 133)
	if err := in.end(true); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	prepare := func(child Window) error {
		if body == nil || as == nil {
			return nil
		}
		x.scopes = append(x.scopes, map[string]*variable{strings.ToLower(as.Text): {windowRef{child}}})
		f := x.block(body)
		x.scopes = x.scopes[:len(x.scopes)-1]
		if f != flowNext {
			return fmt.Errorf("the block of %s ended with return or close", window.Text)
		}
		return in.end(true)
	}
	result, err := in.host.Open(unit.Form.Name, arg, prepare, wait)
	// the window the block waited for may have changed data: the rules that read the database are counted again
	in.dbDirty = true
	if err != nil {
		if _, user := err.(*UserError); user {
			panic(stopped{err})
		}
		panic(stopped{x.host(window.Pos, err)})
	}
	return fromHost(result)
}

// ask asks a question and waits for the answer (point 146). The transaction ends before the question, as before a
// window the block waits for: the check does not allow changing data before a question.
func (x *exec) ask(e *syntax.AskExpr) any {
	in := x.in
	q := Question{Kind: e.Kind.Text, Text: text(x.eval(e.Text)), Answers: e.Answers.Text}
	if q.Kind == "" {
		q.Kind = "question"
	}
	if q.Answers == "" {
		q.Answers = "yesno"
	}
	if e.Three() {
		q.Answers = "yesnocancel"
	}
	if e.Title != nil {
		q.Title = text(x.eval(e.Title))
	}
	if e.Cancel != nil {
		q.Cancel = text(x.eval(e.Cancel))
	}
	if e.Yes != nil {
		q.Yes = text(x.eval(e.Yes))
	}
	if e.No != nil {
		q.No = text(x.eval(e.No))
	}
	if e.Skip {
		q.Skip = in.unit.Form.Name + ": " + askKey(e.Text)
	}
	x.pos = e.Pos
	if err := in.end(true); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	answer, err := in.host.Ask(q)
	if err != nil {
		panic(stopped{x.host(e.Pos, err)})
	}
	if answer == Cancel && e.Three() {
		return nil // a question with three answers: cancelling is an empty value (point 162)
	}
	return answer == Yes
}

// askKey: the text of the question as it stands in the script, with {} in place of the insertions. The consent "do not
// ask again" concerns the question, not the values that happened to stand in it.
func askKey(s *syntax.StringLit) string {
	var b strings.Builder
	for _, p := range s.Parts {
		if p.Expr == nil {
			b.WriteString(p.Text)
		} else {
			b.WriteString("{}")
		}
	}
	return b.String()
}

// tableRow reads @Table(key).
func (x *exec) tableRow(e *syntax.TableRef) any {
	x.pos = e.Name.Pos
	s := x.in.m.prog.Schema
	if s == nil {
		x.fail(ErrNoDatabase, "the program has no schema")
	}
	t := s.Table(e.Name.Text)
	if t == nil || e.Key == nil {
		x.fail(ErrInternal, "@%s without a key", e.Name.Text)
	}
	key := make([]any, len(e.Key))
	for i, k := range e.Key {
		key[i] = x.eval(k)
	}
	if r := x.byKey(t, key); r != nil {
		return r
	}
	return nil
}

// gridRow: the row of the grid the event concerns.
func (x *exec) gridRow(grid string, args map[string]any) any {
	key, _ := args["row"].(string)
	if r := x.in.shown[strings.ToLower(grid)][key]; r != nil {
		return r
	}
	r := &row{vals: map[string]any{}}
	if values, ok := args["values"].(map[string]any); ok {
		for name, v := range values {
			r.names = append(r.names, name)
			r.vals[strings.ToLower(name)] = fromHost(v)
		}
	}
	return r
}

// Sort is one key of the order a grid asks for.
type Sort struct {
	Column string
	Desc   bool
}

// Filter is one condition a grid asks for: Op is "contains" or "equals".
type Filter struct {
	Column string
	Op     string
	Value  any
}

// RowsQuery is the page of rows a grid asks for. Limit 0 means all rows.
type RowsQuery struct {
	Offset, Limit int
	Sort          []Sort
	Filters       []Filter
}

// GridRow is one row of a grid: an opaque key and the values by column.
type GridRow struct {
	Key    string
	Values map[string]any
}

// Rows returns one page of the rows of a grid the script binds to a table or to a query, and the number of
// all rows.
func (in *Instance) Rows(grid string, q RowsQuery) (rows []GridRow, total int, err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	defer in.reading(&err, func() { rows, total = nil, 0 })
	b := in.grids[strings.ToLower(grid)]
	if b == nil || in.closed {
		return nil, 0, nil
	}
	x.pos = b.Pos
	if buf := x.buffer(grid); buf != nil {
		rows, total = x.detailPage(grid, buf, q)
		return rows, total, nil
	}
	if b.Source.Call != nil {
		rows, total = x.metaPage(grid, b, q)
		return rows, total, nil
	}
	m := in.m
	var inner, unordered string // unordered: the author's query without its order by; empty when there is no such query
	var args, unorderedArgs []any
	var kinds map[string]schema.Kind
	var table *schema.Table
	switch {
	case b.Source.Table != nil:
		if m.prog.Schema != nil {
			table = m.prog.Schema.Table(b.Source.Table.Text)
		}
		if table == nil {
			x.fail(ErrNoDatabase, "the program has no table %s", b.Source.Table.Text)
		}
		kinds = tableKinds(table)
		inner = "SELECT * FROM " + m.quote(table.Name.Text)
		if b.Detail {
			link := x.link(table, b)
			if in.isNew || in.rec == nil {
				return nil, 0, nil
			}
			inner += " WHERE " + m.quote(link.Name.Text) + " = " + m.hole(1)
			args = append(args, m.toDB(x.key()[0]))
		}
	case b.Source.SQL != nil:
		sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery)
		if !ok {
			x.fail(ErrInternal, "a grid needs a select")
		}
		x.scopes = []map[string]*variable{{}}
		var rerr error
		if inner, args, rerr = x.render(sel); rerr != nil {
			x.fail(ErrDatabase, "%v", rerr)
		}
		kinds = m.kinds(sel)
		// The author's order counts only when the user has not sorted the grid; for counting the rows it is never
		// needed. A query with limit stays whole, because there the order chooses the rows.
		if len(sel.OrderBy) > 0 && sel.Limit == nil {
			plain := *sel
			plain.OrderBy = nil
			if bare, bareArgs, berr := x.render(&plain); berr == nil {
				unordered, unorderedArgs = bare, bareArgs
			}
		}
		if sel.From != nil && len(sel.Joins) == 0 && m.prog.Schema != nil {
			table = m.prog.Schema.Table(sel.From.Table.Text)
		}
	default:
		x.fail(ErrNotSupported, "this machine does not fill a grid from a variable yet")
	}
	// the filters of the grid: an outer condition; the numbers of the parameters depend on how many the query inside
	// has
	var filterArgs []any
	var filters []func(n int) string
	for _, f := range q.Filters {
		v := m.toDB(fromHost(f.Value))
		if v == nil {
			continue
		}
		column := m.quote(f.Column)
		if f.Op == "contains" {
			v = contains(text(fromHost(f.Value)))
			cast := "CAST(" + column + " AS " + map[sqltext.Dialect]string{sqltext.SQLite: "TEXT", sqltext.MySQL: "CHAR", sqltext.PostgreSQL: "TEXT"}[m.dialect] + ")"
			filters = append(filters, func(n int) string { return m.like(cast, m.hole(n)) })
		} else {
			filters = append(filters, func(n int) string { return column + " = " + m.hole(n) })
		}
		filterArgs = append(filterArgs, v)
	}
	wrap := func(query string, queryArgs []any) (string, []any) {
		where := ""
		for i, f := range filters {
			if i == 0 {
				where = " WHERE "
			} else {
				where += " AND "
			}
			where += f(len(queryArgs) + i + 1)
		}
		return " FROM (" + query + ") AS " + m.quote("q") + where, append(append([]any{}, queryArgs...), filterArgs...)
	}
	from, fromArgs := wrap(inner, args)
	bare, bareArgs := from, fromArgs
	if unordered != "" {
		bare, bareArgs = wrap(unordered, unorderedArgs)
	}
	_, count, cerr := x.tx().Query("SELECT COUNT(*)"+bare, bareArgs)
	if cerr != nil {
		x.fail(ErrDatabase, "%v", cerr)
	}
	if len(count) == 1 && len(count[0]) == 1 {
		if n, ok := fromDB(count[0][0], schema.Int, true).(int64); ok {
			total = int(n)
		}
	}
	order := ""
	sorted := map[string]bool{}
	for i, s := range q.Sort {
		if i == 0 {
			order = " ORDER BY "
		} else {
			order += ", "
		}
		order += m.quote(s.Column)
		if s.Desc {
			order += " DESC"
		}
		sorted[strings.ToLower(s.Column)] = true
	}
	if order != "" {
		// the user sorts: the author's order no longer matters, and the primary key settles ties, so that a row does
		// not land on two pages or on none
		from, fromArgs = bare, bareArgs
		if table != nil {
			for _, c := range table.PrimaryKey {
				if _, shown := kinds[strings.ToLower(c.Name.Text)]; shown && !sorted[strings.ToLower(c.Name.Text)] {
					order += ", " + m.quote(c.Name.Text)
				}
			}
		}
	}
	page := ""
	if q.Limit > 0 {
		page = fmt.Sprintf(" LIMIT %d OFFSET %d", q.Limit, max(q.Offset, 0))
	}
	found := x.queryRows("SELECT *"+from+order+page, fromArgs, kinds)
	shown := map[string]*row{}
	keys := make([]string, 0, len(found))
	for i, r := range found {
		key := fmt.Sprintf("#%d", q.Offset+i)
		if k := pkKey(table, r); k != "" {
			key = k
		}
		x.rowRules(grid, r)
		shown[key] = r
		keys = append(keys, key)
		rows = append(rows, GridRow{Key: key, Values: x.cells(grid, copyRow(r))})
	}
	in.shown[strings.ToLower(grid)] = shown
	if in.pageKeys == nil {
		in.pageKeys = map[string][]string{}
	}
	in.pageKeys[strings.ToLower(grid)] = keys
	return rows, total, nil
}

// link: the column of the detail grid's table that points to the record of the window.
func (x *exec) link(table *schema.Table, b *syntax.BindDecl) *schema.Column {
	if b.Of != nil {
		// the third level (point 48) is in the language, but the machine knows only rows that belong to the record of
		// the window
		x.fail(ErrNotSupported, "this machine does not run detail [%s] of [%s] yet: rows that belong to a row of another grid", b.Name.Text, b.Of.Text)
	}
	if b.By != nil {
		if c := table.Column(b.By.Text); c != nil {
			return c
		}
	}
	if x.in.table != nil {
		for _, c := range table.Columns {
			if c.References != nil && strings.EqualFold(c.References.Table.Text, x.in.table.Name.Text) {
				return c
			}
		}
	}
	x.fail(ErrInternal, "detail [%s] has no link to the record of the window", b.Name.Text)
	return nil
}

// GridKinds gives the types of the columns of a grid the schema knows, by name in lower case.
func (m *Machine) GridKinds(window, grid string) map[string]schema.Kind {
	u := m.window(window)
	if u == nil {
		return nil
	}
	for _, d := range u.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok || !strings.EqualFold(b.Name.Text, grid) {
			continue
		}
		switch {
		case b.Source.Table != nil && m.prog.Schema != nil:
			if t := m.prog.Schema.Table(b.Source.Table.Text); t != nil {
				return tableKinds(t)
			}
		case b.Source.SQL != nil:
			if sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery); ok {
				return m.kinds(sel)
			}
		case b.Source.Call != nil:
			return metaKinds(b.Source.Call)
		}
	}
	return nil
}

// GridColumns lists the columns the form gives a grid, as the form spells them.
func (m *Machine) GridColumns(window, grid string) []string {
	u := m.window(window)
	if u == nil || u.Form == nil {
		return nil
	}
	ctl := u.Form.Control(grid)
	if ctl == nil {
		return nil
	}
	var out []string
	for _, c := range ctl.Columns {
		out = append(out, c.Name)
	}
	return out
}

// GridEditors gives the element of each column of a grid by the name the form spells: "column" for a plain
// column, the element of its editor otherwise.
func (m *Machine) GridEditors(window, grid string) map[string]string {
	out := map[string]string{}
	if u := m.window(window); u != nil && u.Form != nil {
		if ctl := u.Form.Control(grid); ctl != nil {
			for _, c := range ctl.Columns {
				out[c.Name] = c.Kind
			}
		}
	}
	return out
}

// Window returns the name of the window of the instance, as its form spells it.
func (in *Instance) Window() string { return in.unit.Form.Name }

// Lookup is the value of a lookup field as it passes between the machine and the window: the key of the
// chosen record as text and the values the list shows. Inside a script the field is just the key.
type Lookup struct {
	Key    string
	Values map[string]any
}

// lookupTable: the table a lookup field takes its list from: the foreign key of the column with the name of the field,
// or the attribute source in the form file (point 117); nil when the control is not a lookup field.
func (in *Instance) lookupTable(name string) *schema.Table {
	s := in.m.prog.Schema
	ctl := in.unit.Form.Control(name)
	if s == nil || ctl == nil {
		return nil
	}
	if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value || !k.Rows {
		return nil
	}
	if in.table != nil {
		if c := in.table.Column(ctl.Name); c != nil && c.References != nil {
			return s.Table(c.References.Table.Text)
		}
	}
	if source := ctl.Set["source"]; source != "" {
		return s.Table(source)
	}
	return nil
}

// lookupValue turns a key into the value of a lookup field with the values of the record it points to.
func (x *exec) lookupValue(t *schema.Table, key any) any {
	if key == nil || len(t.PrimaryKey) != 1 {
		return nil
	}
	r := x.byKey(t, []any{key})
	if r == nil {
		return nil
	}
	return lookupOf(t, r)
}

func lookupOf(t *schema.Table, r *row) Lookup {
	out := Lookup{Values: map[string]any{}}
	for _, c := range t.Columns {
		v, _ := r.get(c.Name.Text)
		out.Values[c.Name.Text] = v
	}
	if len(t.PrimaryKey) == 1 {
		v, _ := r.get(t.PrimaryKey[0].Name.Text)
		out.Key = text(v)
	}
	return out
}

// Find returns the records a lookup offers for the text the user typed; the empty text asks for the first
// ones. The finder is the name of the lookup field, or the table its source names.
func (in *Instance) Find(finder, typed string) (found []Lookup, err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	defer in.reading(&err, func() { found = nil })
	t, shown := in.m.finder(in.unit, in, finder)
	if t == nil || in.closed {
		return nil, nil
	}
	m := in.m
	var conds []string
	var args []any
	for _, name := range shown {
		if c := t.Column(name); c != nil && c.Type.Kind == schema.Text {
			args = append(args, contains(typed))
			conds = append(conds, m.like(m.quote(c.Name.Text), m.hole(len(args))))
		}
	}
	query := "SELECT * FROM " + m.quote(t.Name.Text)
	if typed != "" && len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " OR ")
	} else {
		args = nil
	}
	if len(shown) > 0 {
		if c := t.Column(shown[0]); c != nil {
			query += " ORDER BY " + m.quote(c.Name.Text)
		}
	}
	query += " LIMIT 50"
	for _, r := range x.queryRows(query, args, tableKinds(t)) {
		found = append(found, lookupOf(t, r))
	}
	return found, nil
}

// finder: the table and the shown columns of the lookup field or the source with this name.
func (m *Machine) finder(u *check.Unit, in *Instance, name string) (*schema.Table, []string) {
	if m.prog.Schema == nil || u == nil || u.Form == nil {
		return nil, nil
	}
	columns := func(ctl *form.Control) []string {
		var out []string
		for _, c := range ctl.Columns {
			out = append(out, c.Name)
		}
		return out
	}
	if in == nil {
		in, _ = m.Open(u.Form.Name, nil)
	}
	if in == nil {
		return nil, nil
	}
	if ctl := u.Form.Control(name); ctl != nil {
		return in.lookupTable(ctl.Name), columns(ctl)
	}
	if grid, column, ok := strings.Cut(name, "."); ok {
		if ctl := u.Form.Control(grid); ctl != nil {
			for i := range ctl.Columns {
				if strings.EqualFold(ctl.Columns[i].Name, column) {
					return m.columnLookup(u, grid, column), columns(&ctl.Columns[i])
				}
			}
		}
	}
	for i := range u.Form.Controls {
		if ctl := &u.Form.Controls[i]; strings.EqualFold(ctl.Set["source"], name) {
			return in.lookupTable(ctl.Name), columns(ctl)
		}
	}
	return nil, nil
}

// FinderKinds gives the types of the fields a lookup shows, by name as the form spells them.
func (m *Machine) FinderKinds(window, finder string) map[string]schema.Kind {
	u := m.window(window)
	t, shown := m.finder(u, nil, finder)
	out := map[string]schema.Kind{}
	if t == nil {
		return out
	}
	for _, name := range shown {
		if c := t.Column(name); c != nil {
			out[name] = c.Type.Kind
		}
	}
	return out
}

// like writes a comparison with a pattern regardless of the case of letters, as sqltext does for the queries of the
// script. The machine builds the pattern from the text the user typed (contains), so the characters % and _ of that
// text have the escape character "!" before them in it and mean themselves.
func (m *Machine) like(left, pattern string) string {
	switch m.dialect {
	case sqltext.PostgreSQL:
		return left + " ILIKE " + pattern + " ESCAPE '!'"
	case sqltext.MySQL:
		return left + " LIKE " + pattern + " COLLATE " + sqltext.MySQLLikeCollation + " ESCAPE '!'"
	}
	return left + " LIKE " + pattern + " ESCAPE '!'"
}

// contains: the pattern "contains this text" for like; the pattern characters in the text become literal.
func contains(typed string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(typed) + "%"
}

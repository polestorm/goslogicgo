package run

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Editing the rows of a grid (ADR 0001 points 46, 77, 144).
//
// A detail grid keeps its rows in the window: a buffer loaded at the first request for a page, changed by the row
// events (post, delete) and saved by the save of the window together with the record, in the same transaction. A grid
// bound directly to a table (grid … for @Table, or a query on one table) has no save, so post and delete go to the
// database at once.

// gridRow is a row of the buffer: the key the window knows, the values, and what was loaded from the database (nil for
// a new row).
type gridRow struct {
	key  string
	r    *row
	orig *row
}

type detail struct {
	loaded  bool
	rows    []*gridRow
	removed []*gridRow
}

// RowHost is what the window of a grid with editable rows also gives the machine.
type RowHost interface {
	// SetRow replaces the row with the given key, its key included; the empty key means the row of the event.
	SetRow(grid, key, newKey string, values map[string]any) error
	// SetCell changes one cell of the row with the given key.
	SetCell(grid, key, column string, value any) error
}

// bindTable: the table whose rows the grid can save: the table of the binding or the only table of the query.
func (m *Machine) bindTable(b *syntax.BindDecl) *schema.Table {
	if m.prog.Schema == nil || b == nil {
		return nil
	}
	if b.Source.Table != nil {
		return m.prog.Schema.Table(b.Source.Table.Text)
	}
	if b.Source.SQL != nil {
		if sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery); ok && sel.From != nil && len(sel.Joins) == 0 {
			return m.prog.Schema.Table(sel.From.Table.Text)
		}
	}
	return nil
}

// pkKey: the key of a row for the window, from the primary key of the table; empty when the row has none.
func pkKey(t *schema.Table, r *row) string {
	if t == nil || len(t.PrimaryKey) == 0 {
		return ""
	}
	var parts []string
	for _, c := range t.PrimaryKey {
		v, ok := r.get(c.Name.Text)
		if !ok || v == nil {
			return ""
		}
		parts = append(parts, text(v))
	}
	return strings.Join(parts, "\x1f")
}

// columnLookup: the table a lookup column of a grid takes its list from (the foreign key of the column), or nil.
func (m *Machine) columnLookup(u *check.Unit, grid, column string) *schema.Table {
	if m.prog.Schema == nil || u.Form == nil {
		return nil
	}
	ctl := u.Form.Control(grid)
	if ctl == nil {
		return nil
	}
	for _, col := range ctl.Columns {
		if !strings.EqualFold(col.Name, column) {
			continue
		}
		if k, _ := u.Form.Kind(col.Kind); !k.Value || !k.Rows {
			return nil
		}
		if source := col.Set["source"]; source != "" {
			return m.prog.Schema.Table(source)
		}
		for _, d := range u.Tree.Decls {
			if b, ok := d.(*syntax.BindDecl); ok && strings.EqualFold(b.Name.Text, grid) {
				if t := m.bindTable(b); t != nil {
					if c := t.Column(col.Name); c != nil && c.References != nil {
						return m.prog.Schema.Table(c.References.Table.Text)
					}
				}
			}
		}
	}
	return nil
}

// buffer returns the buffer of a detail grid, loaded from the database at first use; nil for another grid.
func (x *exec) buffer(grid string) *detail {
	in := x.in
	name := strings.ToLower(grid)
	b := in.grids[name]
	if b == nil || !b.Detail {
		return nil
	}
	t := in.m.bindTable(b)
	if t == nil {
		x.fail(ErrNotSupported, "this machine edits only a detail grid bound to one table")
	}
	d := in.details[name]
	if d == nil {
		d = &detail{}
		in.details[name] = d
	}
	if d.loaded {
		return d
	}
	d.loaded, d.rows, d.removed = true, nil, nil
	if in.isNew || in.rec == nil {
		return d
	}
	m := in.m
	link := x.link(t, b)
	query := "SELECT * FROM " + m.quote(t.Name.Text) + " WHERE " + m.quote(link.Name.Text) + " = " + m.hole(1)
	for i, c := range t.PrimaryKey {
		if i == 0 {
			query += " ORDER BY "
		} else {
			query += ", "
		}
		query += m.quote(c.Name.Text)
	}
	for i, r := range x.queryRows(query, []any{m.toDB(x.key()[0])}, tableKinds(t)) {
		key := pkKey(t, r)
		if key == "" {
			key = fmt.Sprintf("#%d", i)
		}
		d.rows = append(d.rows, &gridRow{key: key, r: r, orig: copyRow(r)})
	}
	return d
}

func copyRow(r *row) *row {
	out := &row{names: append([]string(nil), r.names...), vals: make(map[string]any, len(r.vals))}
	for k, v := range r.vals {
		out.vals[k] = v
	}
	return out
}

func (r *row) set(name string, v any) {
	key := strings.ToLower(name)
	if _, known := r.vals[key]; !known {
		r.names = append(r.names, name)
	}
	r.vals[key] = v
}

// rowRules counts the rules of a grid row (rules in [Grid] as $row). The order of the rules does not matter, so we
// count until nothing changes; the check rejects circular dependencies, so there are at most as many passes as rules.
func (x *exec) rowRules(grid string, r *row) {
	var decls []*syntax.RulesDecl
	n := 0
	for _, d := range x.in.unit.Tree.Decls {
		if decl, ok := d.(*syntax.RulesDecl); ok && decl.In != nil && strings.EqualFold(decl.In.Text, grid) {
			decls = append(decls, decl)
			n += len(decl.Rules)
		}
	}
	if n == 0 {
		return
	}
	saved, pos := x.scopes, x.pos
	for pass := 0; pass <= n; pass++ {
		changed := false
		for _, decl := range decls {
			x.in.note("rules in ["+decl.In.Text+"]", decl.Pos)
			x.scopes = []map[string]*variable{{}}
			if decl.Row != nil {
				x.scopes[0][strings.ToLower(decl.Row.Text)] = &variable{r}
			}
			for _, stmt := range decl.Rules {
				x.pos = stmt.Pos
				target, ok := stmt.Target.(*syntax.MemberExpr)
				if !ok {
					continue
				}
				v := x.eval(stmt.Value)
				if old, known := r.get(target.Name.Text); !known || !same(old, v) {
					r.set(target.Name.Text, v)
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	x.scopes, x.pos = saved, pos
}

// cells: the values of a row for the window; a lookup column gets the notation of the record it points to instead of
// the key.
func (x *exec) cells(grid string, r *row) map[string]any {
	out := make(map[string]any, len(r.names))
	for _, name := range r.names {
		v := r.vals[strings.ToLower(name)]
		if t := x.in.m.columnLookup(x.in.unit, grid, name); t != nil {
			v = x.lookupValue(t, v)
		}
		out[name] = v
	}
	return out
}

// rowOf builds the row of the event from what the window sent; a lookup column becomes a key.
func (x *exec) rowOf(grid string, args map[string]any) (string, *row) {
	key, _ := args["row"].(string)
	r := &row{vals: map[string]any{}}
	values, _ := args["values"].(map[string]any)
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	t := x.in.m.bindTable(x.in.grids[strings.ToLower(grid)])
	for _, name := range names {
		v := fromHost(values[name])
		if chosen, ok := v.(Lookup); ok {
			v = nil
			if lt := x.in.m.columnLookup(x.in.unit, grid, name); lt != nil && len(lt.PrimaryKey) == 1 && chosen.Key != "" {
				v = fromDB(chosen.Key, lt.PrimaryKey[0].Type.Kind, true)
			}
		}
		if t != nil {
			if c := t.Column(name); c != nil {
				v = toColumn(v, c)
			}
		}
		r.set(name, v)
	}
	return key, r
}

func (x *exec) rowHost() RowHost {
	h, ok := x.in.host.(RowHost)
	if !ok {
		x.fail(ErrHost, "the window does not let the program change the rows of a grid")
	}
	return h
}

// push sends to the window the cells that the script or the rules changed compared with what the window sent.
func (x *exec) push(grid, key string, before, after *row) {
	var h RowHost
	for _, name := range after.names {
		old, known := before.get(name)
		v := after.vals[strings.ToLower(name)]
		if known && same(old, v) {
			continue
		}
		if ctl := x.in.unit.Form.Control(grid); ctl != nil {
			shown := false
			for _, col := range ctl.Columns {
				shown = shown || strings.EqualFold(col.Name, name)
			}
			if !shown {
				continue
			}
		}
		if t := x.in.m.columnLookup(x.in.unit, grid, name); t != nil {
			v = x.lookupValue(t, v)
		}
		if h == nil {
			h = x.rowHost()
		}
		if err := h.SetCell(grid, key, name, v); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
	}
}

// rowEvent handles an event of a row of a grid bound to data.
func (x *exec) rowEvent(grid, event string, args map[string]any) flow {
	in := x.in
	name := strings.ToLower(grid)
	b := in.grids[name]
	if event != "newrow" && event != "change" && event != "post" && event != "delete" {
		return x.handlers("on", event, grid, x.gridRow(grid, args))
	}
	key, r := x.rowOf(grid, args)
	sent := copyRow(r)
	buf := x.buffer(grid)
	t := in.m.bindTable(b)
	// a row we already know also carries the columns the grid does not show (the key, the link)
	var known *gridRow
	if buf != nil {
		for _, g := range buf.rows {
			if g.key == key {
				known = g
			}
		}
	} else if old := in.shown[name][key]; old != nil {
		known = &gridRow{key: key, r: old, orig: old}
	}
	if known != nil {
		for _, column := range known.r.names {
			if _, has := r.get(column); !has {
				r.set(column, known.r.vals[strings.ToLower(column)])
			}
		}
	}
	switch event {
	case "newrow":
		in.nextRow++
		key = fmt.Sprintf("new/%d", in.nextRow)
		// The row gets a default value of the schema that is a constant at once, so that the user sees it.
		ctl := in.unit.Form.Control(grid)
		if ctl == nil {
			x.fail(ErrInternal, "the form has no grid %s", grid)
		}
		for _, col := range ctl.Columns {
			var v any
			if t != nil {
				if c := t.Column(col.Name); c != nil && c.Default != nil {
					switch c.Default.Kind {
					case "bool":
						v = strings.EqualFold(c.Default.Text, "true")
					case "text":
						v = c.Default.Text
					case "number":
						if d, ok := ParseDecimal(c.Default.Text); ok {
							v = toColumn(d, c)
						}
					}
				}
			}
			r.set(col.Name, v)
		}
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		if err := x.rowHost().SetRow(grid, "", key, x.shownCells(grid, r)); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
		return flowNext
	case "change":
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		x.push(grid, key, sent, r)
		return flowNext
	case "post":
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		x.push(grid, key, sent, r)
		if buf != nil {
			if known != nil {
				known.r = r
			} else {
				buf.rows = append(buf.rows, &gridRow{key: key, r: r})
			}
			return flowNext
		}
		if t == nil {
			x.fail(ErrNotSupported, "the rows of the grid [%s] cannot be saved: its query reads more than one table", grid)
		}
		if known != nil {
			x.updateRow(t, known.orig, r)
			// from now on the window knows the row after its own change: the next save or delete does not take it for
			// someone else's
			if in.shown[name][key] != nil {
				in.shown[name][key] = r
			}
			return flowNext
		}
		stored := x.insertRow(t, r, nil, nil)
		if newKey := pkKey(t, stored); newKey != "" {
			if in.shown[name] == nil {
				in.shown[name] = map[string]*row{}
			}
			if _, known := in.shown[name][newKey]; !known {
				if in.pageKeys == nil {
					in.pageKeys = map[string][]string{}
				}
				in.pageKeys[name] = append(in.pageKeys[name], newKey) // the new row stands at the end of the page
			}
			in.shown[name][newKey] = stored
			x.rowRules(grid, stored)
			if err := x.rowHost().SetRow(grid, key, newKey, x.shownCells(grid, stored)); err != nil {
				panic(stopped{x.host(x.pos, err)})
			}
		}
		return flowNext
	}
	// delete
	if f := x.handlers("before", "delete", grid, r); f != flowNext {
		return f
	}
	switch {
	case buf != nil:
		for i, g := range buf.rows {
			if g.key == key {
				buf.rows = append(buf.rows[:i:i], buf.rows[i+1:]...)
				if g.orig != nil {
					buf.removed = append(buf.removed, g)
				}
				break
			}
		}
	case known != nil && t != nil:
		x.deleteRow(t, known.orig)
	case known == nil:
		// a row that is not in the database yet disappears only from the window
	default:
		x.fail(ErrNotSupported, "the rows of the grid [%s] cannot be deleted: its query reads more than one table", grid)
	}
	return x.handlers("after", "delete", grid, r)
}

// shownCells: the cells of a row limited to the columns the grid shows.
func (x *exec) shownCells(grid string, r *row) map[string]any {
	all := x.cells(grid, r)
	out := map[string]any{}
	if ctl := x.in.unit.Form.Control(grid); ctl != nil {
		for _, col := range ctl.Columns {
			for name, v := range all {
				if strings.EqualFold(name, col.Name) {
					out[col.Name] = v
				}
			}
		}
	}
	return out
}

func (x *exec) pkWhere(t *schema.Table, r *row, from int) (string, []any) {
	m := x.in.m
	if len(t.PrimaryKey) == 0 {
		x.fail(ErrNotSupported, "the table %s has no primary key, so its rows cannot be changed in a grid", t.Name.Text)
	}
	return m.keyWhere(t, r.key(t), from)
}

// stale checks before a row is saved that nobody has changed or deleted it in the meantime (point 142).
func (x *exec) stale(t *schema.Table, orig *row) {
	if !x.unchangedRow(t, orig) {
		panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
	}
}

// unchangedRow: the overwrite check for a row of a grid, against what the grid showed.
func (x *exec) unchangedRow(t *schema.Table, orig *row) bool {
	return x.unchangedSince(t, orig.key(t), orig.get, func(name string) string { return name })
}

// insertRow inserts a row and gives it as the database saved it; link and parent set the linking column.
func (x *exec) insertRow(t *schema.Table, r *row, link *schema.Column, parent any) *row {
	query, args := x.in.m.insertText(t, func(c *schema.Column) any {
		if link != nil && c == link {
			return parent
		}
		v, _ := r.get(c.Name.Text)
		return v
	})
	id := x.insert(t, query, args)
	x.in.wrote = true
	key := make([]any, len(t.PrimaryKey))
	for i, c := range t.PrimaryKey {
		key[i], _ = r.get(c.Name.Text)
		if key[i] == nil && c.Auto {
			key[i] = x.newKey(id)
		}
	}
	if stored := x.byKey(t, key); stored != nil {
		return stored
	}
	return r
}

// updateRow saves the columns of a row that differ from the loaded ones.
func (x *exec) updateRow(t *schema.Table, orig, r *row) {
	m := x.in.m
	var sets []string
	var args []any
	for _, c := range t.Columns {
		v, has := r.get(c.Name.Text)
		old, _ := orig.get(c.Name.Text)
		if !has || same(v, old) {
			continue
		}
		if v == nil && c.NotNull && c.Type.Kind == schema.Text {
			v = ""
		}
		args = append(args, m.toDB(toColumn(v, c)))
		sets = append(sets, m.quote(c.Name.Text)+" = "+m.hole(len(args)))
	}
	if len(sets) == 0 {
		return
	}
	x.stale(t, orig)
	where, key := x.pkWhere(t, orig, len(args))
	if _, err := x.tx().Exec("UPDATE "+m.quote(t.Name.Text)+" SET "+strings.Join(sets, ", ")+" WHERE "+where, append(args, key...)); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.wrote = true
}

func (x *exec) deleteRow(t *schema.Table, orig *row) {
	where, key := x.pkWhere(t, orig, 0)
	// a row changed by someone else does not disappear silently; a row that is already gone is a successful delete
	// (point 142)
	if !x.unchangedRow(t, orig) {
		return
	}
	if _, err := x.tx().Exec("DELETE FROM "+x.in.m.quote(t.Name.Text)+" WHERE "+where, key); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.wrote = true
}

// saveDetails saves the rows of the detail grids after the record of the window is saved, in the same transaction: the
// deleted ones, then the changed and the new ones with the key of the record.
func (x *exec) saveDetails() {
	in := x.in
	for _, d := range in.unit.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok || !b.Detail {
			continue
		}
		name := strings.ToLower(b.Name.Text)
		buf := in.details[name]
		if buf == nil || !buf.loaded {
			continue
		}
		t := in.m.bindTable(b)
		link := x.link(t, b)
		parent := x.key()[0]
		for _, g := range buf.removed {
			x.deleteRow(t, g.orig)
		}
		for _, g := range buf.rows {
			if g.orig == nil {
				x.insertRow(t, g.r, link, parent)
			} else {
				x.updateRow(t, g.orig, g.r)
			}
		}
		buf.loaded = false // the next request for a page reads the rows with the keys given by the database
		if err := in.host.Refresh(b.Name.Text); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
	}
}

// detailPage gives a page of rows from the buffer of a detail grid, in the order the grid asks for.
func (x *exec) detailPage(grid string, buf *detail, q RowsQuery) ([]GridRow, int) {
	rows := make([]*gridRow, 0, len(buf.rows))
	for _, g := range buf.rows {
		x.rowRules(grid, g.r)
		if passes(g.r, q.Filters) {
			rows = append(rows, g)
		}
	}
	for i := len(q.Sort) - 1; i >= 0; i-- {
		s := q.Sort[i]
		sort.SliceStable(rows, func(a, b int) bool {
			va, _ := rows[a].r.get(s.Column)
			vb, _ := rows[b].r.get(s.Column)
			c := order(va, vb)
			if s.Desc {
				return c > 0
			}
			return c < 0
		})
	}
	total := len(rows)
	if q.Limit > 0 {
		from := min(max(q.Offset, 0), total)
		rows = rows[from:min(from+q.Limit, total)]
	}
	out := make([]GridRow, len(rows))
	for i, g := range rows {
		out[i] = GridRow{Key: g.key, Values: x.cells(grid, g.r)}
	}
	return out, total
}

// passes says whether a row meets every condition of the filter, as the database would say it about a stored row: an
// empty condition is no condition, and "contains" ignores the case of letters in every alphabet.
func passes(r *row, filters []Filter) bool {
	for _, f := range filters {
		want := fromHost(f.Value)
		if empty(want) {
			continue
		}
		v, _ := r.get(f.Column)
		if v == nil {
			return false
		}
		if f.Op == "contains" {
			if !strings.Contains(foldCase(text(v)), foldCase(text(want))) {
				return false
			}
		} else if !same(v, want) {
			return false
		}
	}
	return true
}

// foldCase: the text regardless of the case of letters, like the function like of sqldb.
func foldCase(s string) string {
	return strings.Map(func(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }, s)
}

// order compares values for sorting: an empty one before any other, incomparable ones as equal.
func order(a, b any) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	if sa, ok := a.(string); ok {
		if sb, ok := b.(string); ok {
			return strings.Compare(strings.ToLower(sa), strings.ToLower(sb))
		}
	}
	c, _ := compare(a, b)
	return c
}

// gridRows: the rows of a grid for the script ([Grid].count, the for loop): the buffer of a detail grid, or the page of
// another grid shown last. A change of a row in a loop stays in the buffer and goes to the database with save.
func (x *exec) gridRows(grid string) ([]*row, bool) {
	name := strings.ToLower(grid)
	if _, bound := x.in.grids[name]; !bound {
		return nil, false
	}
	var out []*row
	if buf := x.buffer(grid); buf != nil {
		for _, g := range buf.rows {
			x.rowRules(grid, g.r)
			out = append(out, g.r)
		}
		if err := x.in.host.Refresh(grid); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
		return out, true
	}
	// the order of the page, not of the key texts: "10" stands after "9"
	for _, key := range x.in.pageKeys[name] {
		if r := x.in.shown[name][key]; r != nil {
			out = append(out, r)
		}
	}
	return out, true
}

// fill copies the columns of the source row to the target by names (spec, chapter 12): to a row of a grid or to the
// fields of a container or a window. It does not overwrite the key of the target.
func (x *exec) fill(s *syntax.FillStmt) {
	if box, isRef := bare(s.Target).(*syntax.FormRef); isRef {
		source := x.fillSource(s.Source)
		if source == nil {
			return // the query found no row: there is nothing to copy
		}
		in := x.in
		for _, ctl := range inside(in.unit.Form, box.Name.Text, "") {
			if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value {
				continue
			}
			v, has := source.get(ctl.Name)
			if !has || in.table != nil && isKey(in.table, ctl.Name) {
				continue
			}
			x.set(control{ctl.Name}, "value", v)
		}
		return
	}
	to := x.eval(s.Target)
	if to == nil {
		x.fail(ErrNoRecord, "there is no record to fill")
	}
	target, ok := to.(*row)
	if !ok {
		x.fail(ErrInternal, "fill needs a row, a group or the window")
	}
	source := x.fillSource(s.Source)
	if source == nil {
		return
	}
	table := x.rowTable(target)
	for _, name := range source.names {
		if table != nil && isKey(table, name) {
			continue
		}
		if _, has := target.get(name); has || !s.Matching {
			target.set(name, source.vals[strings.ToLower(name)])
		}
	}
}

// fillSource: the source row of fill. A query with one column also gives a row here, not the value alone.
func (x *exec) fillSource(e syntax.Expr) *row {
	for {
		p, ok := e.(*syntax.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	if q, ok := e.(*syntax.SQLExpr); ok {
		if sel, isSelect := q.Query.(*syntax.SelectQuery); isSelect {
			x.pos = q.Pos
			if rows := x.selectRows(sel); len(rows) > 0 {
				return rows[0]
			}
			return nil
		}
	}
	r, _ := x.eval(e).(*row)
	return r
}

func isKey(t *schema.Table, column string) bool {
	for _, c := range t.PrimaryKey {
		if strings.EqualFold(c.Name.Text, column) {
			return true
		}
	}
	return false
}

// rowTable: the table of the grid whose buffer holds the row; nil when the row does not belong to a grid of the window.
func (x *exec) rowTable(r *row) *schema.Table {
	for name, d := range x.in.details {
		for _, g := range d.rows {
			if g.r == r {
				return x.in.m.bindTable(x.in.grids[name])
			}
		}
	}
	return nil
}

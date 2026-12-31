package run

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sqltext"
	"github.com/polestorm/goslogicgo/syntax"
)

// The rows of a table the program does not know: grid [Rows] for sqlmeta.rows($table); (ADR 0001 points 196 and 201).

// ColumnHost is what a window offers on top of Window when its grids may get their columns while the window is open.
type ColumnHost interface {
	// SetColumns replaces the columns of a grid and starts it again from its first page; no columns make it empty.
	SetColumns(grid string, columns []GridColumn) error
}

// GridColumn is one column of a grid whose columns are known when the program runs.
type GridColumn struct {
	Name string
	Kind schema.Kind
}

// maxCell is the number of characters of one value a grid of an unknown table shows.
const maxCell = 1000

// tableGrid is what a grid of sqlmeta.rows shows now.
type tableGrid struct {
	name  string          // the name the script gave, also of a table that does not exist
	table *TableStructure // nil: nothing to show
}

// typedField: the values of the field keep their type in the grid. The others are shown as the engine writes them, because
// one value outside our types (a number too long, the year 0, a text in a number column of SQLite) would hide the whole table.
func (m *Machine) typedField(f FieldStructure) bool {
	return m.dialect != sqltext.SQLite && (f.Type == "int" || f.Type == "bool")
}

func (m *Machine) fieldKind(f FieldStructure) schema.Kind {
	switch {
	case !m.typedField(f):
		return schema.Text
	case f.Type == "bool":
		return schema.Bool
	}
	return schema.Int
}

// tableGrids gives new columns to the grids of sqlmeta.rows whose table has changed.
func (x *exec) tableGrids() {
	for _, d := range x.in.unit.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok || !x.in.m.isTableRows(b.Source.Call) || len(b.Source.Call.Args) != 1 {
			continue
		}
		saved := x.scopes
		x.scopes = []map[string]*variable{{}}
		x.pos = b.Pos
		name, _ := x.metaName(b.Source.Call.Args[0])
		x.scopes = saved
		key := strings.ToLower(b.Name.Text)
		now := x.in.tableGrids[key]
		if now.name == name {
			continue
		}
		var table *TableStructure
		if name != "" {
			table = x.structure().table(name)
		}
		var columns []GridColumn
		if table != nil {
			for _, f := range table.Fields {
				columns = append(columns, GridColumn{Name: f.Name, Kind: x.in.m.fieldKind(f)})
			}
		}
		host, ok := x.in.host.(ColumnHost)
		if !ok {
			x.fail(ErrHost, "the window has no grids whose columns change while it is open")
		}
		if x.in.tableGrids == nil {
			x.in.tableGrids = map[string]tableGrid{}
		}
		// also a name of no table is remembered, so that the error comes once and not after every event
		x.in.tableGrids[key] = tableGrid{name: name, table: table}
		if err := host.SetColumns(b.Name.Text, columns); err != nil {
			x.in.tableGrids[key] = tableGrid{name: name}
			panic(stopped{x.host(b.Pos, err)})
		}
		if name != "" && table == nil {
			x.pos = b.Source.Call.Name.Pos
			x.fail(ErrNoTable, "the database has no table %s; ask sqlmeta.tableExists first", name)
		}
	}
}

func (m *Machine) isTableRows(e *syntax.CallExpr) bool {
	return e != nil && m.isMeta(e) && strings.EqualFold(e.Name.Text, "rows")
}

// shownField writes a field for a query: with its type, or as a text no longer than a cell. Binary data is its size.
func (m *Machine) shownField(f FieldStructure) string {
	column := m.quote("t") + "." + m.quote(f.Name)
	short := func(text string) string { return fmt.Sprintf("SUBSTR(%s, 1, %d)", text, maxCell+1) }
	switch {
	case m.typedField(f):
		return column
	case m.dialect == sqltext.SQLite: // a column holds values of any type, so every value is asked
		return "CASE typeof(" + column + ") WHEN 'blob' THEN length(" + column + ") || ' B' ELSE " + short("CAST("+column+" AS TEXT)") + " END"
	case m.dialect == sqltext.MySQL:
		switch {
		case f.Spatial:
			return short("ST_AsText(" + column + ")")
		case f.Binary:
			return "CONCAT(OCTET_LENGTH(" + column + "), ' B')"
		}
		return short("CAST(" + column + " AS CHAR)")
	case f.Binary:
		return "octet_length(" + column + ") || ' B'"
	}
	return short("CAST(" + column + " AS TEXT)")
}

// tablePage gives a page of the rows of a table the program does not know. Every name in the query comes from the structure
// of the database and none from the script.
func (x *exec) tablePage(grid string, q RowsQuery) ([]GridRow, int) {
	name := strings.ToLower(grid)
	x.in.shown[name] = map[string]*row{}
	if x.in.pageKeys == nil {
		x.in.pageKeys = map[string][]string{}
	}
	x.in.pageKeys[name] = nil
	t := x.in.tableGrids[name].table
	if t == nil {
		return nil, 0
	}
	m := x.in.m
	field := func(column string) *FieldStructure {
		for i := range t.Fields {
			if t.Fields[i].Name == column {
				return &t.Fields[i]
			}
		}
		return nil
	}
	from := " FROM " + m.quote(t.Name) + " " + m.quote("t")
	var args []any
	for _, f := range q.Filters {
		v, column := m.toDB(fromHost(f.Value)), field(f.Column)
		if v == nil || column == nil {
			continue
		}
		if len(args) == 0 {
			from += " WHERE "
		} else {
			from += " AND "
		}
		shown := m.shownField(*column)
		if f.Op == "contains" {
			if m.typedField(*column) {
				shown = "CAST(" + shown + " AS " + map[sqltext.Dialect]string{sqltext.MySQL: "CHAR", sqltext.PostgreSQL: "TEXT"}[m.dialect] + ")"
			}
			args = append(args, contains(text(fromHost(f.Value))))
			from += m.like(shown, m.hole(len(args)))
			continue
		}
		args = append(args, v)
		from += shown + " = " + m.hole(len(args))
	}
	total := 0
	_, count, err := x.tx().Query("SELECT COUNT(*)"+from, args)
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	if len(count) == 1 && len(count[0]) == 1 {
		if n, ok := fromDB(count[0][0], schema.Int, true).(int64); ok {
			total = int(n)
		}
	}
	var fields, order []string
	kinds := map[string]schema.Kind{}
	sorted := map[string]bool{}
	for i, f := range t.Fields {
		fields = append(fields, m.shownField(f)+" AS "+m.quote(fmt.Sprintf("c%d", i))) // names may differ in the letter case only
		kinds[fmt.Sprintf("c%d", i)] = m.fieldKind(f)
	}
	sort := func(f FieldStructure) string {
		if f.Type == "" { // a type without an order in some engines, such as json
			return m.shownField(f)
		}
		return m.quote("t") + "." + m.quote(f.Name)
	}
	for _, s := range q.Sort {
		if f := field(s.Column); f != nil && !sorted[f.Name] {
			sorted[f.Name] = true
			by := sort(*f)
			if s.Desc {
				by += " DESC"
			}
			order = append(order, by)
		}
	}
	keyed := false
	for _, f := range t.Fields { // the primary key settles ties, so that a row does not land on two pages or on none
		if f.Key {
			keyed = true
			if !sorted[f.Name] {
				order = append(order, sort(f))
			}
		}
	}
	query := "SELECT " + strings.Join(fields, ", ") + from
	if len(order) > 0 {
		query += " ORDER BY " + strings.Join(order, ", ")
	}
	if q.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d OFFSET %d", q.Limit, max(q.Offset, 0))
	}
	var out []GridRow
	seen := map[string]bool{}
	for i, r := range x.queryRows(query, args, kinds) {
		one := GridRow{Values: make(map[string]any, len(t.Fields))}
		var key []string
		for j, f := range t.Fields {
			v := r.vals[fmt.Sprintf("c%d", j)]
			if !m.typedField(f) && v != nil {
				v = cell(text(v))
			}
			one.Values[f.Name] = v
			if f.Key {
				keyed = keyed && v != nil && !f.Binary
				key = append(key, text(v))
			}
		}
		one.Key = strings.Join(key, "\x1f")
		keyed = keyed && !seen[one.Key]
		seen[one.Key] = true
		out = append(out, one)
		place := fmt.Sprintf("#%d", i) // for the loop over the rows and .count
		x.in.shown[name][place] = &row{vals: map[string]any{}}
		x.in.pageKeys[name] = append(x.in.pageKeys[name], place)
	}
	if !keyed { // a key that does not tell the rows apart is none
		for i := range out {
			out[i].Key = ""
		}
	}
	return out, total
}

// cell shortens a long text and drops bytes that are no text.
func cell(s string) any {
	s = strings.ToValidUTF8(s, "\uFFFD")
	if utf8.RuneCountInString(s) > maxCell {
		s = string([]rune(s)[:maxCell]) + "…"
	}
	if s == "" {
		return nil
	}
	return s
}

// ShowsTable says that the grid shows a table the program does not know, so its columns come from SetColumns.
func (in *Instance) ShowsTable(grid string) bool {
	b := in.grids[strings.ToLower(grid)]
	return b != nil && in.m.isTableRows(b.Source.Call)
}

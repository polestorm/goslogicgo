package run

import (
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Structure is what a Tx also offers when a program may read the structure of its database (library sqlmeta;, ADR 0001
// points 192 to 198). A program that asks a Tx without it stops with an error.
type Structure interface {
	// Structure reads the tables of the database; engine is "sqlite", "mysql" or "postgresql".
	Structure(engine string) (*DatabaseStructure, error)
}

// DatabaseStructure is the structure of a database.
type DatabaseStructure struct {
	Tables []TableStructure
	// AnyCaseTables and AnyCaseFields say that the engine finds a table or a field whatever the case of the letters.
	AnyCaseTables, AnyCaseFields bool
}

// TableStructure is one table: its fields in their order, and its indexes with its unique constraints.
type TableStructure struct {
	Name    string
	Fields  []FieldStructure
	Indexes []IndexStructure
}

// FieldStructure is one field of a table.
type FieldStructure struct {
	Name          string
	Type          string // a type of slogic, or empty when slogic has no such type
	Length, Scale int    // Length: the longest text, or the digits of a number in all; 0 when there is no limit
	NativeType    string // as the engine writes it
	Required      bool
	Key           bool // part of the primary key
	Auto          bool // the database gives the value
	Binary        bool // binary data, of which a program shows only the size
	Spatial       bool // a shape of MySQL, which it writes as a text only when asked for it
	RefTable      string
}

// IndexStructure is one index.
type IndexStructure struct {
	Name   string
	Fields []string
	Unique bool
}

func sameName(a, b string, anyCase bool) bool { return a == b || anyCase && strings.EqualFold(a, b) }

func (s *DatabaseStructure) table(name string) *TableStructure {
	for i := range s.Tables {
		if sameName(s.Tables[i].Name, name, s.AnyCaseTables) {
			return &s.Tables[i]
		}
	}
	return nil
}

// structure reads the structure of the database once for a transaction.
func (x *exec) structure() *DatabaseStructure {
	if x.in.structure != nil {
		return x.in.structure
	}
	reader, ok := x.tx().(Structure)
	if !ok {
		x.fail(ErrHost, "the host of the program does not let it read the structure of the database")
	}
	s, err := reader.Structure(x.in.m.prog.Schema.Dialect)
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.structure = s
	return s
}

// isMeta: the call is one of the built-in library sqlmeta.
func (m *Machine) isMeta(e *syntax.CallExpr) bool {
	return m.prog.SQLMeta && e.File != nil && strings.EqualFold(e.File.Text, syntax.SQLMeta)
}

// metaName evaluates the name of a table or of a field; an empty one is not a name.
func (x *exec) metaName(e syntax.Expr) (string, bool) {
	v := x.eval(e)
	if empty(v) {
		return "", false
	}
	return text(v), true
}

// metaValue answers tableExists and fieldExists.
func (x *exec) metaValue(e *syntax.CallExpr) any {
	names := make([]string, len(e.Args))
	given := true
	for i, a := range e.Args {
		name, ok := x.metaName(a)
		names[i], given = name, given && ok
	}
	x.pos = e.Name.Pos
	if !given {
		return false
	}
	s := x.structure()
	t := s.table(names[0])
	switch strings.ToLower(e.Name.Text) {
	case "tableexists":
		return t != nil
	case "fieldexists":
		if t != nil {
			for _, f := range t.Fields {
				if sameName(f.Name, names[1], s.AnyCaseFields) {
					return true
				}
			}
		}
		return false
	}
	x.fail(ErrInternal, "sqlmeta.%s gives no value", e.Name.Text)
	return nil
}

// metaRows gives the rows of tables, fields and indexes. The rows of the table null are none; a table that is not in the
// database stops the event.
func (x *exec) metaRows(e *syntax.CallExpr) []*row {
	function := strings.ToLower(e.Name.Text)
	columns := check.SQLMetaColumns(function)
	var out []*row
	add := func(values ...any) {
		x.step()
		r := &row{vals: make(map[string]any, len(columns))}
		for i, c := range columns {
			r.set(c.Name, values[i])
		}
		out = append(out, r)
	}
	if function == "tables" {
		x.pos = e.Name.Pos
		for _, t := range x.structure().Tables {
			add(t.Name)
		}
		return out
	}
	if len(e.Args) != 1 || columns == nil {
		x.fail(ErrInternal, "sqlmeta.%s gives no rows", e.Name.Text)
	}
	name, given := x.metaName(e.Args[0])
	x.pos = e.Name.Pos
	if !given {
		return nil
	}
	t := x.structure().table(name)
	if t == nil {
		x.fail(ErrNoTable, "the database has no table %s; ask sqlmeta.tableExists first", name)
	}
	if function == "indexes" {
		for _, i := range t.Indexes {
			add(orNull(i.Name), strings.Join(i.Fields, ", "), i.Unique)
		}
		return out
	}
	for _, f := range t.Fields {
		var length, scale any
		if f.Length > 0 {
			length = int64(f.Length)
		}
		if f.Type == "decimal" && f.Length > 0 {
			scale = int64(f.Scale)
		}
		add(f.Name, orNull(f.Type), length, scale, orNull(f.NativeType), f.Required, f.Key, f.Auto, orNull(f.RefTable))
	}
	return out
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// metaPage gives a page of a grid bound to rows of sqlmeta. The rows are all in memory, so it sorts and filters them like
// the buffer of a detail grid.
func (x *exec) metaPage(grid string, b *syntax.BindDecl, q RowsQuery) ([]GridRow, int) {
	if x.in.m.isTableRows(b.Source.Call) {
		return x.tablePage(grid, q)
	}
	x.scopes = []map[string]*variable{{}}
	buf := &detail{loaded: true}
	shown := map[string]*row{}
	for i, r := range x.metaRows(b.Source.Call) {
		key, _ := r.vals["name"].(string)
		if key == "" || shown[key] != nil {
			key = "#" + text(int64(i)) // a unique constraint without a name
		}
		shown[key] = r
		buf.rows = append(buf.rows, &gridRow{key: key, r: r})
	}
	rows, total := x.detailPage(grid, buf, q)
	name := strings.ToLower(grid)
	keys := make([]string, len(rows))
	for i, r := range rows {
		keys[i] = r.Key
	}
	x.in.shown[name] = shown
	if x.in.pageKeys == nil {
		x.in.pageKeys = map[string][]string{}
	}
	x.in.pageKeys[name] = keys
	return rows, total
}

// metaKinds: the types of the columns of the rows of sqlmeta.
func metaKinds(e *syntax.CallExpr) map[string]schema.Kind {
	out := map[string]schema.Kind{}
	for _, c := range check.SQLMetaColumns(e.Name.Text) {
		out[strings.ToLower(c.Name)] = c.Kind
	}
	return out
}

// varsRead: the names of the variables an expression reads, in lower case.
func varsRead(x syntax.Expr, out map[string]bool) {
	switch x := x.(type) {
	case *syntax.VarRef:
		out[strings.ToLower(x.Name.Text)] = true
	case *syntax.SQLExpr:
		if x != nil {
			for _, ref := range x.Refs {
				if !ref.Form {
					out[strings.ToLower(ref.Name.Text)] = true
				}
			}
		}
	case *syntax.MemberExpr:
		varsRead(x.X, out)
	case *syntax.ParenExpr:
		varsRead(x.X, out)
	case *syntax.UnaryExpr:
		varsRead(x.X, out)
	case *syntax.BinaryExpr:
		varsRead(x.X, out)
		varsRead(x.Y, out)
	case *syntax.CondExpr:
		varsRead(x.Cond, out)
		varsRead(x.Then, out)
		varsRead(x.Else, out)
	case *syntax.IndexExpr:
		varsRead(x.X, out)
		varsRead(x.Index, out)
	case *syntax.CallExpr:
		if x != nil {
			for _, a := range x.Args {
				varsRead(a, out)
			}
		}
	case *syntax.StringLit:
		for _, p := range x.Parts {
			if p.Expr != nil {
				varsRead(p.Expr, out)
			}
		}
	}
}

// varChanged notes that a variable of the window got a value in this event.
func (x *exec) varChanged(name string, slot *variable) {
	key := strings.ToLower(name)
	if x.in.vars[key] != slot {
		return // a variable of the block or of the function
	}
	if x.in.varsSet == nil {
		x.in.varsSet = map[string]bool{}
	}
	x.in.varsSet[key] = true
}

// Stale lists the grids whose data depends on a variable of the window that the last event set, so that the caller can
// refresh them: the query or the function of the binding reads it, or a rule of the rows of the grid does.
func (in *Instance) Stale() []string {
	in.mu.Lock()
	defer in.mu.Unlock()
	if len(in.varsSet) == 0 {
		return nil
	}
	reads := func(vars map[string]bool) bool {
		for name := range vars {
			if in.varsSet[name] {
				return true
			}
		}
		return false
	}
	var out []string
	for _, d := range in.unit.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok {
			continue
		}
		vars := map[string]bool{}
		varsRead(b.Source.SQL, vars)
		varsRead(b.Source.Call, vars)
		for _, d := range in.unit.Tree.Decls {
			if rules, ok := d.(*syntax.RulesDecl); ok && rules.In != nil && strings.EqualFold(rules.In.Text, b.Name.Text) {
				read := map[string]bool{}
				for _, r := range rules.Rules {
					varsRead(r.Value, read)
				}
				if rules.Row != nil {
					delete(read, strings.ToLower(rules.Row.Text)) // the row itself, whatever variable has its name
				}
				for name := range read {
					vars[name] = true
				}
			}
		}
		if reads(vars) {
			out = append(out, b.Name.Text)
		}
	}
	return out
}

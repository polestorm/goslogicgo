package sqldb

import (
	"context"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/diff"
	"github.com/polestorm/gosqldiffgo/livedb"
	ds "github.com/polestorm/gosqldiffgo/schema"

	"github.com/polestorm/goslogicgo/schema"
)

// Create writes the statements that make the tables and indexes of a schema in an empty database, for the
// engine "sqlite", "mysql" or "postgresql", in the order of the file; another engine gives nothing. The text
// is written by gosqldiffgo.
func Create(s *schema.Schema, engine string) []string {
	e, ok := ds.ParseEngine(strings.ToLower(engine))
	if !ok || s == nil {
		return nil
	}
	var out []string
	for _, st := range ddl.Create(model(s, e), e).Statements {
		if st.SQL != "" && !st.Disabled {
			out = append(out, st.SQL)
		}
	}
	return out
}

// CreateSQLite is Create for SQLite.
func CreateSQLite(s *schema.Schema) []string { return Create(s, "sqlite") }

// Difference is what Compare found between a database and the schema of a program.
type Difference struct {
	// Tables is the number of tables of the schema the database already has.
	Tables int
	// Changes lists what would turn the database into the schema, one line for each change, with its class
	// (safe, data or destructive). Empty when the database matches the schema.
	Changes []string
	// Script is the SQL that makes the changes, as gosqldiffgo writes it; changes that lose data stand in it
	// as comments. Nothing here runs it.
	Script string
	// Steps are the changes one by one, with their statements, in the order in which they must run.
	Steps []Step
	// Before and After are settings of the connection the statements need around their transaction, and Verify
	// are queries that must give no rows before the changes are kept (SQLite, when a table is rebuilt).
	Before, After, Verify []string
	// Notes say what a person should know before running the changes.
	Notes []string
	// Engine is the engine the comparison was made for. State and Schema are short fingerprints of the tables
	// of the program as the database has them and as the schema wants them; Migrate uses them to refuse a
	// file written for another state.
	Engine, State, Schema string
}

// Compare reads the schema of a live database and compares it with the schema of the program. Tables the
// database has and the schema does not are left alone: other programs may keep theirs in the same database.
func Compare(ctx context.Context, db livedb.Queryer, s *schema.Schema, engine string) (*Difference, error) {
	e, ok := ds.ParseEngine(strings.ToLower(engine))
	if !ok || s == nil {
		return &Difference{}, nil
	}
	live, err := livedb.Read(ctx, db, e)
	if err != nil {
		return nil, err
	}
	// we compare only the tables of the program: from the database that was read, those the schema knows stay
	old := &ds.Schema{Engine: e}
	out := &Difference{Engine: string(e)}
	for _, t := range live.Schema.Tables {
		if s.Table(t.Name) != nil {
			old.Tables = append(old.Tables, t)
			out.Tables++
		}
	}
	// servers rewrite check conditions in their own way, and the schema of the program does not know comparisons of characters
	want := model(s, e)
	out.State, out.Schema = sum(old.String(), 12), sum(want.String(), 12)
	res := diff.Compare(old, want, diff.Options{Engine: e, CheckByName: e != ds.SQLite, KeepCollation: true})
	if len(res.Changes) == 0 {
		return out, nil
	}
	for _, c := range res.Changes {
		out.Changes = append(out.Changes, c.String())
	}
	opts := ddl.Options{}
	if e == ds.SQLite {
		opts.SQLiteVersion, _ = livedb.Version(ctx, db, e)
	}
	script, err := ddl.Alter(res, opts)
	if err != nil {
		return nil, err
	}
	out.Script = script.String()
	out.Notes = script.Notes
	// steps: every change with its statements; a statement shared by several changes stands at the first of them
	steps := map[*diff.Change]*Step{}
	for _, c := range res.Changes {
		st := &Step{ID: sum(c.String(), 7), Class: c.Class.String(), Title: title(c), Code: c.Code, Table: c.Table, Object: c.Object,
			Text: c.String(), Reason: c.Reason, Rename: c.Rename}
		steps[c] = st
	}
	body := false
	for _, st := range script.Statements {
		switch {
		case st.Kind == ddl.Begin || st.Kind == ddl.Commit || st.SQL == "":
		case st.Kind == ddl.Verify:
			out.Verify = append(out.Verify, st.SQL)
		case st.Kind == ddl.Pragma && !body:
			out.Before = append(out.Before, st.SQL)
		case st.Kind == ddl.Pragma:
			out.After = append(out.After, st.SQL)
		default:
			body = true
			owner := (*Step)(nil)
			if len(st.Changes) > 0 {
				owner = steps[st.Changes[0]]
			}
			if owner == nil {
				// a statement without a change (e.g. putting back a foreign key after a rebuild) goes to the step before it
				for i := len(res.Changes) - 1; i >= 0 && owner == nil; i-- {
					if len(steps[res.Changes[i]].SQL) > 0 {
						owner = steps[res.Changes[i]]
					}
				}
			}
			if owner == nil {
				owner = steps[res.Changes[0]]
			}
			owner.SQL = append(owner.SQL, st.SQL)
			owner.Off = owner.Off || st.Disabled
		}
	}
	for _, c := range res.Changes {
		out.Steps = append(out.Steps, *steps[c])
	}
	return out, nil
}

// model translates a slogic schema into the model of gosqldiffgo for the given engine. For SQLite it builds it the way the
// database writes tables: storage types instead of slogic types, true as 1, the current date as an expression. Otherwise
// every database would "differ" from its own schema.
func model(s *schema.Schema, engine ds.Engine) *ds.Schema {
	out := &ds.Schema{Engine: engine}
	for _, t := range s.Tables {
		nt := &ds.Table{Name: t.Name.Text}
		for _, c := range t.Columns {
			nc := &ds.Column{Name: c.Name.Text, NotNull: c.NotNull || c.PrimaryKey, Auto: c.Auto}
			switch c.Type.Kind {
			case schema.Text:
				nc.Type = ds.Type{Kind: ds.Text, Length: c.Type.MaxLength}
			case schema.Int:
				nc.Type = ds.Type{Kind: ds.Integer, Bits: 64}
			case schema.Decimal:
				nc.Type = ds.Type{Kind: ds.Decimal, Precision: c.Type.Precision, Scale: c.Type.Scale}
				if c.Type.Precision == 0 {
					nc.Type.Precision, nc.Type.Scale = 38, 10
				}
			case schema.Bool:
				nc.Type = ds.Type{Kind: ds.Boolean}
			case schema.Date:
				nc.Type = ds.Type{Kind: ds.Date}
			case schema.DateTime:
				nc.Type = ds.Type{Kind: ds.DateTime}
			}
			if engine == ds.SQLite {
				// sqldb.CreateSQLite writes the storage types of SQLite: dates as TEXT, bool as INTEGER
				nc.Type = ds.ParseNative(engine, map[schema.Kind]string{schema.Text: "TEXT", schema.Int: "INTEGER", schema.Decimal: "NUMERIC",
					schema.Bool: "INTEGER", schema.Date: "TEXT", schema.DateTime: "TEXT"}[c.Type.Kind])
			}
			if c.Native != "" {
				nc.Type = ds.ParseNative(engine, c.Native)
			}
			if c.Auto && engine == ds.SQLite {
				nc.AutoNative = "autoincrement"
			}
			if d := c.Default; d != nil {
				switch d.Kind {
				case "number":
					nc.Default = &ds.Default{Kind: ds.DefaultNumber, Text: d.Text}
				case "text":
					nc.Default = &ds.Default{Kind: ds.DefaultText, Text: d.Text}
				case "bool":
					yes := strings.EqualFold(d.Text, "true")
					if engine == ds.SQLite {
						nc.Default = &ds.Default{Kind: ds.DefaultNumber, Text: map[bool]string{true: "1", false: "0"}[yes]}
					} else {
						nc.Default = &ds.Default{Kind: ds.DefaultBool, Text: map[bool]string{true: "true", false: "false"}[yes]}
					}
				case "function":
					if engine == ds.SQLite {
						fn := "DATETIME"
						if strings.EqualFold(d.Text, "current_date") {
							fn = "DATE"
						}
						nc.Default = &ds.Default{Kind: ds.DefaultExpression, Text: fn + "('now', 'localtime')"}
					} else if strings.EqualFold(d.Text, "current_date") {
						nc.Default = &ds.Default{Kind: ds.DefaultToday}
					} else {
						nc.Default = &ds.Default{Kind: ds.DefaultNow}
					}
				}
			}
			nt.Columns = append(nt.Columns, nc)
			if c.Unique {
				nt.Uniques = append(nt.Uniques, &ds.Key{Columns: []string{c.Name.Text}})
			}
			if r := c.References; r != nil {
				fk := &ds.ForeignKey{Columns: []string{c.Name.Text}, RefTable: r.Table.Text, OnDelete: strings.ToLower(r.OnDelete)}
				if target := s.Table(r.Table.Text); target != nil {
					fk.RefTable = target.Name.Text
					if r.Column.Text != "" {
						if col := target.Column(r.Column.Text); col != nil {
							fk.RefColumns = []string{col.Name.Text}
						}
					} else if len(target.PrimaryKey) == 1 {
						fk.RefColumns = []string{target.PrimaryKey[0].Name.Text}
					}
				}
				nt.ForeignKeys = append(nt.ForeignKeys, fk)
			}
		}
		if len(t.PrimaryKey) > 0 {
			nt.PrimaryKey = &ds.Key{Columns: colNames(t.PrimaryKey)}
		}
		for _, u := range t.Unique {
			nt.Uniques = append(nt.Uniques, &ds.Key{Columns: colNames(u)})
		}
		for _, k := range t.Checks {
			nt.Checks = append(nt.Checks, &ds.Check{Name: k.Name.Text, Expr: cond(k.Cond, engine)})
		}
		out.Tables = append(out.Tables, nt)
	}
	for _, x := range s.Indexes {
		if t := out.Table(x.Table.Name.Text); t != nil {
			t.Indexes = append(t.Indexes, &ds.Index{Name: x.Name.Text, Columns: colNames(x.Columns), Unique: x.Unique})
		}
	}
	return out
}

func colNames(cols []*schema.Column) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Name.Text
	}
	return out
}

// cond writes a check condition the way sqldb does (brackets around every operation, names in the quotes of the engine).
func cond(c *schema.Cond, engine ds.Engine) string {
	arg := func(i int) string { return cond(c.Args[i], engine) }
	switch c.Op {
	case "column":
		return ddl.Quote(engine, c.Column.Text)
	case "value":
		switch c.Value.Kind {
		case "text":
			return "'" + strings.ReplaceAll(c.Value.Text, "'", "''") + "'"
		case "bool":
			if engine == ds.SQLite {
				if strings.EqualFold(c.Value.Text, "true") {
					return "1"
				}
				return "0"
			}
			return strings.ToUpper(c.Value.Text)
		}
		return c.Value.Text
	case "not":
		return "(NOT " + arg(0) + ")"
	case "is null", "is not null":
		return "(" + arg(0) + " " + strings.ToUpper(c.Op) + ")"
	case "in", "not in":
		var list []string
		for i := 1; i < len(c.Args); i++ {
			list = append(list, arg(i))
		}
		return "(" + arg(0) + " " + strings.ToUpper(c.Op) + " (" + strings.Join(list, ", ") + "))"
	case "between", "not between":
		return "(" + arg(0) + " " + strings.ToUpper(c.Op) + " " + arg(1) + " AND " + arg(2) + ")"
	}
	return "(" + arg(0) + " " + strings.ToUpper(c.Op) + " " + arg(1) + ")"
}

// title says a change in words, for a person
func title(c *diff.Change) string {
	t, o := c.Table, c.Object
	col := "column " + o + " of " + t
	switch c.Code {
	case diff.TableAdd:
		return "new table " + t
	case diff.TableDrop:
		return "table " + t + " is not in the schema"
	case diff.ColumnAdd:
		return "new column " + o + " in " + t
	case diff.ColumnDrop:
		return col + " is not in the schema"
	case diff.ColumnType:
		return col + " changes its type"
	case diff.ColumnNotNull:
		return col + " may no longer be empty"
	case diff.ColumnNullable:
		return col + " may be empty"
	case diff.ColumnDefault:
		return col + " changes its default value"
	case diff.ColumnAuto:
		return col + " changes its numbering by the database"
	case diff.ColumnCollation:
		return col + " changes the rules of comparing text"
	case diff.ColumnGenerated:
		return col + " changes between stored and computed"
	case diff.PrimaryKeyAdd:
		return "new primary key of " + t
	case diff.PrimaryKeyDrop:
		return "the primary key of " + t + " is not in the schema"
	case diff.PrimaryKeyChange:
		return "the primary key of " + t + " changes"
	case diff.UniqueAdd:
		return "new unique constraint in " + t
	case diff.UniqueDrop:
		return "a unique constraint of " + t + " is not in the schema"
	case diff.CheckAdd:
		return "new condition in " + t
	case diff.CheckDrop:
		return "a condition of " + t + " is not in the schema"
	case diff.ForeignKeyAdd:
		return "new foreign key in " + t
	case diff.ForeignKeyDrop:
		return "a foreign key of " + t + " is not in the schema"
	case diff.ForeignKeyChange:
		return "a foreign key of " + t + " changes what happens on delete or update"
	case diff.IndexAdd:
		return "new index " + o + " on " + t
	case diff.IndexDrop:
		return "index " + o + " of " + t + " is not in the schema"
	case diff.IndexChange:
		return "index " + o + " of " + t + " changes"
	}
	return strings.TrimPrefix(c.Code, "change.") + " in " + t
}

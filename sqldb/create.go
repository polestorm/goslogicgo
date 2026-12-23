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
	// porównujemy tylko tabele programu: z odczytanej bazy zostają te, które zna schemat
	old := &ds.Schema{Engine: e}
	out := &Difference{}
	for _, t := range live.Schema.Tables {
		if s.Table(t.Name) != nil {
			old.Tables = append(old.Tables, t)
			out.Tables++
		}
	}
	// serwery przepisują warunki check po swojemu, a schemat programu nie zna porównań znaków
	res := diff.Compare(old, model(s, e), diff.Options{Engine: e, CheckByName: e != ds.SQLite, KeepCollation: true})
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
	return out, nil
}

// model przekłada schemat slogic na model gosqldiffgo dla danego silnika. Dla SQLite buduje go tak, jak
// tabele zapisuje baza: typy składowania zamiast typów slogic, true jako 1, bieżąca data jako wyrażenie.
// Inaczej każda baza „różniłaby się” od własnego schematu.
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
				// sqldb.CreateSQLite pisze typy składowania SQLite: daty jako TEXT, bool jako INTEGER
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
				case "bool", "true", "false":
					yes := strings.EqualFold(d.Text, "true") || d.Kind == "true"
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

// cond pisze warunek check tak jak sqldb (nawiasy wokół każdego działania, nazwy w cudzysłowach silnika).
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

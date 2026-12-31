package sqldb

import (
	"slices"
	"strings"

	"github.com/polestorm/gosqldiffgo/livedb"
	ds "github.com/polestorm/gosqldiffgo/schema"

	"github.com/polestorm/goslogicgo/run"
)

// metaTypes: the slogic type of a kind of column. The kinds that are not here have none; their values still have the
// notation of the engine.
var metaTypes = map[ds.Kind]string{ds.Text: "text", ds.Integer: "int", ds.Decimal: "decimal", ds.Float: "decimal",
	ds.Boolean: "bool", ds.Date: "date", ds.DateTime: "datetime"}

// spatial: the types of MySQL whose values have no notation of their own in a cast.
var spatial = map[string]bool{"geometry": true, "point": true, "linestring": true, "polygon": true, "multipoint": true,
	"multilinestring": true, "multipolygon": true, "geometrycollection": true, "geomcollection": true}

// Structure reads the tables of the database for sqlmeta (run.Structure), in the transaction of the event.
func (t transaction) Structure(engine string) (*run.DatabaseStructure, error) {
	e, ok := ds.ParseEngine(strings.ToLower(engine))
	if !ok {
		return nil, &livedb.Error{Code: livedb.ErrEngine, Message: "unknown engine " + engine, Statement: -1}
	}
	ctx, cancel := t.deadline()
	defer cancel()
	live, err := livedb.Read(ctx, t.tx, e)
	if err != nil {
		return nil, err
	}
	out := &run.DatabaseStructure{AnyCaseTables: e == ds.SQLite, AnyCaseFields: e != ds.PostgreSQL}
	if e == ds.MySQL {
		var mode int
		if err := t.tx.QueryRowContext(ctx, "SELECT @@lower_case_table_names").Scan(&mode); err != nil {
			return nil, err
		}
		out.AnyCaseTables = mode != 0
	}
	for _, table := range live.Schema.Tables {
		one := run.TableStructure{Name: table.Name}
		for _, c := range table.Columns {
			f := run.FieldStructure{Name: c.Name, Type: metaTypes[c.Type.Kind], Length: c.Type.Length, NativeType: c.Type.Native,
				Required: c.NotNull, Key: table.InPrimaryKey(c.Name), Auto: c.Auto,
				Binary: c.Type.Kind == ds.Binary, Spatial: e == ds.MySQL && spatial[strings.ToLower(strings.Fields(c.Type.Native + " x")[0])]}
			if c.Type.Kind == ds.Decimal {
				f.Length, f.Scale = c.Type.Precision, c.Type.Scale
			}
			for _, fk := range table.ForeignKeys {
				if slices.ContainsFunc(fk.Columns, func(name string) bool { return strings.EqualFold(name, c.Name) }) && f.RefTable == "" {
					f.RefTable = fk.RefTable
				}
			}
			one.Fields = append(one.Fields, f)
		}
		for _, u := range table.Uniques {
			one.Indexes = append(one.Indexes, run.IndexStructure{Name: u.Name, Fields: u.Columns, Unique: true})
		}
		for _, x := range table.Indexes {
			fields := x.Columns
			if x.Expr != "" {
				fields = []string{strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(x.Expr), "("), ")")}
			}
			one.Indexes = append(one.Indexes, run.IndexStructure{Name: x.Name, Fields: fields, Unique: x.Unique})
		}
		out.Tables = append(out.Tables, one)
	}
	return out, nil
}

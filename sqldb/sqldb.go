// Package sqldb gives the machine a database through database/sql. The program that runs slogic chooses and
// links the driver; this package knows none (ADR 0002, decision 2).
package sqldb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/schema"
)

// New wraps an open database for the machine.
func New(db *sql.DB) run.Database { return database{db: db} }

// NewLimited is New with a limit of time for every query and statement: one that takes longer is interrupted
// and fails, if the driver can interrupt it. A limit of zero or less is no limit. A program that serves many
// people uses it so that one heavy query does not hold the database.
func NewLimited(db *sql.DB, limit time.Duration) run.Database { return database{db: db, limit: limit} }

type database struct {
	db    *sql.DB
	limit time.Duration
}

func (d database) Begin() (run.Tx, error) {
	tx, err := d.db.Begin()
	if err != nil {
		return nil, err
	}
	return transaction{tx: tx, limit: d.limit}, nil
}

type transaction struct {
	tx    *sql.Tx
	limit time.Duration
}

// deadline daje kontekst jednego zapytania; bez limitu jest to kontekst bez końca.
func (t transaction) deadline() (context.Context, context.CancelFunc) {
	if t.limit <= 0 {
		return context.Background(), func() {}
	}
	return context.WithTimeout(context.Background(), t.limit)
}

func (t transaction) Query(query string, args []any) ([]string, [][]any, error) {
	ctx, cancel := t.deadline()
	defer cancel()
	rows, err := t.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	names, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	var out [][]any
	for rows.Next() {
		values := make([]any, len(names))
		targets := make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, nil, err
		}
		out = append(out, values)
	}
	return names, out, rows.Err()
}

func (t transaction) Exec(query string, args []any) (int64, error) {
	ctx, cancel := t.deadline()
	defer cancel()
	result, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, nil // silnik bez klucza ostatniego wiersza
	}
	return id, nil
}

func (t transaction) Commit() error   { return t.tx.Commit() }
func (t transaction) Rollback() error { return t.tx.Rollback() }

// CreateSQLite writes the create table statements of a schema for SQLite, in the order of the file. It is
// meant for a new, empty database of a small program; changing an existing database is not its job.
func CreateSQLite(s *schema.Schema) []string {
	if s == nil { // program bez bazy
		return nil
	}
	quote := func(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }
	types := map[schema.Kind]string{schema.Text: "TEXT", schema.Int: "INTEGER", schema.Decimal: "NUMERIC",
		schema.Bool: "INTEGER", schema.Date: "TEXT", schema.DateTime: "TEXT"}
	var out []string
	for _, t := range s.Tables {
		var parts []string
		single := len(t.PrimaryKey) == 1
		for _, c := range t.Columns {
			def := quote(c.Name.Text) + " " + types[c.Type.Kind]
			if c.PrimaryKey && single {
				def += " PRIMARY KEY"
				if c.Auto {
					def += " AUTOINCREMENT"
				}
			} else if c.NotNull {
				def += " NOT NULL"
			}
			if c.Default != nil {
				switch c.Default.Kind {
				case "number":
					def += " DEFAULT " + c.Default.Text
				case "text":
					def += " DEFAULT '" + strings.ReplaceAll(c.Default.Text, "'", "''") + "'"
				case "bool", "true", "false":
					if strings.EqualFold(c.Default.Text, "true") || c.Default.Kind == "true" {
						def += " DEFAULT 1"
					} else {
						def += " DEFAULT 0"
					}
				case "function":
					if strings.EqualFold(c.Default.Text, "current_date") {
						def += " DEFAULT (DATE('now', 'localtime'))"
					} else {
						def += " DEFAULT (DATETIME('now', 'localtime'))"
					}
				}
			}
			if c.Unique {
				def += " UNIQUE"
			}
			if c.References != nil {
				def += " REFERENCES " + quote(c.References.Table.Text)
				if c.References.OnDelete != "" {
					def += " ON DELETE " + strings.ToUpper(c.References.OnDelete)
				}
			}
			parts = append(parts, def)
		}
		if !single && len(t.PrimaryKey) > 0 {
			var key []string
			for _, c := range t.PrimaryKey {
				key = append(key, quote(c.Name.Text))
			}
			parts = append(parts, "PRIMARY KEY ("+strings.Join(key, ", ")+")")
		}
		for _, u := range t.Unique {
			parts = append(parts, "UNIQUE ("+columnList(u, quote)+")")
		}
		for _, c := range t.Checks {
			def := "CHECK (" + condSQLite(c.Cond, quote) + ")"
			if c.Name.Text != "" {
				def = "CONSTRAINT " + quote(c.Name.Text) + " " + def
			}
			parts = append(parts, def)
		}
		out = append(out, fmt.Sprintf("CREATE TABLE %s (%s)", quote(t.Name.Text), strings.Join(parts, ", ")))
	}
	for _, x := range s.Indexes {
		unique := ""
		if x.Unique {
			unique = "UNIQUE "
		}
		out = append(out, fmt.Sprintf("CREATE %sINDEX %s ON %s (%s)", unique, quote(x.Name.Text), quote(x.Table.Name.Text),
			columnList(x.Columns, quote)))
	}
	return out
}

func columnList(cols []*schema.Column, quote func(string) string) string {
	var names []string
	for _, c := range cols {
		names = append(names, quote(c.Name.Text))
	}
	return strings.Join(names, ", ")
}

// condSQLite pisze warunek check dla SQLite; każdy węzeł w nawiasach, więc pierwszeństwo działań nie ma znaczenia.
func condSQLite(c *schema.Cond, quote func(string) string) string {
	arg := func(i int) string { return condSQLite(c.Args[i], quote) }
	switch c.Op {
	case "column":
		return quote(c.Column.Text)
	case "value":
		switch c.Value.Kind {
		case "text":
			return "'" + strings.ReplaceAll(c.Value.Text, "'", "''") + "'"
		case "bool":
			if c.Value.Text == "true" {
				return "1"
			}
			return "0"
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

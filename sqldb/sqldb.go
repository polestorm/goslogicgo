// Package sqldb gives the machine a database through database/sql. The program that runs slogic chooses and
// links the driver; this package knows none (ADR 0002, decision 2).
package sqldb

import (
	"context"
	"database/sql"
	"time"

	"github.com/polestorm/goslogicgo/run"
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

// deadline gives the context of one query; without a limit it is a context without an end.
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
		if len(out) == run.MaxRows {
			return nil, nil, run.ErrTooManyRows // we do not read further: a result must not take the whole memory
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
		return 0, nil // an engine without the key of the last row
	}
	return id, nil
}

func (t transaction) Commit() error   { return t.tx.Commit() }
func (t transaction) Rollback() error { return t.tx.Rollback() }

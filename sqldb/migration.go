package sqldb

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/polestorm/gosqldiffgo/ddl"
	"github.com/polestorm/gosqldiffgo/livedb"
	ds "github.com/polestorm/gosqldiffgo/schema"

	"github.com/polestorm/goslogicgo/schema"
)

// Error codes of a migration.
const (
	ErrNotMigration = "migration.not-a-migration" // the text does not start with the heading Difference.Migration writes
	ErrStale        = "migration.stale"           // the database or the schema changed since the file was written
	ErrFailed       = "migration.failed"          // a statement failed; where the engine has transactions, nothing was changed
)

// Error is a failure to run a migration, with a stable code.
type Error struct {
	Code string
	Msg  string
}

// Error returns the code and the message.
func (e *Error) Error() string { return e.Code + ": " + e.Msg }

// Step is one change of a migration: what differs, and the statements that make the change.
type Step struct {
	// ID names the change; the same difference gets the same ID in every run.
	ID string
	// Class is "safe", "data" (the change may fail on the rows the table has) or "destructive" (it loses data).
	Class string
	// Text is the change in one line, as Difference.Changes has it.
	Text string
	// Reason says why the change has its class; Rename, when not empty, is the hint that a removed column
	// or table and an added one look like one renamed thing.
	Reason, Rename string
	// SQL are the statements of the change. Off says that they are written as comments, because the change
	// loses data: a person uncomments them to run them.
	SQL []string
	Off bool
}

const migrationHead = "-- slogic migration: "

// sum skraca tekst do odcisku, który mieści się w wierszu nagłówka
func sum(text string, n int) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])[:n]
}

// Migration writes the difference as a file a person reads, edits and gives back to Migrate: a heading with
// the state of the database and of the schema, and then every change with its statements. Changes that lose
// data are comments. name is the name of the database, for the heading. Empty when nothing differs.
func (d *Difference) Migration(name string) string {
	if len(d.Steps) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s (%s), %d changes\n", migrationHead, name, d.Engine, len(d.Steps))
	fmt.Fprintf(&b, "-- database state: %s   schema: %s\n", d.State, d.Schema)
	b.WriteString("--\n-- Read the changes, correct or remove the ones that should not run as they are written,\n")
	b.WriteString("-- and give the file to the migrate command. A change of class destructive loses data and is\n")
	b.WriteString("-- a comment: remove the two dashes before its statements to run it.\n")
	if d.Engine == string(ds.MySQL) {
		b.WriteString("-- MySQL does not roll back changes of tables: a failure leaves the earlier statements done.\n")
	} else {
		b.WriteString("-- The file runs as one transaction: when a statement fails, nothing is changed.\n")
	}
	for _, n := range d.Notes {
		b.WriteString("-- note: " + strings.ReplaceAll(n, "\n", " ") + "\n")
	}
	write := func(mark string, stmts []string) {
		for _, s := range stmts {
			b.WriteString("\n-- " + mark + "\n" + s + ";\n")
		}
	}
	write("setting", d.Before)
	for i, s := range d.Steps {
		fmt.Fprintf(&b, "\n-- change %d/%d  id %s  class %s\n-- %s\n", i+1, len(d.Steps), s.ID, s.Class, s.Text)
		if s.Reason != "" {
			b.WriteString("-- reason: " + s.Reason + "\n")
		}
		if s.Rename != "" {
			b.WriteString("-- hint: looks like a rename of " + s.Rename + "; write the rename by hand to keep the data\n")
		}
		for _, stmt := range s.SQL {
			if s.Off {
				b.WriteString("-- " + strings.ReplaceAll(stmt, "\n", "\n-- ") + ";\n")
			} else {
				b.WriteString(stmt + ";\n")
			}
		}
	}
	write("check: must give no rows", d.Verify)
	write("setting", d.After)
	return b.String()
}

// statement to jedno polecenie pliku migracji z rodzajem, który nadał mu komentarz przed nim
type statement struct {
	sql, kind string
}

// splitMigration tnie tekst na polecenia przy średnikach, które nie stoją w tekście, nazwie ani komentarzu.
// Komentarz „-- setting” albo „-- check:” przed poleceniem nadaje mu rodzaj; inne komentarze nic nie znaczą.
func splitMigration(text string) []statement {
	var out []statement
	var cur strings.Builder
	kind := ""
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, statement{sql: s, kind: kind})
		}
		cur.Reset()
		kind = ""
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '-' && i+1 < len(text) && text[i+1] == '-':
			end := strings.IndexByte(text[i:], '\n')
			if end < 0 {
				end = len(text) - i
			}
			note := strings.TrimSpace(text[i+2 : i+end])
			if strings.TrimSpace(cur.String()) == "" {
				switch {
				case note == "setting":
					kind = ddl.Pragma
				case strings.HasPrefix(note, "check:"):
					kind = ddl.Verify
				}
			}
			i += end - 1
		case c == '/' && i+1 < len(text) && text[i+1] == '*':
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				i = len(text)
			} else {
				i += end + 3
			}
		case c == '\'' || c == '"' || c == '`':
			j := i + 1
			for j < len(text) {
				if text[j] == c {
					if j+1 < len(text) && text[j+1] == c {
						j += 2
						continue
					}
					break
				}
				j++
			}
			if j >= len(text) {
				j = len(text) - 1
			}
			cur.WriteString(text[i : j+1])
			i = j
		case c == ';':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

// Migrate runs a migration file on the database and compares the database with the schema again; the result
// is what still differs. The file must be the one Difference.Migration wrote for this state of the database
// and of the schema (a person may have edited its statements); otherwise the error has the code
// migration.stale and nothing runs. Statements run in the order of the file, in one transaction where the
// engine has them.
func Migrate(ctx context.Context, db *sql.DB, s *schema.Schema, engine, text string) (*Difference, error) {
	head, rest, _ := strings.Cut(text, "\n")
	if !strings.HasPrefix(head, migrationHead) {
		return nil, &Error{Code: ErrNotMigration, Msg: "the file does not start with \"" + strings.TrimSpace(migrationHead) + "\""}
	}
	state, _, _ := strings.Cut(rest, "\n")
	fields := strings.Fields(strings.TrimPrefix(state, "-- database state:"))
	if !strings.HasPrefix(state, "-- database state:") || len(fields) != 3 || fields[1] != "schema:" {
		return nil, &Error{Code: ErrNotMigration, Msg: "the second line does not give the state of the database and of the schema"}
	}
	now, err := Compare(ctx, db, s, engine)
	if err != nil {
		return nil, err
	}
	if now.State != fields[0] {
		return nil, &Error{Code: ErrStale, Msg: "the database changed since the file was written; start the program to write the file again"}
	}
	if now.Schema != fields[2] {
		return nil, &Error{Code: ErrStale, Msg: "the schema changed since the file was written; start the program to write the file again"}
	}
	e, _ := ds.ParseEngine(strings.ToLower(engine))
	sc := &ddl.Script{Engine: e}
	stmts := splitMigration(text)
	// ustawienia połączenia stoją poza transakcją: te przed pierwszym zwykłym poleceniem przed nią, reszta po niej
	first, last := len(stmts), -1
	for i, st := range stmts {
		if st.kind != ddl.Pragma {
			if first == len(stmts) {
				first = i
			}
			last = i
		}
	}
	if last < 0 {
		return now, nil // sam nagłówek i komentarze: nie ma czego wykonać
	}
	for i, st := range stmts {
		if i == first && e != ds.MySQL {
			sc.Statements = append(sc.Statements, ddl.Statement{SQL: "BEGIN", Kind: ddl.Begin})
		}
		kind := st.kind
		if kind == ddl.Pragma && i > first && i < last {
			kind = ddl.Plain
		}
		sc.Statements = append(sc.Statements, ddl.Statement{SQL: st.sql, Kind: kind})
		if i == last && e != ds.MySQL {
			sc.Statements = append(sc.Statements, ddl.Statement{SQL: "COMMIT", Kind: ddl.Commit})
		}
	}
	if err := livedb.ApplyDB(ctx, db, sc); err != nil {
		return nil, &Error{Code: ErrFailed, Msg: err.Error()}
	}
	return Compare(ctx, db, s, engine)
}

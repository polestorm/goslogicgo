package sqldb

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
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
	// Step is the ID of the change whose statement failed, when the failure belongs to one.
	Step string
}

// Error returns the code and the message.
func (e *Error) Error() string { return e.Code + ": " + e.Msg }

// Step is one change of a migration: what differs, and the statements that make the change.
type Step struct {
	// ID names the change; the same difference gets the same ID in every run.
	ID string
	// Class is "safe", "data" (the change may fail on the rows the table has) or "destructive" (it loses data).
	Class string
	// Title says the change in words, for a person: "new column Phone in Customers".
	Title string
	// Code is the code of the change ("change.column-add"); Table and Object name what it is about, Object
	// being the column, the index or the description of a key or condition, and empty for a whole table.
	Code, Table, Object string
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

// sum shortens a text to a fingerprint that fits in the line of a heading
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
		fmt.Fprintf(&b, "\n-- change %d/%d  id %s  class %s\n-- %s\n-- %s\n", i+1, len(d.Steps), s.ID, s.Class, s.Title,
			strings.TrimPrefix(s.Text, s.Class+" "))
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

// statement is one statement of a migration file with the kind given to it by the comment before it
type statement struct {
	sql, kind string
	step      string // the identifier of the change under whose heading the statement stands
}

// stepHead reads the heading of a change "change 1/3  id a6717b0  class safe" (without the dashes of the comment)
func stepHead(note string) (id, class string, ok bool) {
	f := strings.Fields(note)
	if len(f) != 6 || f[0] != "change" || f[2] != "id" || f[4] != "class" {
		return "", "", false
	}
	return f[3], f[5], true
}

// splitMigration cuts the text into statements at the semicolons that do not stand in a text, a name or a comment.
// A comment "-- setting" or "-- check:" before a statement gives it a kind; other comments mean nothing.
func splitMigration(text string) []statement {
	// MySQL reads the character after a backslash in a text literally ('a\'b'); the other engines do not. The engine stands in
	// the first line of the file: "-- slogic migration: name (mysql), …".
	head, _, _ := strings.Cut(text, "\n")
	backslash := strings.Contains(head, "(mysql)")
	var out []statement
	var cur strings.Builder
	kind, step := "", ""
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, statement{sql: s, kind: kind, step: step})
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
					kind, step = ddl.Pragma, ""
				case strings.HasPrefix(note, "check:"):
					kind, step = ddl.Verify, ""
				default:
					if id, _, ok := stepHead(note); ok {
						step = id
					}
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
				if backslash && c != '`' && text[j] == '\\' {
					j += 2
					continue
				}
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

// ReadMigration reads the changes of a migration file as a person left it: for every change its ID, class,
// title, text and reason from the comments, and in SQL the statements that will run. Off says that none will:
// the statements of the change are still comments, or were removed.
func ReadMigration(text string) []Step {
	var out []Step
	at := map[string]int{}
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		id, class, ok := stepHead(strings.TrimSpace(strings.TrimPrefix(lines[i], "--")))
		if !ok || !strings.HasPrefix(lines[i], "--") {
			continue
		}
		st := Step{ID: id, Class: class, Off: true}
		for n := 0; i+1 < len(lines) && strings.HasPrefix(lines[i+1], "-- "); n++ {
			note := strings.TrimPrefix(lines[i+1], "-- ")
			if _, _, next := stepHead(note); next || n > 4 {
				break
			}
			switch {
			case strings.HasPrefix(note, "reason: "):
				st.Reason = strings.TrimPrefix(note, "reason: ")
			case strings.HasPrefix(note, "hint: "):
			case n == 0:
				st.Title = note
			case n == 1 && strings.HasPrefix(note, "change."):
				st.Text = class + " " + note
				st.Code, _, _ = strings.Cut(note, " ")
			default:
				n = 5 // from here on there are statements that are already commented out
				continue
			}
			i++
		}
		at[id] = len(out)
		out = append(out, st)
	}
	for _, s := range splitMigration(text) {
		if i, ok := at[s.step]; ok && s.step != "" {
			out[i].SQL = append(out[i].SQL, s.sql)
			out[i].Off = false
		}
	}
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
	// settings of the connection stand outside the transaction: those before the first ordinary statement before it,
	// the rest after it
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
		return now, nil // only a heading and comments: there is nothing to run
	}
	from := map[int]statement{} // the number of the statement in the script -> the statement of the file
	for i, st := range stmts {
		if i == first && e != ds.MySQL {
			sc.Statements = append(sc.Statements, ddl.Statement{SQL: "BEGIN", Kind: ddl.Begin})
		}
		from[len(sc.Statements)] = st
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
		out := &Error{Code: ErrFailed, Msg: err.Error()}
		var le *livedb.Error
		if errors.As(err, &le) {
			if st, ok := from[le.Statement]; ok && st.step != "" {
				why := le.Message
				if le.Err != nil {
					why = le.Err.Error()
				}
				out.Step, out.Msg = st.step, "the change "+st.step+" failed: "+why
				for _, s := range ReadMigration(text) {
					if s.ID == st.step && s.Title != "" {
						out.Msg = "the change " + st.step + " (" + s.Title + ") failed: " + why
					}
				}
			}
		}
		return nil, out
	}
	return Compare(ctx, db, s, engine)
}

package program

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/sqldb"
)

// What a build does with a database whose tables differ from the schema of the program (Program.Schema).
const (
	// SchemaStop writes the changes to MigrationFile in the directory of the program and does not start it:
	// a person reads the file and runs it with Program.Migrate, or changes the schema.
	SchemaStop = ""
	// SchemaIgnore starts the program on the database as it is, with a warning that lists the changes.
	SchemaIgnore = "ignore"
	// SchemaApply makes the changes that lose no data and starts the program; changes that lose data are
	// left out, with a warning.
	SchemaApply = "apply"
)

// MigrationFile is the name of the file with the changes, in the directory of the program.
const MigrationFile = "migration.sql"

// MigrationsDir is the directory, inside the directory of the program, that keeps every migration that was
// run: the file as it ran, with the time and the number of changes made in its heading.
const MigrationsDir = "migrations"

// keep saves the file of changes that was run in the directory of the history (ADR 0001 point 165). The name carries
// the date, the time and the database; a second file of the same minute gets a number.
func keep(dir, name, text string, made, of int, now time.Time) error {
	head, rest, _ := strings.Cut(text, "\n")
	state, rest, _ := strings.Cut(rest, "\n")
	text = fmt.Sprintf("%s\n%s\n-- done: %s, %d of %d changes made\n%s", head, state, now.Format("2006-01-02 15:04"), made, of, rest)
	safe := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == ' ' {
			return '_'
		}
		return r
	}, name)
	folder := filepath.Join(dir, MigrationsDir)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for n := 1; ; n++ {
		file := now.Format("2006-01-02_1504") + "_" + safe
		if n > 1 {
			file += fmt.Sprintf("-%d", n)
		}
		f, err := os.OpenFile(filepath.Join(folder, file+".sql"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) && n < 1000 {
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.WriteString(text)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return err
	}
}

// SchemaError is the error of a build that stopped because the database differs from the schema.
type SchemaError struct {
	Database string            // the name of the database
	File     string            // the path of the file with the changes
	Found    *sqldb.Difference // what differs
}

// Error lists the changes and says where the file is.
func (e *SchemaError) Error() string {
	return fmt.Sprintf("the database %s differs from the schema of the program (%d changes):\n  %s\nthe statements that make them are in %s: read the file and run it with \"migrate\", or change the schema; \"-schema apply\" makes the changes that lose no data without asking, \"-schema ignore\" starts the program on the database as it is",
		e.Database, len(e.Found.Steps), strings.Join(e.Found.Changes, "\n  "), e.File)
}

// settle decides what to do with a difference between the database and the schema (ADR 0001 point 164)
func (p *Program) settle(db *sql.DB, loaded *check.Loaded, engine, name string, found *sqldb.Difference) error {
	path := filepath.Join(p.Dir, MigrationFile)
	log := func(format string, args ...any) {
		if p.Log != nil {
			p.Log(fmt.Sprintf(format, args...))
		}
	}
	if found == nil || len(found.Steps) == 0 {
		// a file of changes that no longer changes anything disappears; we do not touch somebody else's file of this name
		if old, err := os.ReadFile(path); err == nil && strings.HasPrefix(string(old), "-- slogic migration: ") {
			os.Remove(path)
		}
		return nil
	}
	if p.Schema == SchemaApply {
		text := found.Migration(name)
		left, err := sqldb.Migrate(context.Background(), db, loaded.Schema, engine, text)
		if err != nil {
			return fmt.Errorf("the database %s: %v", name, err)
		}
		if made := len(found.Steps) - len(left.Steps); made > 0 {
			if err := keep(p.Dir, name, text, made, len(found.Steps), time.Now()); err != nil {
				log("warning: the changes were made, and their file cannot be kept in %s: %v", MigrationsDir, err)
			}
		}
		log("the database %s differed from the schema: made %d of %d changes", name, len(found.Steps)-len(left.Steps), len(found.Steps))
		if found = left; len(found.Steps) == 0 {
			return nil
		}
	}
	if p.Schema == SchemaApply || p.Schema == SchemaIgnore {
		log("warning: the database %s differs from the schema of the program (%d changes), and the program runs on it as it is:\n  %s",
			name, len(found.Steps), strings.Join(found.Changes, "\n  "))
		return nil
	}
	// the file for the same state of the database and the schema stays: somebody may already have corrected its statements
	text := found.Migration(name)
	old, _ := os.ReadFile(path)
	if !sameState(string(old), text) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return fmt.Errorf("the database %s differs from the schema, and the file with the changes cannot be written: %v", name, err)
		}
	}
	return &SchemaError{Database: name, File: path, Found: found}
}

// sameState: both texts have the same second line, so they describe the same state of the database and the schema
func sameState(a, b string) bool {
	line := func(s string) string {
		_, rest, _ := strings.Cut(s, "\n")
		l, _, _ := strings.Cut(rest, "\n")
		return l
	}
	return a != "" && line(a) == line(b)
}

// Migrate runs MigrationFile of the directory on the database of the program and compares the database with
// the schema again. made is the number of changes that are gone; left is what still differs. When nothing
// differs any more the file is removed; otherwise it is written again for the new state. The file as it ran
// is kept in MigrationsDir.
func (p *Program) Migrate() (made int, left *sqldb.Difference, err error) {
	loaded, problems, err := check.Load(os.DirFS(p.Dir), check.Options{Forms: sformbind.Read, Libraries: p.Libraries})
	if err != nil {
		return 0, nil, err
	}
	for _, problem := range problems {
		if !problem.Warning {
			return 0, nil, fmt.Errorf("the program in %s has errors: %s", p.Dir, problem.String())
		}
	}
	if loaded.Schema == nil {
		return 0, nil, fmt.Errorf("the program in %s has no schema", p.Dir)
	}
	path := filepath.Join(p.Dir, MigrationFile)
	text, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, fmt.Errorf("no %s in %s: start the program, and it writes the file when the database differs from the schema", MigrationFile, p.Dir)
	}
	// the database opened without settling the differences: that is what this command does
	mode, log := p.Schema, p.Log
	p.Schema, p.Log = SchemaIgnore, nil
	defer func() { p.Schema, p.Log = mode, log }()
	engine := loaded.Schema.Dialect
	var db *sql.DB
	if engine == "sqlite" {
		db, _, _, err = open(p.Dir, loaded)
	} else {
		db, err = p.openServer(loaded)
	}
	if err != nil {
		return 0, nil, err
	}
	defer db.Close()
	ctx := context.Background()
	before, err := sqldb.Compare(ctx, db, loaded.Schema, engine)
	if err != nil {
		return 0, nil, err
	}
	left, err = sqldb.Migrate(ctx, db, loaded.Schema, engine, string(text))
	if err != nil {
		return 0, nil, err
	}
	head, _, _ := strings.Cut(string(text), "\n")
	name := strings.TrimPrefix(head, "-- slogic migration: ")
	if i := strings.LastIndex(name, " ("); i >= 0 {
		name = name[:i]
	}
	made = len(before.Steps) - len(left.Steps)
	if made > 0 {
		if err := keep(p.Dir, name, string(text), made, len(before.Steps), time.Now()); err != nil {
			return made, left, fmt.Errorf("the changes were made, and their file cannot be kept in %s: %v", MigrationsDir, err)
		}
	}
	if len(left.Steps) == 0 {
		os.Remove(path)
	} else {
		if err := os.WriteFile(path, []byte(left.Migration(name)), 0o644); err != nil {
			return 0, left, err
		}
	}
	return made, left, nil
}

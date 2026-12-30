// Package program builds the web application of a slogic program with its database: a SQLite file, or a MySQL
// or PostgreSQL server named by the connection file of the program. The slrun command and
// the studio share it, so that both run a program the same way. The SQLite driver lives in this module and
// not in the main one, which has no driver (ADR 0002, decision 2).
package program

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/deploy"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/sqldb"
	"github.com/polestorm/goslogicgo/syntax"
	"modernc.org/sqlite"
)

// LIKE in SQLite ignores the case only of the letters a–z; our own function like does it for every alphabet, so "ż"
// finds „Żywność” (ADR 0001 point 139). The third argument is the escape character from LIKE … ESCAPE, which the
// machine uses to look for a text typed by the user; the driver accepts one function per name, so the same one
// handles two and three arguments.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("like", -1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if len(args) != 2 && len(args) != 3 {
			return nil, fmt.Errorf("wrong number of arguments to function like()")
		}
		for _, a := range args {
			if a == nil {
				return nil, nil
			}
		}
		pattern, value := fmt.Sprint(textOf(args[0])), fmt.Sprint(textOf(args[1]))
		if len(args) == 2 {
			return sqldb.Like(pattern, value), nil
		}
		escape := []rune(fmt.Sprint(textOf(args[2])))
		if len(escape) != 1 {
			return nil, fmt.Errorf("ESCAPE expression must be a single character")
		}
		return sqldb.LikeEscape(pattern, value, escape[0]), nil
	})
}

func textOf(v driver.Value) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

// Program is a slogic program in a directory, ready to be built into a web application as often as its files
// change. The database is opened by the first build that needs it and stays open until Close.
type Program struct {
	Dir string
	// Lang is the language of the texts that come from the form library and from the machine, such as "en";
	// empty: the one that app.slogic names. It is one for all programs of the process: the last build decides about the messages of the machine.
	Lang  string
	Debug bool // show the debugging log in forms with a <debug> element
	// Trace, when set, receives every entry of the debugging log as data, of every window and with or
	// without Debug; several requests may call it at the same time.
	Trace func(sformbind.DebugEvent)
	Log   func(problem string) // receives the errors and warnings of a build; nil drops them
	// Schema says what a build does with a database whose tables differ from the schema of the program:
	// SchemaStop (the zero value), SchemaIgnore or SchemaApply.
	Schema string
	// RunMode is what the program read by the first successful build says about how to show it (runmode in
	// app.slogic): "browser", "window" or "server".
	RunMode string
	// Mode, when not empty, replaces what app.slogic says. Quit, when set, is called a few seconds after the
	// user closed the last page of a program that runs in the mode "window"; the tool ends the process there.
	Mode string
	Quit func()
	// Owner, when set, tells the browsers of a program that signs people in apart: it becomes sform.App.Owner
	// and returns a *sformbind.Session as the value. Sessions, when set, hears after every build whether the
	// program signs people in. Without Owner such a program runs, but nobody can sign in.
	Owner    func(r *http.Request) (key string, value any, ok bool)
	Sessions func(used bool)
	// EveryBrowser makes Owner tell browsers apart also in a program that signs nobody in: every browser then
	// has windows of its own, and Sessions always hears true. A tool that serves a program to many people at a
	// public address sets it; on the local machine it is not needed. The settings of the user stay shared.
	EveryBrowser bool
	// Settings, when not empty, is the directory where the program keeps what its users set up: answers
	// not to be asked again and the layout of tables.
	Settings string
	// QueryLimit, when positive, is the longest one query or statement of the program may take; a longer one is
	// interrupted and fails. Zero sets no limit.
	QueryLimit time.Duration
	// Servers lets the program connect to the MySQL or PostgreSQL server its connection file names. Without it
	// only programs on SQLite run: a tool that runs the programs of strangers must not open connections for
	// them. In a server database that has none of the tables of the schema the first build makes them and reads
	// seed.sql, as it does for a new SQLite file. KeyDir, when not empty, is where the key of the machine lives;
	// otherwise it is the directory slogic in the configuration directory of the user.
	Servers bool
	KeyDir  string
	// Libraries holds the libraries written in Go that programs may name in app.slogic; nil: none. A package
	// that was built with other versions of them does not start.
	Libraries *library.Set

	db      *sql.DB
	dbName  string // the name of the database for messages
	dbKind  string // the engine of the open database: a schema that changed its engine opens the database again
	settled string // the state of the database and the schema for which the differences are already settled
}

// Build checks the program and returns its application. A program with errors gives an error and no handler.
func (p *Program) Build() (http.Handler, error) {
	fsys := os.DirFS(p.Dir)
	loaded, problems, err := check.Load(fsys, check.Options{Forms: sformbind.Read, Libraries: p.Libraries})
	if err != nil {
		return nil, err
	}
	failed := false
	for _, problem := range problems {
		if p.Log != nil {
			p.Log(problem.String())
		}
		failed = failed || !problem.Warning
	}
	if failed {
		return nil, fmt.Errorf("the program in %s has errors", p.Dir)
	}
	if err := deploy.CheckLibraries(fsys, loaded.Libraries); err != nil {
		return nil, err
	}
	if p.RunMode == "" {
		p.RunMode = loaded.RunMode
	}
	opts := run.Options{Today: time.Now, Random: rand.Read}
	if loaded.Schema != nil {
		if loaded.Schema.Dialect != "sqlite" && !p.Servers {
			return nil, fmt.Errorf("this tool runs SQLite programs, and the schema is for %s", loaded.Schema.Dialect)
		}
		// the database stays the same between builds; a schema that has changed since the last build is compared with it
		// again (ADR 0001 point 164)
		if p.db != nil && p.dbKind != loaded.Schema.Dialect {
			// the schema changed its engine between builds: queries for the new engine must not go to the old database
			p.db.Close()
			p.db = nil
		}
		if p.db == nil {
			p.dbKind = loaded.Schema.Dialect
			if loaded.Schema.Dialect == "sqlite" {
				var found *sqldb.Difference
				if p.db, p.dbName, found, err = open(p.Dir, loaded); err == nil {
					if err = p.settle(p.db, loaded, "sqlite", p.dbName, found); err != nil {
						p.db.Close()
						p.db = nil
					}
				}
			} else {
				if loaded.Connection != nil {
					p.dbName = loaded.Connection.Base
				}
				p.db, err = p.openServer(loaded)
			}
			if err != nil {
				return nil, err
			}
			p.settled, _ = p.state(loaded)
		} else if now, found := p.state(loaded); found != nil && now != p.settled {
			if err := p.settle(p.db, loaded, loaded.Schema.Dialect, p.dbName, found); err != nil {
				return nil, err
			}
			p.settled, _ = p.state(loaded)
		}
		opts.Database = sqldb.NewLimited(p.db, p.QueryLimit)
	}
	var trace *sformbind.Debug
	if p.Debug || p.Trace != nil {
		trace = &sformbind.Debug{Now: time.Now, Dir: p.Dir, Sink: p.Trace, Quiet: !p.Debug}
	}
	app, err := sformbind.App(fsys, loaded, run.New(loaded, opts), p.Lang, trace)
	if err != nil {
		return nil, err
	}
	apart := loaded.Sessions || p.EveryBrowser
	if p.Sessions != nil {
		p.Sessions(apart)
	}
	if apart && p.Owner != nil {
		app.Owner = p.Owner
		if app.SettingsOwner == nil { // a program without signing in: shared settings, not separate ones for every cookie
			app.SettingsOwner = func(any) string { return "local" }
		}
	}
	if p.Settings != "" {
		app.Settings = sform.FileSettings(p.Settings)
	}
	mode := p.Mode
	if mode == "" {
		mode = loaded.RunMode
	}
	if mode == "window" && p.Quit != nil {
		app.LastPageClosed = func(any) { p.Quit() }
		// the cross of the application bar closes the window; the answer must get out before the process ends
		app.QuitCloses = true
		app.Quit = func(any) { time.Sleep(300 * time.Millisecond); p.Quit() }
	}
	return app.Handler(), nil
}

// Close closes the database, when a build opened one.
func (p *Program) Close() {
	if p.db != nil {
		p.db.Close()
		p.db = nil
	}
}

// state returns the fingerprint of the database and the schema, and how they differ; nil when the database cannot be read
func (p *Program) state(loaded *check.Loaded) (string, *sqldb.Difference) {
	found, err := sqldb.Compare(context.Background(), p.db, loaded.Schema, loaded.Schema.Dialect)
	if err != nil {
		return "", nil
	}
	return found.State + " " + found.Schema, found
}

// Open opens the database file the program names in app.slogic, inside dir, and creates its tables from the
// schema (and fills them from seed.sql) when the file is new. When that fails, the new file is removed, so that
// the next call tries again and reports the same error. An existing file is left as it is, also when its
// tables differ from the schema: what happens then is for Program.Build to say (Program.Schema), and Ensure
// gives the difference to other callers.
func Open(dir string, loaded *check.Loaded) (*sql.DB, error) {
	db, _, _, err := open(dir, loaded)
	return db, err
}

// open returns the database, the name of its file and how an existing file differs from the schema
func open(dir string, loaded *check.Loaded) (*sql.DB, string, *sqldb.Difference, error) {
	name := ""
	for _, u := range loaded.Units {
		for _, d := range u.Tree.Decls {
			if decl, ok := d.(*syntax.DatabaseDecl); ok && decl.Path != nil {
				for _, part := range decl.Path.Parts {
					name += part.Text
				}
			}
		}
	}
	if name == "" {
		return nil, "", nil, fmt.Errorf("app.slogic names no database file")
	}
	path := filepath.Join(dir, filepath.Base(name))
	_, statErr := os.Stat(path)
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, "", nil, err
	}
	db.SetMaxOpenConns(1) // one connection: the transactions of windows do not block each other on the file
	if statErr == nil {
		// an existing file stays as it is (an empty one gets its tables now); differences from the schema are a warning
		_, found, err := Ensure(db, dir, loaded, "sqlite", filepath.Base(path))
		if err != nil {
			db.Close()
			return nil, "", nil, err
		}
		return db, filepath.Base(path), found, nil
	}
	if err := Create(db, dir, loaded); err != nil {
		// a file created a moment ago and not finished disappears: otherwise the next opening would take it for a ready
		// database and start without data and without a message
		db.Close()
		for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
			os.Remove(path + suffix)
		}
		return nil, "", nil, err
	}
	return db, filepath.Base(path), &sqldb.Difference{}, nil
}

// Create makes the tables of the schema and fills them from seed.sql, when the program has one (see Seed).
func Create(db *sql.DB, dir string, loaded *check.Loaded) error {
	return CreateFor(db, dir, loaded, "sqlite")
}

// CreateFor is Create for the engine "sqlite", "mysql" or "postgresql".
func CreateFor(db *sql.DB, dir string, loaded *check.Loaded, engine string) error {
	for _, stmt := range sqldb.Create(loaded.Schema, engine) {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	text, err := os.ReadFile(filepath.Join(dir, "seed.sql"))
	if err != nil {
		return nil
	}
	return seed(db, string(text), engine, loaded.Schema)
}

// WithFonts serves the font files of the binding at /fonts/ and everything else from the application.
func WithFonts(app http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/fonts/", http.FileServerFS(sformbind.Fonts))
	mux.Handle("/", app)
	return mux
}

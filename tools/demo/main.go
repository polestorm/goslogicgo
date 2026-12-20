// Command demo serves a slogic program with a SQLite database as a web application.
//
//	demo [-addr HOST:PORT] [-watch] [-debug] DIR
//
// The database file is the one app.slogic names, inside DIR. A file that does not exist yet is created from
// the schema file and filled from seed.sql, when DIR has one. The SQLite driver lives here and not in the
// main module, which has no driver (ADR 0002, decision 2).
package main

import (
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/sqldb"
	"github.com/polestorm/goslogicgo/syntax"
	"modernc.org/sqlite"
)

// LIKE w SQLite zrównuje wielkość tylko liter a–z; własna funkcja like robi to dla każdego alfabetu,
// więc „ż” znajduje „Żywność” (ADR 0001 pkt 139).
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("like", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if args[0] == nil || args[1] == nil {
			return nil, nil
		}
		return sqldb.Like(fmt.Sprint(textOf(args[0])), fmt.Sprint(textOf(args[1]))), nil
	})
}

func textOf(v driver.Value) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8770", "address to listen on")
	watch := flag.Bool("watch", false, "read the program again when its files change")
	debug := flag.Bool("debug", false, "show the debugging log in forms with a <debug> element")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: demo [-addr HOST:PORT] [-watch] [-debug] DIR")
		os.Exit(2)
	}
	if err := serve(flag.Arg(0), *addr, *watch, *debug); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(dir, addr string, watch, debug bool) error {
	fsys := os.DirFS(dir)
	var db *sql.DB
	defer func() {
		if db != nil {
			db.Close()
		}
	}()
	var trace *sformbind.Debug
	if debug {
		trace = &sformbind.Debug{Now: time.Now, Dir: dir}
	}
	build := func() (http.Handler, error) {
		loaded, problems, err := check.Load(fsys, check.Options{Forms: sformbind.Read})
		if err != nil {
			return nil, err
		}
		failed := false
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p.String())
			failed = failed || !p.Warning
		}
		if failed {
			return nil, fmt.Errorf("the program in %s has errors", dir)
		}
		opts := run.Options{Today: time.Now, Random: rand.Read}
		if loaded.Schema != nil {
			if loaded.Schema.Dialect != "sqlite" {
				return nil, fmt.Errorf("demo runs SQLite programs, and the schema is for %s", loaded.Schema.Dialect)
			}
			// baza zostaje ta sama między budowami: zmiana pliku schematu nie zmienia istniejącej bazy
			if db == nil {
				if db, err = open(dir, loaded); err != nil {
					return nil, err
				}
			}
			opts.Database = sqldb.New(db)
		}
		app, err := sformbind.App(fsys, loaded, run.New(loaded, opts), "pl", trace)
		if err != nil {
			return nil, err
		}
		return app.Handler(), nil
	}
	var handler http.Handler
	var err error
	if watch {
		var w *sformbind.Watcher[http.Handler]
		if w, err = sformbind.NewWatcher(fsys, build, func(line string) { fmt.Fprintln(os.Stderr, line) }); err == nil {
			go w.Run(500 * time.Millisecond)
			go restartOnRebuild()
			handler = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { w.Current().ServeHTTP(rw, r) })
		}
	} else {
		handler, err = build()
	}
	if err != nil {
		return err
	}
	fmt.Printf("http://%s/\n", addr)
	return http.ListenAndServe(addr, withFonts(handler))
}

// open opens the database file of the program and creates its tables when the file is new.
func open(dir string, loaded *check.Loaded) (*sql.DB, error) {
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
		return nil, fmt.Errorf("app.slogic names no database file")
	}
	path := filepath.Join(dir, filepath.Base(name))
	_, statErr := os.Stat(path)
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // jedno połączenie: transakcje okien nie blokują się nawzajem na pliku
	if statErr == nil {
		return db, nil
	}
	if err := create(db, dir, loaded); err != nil {
		return nil, err
	}
	return db, nil
}

// create makes the tables of the schema and runs seed.sql, when the program has one.
func create(db *sql.DB, dir string, loaded *check.Loaded) error {
	for _, stmt := range sqldb.CreateSQLite(loaded.Schema) {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("%s: %w", stmt, err)
		}
	}
	seed, err := os.ReadFile(filepath.Join(dir, "seed.sql"))
	if err != nil {
		return nil
	}
	for _, stmt := range strings.Split(string(seed), ";\n") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("seed.sql: %s: %w", strings.TrimSpace(stmt), err)
		}
	}
	return nil
}

// withFonts serves the font files of the binding at /fonts/ and everything else from the application.
func withFonts(app http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/fonts/", http.FileServerFS(sformbind.Fonts))
	mux.Handle("/", app)
	return mux
}

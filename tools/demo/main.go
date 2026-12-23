// Command demo serves a slogic program with a SQLite database as a web application.
//
//	demo [-addr HOST:PORT] [-runmode MODE] [-schema stop|ignore|apply] [-watch] [-debug] DIR
//	demo migrate DIR
//
// A database whose tables differ from the schema stops the start: the changes are written to migration.sql in
// DIR, and "demo migrate DIR" runs that file once a person has read it. -schema ignore starts the program on
// the database as it is; -schema apply makes the changes that lose no data without asking.
//
// The database file is the one app.slogic names, inside DIR. A file that does not exist yet is created from
// the schema file and filled from seed.sql, when DIR has one.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/tools/demo/program"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8770", "address to listen on")
	watch := flag.Bool("watch", false, "read the program again when its files change")
	mode := flag.String("runmode", "", "how to show the program: browser, window or server; app.slogic says it otherwise")
	debug := flag.Bool("debug", false, "show the debugging log in forms with a <debug> element")
	schema := flag.String("schema", "stop", "a database that differs from the schema: stop (write migration.sql), ignore, or apply the changes that lose no data")
	flag.Parse()
	if flag.NArg() == 2 && flag.Arg(0) == "migrate" {
		if err := migrate(flag.Arg(1)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	modes := map[string]string{"stop": program.SchemaStop, "ignore": program.SchemaIgnore, "apply": program.SchemaApply}
	onDiff, known := modes[*schema]
	if flag.NArg() != 1 || *mode != "" && !validRunMode(*mode) || !known {
		fmt.Fprintln(os.Stderr, "usage: demo [-addr HOST:PORT] [-runmode browser|window|server] [-schema stop|ignore|apply] [-watch] [-debug] DIR\n       demo migrate DIR")
		os.Exit(2)
	}
	if err := serve(flag.Arg(0), *addr, *mode, onDiff, *watch, *debug); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// migrate wykonuje plik zmian katalogu i mówi, co zostało
func migrate(dir string) error {
	p := &program.Program{Dir: dir, Servers: true}
	made, left, err := p.Migrate()
	if err != nil {
		return err
	}
	if len(left.Steps) == 0 {
		fmt.Printf("made %d changes; the database matches the schema\n", made)
		return nil
	}
	fmt.Printf("made %d changes; %d are left, written to %s:\n", made, len(left.Steps), program.MigrationFile)
	for _, c := range left.Changes {
		fmt.Println("  " + c)
	}
	return nil
}

func serve(dir, addr, mode, schema string, watch, debug bool) error {
	log := func(line string) { fmt.Fprintln(os.Stderr, line) }
	p := &program.Program{Dir: dir, Debug: debug, Log: log, Mode: mode, Schema: schema, Quit: quit, Settings: settingsDir(dir), Servers: true}
	store := program.NewSessions("/")
	p.Owner, p.Sessions = store.Owner, store.Use
	defer p.Close()
	var handler http.Handler
	var err error
	shown := ""
	if watch {
		var w *sformbind.Watcher[http.Handler]
		if w, err = sformbind.NewWatcher(os.DirFS(dir), p.Build, log); err == nil {
			shown = p.RunMode // przed startem obserwatora: jego budowania biegną już obok
			go w.Run(500 * time.Millisecond)
			go restartOnRebuild()
			handler = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { w.Current().ServeHTTP(rw, r) })
		}
	} else {
		handler, err = p.Build()
		shown = p.RunMode
	}
	if err != nil {
		return err
	}
	if mode == "" {
		mode = shown
	}
	return listenAndShow(addr, mode, dir, store.Wrap(program.WithFonts(handler)))
}

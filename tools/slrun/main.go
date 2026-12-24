// Command slrun runs a slogic program with its database as a web application: in a window, in the browser or as
// a server. It is the one file a person who uses programs written in slogic needs.
//
//	slrun [-addr HOST:PORT] [-runmode MODE] [-schema stop|ignore|apply] [-watch] [-debug] [DIR]
//	slrun migrate DIR
//
// Without DIR it runs the program in its own directory, and when there is none, the programs in the
// directories next to it: one is started at once, several are offered in a list. A server (-runmode server)
// needs DIR: one process serves one program.
//
// Without -addr a program shown on the same machine takes the first free port from 8770 on, so several run
// side by side; a server listens exactly where it was told.
//
// A database whose tables differ from the schema stops the start: the changes are written to migration.sql in
// DIR, and "slrun migrate DIR" runs that file once a person has read it. -schema ignore starts the program on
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
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8770", "address to listen on")
	watch := flag.Bool("watch", false, "read the program again when its files change")
	mode := flag.String("runmode", "", "how to show the program: browser, window or server; app.slogic says it otherwise")
	debug := flag.Bool("debug", false, "show the debugging log in forms with a <debug> element")
	schema := flag.String("schema", "stop", "a database that differs from the schema: stop (write migration.sql), ignore, or apply the changes that lose no data")
	flag.Parse()
	if flag.NArg() >= 1 && flag.Arg(0) == "migrate" {
		if flag.NArg() != 2 {
			usage()
		}
		if err := migrate(flag.Arg(1)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	modes := map[string]string{"stop": program.SchemaStop, "ignore": program.SchemaIgnore, "apply": program.SchemaApply}
	onDiff, known := modes[*schema]
	if flag.NArg() > 1 || *mode != "" && !validRunMode(*mode) || !known {
		usage()
	}
	// adres podany wprost jest dokładny; domyślny ustępuje następnym portom, gdy program nie jest serwerem
	exact := false
	flag.Visit(func(f *flag.Flag) { exact = exact || f.Name == "addr" })
	dir := flag.Arg(0)
	if dir == "" {
		if *mode == "server" {
			fmt.Fprintln(os.Stderr, "slrun: a server needs the directory of its program")
			usage()
		}
		var err error
		if dir, err = choose(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if dir == "" {
			return // program wybrany z listy działa już we własnym procesie
		}
	}
	if err := serve(dir, *addr, *mode, onDiff, *watch, *debug, !exact); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: slrun [-addr HOST:PORT] [-runmode browser|window|server] [-schema stop|ignore|apply] [-watch] [-debug] [DIR]\n       slrun migrate DIR")
	os.Exit(2)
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

func serve(dir, addr, mode, schema string, watch, debug, spare bool) error {
	log := func(line string) { fmt.Fprintln(os.Stderr, line) }
	p := &program.Program{Dir: dir, Debug: debug, Log: log, Mode: mode, Schema: schema, Quit: quit, Settings: settingsDir(dir), Servers: true}
	store := program.NewSessions("/")
	store.For(programKey(dir)) // programy pod jedną nazwą hosta nie wylogowują się nawzajem (pkt 173)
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
	return listenAndShow(addr, mode, dir, spare, store.Wrap(program.WithFonts(handler)))
}

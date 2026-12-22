// Command demo serves a slogic program with a SQLite database as a web application.
//
//	demo [-addr HOST:PORT] [-runmode MODE] [-watch] [-debug] DIR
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
	create := flag.Bool("create", false, "make the tables of the schema in a server database that has none of them")
	flag.Parse()
	if flag.NArg() != 1 || *mode != "" && !validRunMode(*mode) {
		fmt.Fprintln(os.Stderr, "usage: demo [-addr HOST:PORT] [-runmode browser|window|server] [-watch] [-debug] DIR")
		os.Exit(2)
	}
	if err := serve(flag.Arg(0), *addr, *mode, *watch, *debug, *create); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(dir, addr, mode string, watch, debug, create bool) error {
	log := func(line string) { fmt.Fprintln(os.Stderr, line) }
	p := &program.Program{Dir: dir, Debug: debug, Log: log, Mode: mode, Quit: quit, Settings: settingsDir(dir),
		Servers: true, CreateTables: create}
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

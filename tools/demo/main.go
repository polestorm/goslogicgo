// Command demo serves a slogic program with a SQLite database as a web application.
//
//	demo [-addr HOST:PORT] [-watch] [-debug] DIR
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
	log := func(line string) { fmt.Fprintln(os.Stderr, line) }
	p := &program.Program{Dir: dir, Debug: debug, Log: log}
	defer p.Close()
	var handler http.Handler
	var err error
	if watch {
		var w *sformbind.Watcher[http.Handler]
		if w, err = sformbind.NewWatcher(os.DirFS(dir), p.Build, log); err == nil {
			go w.Run(500 * time.Millisecond)
			go restartOnRebuild()
			handler = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { w.Current().ServeHTTP(rw, r) })
		}
	} else {
		handler, err = p.Build()
	}
	if err != nil {
		return err
	}
	fmt.Printf("http://%s/\n", addr)
	return http.ListenAndServe(addr, program.WithFonts(handler))
}

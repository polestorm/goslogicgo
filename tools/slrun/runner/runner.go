// Package runner is the program slrun: it runs slogic programs as web applications. An application whose programs
// use libraries written in Go is built from a main function of a few lines:
//
//	func main() { runner.Main(barcode.Library, sign.Library) }
//
// Its go.mod pins the versions of the libraries. Everything slrun does, it does as well; the documentation of the
// command is in tools/slrun.
package runner

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/polestorm/goslogicgo/cmd/slogic/command"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// libraries are the libraries the program was built with.
var libraries *library.Set

// Main runs the program with the libraries its scripts may name in app.slogic. It reads the command line and ends
// the process when the work is done or cannot be done. A library slogic cannot take is a mistake in the program that
// calls Main; it is reported at once.
func Main(libs ...library.Library) {
	set, err := library.NewSet(libs...)
	if err != nil {
		fmt.Fprintln(os.Stderr, "slrun:", err)
		os.Exit(1)
	}
	libraries = set
	if len(os.Args) > 1 && os.Args[1] == "check" {
		os.Exit(command.Check(os.Args[2:], sformbind.Read, libraries, os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "build" {
		os.Exit(command.Build(os.Args[2:], libraries, os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "describe" {
		os.Stdout.Write(libraries.Describe())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "embed" {
		// the output belongs to the editor: a library that prints something must not get between the lines of JSON
		out := os.Stdout
		os.Stdout = os.Stderr
		os.Exit(embed(os.Args[2:], libraries, os.Stdin, out, os.Stderr))
	}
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
	// an address given explicitly is exact; the default one gives way to the following ports when the program is not a server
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
			return // the program chosen from the list already runs in a process of its own
		}
	}
	if err := serve(dir, *addr, *mode, onDiff, *watch, *debug, !exact); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: slrun [-addr HOST:PORT] [-runmode browser|window|server] [-schema stop|ignore|apply] [-watch] [-debug] [DIR]\n       slrun migrate DIR\n       slrun check FILE|DIR...\n       slrun build [-os windows|macos|linux] [-connection FILE] [-o DIR] DIR\n       slrun describe\n       slrun embed [-base /PATH/] [-debug] DIR")
	os.Exit(2)
}

// migrate runs the file of changes of the directory and says what is left
func migrate(dir string) error {
	p := &program.Program{Dir: dir, Servers: true, Libraries: libraries}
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
	p := &program.Program{Dir: dir, Debug: debug, Log: log, Mode: mode, Schema: schema, Quit: quit, Settings: settingsDir(dir), Servers: true, Libraries: libraries}
	store := program.NewSessions("/")
	store.For(programKey(dir)) // programs under one host name do not sign each other out (point 173)
	p.Owner, p.Sessions = store.Owner, store.Use
	defer p.Close()
	var handler http.Handler
	var err error
	shown := ""
	if watch {
		var w *sformbind.Watcher[http.Handler]
		if w, err = sformbind.NewWatcher(os.DirFS(dir), p.Build, log); err == nil {
			shown = p.RunMode // before the watcher starts: its builds already run at the same time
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

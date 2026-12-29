//go:build sform

package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/sformbind"
)

// runProgram serves the program in a directory as a web application.
func runProgram(args []string) int {
	flags := flag.NewFlagSet("run", flag.ExitOnError)
	addr := flags.String("addr", "127.0.0.1:8770", "address to listen on")
	lang := flags.String("lang", "", "language of the texts of the form library and the machine, such as en; app.slogic says it otherwise")
	watch := flags.Bool("watch", false, "read the program again when its files change")
	modeFlag := flags.String("runmode", "", "how to show the program: browser, window or server; app.slogic says it otherwise")
	debugFlag := flags.Bool("debug", false, "show the debugging log in forms with a <debug> element")
	flags.Parse(args)
	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: slogic run [-addr HOST:PORT] [-lang LANG] [-runmode MODE] [-watch] [-debug] DIR")
		return 2
	}
	if *modeFlag != "" && !validRunMode(*modeFlag) {
		fmt.Fprintln(os.Stderr, "slogic run: -runmode is browser, window or server")
		return 2
	}
	declared := "" // tryb z app.slogic, z pierwszego udanego budowania
	dir := os.DirFS(flags.Arg(0))
	var trace *sformbind.Debug
	if *debugFlag {
		trace = &sformbind.Debug{Now: time.Now, Dir: flags.Arg(0)}
	}
	store := NewSessions("/")
	store.For(programKey(flags.Arg(0)))
	build := func() (http.Handler, error) {
		loaded, problems, err := check.Load(dir, check.Options{Forms: sformbind.Read})
		if err != nil {
			return nil, err
		}
		failed := false
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p.String())
			failed = failed || !p.Warning
		}
		if failed {
			return nil, fmt.Errorf("the program in %s has errors", flags.Arg(0))
		}
		if declared == "" {
			declared = loaded.RunMode
		}
		// zegar czyta polecenie, nie maszyna: maszyna dostaje datę z zewnątrz
		m := run.New(loaded, run.Options{Today: time.Now, Random: rand.Read})
		app, err := sformbind.App(dir, loaded, m, *lang, trace)
		if err != nil {
			return nil, err
		}
		// program, który loguje osoby, rozróżnia przeglądarki po sesji (pkt 150)
		store.Use(loaded.Sessions)
		if loaded.Sessions {
			app.Owner = store.Owner
		}
		if d := settingsDir(flags.Arg(0)); d != "" {
			// zgody „nie pokazuj więcej” i układ tabel przetrwają zamknięcie programu
			app.Settings = sform.FileSettings(d)
		}
		if *modeFlag == "window" || *modeFlag == "" && loaded.RunMode == "window" {
			// program biurkowy kończy się, gdy użytkownik zamknął jego ostatnie okno
			app.LastPageClosed = func(any) { quit() }
			// krzyżyk paska aplikacji zamyka okno; odpowiedź musi zdążyć wyjść, zanim proces się skończy
			app.QuitCloses = true
			app.Quit = func(any) { time.Sleep(300 * time.Millisecond); quit() }
		}
		return app.Handler(), nil
	}
	var handler http.Handler
	var err error
	mode := ""
	if *watch {
		var w *sformbind.Watcher[http.Handler]
		if w, err = sformbind.NewWatcher(dir, build, func(line string) { fmt.Fprintln(os.Stderr, line) }); err == nil {
			mode = declared // przed startem obserwatora: jego budowania biegną już obok
			go w.Run(500 * time.Millisecond)
			go restartOnRebuild()
			handler = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { w.Current().ServeHTTP(rw, r) })
		}
	} else {
		handler, err = build()
		mode = declared
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *modeFlag != "" {
		mode = *modeFlag
	}
	if mode == "" {
		mode = "browser"
	}
	exact := false
	flags.Visit(func(f *flag.Flag) { exact = exact || f.Name == "addr" })
	if err := listenAndShow(*addr, mode, flags.Arg(0), !exact, store.Wrap(withFonts(handler))); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// withFonts serves the font files of the binding at /fonts/ and everything else from the application.
func withFonts(app http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/fonts/", http.FileServerFS(sformbind.Fonts))
	mux.Handle("/", app)
	return mux
}

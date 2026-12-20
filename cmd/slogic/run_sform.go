//go:build sform

package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/sformbind"
)

// runProgram serves the program in a directory as a web application.
func runProgram(args []string) int {
	flags := flag.NewFlagSet("run", flag.ExitOnError)
	addr := flags.String("addr", "127.0.0.1:8770", "address to listen on")
	lang := flags.String("lang", "pl", "language of the texts of the form library")
	flags.Parse(args)
	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: slogic run [-addr HOST:PORT] [-lang LANG] DIR")
		return 2
	}
	dir := os.DirFS(flags.Arg(0))
	loaded, problems, err := check.Load(dir, check.Options{Forms: sformbind.Read})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	failed := false
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p.String())
		failed = failed || !p.Warning
	}
	if failed {
		return 1
	}
	// zegar czyta polecenie, nie maszyna: maszyna dostaje datę z zewnątrz
	m := run.New(loaded, run.Options{Today: time.Now, Random: rand.Read})
	app, err := sformbind.App(dir, loaded, m, *lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("http://%s/\n", *addr)
	if err := http.ListenAndServe(*addr, app.Handler()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

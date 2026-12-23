// Command slogic checks slogic source files and schema files (a file whose name ends in .sql is a schema file).
//
//	slogic check [-max-errors N] FILE|DIR...
//	slogic run [-addr HOST:PORT] DIR
//	slogic build [-os windows|macos|linux] [-connection FILE] [-o DIR] DIR
//
// A directory is checked as a whole program: names are compared with the schema file, windows with the form
// files. It prints every problem as file:line:col: code: message and exits with 1 when any file has one.
//
// run serves a program as a web application, without a database: programs with one are run by slrun
// (tools/slrun). build makes the package of a program for the person who will use it: the checked files of the
// program in DIR/dist and, with -os, the slrun of that system next to them. Both need a build with the form
// library (-tags sform).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "run" {
		os.Exit(runProgram(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "build" {
		os.Exit(buildProgram(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) < 2 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "usage: slogic check [-max-errors N] FILE|DIR...")
		os.Exit(2)
	}
	flags := flag.NewFlagSet("check", flag.ExitOnError)
	maxErrors := flags.Int("max-errors", syntax.DefaultMaxErrors, "errors reported for one file")
	flags.Parse(os.Args[2:])
	if flags.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: slogic check [-max-errors N] FILE|DIR...")
		os.Exit(2)
	}
	failed := false
	for _, name := range flags.Args() {
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			problems, err := check.Program(os.DirFS(name), check.Options{MaxErrors: *maxErrors, Forms: formReader})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				failed = true
			}
			for _, p := range problems {
				fmt.Println(filepath.Join(name, p.File) + ":" + p.Error.Error())
			}
			for _, p := range problems {
				failed = failed || !p.Warning // ostrzeżenie nie zmienia kodu wyjścia
			}
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			failed = true
			continue
		}
		var errs []*syntax.Error
		if strings.HasSuffix(strings.ToLower(name), ".sql") {
			_, errs = schema.Parse(src, schema.Options{MaxErrors: *maxErrors})
		} else {
			_, errs = syntax.Parse(src, syntax.Options{MaxErrors: *maxErrors})
		}
		for _, e := range errs {
			fmt.Printf("%s:%v\n", name, e)
		}
		failed = failed || len(errs) > 0
	}
	if failed {
		os.Exit(1)
	}
}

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
//
// slogic has no libraries written in Go: a program that names one in app.slogic is checked and built with the slrun
// of its application (slrun check, slrun build).
package main

import (
	"fmt"
	"os"

	"github.com/polestorm/goslogicgo/cmd/slogic/command"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "run" {
		os.Exit(runProgram(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "build" {
		os.Exit(command.Build(os.Args[2:], nil, os.Stdout, os.Stderr))
	}
	if len(os.Args) < 2 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "usage: slogic check [-max-errors N] FILE|DIR...")
		os.Exit(2)
	}
	os.Exit(command.Check(os.Args[2:], formReader, nil, os.Stdout, os.Stderr))
}

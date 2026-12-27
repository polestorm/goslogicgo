// Command slrun runs a slogic program with its database as a web application: in a window, in the browser or as
// a server. It is the one file a person who uses programs written in slogic needs.
//
//	slrun [-addr HOST:PORT] [-runmode MODE] [-schema stop|ignore|apply] [-watch] [-debug] [DIR]
//	slrun migrate DIR
//	slrun check [-max-errors N] FILE|DIR...
//	slrun build [-os windows|macos|linux] [-connection FILE] [-o DIR] DIR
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
//
// check and build do what they do in slogic. An application whose programs use libraries written in Go builds an
// slrun of its own (package runner), and only that one can check, build and run them.
package main

import "github.com/polestorm/goslogicgo/tools/slrun/runner"

func main() { runner.Main() }

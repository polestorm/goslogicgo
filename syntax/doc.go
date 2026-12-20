// Package syntax reads slogic source files: it splits the text into tokens and builds the syntax tree.
//
// The package checks the shape of a file only. Names of form controls, tables, columns and functions, types
// and the contents of sql( … ) beyond its first word are checked by later stages, which work on the tree
// returned by [Parse].
//
// Every problem is reported as an [Error] with a stable code, an English message and the place in the file.
// A file that does not start like a slogic file is rejected with a single error, and the number of reported
// errors is bounded (see [Options]).
package syntax

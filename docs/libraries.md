# Libraries written in Go

A slogic program can call functions written in Go. The language stays general: a program gets only the
libraries its `app.slogic` names, and they are compiled into the file that runs it.

- **Libraries of slogic** join modules of the go*go family: `library barcode;` is enough. They are listed in
  [libraries/README.md](../libraries/README.md); the example is [examples/barcodes](../examples/barcodes).
- **`library sqlmeta;`** is built into slogic: it reads the structure of the database and needs nothing described here
  ([spec.md](spec.md), chapter 14).
- **Libraries of your own** are Go packages in a directory or a module, named with `from`. The example is
  [examples/labels](../examples/labels).

## A library

```go
var Library = library.Library{
	Name:    "label",
	Version: "v1.0.0",
	Functions: []library.Function{
		{Name: "draw", Params: []string{"text"}, Func: draw, Doc: "A picture of the label, as an SVG file."},
	},
}

func draw(text string) (library.File, error) { … }
```

- The slogic types follow from the Go signature; the table is in the documentation of package `library`. A pointer
  means a value that may be empty.
- A function gets its arguments only: not the database, the window or the person signed in. Several windows may call it
  at once.
- `*library.Refusal` is the error for data the user can correct. The user sees its text, or the translation in `Texts`.
  Any other error, and a panic, goes to the log as `run.library`.
- `Version` must change whenever a function may give another result. A library that wraps a Go module can take the version
  of that module: `library.ModuleVersion("github.com/polestorm/gobarcodego")`.

The code that joins a general Go module with slogic does not belong to that module, which knows nothing about slogic. For the
go*go family it is a directory in `libraries/`; otherwise it belongs to the application. A package written for slogic only
needs no layer: it exports `Library` itself.

## Compiling a library into a program

A line in `app.slogic` names a library of slogic or says where the Go package of another one is, and `slogic` does the rest:

```
library barcode;
library scale from "example.com/go/scale" version "v1.0.0";
library qms from "../go/qms";
binary "qms";
```

- A library of slogic has no `from` and no version: it comes in the version that belongs to this slogic. With `from` the same
  name means another library.
- `from` holds the path of a Go package with the version of its module, or a directory that starts with `./` or `../`,
  seen from the directory of the program and without a version. The directory belongs to a Go module (a `go.mod` in it or
  above it). The package exports `var Library library.Library`, whose `Name` is the name in the line.
- `binary` names the file that runs the program: `qms`, and `qms.exe` on Windows. Without it the file is called `slrun`. On
  macOS and Linux it needs another name than the directory of the program, because both stand side by side in the package.

```
slogic check DIR                        checks the program with its libraries
slogic compile DIR                      writes dist/run/qms for this machine and prints its path
slogic build -os windows,linux DIR      makes the packages, each with a file compiled for its system
```

The author needs the Go compiler. The source of slogic is the release from which the command `slogic` was built, and Go fetches it
by itself. A command built from a directory has no release; then `-source` or the variable `SLOGIC_SOURCE` names the directory with
the source. The person who uses the program needs neither. A program without libraries
needs no compiler.

When a library comes from a module, the checksums of the modules stay in `go.sum` next to `app.slogic`. Keep this file with the
program: the same version with another content is then refused. It does not travel in the package.

Compiling a library runs none of its code, but the compiled program does run it: name only libraries you trust.

## An slrun made by hand

The line of a library of your own may leave `from` out (`library label;`). The application then has a Go program of its own:

```go
package main

import (
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/tools/slrun/runner"
)

func main() { runner.Main(label.Library) }
```

It does everything `slrun` does. `go.mod` of the application pins the versions. Run in the directory of this program,
`go run github.com/polestorm/goslogicgo/tools/slrun/release` builds it for Windows, macOS and Linux. The program is checked
and packed with this file, because the plain `slogic` does not have the library:

```
slrun check DIR
slrun build -os windows -runner FILE DIR
```

`-runner` names the file built for that system; the plain `slrun` would refuse the package.

## For an editor

`slrun describe` writes the libraries of the file and the signatures of their functions as JSON. `library.FromDescription`
turns that into a set for `check.Options.Libraries`: an editor checks a program and completes calls without having the
libraries. The functions of such a set cannot be called.

`slrun embed [-base /PATH/] [-debug] [-lang en] DIR` (`-lang` replaces what `app.slogic` says) runs the program under the editor, which passes the requests for `/PATH/` on to it:

- It listens on a free port of `127.0.0.1` and opens nothing. The database works as in `slrun DIR`.
- Standard output holds one JSON object on a line. The editor must keep reading it. The first line says how the start went:
  `{"type":"ready","format":1,"url":"http://127.0.0.1:PORT/PATH/"}`, or
  `{"type":"error","format":1,"error":"…","problems":["…"],"schema":{"database":"…","file":"…","steps":1}}` and the exit code 1.
  `schema` is there when the database differs from the schema.
- Later lines are `{"type":"log","text":"…"}` and, with `-debug`, `{"type":"trace",…}`: the fields of `sformbind.DebugEvent`
  in lower case, with `error_file` and `error_line`, and the time with milliseconds.
- What a library prints goes to standard error.
- A changed file of the program is read within half a second, and at once when somebody opens `/PATH/`. A changed library needs
  a new `slogic compile` and a new start.
- The process ends when its standard input ends, so it does not outlive the editor.

## Versions in a package

`build` writes `libraries.txt` into the package: the libraries of the program and their versions. An `slrun` with another
version refuses to start the package and names both versions (`deploy.libraries`); build the package again after checking
the program with the new version. A directory without this file, where a program is being written, is not compared.

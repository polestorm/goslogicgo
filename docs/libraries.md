# Libraries written in Go

A slogic program can call functions written in Go. The language stays general: what one application needs (a barcode, a
signature, an archive) comes with that application's own `slrun`. The working example is
[examples/labels](../examples/labels) with [tools/slrun/labels](../tools/slrun/labels/main.go).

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

The code that joins a Go module with slogic belongs to the application or to a small module of its own, not to the wrapped
module, which knows nothing about slogic.

## An slrun with libraries

```go
package main

import (
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/tools/slrun/runner"
)

func main() { runner.Main(label.Library) }
```

It does everything `slrun` does. `go.mod` of the application pins the versions. Run in the directory of this program,
`go run github.com/polestorm/goslogicgo/tools/slrun/release` builds it for Windows, macOS and Linux.

## Working on a program

`app.slogic` names the library (`library label;`). The plain `slogic` does not have it, so the `slrun` of the application
checks, runs and packs the program:

```
slrun check DIR
slrun -watch DIR
slrun build -os windows -runner FILE DIR
```

`-runner` names the file built for that system; the plain `slrun` would refuse the package.

## Versions in a package

`build` writes `libraries.txt` into the package: the libraries of the program and their versions. An `slrun` with another
version refuses to start the package and names both versions (`deploy.libraries`); build the package again after checking
the program with the new version. A directory without this file, where a program is being written, is not compared.

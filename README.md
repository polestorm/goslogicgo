# goslogicgo

slogic is a small, statically typed scripting language for the logic of
[sform](https://github.com/polestorm/gosformgo) forms: event procedures, values the form asks the program for,
and reading and writing a database. Its types come from the form file and from the database schema, so a
misspelt control name or an unhandled empty field is a compile error. Pure Go, no cgo.

## Usage

```
go run ./cmd/slogic check examples/invoices
```

`slogic check [-max-errors N] FILE|DIR...` prints every problem as `file:line:col: code: message`. A directory is
checked as a whole program; a single `.slogic` or `.sql` file is checked for its syntax only. In Go these are
`check.Program`, `syntax.Parse` and `schema.Parse`.

Control names are compared with the form files when the command is built with the tag `sform`, which needs
[gosformgo](https://github.com/polestorm/gosformgo) next to this repository until it has a release
([docs/testing.md](docs/testing.md)).

## Status

Early: the language is designed, a program is checked as a whole, and the smallest example runs.

- Package `syntax` reads `.slogic` files, including the contents of `sql( … )`; package `schema` reads the schema
  file; package `check` compares a whole program directory with its schema: tables, columns, keys, windows and
  functions, and with the form files: controls, events and properties. It checks types, variables, rules and
  the results of functions and windows. Errors have stable codes ([docs/errors.md](docs/errors.md)). All
  programs under `examples/` pass.
- Programs run in a browser on SQLite: lists with search, record windows with save and delete, lookup fields, windows that
  open other windows and wait for their result, queries inside one transaction for an event. The examples
  `hello`, `calculator`, `contacts`, `holidays`, `issues`, `products` and `login` work ([examples/README.md](examples/README.md)). The
  machine counts its steps, so a program stops at the same place on every machine.
- Queries are written for SQLite, MySQL and PostgreSQL with every value as a parameter (package `sqltext`);
  the examples pass their tests on SQLite, on MySQL 9.6 and on PostgreSQL 19 ([docs/testing.md](docs/testing.md)).
  `tools/slrun` runs a program on a MySQL or PostgreSQL server named by its `connection.ini`; the password in
  that file is encrypted with a key of the machine on the first start (package `connection`).
- `slogic build` makes the package of a program for the person who will use it: the checked files of the
  program and, on request, `slrun`, the one file that runs them on Windows, macOS or Linux
  ([examples/README.md](examples/README.md)). How to install a program, run it as a server and keep copies of
  its database is in [docs/deployment.md](docs/deployment.md).
- A program can call functions written in Go that its application adds to its own `slrun`
  ([docs/libraries.md](docs/libraries.md), example `labels`).
- A database script written for SQLite, MySQL or PostgreSQL becomes a slogic schema (package `sqlimport`); what
  the schema cannot hold is skipped and reported in notes.
- Not there yet: rows that belong to a row of another grid.
- No release and no fuzzing campaign yet; see [docs/test-log.md](docs/test-log.md).

## Documentation

- [docs/spec.md](docs/spec.md): the language (in Polish), with links to the decisions in `docs/adr/`.
- [examples/](examples/): small programs, the largest is `invoices/`.
- `syntax.Vocab()`: the words, built-in functions, window events and properties of the language with
  descriptions, for editors that complete and explain code.
- [docs/libraries.md](docs/libraries.md): giving functions written in Go to scripts.
- [docs/errors.md](docs/errors.md): error codes. [docs/testing.md](docs/testing.md): what the tests check
  (in Polish).

slogic has no comparable projects to measure against, so there is no comparison table (ADR 0002).

## License

Apache License 2.0, see `LICENSE` and `NOTICE`.

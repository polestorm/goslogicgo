# goslogicgo

slogic is a small, statically typed scripting language for the logic of
[sform](https://github.com/polestorm/gosformgo) forms: event procedures, values the form asks the program for,
and reading and writing a database. Its types come from the form file and from the database schema, so a
misspelt control name or an unhandled empty field is an error before the program runs. Written from scratch in pure Go,
without cgo.

```
form [Contact] for @Contacts as $contact;

rules {
  [Phone].visible = [Kind] == "person";
}

before save {
  if [Name].isEmpty { fail [Name], "Enter the name"; }
}
```

## Why goslogicgo

A program with windows and a database usually needs a general language, a form library, a database layer and code that
joins them. slogic does the joining: a program is a directory with form files, a schema and scripts, and one file, `slrun`,
runs it in a browser on Windows, macOS or Linux.

- **Checked as a whole.** Names of controls, tables and columns, types, empty values and rules are compared with the forms and
  the schema. Every problem has a stable code and a place in the file.
- **One query, three engines.** `sql( … )` is part of the language. It is written for SQLite, MySQL and PostgreSQL, always with
  values as parameters.
- **Rules instead of event chains.** A rule says what a property equals; the machine counts it again when something it reads
  changes.
- **Repeatable.** The machine counts its steps and never looks at a clock, so a runaway script stops at the same place on every
  computer.
- **Closed by default.** A script reaches the form and its database only. Anything else comes from a library written in Go that
  the program names.

Where it is weaker, by design or for now:

- it is made for sform windows and databases, and is no general scripting language: no files, no network, no threads;
- a query keeps to what the three engines share;
- libraries written in Go are compiled in, so their author needs the Go compiler (the user of the program does not);
- rows that belong to a row of another grid are not supported;
- the language may still change in 0.x.

## Contents

- `syntax`, `schema`, `check`: reading scripts and schema files and checking a program; `form` is the model of a form;
- `run`, `sqltext`, `sqldb`: the machine, the text of queries for each engine, and the link to `database/sql`;
- `sformbind`: the link to gosformgo;
- `library` and [`libraries/`](libraries/README.md): functions written in Go for scripts, and the ones that come with slogic
  (barcodes);
- `sqlimport`: a schema made from a database script of SQLite, MySQL or PostgreSQL;
- `connection`, `deploy`: the file that names a database server, and the package of a program for its user;
- `cmd/slogic`: the command for authors; `tools/slrun`: the program that runs slogic programs, a separate module because it
  holds the database drivers.

## Usage

```
go install github.com/polestorm/goslogicgo/cmd/slogic@v0.2.0
slogic check examples/invoices
```

`slrun` runs programs with a database: `go install github.com/polestorm/goslogicgo/tools/slrun@v0.2.0`, then `slrun examples/contacts`.

`slogic check [-max-errors N] FILE|DIR...` prints every problem as `file:line:col: code: message`. A directory is
checked as a whole program; a single `.slogic` or `.sql` file is checked for its syntax only. In Go these are
`check.Program`, `syntax.Parse` and `schema.Parse`.

The forms are read by [gosformgo](https://github.com/polestorm/gosformgo). How to run the examples is in
[examples/README.md](examples/README.md), how to run the tests in [docs/testing.md](docs/testing.md).

`slogic build` makes the package of a program for the person who will use it: the checked files and, on request, the one file
that runs them on Windows, macOS or Linux. Installing a program, running it as a server and keeping copies of its database are
described in [docs/deployment.md](docs/deployment.md).

## Status

The current release is v0.2.0 (2026-12-31, [changes](docs/CHANGELOG.md)); the tags are signed. All examples run in a browser. CI tests every change of the code on Linux, macOS and
Windows. Not done yet from the [readiness criteria](docs/adr/0002-readiness-criteria.md): a
list of every rule of the language with its test, a systematic comparison of results between the engines, a snapshot of the public API
and measured speed.

The examples pass their tests on SQLite, MySQL 9.6 and PostgreSQL 19. Each of the seven fuzzers has run
for at least 24 core hours without a finding, 652 core hours in all, the longest run 8 hours by the clock; the eleven mistakes found
on the way are fixed. Commits, stations and findings are in [docs/test-log.md](docs/test-log.md).

## The test corpus

Everything the tests read is in the repository: the programs in [examples/](examples/README.md), the schema scripts of two sample
databases in `sqlimport/testdata`, and the inputs fuzzers have found in `testdata/fuzz`. Requirements are in
[requirements/](requirements/README.md); a test checks that every accepted one is named by a test.

## How the comparison was measured

Nothing is compared: there is no similar language to measure against (ADR 0002).

## Documentation

- [docs/spec.md](docs/spec.md): the language, with links to the decisions in `docs/adr/`;
- [docs/grammar.md](docs/grammar.md): the grammar in EBNF with syntax diagrams;
- [docs/types.md](docs/types.md): the types of the simple values as rules of inference;
- [examples/](examples/README.md): programs from `hello` to `invoices`;
- [docs/libraries.md](docs/libraries.md): libraries written in Go; [libraries/README.md](libraries/README.md): those of slogic;
- [docs/deployment.md](docs/deployment.md): giving a program to its users;
- [docs/errors.md](docs/errors.md): error codes; [docs/CHANGELOG.md](docs/CHANGELOG.md): changes;
- [docs/testing.md](docs/testing.md): what the tests check; [docs/provenance.md](docs/provenance.md): what the code is
  written from;
- `syntax.Vocab()`: the words, functions, events and properties of the language with descriptions, for editors.

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).

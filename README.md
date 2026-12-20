# goslogicgo

slogic is a small, statically typed scripting language for the logic of
[sform](https://github.com/polestorm/gosformgo) forms: event procedures, values the form asks the program for,
and reading and writing a database. Its types come from the form file and from the database schema, so a
misspelt control name or an unhandled empty field is a compile error. Pure Go, no cgo.

## Usage

```
go run ./cmd/slogic check examples/invoices/*.slogic examples/invoices/schema.sql
```

`slogic check [-max-errors N] FILE...` prints every problem as `file:line:col: code: message`. In Go the same
check is `syntax.Parse(src, syntax.Options{})`, which returns the syntax tree and the list of errors.

## Status

Early: the language is designed and the parser reads it, nothing runs yet.

- Package `syntax` reads `.slogic` files, including the contents of `sql( … )`, and reports errors with stable
  codes ([docs/errors.md](docs/errors.md)). Package `schema` reads the schema file. All files under `examples/`
  parse.
- Not there yet: checking names and types against the form file and the database schema, translating queries to
  the SQL of each engine, and running a program. The plan is in [docs/roadmap.md](docs/roadmap.md).
- No release and no fuzzing campaign yet; see [docs/test-log.md](docs/test-log.md).

## Documentation

- [docs/spec.md](docs/spec.md): the language (in Polish), with links to the decisions in `docs/adr/`.
- [examples/](examples/): small programs, the largest is `invoices/`.
- [docs/errors.md](docs/errors.md): error codes. [docs/testing.md](docs/testing.md): what the tests check
  (in Polish).

slogic has no comparable projects to measure against, so there is no comparison table (ADR 0002).

## License

Apache License 2.0, see `LICENSE` and `NOTICE`.

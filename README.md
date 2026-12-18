# goslogicgo

slogic is a small, statically typed scripting language for the logic of
[sform](https://github.com/polestorm/gosformgo) forms: event procedures, values the form asks the program for,
and reading and writing a database. Its types come from the form file and from the database schema, so a
misspelt control name or an unhandled empty field is a compile error. Pure Go, no cgo.

## Status

Design stage: there is no compiler yet. The decisions so far are in `docs/adr/` and the syntax sketches under
discussion are in `docs/sketches.md` (both in Polish).

## License

Apache License 2.0, see `LICENSE` and `NOTICE`.

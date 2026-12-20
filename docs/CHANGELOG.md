# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags will be signed from the first one on.

## Unreleased

- 2026-12-20: repository layout of the go*go family (requirements with the coverage test, CI) and package
  `syntax`: the lexer and the parser of slogic files, error codes in [docs/errors.md](errors.md), the command
  `slogic check`. The parser checks the shape of a file only: no names, no types, and `sql( … )` is kept as text.

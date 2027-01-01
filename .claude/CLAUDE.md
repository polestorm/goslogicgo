# goslogicgo (slogic)

A scripting language for the logic of sform forms. A project of the go*go family, meant for publication: the common rules
from `~/.claude/CLAUDE.md` apply (we do not repeat them here).

- State: the language is designed. There is a parser of the script together with queries (package `syntax`), a parser of the schema file
  (package `schema`), the check of a program directory against the schema (package `check`: tables, columns, keys, windows,
  functions; with a form reader also controls, events and properties; types, variables, rules) and the command
  `slogic check` (errors and `warn.*` warnings). The machine (package `run`) runs programs with a database
  (queries, the record of the window, `save`/`delete`, grids with editing of rows, lookup fields, opening windows). `sqltext` writes queries for
  three engines (all three run in the tests of `tools/slrun`), `sqldb` connects the machine with `database/sql`. The examples `hello`, `calculator`,
  `contacts`, `holidays`, `issues`, `products`, `login`, `shop`, `orders`, `invoices` work in a browser through `tools/slrun` (a separate module with the
  SQLite driver; described in `examples/README.md`). Editing of grid rows is described in ADR 0001 point 144. The binding with sform is the package `sformbind`
  (gosformgo from its release tag). Tests: `go test ./...` in the root directory; `tools/slrun` and `libraries` need `.work/go.work` (`docs/testing.md`). The plan: `docs/roadmap.md`. The language is described in `docs/spec.md` (with links
  to the decisions in `docs/adr/0001`), the readiness criteria in `docs/adr/0002`, a review of the notation in `docs/syntax.md`. Examples:
  `examples/` (the largest is `invoices/`). We judge the syntax on them and correct them after every decision, and
  `TestExamples` makes sure that they can be read. `docs/sketches.md` holds older sketches from before those decisions.
- Since 2026-12-21 the project editor has had its own repository, `../gostudiogo` (the STUDIO session; before that `tools/studio`
  and ADR 0003). It runs programs through our package `tools/slrun/program` and reads our `examples/` in its tests,
  so before committing a change of the API or of the examples we also run its tests:
  `cd ../gostudiogo && GOWORK=$PWD/.work/go.work GOPROXY=off go test -tags sform ./...` (the editor still has that tag). We do not change its code:
  we report to the STUDIO session.
- A change of the notation also goes into `docs/grammar.ebnf`; then `go test ./syntax -run TestGrammarPage -grammar.update` writes
  `docs/grammar.md` and the diagrams (ADR 0001 point 202). A test compares the grammar with the parser.
- A change of the types of simple values, variables or operators also goes into `docs/types.rules`; then `go test ./check -run TestTypeRulesPage
  -rules.update` writes `docs/types.md` (ADR 0001 point 204). A test compares the rules with the check.
- A new error code is added in `syntax/errors.go`, `schema/schema.go` or `check/check.go` and in `docs/errors.md` (a test makes sure of it).
- Libraries in Go (ADR 0001 point 176, `docs/libraries.md`): the set and the signatures are in `library`, the program `slrun` is the package
  `tools/slrun/runner`, the own `slrun` of the example `labels` is built by `tools/slrun/labels`; `check` and `build`, common to `slogic`
  and `slrun`, are in `cmd/slogic/command`, and compiling the libraries from `library … from` lines in `cmd/slogic/compile` (the source of
  slogic comes from its release, or from the directory in `SLOGIC_SOURCE`). Thin layers over go*go modules are in `libraries/<name>` (a separate module;
  tests: `cd libraries && GOWORK=$PWD/../.work/go.work go test ./...`). A new one gets an entry in `check.IncludedLibraries`, a chapter in
  `libraries/README.md`, requirements, and codes in `docs/errors.md`. The go*go modules know nothing about slogic.
- Session: "SLOGIC" (earlier "XFORM").
- Examples are collected in `examples/` (decision by the owner of 2026-12-18): they will serve for learning the language. Every example
  is a separate directory with an entry in `examples/README.md`. A new notation of the syntax is shown on an example.
- Neighbours: `../gostudiogo` (the STUDIO session; the editor depends on slogic, slogic does not know about it), `../gosformgo` (the SFORM session, formerly GUI; slogic depends on it, sform does not know about slogic), `../gopasgo` (the
  PASCAL session; independent, a source of experience, not a dependency).
- Commit, push and a rebuild of the test applications ("c+p+d") after every finished piece of work, without asking (decision
  by the owner of 2026-12-21). Before a commit, as always, `gofmt`, `go vet` and the tests, also `tools/slrun` and gostudiogo.

## Exceptions to the common rules

- No table comparing us with competitors (ADR 0002 point 1).
- Commit and push without asking after every finished piece of work (decision by the owner of 2026-12-21).

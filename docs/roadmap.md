# Plan

The stages follow the order of work in ADR 0001. There are no estimates in hours yet: we will give them after stage 1, when there is
something to compare with.

| Stage | Scope | Status |
|---|---|---|
| 0 | the repository according to the rules of the family: `requirements/` with a coverage test, the skeleton of `docs/`, CI | done 2026-12-20 |
| 1 | package `syntax`: lexer and parser of `.slogic` files, error codes, the command `slogic check`; the examples in `examples/` are read without an error | done 2026-12-20 |
| 2 | the schema file (package `schema`) and the parser of the content of `sql( … )` in the scope of ADR 0001 point 74 (in the package `syntax`); `slogic check` also accepts `.sql` files | done 2026-12-20 |
| 2a | package `check`: names from the database checked against the schema (tables and columns in queries, `@Table`, the number of values of a key), windows, functions, the rules of the program directory from point 102; `slogic check DIRECTORY` | done 2026-12-20 |
| 3a | package `form` (a model of the form without the form library), the binding `sformbind` behind the build tag `sform`, the check of the names of controls, events, kinds, properties and `var` | done 2026-12-20 |
| 3b | types: expressions, assignments, conditions, variables and their scope, columns after a dot (record, row of a grid and of a query, lookup field, window in an `as` block), the result of a function and of a window, rules (one per property, without cycles and without changes of the database), the order of data changes and windows (point 133) | done 2026-12-20 |
| 3c | attributes of the form and warnings: an editable grid over a query (point 119), the list of a lookup field (point 117), a rule on a read-only field (point 58), the type of a number field from `decimals`; warnings about a button without a handler (point 121) and about the spelling of names (point 67) | done 2026-12-20 |
| 3d | types of values in `insert` and `update` | done 2026-12-20 |
| 4a | the machine (package `run`): decimal arithmetic, expressions, commands, functions, rules of a window, `fail`, `close`, limits of steps and memory (ADR 0002 point 5); the binding to sform as a program without a Go struct (ADR 0047 of sform, steps 1 and 2); the command `slogic run DIRECTORY`; the example `calculator` works in the browser | done 2026-12-20 |
| 4b | package `sqltext`: turning `sql( … )` into the text of a query for SQLite, MySQL and PostgreSQL with values as parameters; the text for SQLite checked on a local database, for MySQL and PostgreSQL not yet | done 2026-12-20 (without a run on MySQL and PostgreSQL) |
| 4b2 | the database in the machine: `run.Database`, package `sqldb` over `database/sql`, a transaction per event, queries and the loop over rows, the record of the window, `save` and `delete` with `before` and `after`; read-only grids, `new` and `open` with an `as` block and with the result of a window; the tool `tools/demo` with an SQLite driver; a lookup field from a foreign key; the examples `contacts`, `holidays`, `issues`, `products` work in the browser | done 2026-12-20 (SQLite only) |
| 4c | editing of grid rows (point 144): the `detail` buffer saved on `save`, a table grid saved at once, row rules, a lookup field in a grid column, `fill` of a row, the loop over the rows of a grid, `.count`; the examples `shop`, `orders`, `invoices` in the browser | done 2026-12-20 |
| 4d | `first`/`prior`/`next`/`last`, `.old`/`.changed` of the fields of the window (point 181), `fill` of a window, a lookup field with `source` without a foreign key, computing the rows again after a change of a field of the window, the column filter in a `detail` grid; a run on live MySQL and PostgreSQL. Put off: `.old`/`.changed` and `before`/`after save` in rows of a grid | done 2026-12-30 |
| 5 | v0.1.0 (ADR 0002 point 8): the move to a released tag of `gosformgo` without the build tag `sform` (done 2026-12-30), fuzzers of queries, of the check and of the machine, a campaign on the stations (K6), `TestDeterministic` (K9), CI, README; then the tags of `tools/slrun` and `libraries` and the sources from the tag in `slogic compile` | done 2026-12-30 |
| 5a | text functions in code, the counting loop with `break` and `continue`, one-dimensional arrays (decisions 182 to 191, by the owner, 2026-12-30); for v0.2.0 | done 2026-12-31 |
| 5b | `sqlmeta`: reading the structure and the rows of a database the program does not know (decisions 192 to 201); the rows need a grid with columns known at run time from sform | structure built 2026-12-31, rows 2027-01-01 on sform v0.2.0 |
| 5c | the grammar in EBNF with diagrams and a test of agreement with the parsers, for `.slogic` files and the schema file (decisions 202, 203) | done 2027-01-01 |
| 5d | the types as rules of inference, compared with the check; a trial for the simple types (decision 204) | trial built 2027-01-01, on the branch `type-rules` |
| 6 | the rest of K1–K11 (K1, K2, K4, K5, K8, K10, K11) before QMS is deployed at a client | — |
| — | the project editor: the prototype was made here as `tools/studio` and on 2026-12-21 moved to its own repository `gostudiogo` | moved |

## Ideas for later

Nothing here is decided or started (written down at the owner's wish, 2027-01-01).

- **A reader of EBNF as a library of its own.** `internal/ebnf` reads a grammar, says whether a text fits it and writes texts from it; a
  library would also build a tree. Worth it when a second small language has to be read, such as filters, formulas or an import format.
  The parser of slogic stays written by hand: generated from the grammar, it would lose the independent comparison of decision 202.
- **The grammar for local language models.** Some programs that run models, such as llama.cpp, take a grammar in a similar notation and let
  the model write only what fits it. `docs/grammar.ebnf` turned into that format would leave a model few mistakes of notation; types and
  names would still be checked by `slogic check`.

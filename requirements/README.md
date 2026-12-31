# Requirements

Every requirement has an identifier `PREFIX-nnn`. Tests refer to them with `REQ: PREFIX-nnn`. The test
`TestRequirementsCovered` (`internal/project`) checks the coverage both ways.

| Prefix | File | Scope | Stage | Status |
|---|---|---|---|---|
| `SYN` | `syntax.md` | reading a `.slogic` file: tokens, syntax tree, syntax errors | 1 | accepted |
| `SQL` | `sql.md` | the content of `sql( … )`: scope, errors, the tree of a query | 2 | accepted |
| `SCH` | `schema.md` | the schema file: notation, model, errors | 2 | accepted |
| `NAME` | `names.md` | the check of a program directory: names from the database, windows, functions, the rules of `app.slogic` | 2a | accepted |
| `TYPE` | `types.md` | types of expressions, variables, columns after a dot, the result of a function and of a window, rules, the order of changes and windows | 3b | accepted |
| `WARN` | `warnings.md` | warnings: remarks that do not stop the build | 3c | accepted |
| `RUN` | `run.md` | the machine: arithmetic, statements, rules, errors and limits, the database, the record of the window, grids, opening windows | 4a–4c | accepted |
| `SQLT` | `sqltext.md` | the text of a query for each engine, values as parameters | 4b | accepted |
| `SQLDB` | `sqldb.md` | the connection of the machine with `database/sql` | 4b2 | accepted |
| `IMP` | `sqlimport.md` | the reader of SQL scripts: tables from a SQLite, MySQL or PostgreSQL script as a slogic schema | tools | accepted |
| `CONN` | `connection.md` | the file of the connection with a database server: notation, encryption of the password, running a program on a server | tools | accepted |
| `DEP` | `deploy.md` | the package of a program for its recipient (`slogic build`) and running it there (`slrun`) | tools | accepted |
| `LIB` | `library.md` | libraries in Go: the set of functions, `library …;`, the type `file`, versions in the package, an own `slrun` | tools | accepted |
| `META` | `sqlmeta.md` | the built-in library `sqlmeta`: the structure of the database at run time | 5b | accepted |
| `BAR` | `barcode.md` | the library `barcode` (module `libraries`) | tools | accepted |
| `SAFE` | `safety.md` | dependencies, imports, hostile input | 0–1 | accepted |
| `DET` | `determinism.md` | repeatability of the result | 1 | accepted |
| `API` | `api.md` | the repository, error codes | 0–1 | accepted |

The requirements of the next stages (queries, records and windows at run time) are added at the start of a stage, from
the criteria K1–K11 in [ADR 0002](../docs/adr/0002-readiness-criteria.md).

## A draft and an accepted requirement

A file has a line `Status: draft`, `Status: accepted` or `Status: withdrawn` (exactly these words, nothing more in the
line). The line applies to the tables below it, up to the next such line. `TestRequirementsCovered` demands a test
only for accepted requirements, but a `REQ:` reference to an identifier that does not exist is always an error.
An identifier, once accepted, does not change its meaning. A withdrawn requirement moves to a `Status: withdrawn` table
with a note on what replaced it.

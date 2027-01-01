# Tests and measurements

Every property we promise has a test that can be run from a clean clone.

## Layers

The module `libraries/` has a `go.mod` of its own, so `./...` from the root directory does not cover it: `cd libraries && GOWORK=$PWD/../.work/go.work
GOPROXY=off go test ./...`. `TestReadBack` uses `zbarimg` and `dmtxread` (`brew install zbar dmtx-utils`), and without them it skips its
barcodes. Neither of them reads PDF417.

| Layer | Where | What it checks |
|---|---|---|
| requirements | `requirements/*.md`, `TestRequirementsCovered` | every accepted requirement has a test; every `REQ:` points to an existing requirement |
| repository layout | `TestRootFiles`, `TestGoVersion` | the files of the root directory, the skeleton of `docs/`, `go 1.26`, the Go versions in CI |
| dependencies | `TestDependencies`, `TestImports` | two dependencies, both released tags: `gosqldiffgo` (only in `sqldb` and `sqlimport`) and `godecimalgo`; a library without `os`, network, processes, `unsafe` |
| error codes | `TestErrorCodesDocumented` | the codes in `syntax/errors.go` and in `docs/errors.md` are the same |
| examples | `syntax`: `TestExamples` | all the files `examples/*/*.slogic` are read without an error |
| syntax errors | `syntax`: `TestErrors`, `TestForeignFile`, `TestErrorLimit`, `TestPositions` | the kind of an error, one error for a statement, a foreign file, the limit, line and column |
| tree | `syntax`: `TestTree`, `TestKeywordCase` | bindings, `as`, the precedence of operations, insertions, queries |
| queries | `syntax`: `TestSQLScope`, `TestSQLErrors`, `TestSQLTree`, `TestSQLHostile` | the scope of SQL, constructs outside the scope with a name, the tree of a query, deep nesting |
| schema file | `schema`: `TestExamples`, `TestModel`, `TestErrors`, `TestErrorLimit`, `TestTruncated`, `FuzzParse` | the schemas of the examples, the model, error codes, the limit, truncated files |
| program directory | `check`: `TestExamples`, `TestNames`, `TestProgramRules`, `TestLimitAndOrder` | the examples as whole programs, names from the database, windows, functions, the rules of `app.slogic`, the order and the limit of errors |
| controls | `check`: `TestControls` | the names of controls, events, kinds, properties and `var` on a form built in the test, without the form library |
| types | `check`: `TestTypesAccepted`, `TestTypes` | correct programs without remarks; mistakes in types, variables, columns after a dot, functions, windows and rules with their codes |
| form attributes and warnings | `check`: `TestFormAttributes`, `TestControls` | an editable grid over a query, the list of a lookup field, a rule on a read-only field, the type of a number field; warnings about a button without a handler and about the spelling of names |
| grammar | `syntax`: `TestGrammarLists`, `TestGrammarTexts`, `TestGrammarExamples`, `TestGrammarAgreesWithParser` (longer: `-grammar.rounds 6000 -grammar.seed N`), `TestGrammarPage` (`-grammar.update` writes the page), `FuzzGrammar`; `schema`: `TestGrammarLists`, `TestGrammarAgreesWithParser`, `FuzzGrammar`; the recogniser is `internal/ebnf` | `docs/grammar.ebnf` and the parsers give the same answer about a text |
| type rules | `check`: `TestTypeRulesPairs`, `TestTypeRulesPrograms` (longer: `-rules.rounds 150000 -rules.seed N`), `TestTypeRulesGrammar`, `TestTypeRulesPage` (`-rules.update` writes the page); `internal/typerules`: its own tests with a small language | `docs/types.rules` and the check give the same answer about a program |
| fuzzers | `FuzzParse` (`syntax`, `schema`, `connection`), `FuzzSQL` (`sqltext`), `FuzzCompile` (`check`), `FuzzRun` (`run`), `FuzzConvert` (`sqlimport`) | no panic, limits, repeatability; as many places for values as parameters; a program accepted by the check never gives `run.internal`; a schema from an import is read without an error |
| repeatability | `run`: `TestDeterministic` | ten runs on the examples, also with errors: the same problems, events and query texts |
| machine | `run`: `TestDecimal`, `TestExpressions`, `TestStatements`, `TestRules`, `TestErrors`, `TestLimits` | running on a mock window: arithmetic, statements, rules, error codes, counted limits |
| sform program | `sformbind`: `TestCalculatorOpens` | the example `calculator` as a sform program, a page with the values of the rules |
| query texts | `sqltext`: `TestGolden`, `TestNoSplicedValues` | a fixed text for three engines, values and texts as parameters |
| examples with a database | `tools/slrun`: `TestContacts`, `TestHolidays`, `TestIssues`, `TestProducts`, `TestLogin`, `TestOrders`, `TestInvoices`, `TestShopCategories` (a separate module) | the examples on SQLite in memory, without a browser: saving, refusal, transaction, grids, windows |
| sform binding | `sformbind`: `TestExamples`, `TestModel` | the examples with real sform files, the model of a form |
| hostile input | `syntax`: `TestHostile`, `TestTruncated`, `FuzzParse` | deep nesting, truncated files, arbitrary bytes |

The examples are checked as whole programs: syntax, names of tables and columns, windows and functions, and with the sform
binding also names of controls, events and properties, and types. The type check reports only what it is sure of:
a value of an unknown type gives no error.

### The examples on a live MySQL and PostgreSQL

The tests of `tools/slrun` run by default on SQLite in memory. The same tests on a server:

```
cd tools/slrun
SLOGIC_TEST_ENGINE=postgresql SLOGIC_TEST_POSTGRES=postgres://localhost/postgres \
  GOWORK=$PWD/../../.work/go.work go test -count=1 ./runner
SLOGIC_TEST_ENGINE=mysql SLOGIC_TEST_MYSQL='root@tcp(127.0.0.1:3306)/' \
  GOWORK=$PWD/../../.work/go.work go test -count=1 ./runner
```

The address of the server is given only by the environment variable. It is not in the repository. Every test program gets a
database of its own, `slogic_test_<program>_<process>_<number>`, removed after the test. The tests do not touch other
databases. The account must be able to create and drop databases. A program for SQLite (`schema for sqlite;`) then runs on
another engine without changes in its files: the test replaces only the engine of the schema.

`TestServerProgram` runs with the same variable: a copy of the example `cards` with a `connection.ini` file starts on
the server through `program.Build`, the way `slrun` starts it. The test checks that the password in the file is encrypted,
that the variable `SLOGIC_DATABASE_PASSWORD` comes first, that the tables are created in an empty database, the error for a
database with some of the tables and the refusal with the key of another machine. The test keeps the key of the machine in a
temporary directory, not in the directory of the user's settings.

### The modules of the repository

The main module depends on `gosformgo` from its release tag (since 2026-12-30), so `go test ./...` in the root directory covers the
package `sformbind` and the command `slogic` too. `tools/slrun` and `libraries` are separate modules that depend on a
released main module. To test them with the main module of the working tree, use a local Go workspace, the file `.work/go.work`
(outside git):

```
mkdir -p .work && cd .work && go work init .. ../libraries ../tools/slrun
```

To work on `gosformgo` at the same time, add its directory: `go work use ../../gosformgo`.

## Measurements

| Date | State of the code | What | Result | How |
|---|---|---|---|---|
| 2026-12-20 | working tree on `abd2b92` (the parser before the first commit) | `TestExamples` | 16 `.slogic` files from `examples/` (the state of that day, before `calculator/` was added), 0 errors | `go test ./syntax/ -run TestExamples -v` |
| 2026-12-20 | as above | a short check with `FuzzParse` (not a campaign) | 60 s, 2 processes, 5 841 804 executions, 0 errors | MacBook Air M4, go1.26.6, `go test ./syntax/ -run xxx -fuzz FuzzParse -fuzztime 60s -parallel 2` |
| 2026-12-20 | working tree on `6fe3610` (the parser of queries and of the schema before the commit) | `TestExamples` in `syntax` and `schema` | 16 `.slogic` files with 15 queries and 3 `schema.sql` files, 0 errors | `go test ./...` |
| 2026-12-20 | as above | a short check with `FuzzParse` in `syntax` and in `schema` (not a campaign) | 50 s each, 2 processes, 0 errors | MacBook Air M4, go1.26.6, `go test ./<package>/ -run xxx -fuzz FuzzParse -fuzztime 50s -parallel 2` |
| 2026-12-20 | working tree on `6662e9b` (the package `check` before the commit) | `TestExamples` in `check` | 4 programs from `examples/`, 0 remarks; the forms, after the move to the sform layout `805fdb6`, pass `sform check` | `go test ./check/`; `go run ./cmd/sform check FILE` in `gosformgo` |
| 2026-12-20 | working tree on `99d9f1f` (controls before the commit) | `TestExamples` in `sformbind` | 4 programs from `examples/` with real forms, 0 remarks; on a broken copy of `invoices` 10 planted errors found | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go test ./...` |
| 2026-12-20 | working tree on `4b7ed15` (types before the commit) | `TestExamples` in `check` and in `sformbind` after types were added | 4 programs from `examples/`, 0 remarks; on a broken copy of `invoices` 30 planted errors of types, variables and rules found | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go test ./...` |
| 2026-12-20 | working tree on `32a748f` (stage 3c before the commit) | `slogic check` on the examples with real forms | 4 programs, 0 errors and 0 warnings after a handler for `[Cancel]` was added in `invoices` (the warning found two buttons that did nothing) | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go run ./cmd/slogic check DIRECTORY` |
| 2026-12-20 | working tree on `d771c96` (stage 4a before the commit) | `slogic run examples/calculator` in Chrome, by hand | net 123,45 → VAT 28,39 and gross 151,84; rate 8 → VAT 9,88 and gross 133,33; "Wyczyść" → fields empty, VAT and gross 0,00 | gosformgo `f0ebf9a` with the uncommitted step 3 of the SFORM session; `GOWORK=$PWD/.work/go.work go build ./cmd/slogic` |
| 2026-12-20 | working tree on `d771c96` (the package `sqltext` before the commit) | the SQLite texts from `TestGolden` run by hand in `sqlite3` 3.54.0 on a database with 2 customers and 3 orders, parameters typed by hand | agree with the machine: `/` (3,3333333333; -3,5; 0,625), `div(-7, 2)` = -3, `mod(-7, 2)` = -1, `round(2.5)` = 3, `round(-2.5)` = -3, 31 January + a month = 28 February, 29 February 2024 + a year = 28 February 2025, `.isEmpty` catches an empty text. **Do not agree:** `round(2.675, 2)` gives 2,67 in SQLite and 2,68 in the machine, because SQLite computes on binary fractions; `round(Total, 1)` gives a real number (`10.0`) | the text for MySQL and PostgreSQL comes from the documentation of the engines and was not run on a live database |
| 2026-12-20 | working tree on `57beedf` (stage 4b2 before the commit) | `tools/demo` on `examples/contacts`, `holidays`, `issues` in Chrome, by hand | contacts: the list, searching for "ań", the filter of active ones, editing, the message "NIP ma 10 cyfr" at the field, a new record with default values; holidays: 14 holidays in 2026, Easter on 5 April, Corpus Christi on 4 June, the counter of working days; the register: counters, the rules for the visibility of buttons, closing refused without a cause, the number NC/2026/004 from the counter | gosformgo `f0ebf9a` with the uncommitted steps 3 and 4 of the SFORM session; the driver `modernc.org/sqlite` v1.56.0 from the local module cache |
| 2026-12-20 | working tree on `0a26656` | `tools/demo` on `examples/products` in Chrome, by hand | the list with a join and a gross price; the product window shows the category in a lookup field; changing the category to "Książki" changes VAT from 23 to 5 and the gross price from 306,27 to 261,45; saving returns to the list with the new category. Found and fixed: an empty date field was not empty for the script | as above |
| 2026-12-20 | working tree on `257db8a` | `slogic run examples/hello` and `tools/demo` on `examples/login` in Chrome, by hand | hello: "Witaj, świecie!", after typing a name "Witaj, Michał!"; login: a wrong password gives the message "Nieprawidłowy login lub hasło" at the top of the window, a right one opens the window "Witaj" with the data of the user and the time of signing in. Found: an `<edit>` field on a `datetime` column passes `slogic check` and fails only when the window opens | as above |
| 2026-12-20 | working tree on `9552cc4` | `tools/demo` on `examples/orders` and `examples/shop` in Chrome, by hand | orders: an order with two lines and a computed value; a new line: searching for "słu" in the lookup column, choosing the product suggests the price 259,00, quantity 2 gives the value 518,00; deleting a line; after "Zapisz" the list shows 2 916,00. shop: a new category "Kable" with the default "Aktywna", saved at once and sorted. Not clicked: invoices (the invoice window), changing an existing line, refusal to delete a category |
| 2026-12-21 | working tree on `30ea6d7`, gosformgo `4731538` with the uncommitted folding of the log | `tools/studio` on a copy of `examples/products` in Chrome, by hand | the list of files, the colours of slogic and XML, typing an error in a script (a mark at the line, an entry in "Problemy"), inserting `<check>` from the palette (the preview shows the field at once), changing `caption` and `readonly` from the property list (the text and the preview), clicking a field and a label in the preview (the line of the element is selected), the event `change` added to the script, dragging `check` from the palette under the field "Kod" in the preview (a new line in the file, the field in the preview, the properties of `<check>`), dragging both splitters and hiding the panel of problems, a new window `NotesWindow`, saving with the button and with Cmd+S, the tab "Program" with the list of products, `app.slogic` in one panel. Not checked: dropping into a container in the browser (only a test), Safari, Windows |
| 2026-12-20 | working tree on `015d064`, gosformgo `97c939d` | `tools/demo -watch -debug` on `examples/products`, by hand | `go build` into the same place while the program was running: after 4 s the same port answers from the new version (the log: "the program was built again: starting the new version"), the process number does not change; `/fonts/encode-sans-condensed-latin.woff2` gives 200 and 16600 B, the style sheet of the window names the typeface in `--sf-figures`. Not looked at in Chrome |
| 2026-12-20 | working tree on `257db8a` | `sqlite3` 3.54.0, by hand: the text of `date` and `weekday` for SQLite | `date(2026, 2, 3)` = 2026-02-03; `weekday` of 20.12.2026 = 7, of 21.12.2026 = 1; **`date(2026, 2, 30)` = 2026-03-02** (SQLite shifts the day, the code reports an error; point 137). The text for MySQL and PostgreSQL was not run | — |
| 2026-12-20 | working tree on `257db8a` with decisions 134–140 | `tools/demo` on `examples/products` in Chrome, by hand | searching for "SŁUCH" finds "Słuchawki nauszne" (point 139); gross 306,27 as a number (point 138); changing the stock from 4 to 10 and saving: after the return from the window the value of the stock from the rule changes from 3949,80 to 5443,80 (points 134 and 136) | as above |
| 2026-12-21 | working tree on `3aede58`, gosformgo from the working tree | `tools/studio` in Chrome, by hand, from an empty directory | "Baza danych" → "Utwórz bazę SQLite" (`schema.sql` and the `database` line in `app.slogic` are made); a new table, a change of its name, adding and removing a column, a type chosen by typing in the list (after a fix of the queue of changes the text of the schema stays correct), a foreign key to the second table; "Utwórz okna z tabeli" saves the schema, makes `TasksWindow` and `TaskForm`, sets `start` and opens the window in the editor; the tab "Program" shows a working list. On a copy of "Faktury": a preview of the rows from `seed.sql`. Not checked: Safari, Windows, a schema for MySQL/PostgreSQL in the database window |
| 2026-12-22 | working tree on `6e52424` with decision 158 | the tests of `tools/demo` with `SLOGIC_TEST_ENGINE`, servers from Homebrew on the owner's Mac (darwin/arm64): PostgreSQL 19.0, MySQL 9.6.0 | all the tests of the examples pass on SQLite, PostgreSQL and MySQL | the first run on live servers; fixed on the way: the key of a new row on PostgreSQL, `like` on MySQL |

### Examples with a database

The SQLite driver is not a dependency of the module (ADR 0002 point 2), so the program that runs the examples is
a separate module, `tools/slrun`. The tests and a run:

```
cd tools/slrun
GOWORK=$PWD/../../.work/go.work go test ./runner
GOWORK=$PWD/../../.work/go.work go run . ../../examples/issues
```

### The `slrun` files for `slogic build`

`slogic build -os SYSTEM` copies a ready file from the directory `runners/` next to the file `slogic` (ADR 0001 point 169).
The drivers are in pure Go, so the files for all the systems are made on one machine with one command:

```
cd tools/slrun
GOWORK=$PWD/../../.work/go.work go run ./release -o RUNNERS
GOWORK=$PWD/../../.work/go.work go run ./release -o RUNNERS linux-arm64 macos-amd64
```

Without names it makes `windows-amd64`, `macos-arm64` and `linux-amd64`. The directory also gets `SHA256SUMS` and `LICENSES.txt` (the licences of the modules in these files). The command
calls `go build -trimpath -ldflags="-s -w"` with `CGO_ENABLED=0` for every target.

The size on 2026-12-23 on `fac9c1d` with gosformgo `a7da0f9`: 23,4 MB (Windows), 22,0 MB (macOS), 22,8 MB (Linux).
2026-12-23, working tree on `5ee6865` with the `Secure` mark: a package from `slogic build -os linux` with the examples
`contacts` and `login`, run by hand on the P16 (linux/amd64, Ubuntu 24.04) in the mode `server`: the SQLite database
was made from the schema, the list of contacts answers 200 with rows, the session cookie has `Secure` only with
`X-Forwarded-Proto: https`, `slrun -runmode server` without a directory refuses. On the same day on `adaf057`: packages from `slogic build -os windows` (arm64 and amd64, the latter through emulation)
run with commands in Windows 11 on ARM (a Parallels machine on the owner's Mac, 10.0.26300) in the mode `server`,
from the disk of the machine: the results are the same as on Linux, and a second program at the same exact address refuses. The owner confirmed on the desktop of that machine that a double click on `slrun.exe` (arm64, a directory on the disk `C:`)
shows a list of three programs, and that the chosen program opens and the list window closes. The screen flashed about
twice while this happened (to be checked: the console windows of the list process and of the program process, point 172). Not checked on
Windows: how many console windows stay and what happens to them after the program is closed, the mode `browser`, a real
amd64 processor. Nobody has run the files for linux-arm64 and macos-amd64.

### The project editor

Since 2026-12-21 the editor has had its own repository, `gostudiogo` (before that `tools/studio`). Its
`docs/testing.md` says how to build it. The entries about `tools/studio` in the table above describe the state before the move.


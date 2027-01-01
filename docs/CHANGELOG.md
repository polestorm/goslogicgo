# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first one on. The modules `tools/slrun` and
`libraries` have the same version number and tags of their own (`tools/slrun/v0.1.0`, `libraries/v0.1.0`).

## Unreleased

- 2027-01-01: a second line `start [Window];` in `app.slogic` is the error `program.start`; before, the last one won (decision 206).
- 2027-01-01: new package `docs`: `docs.Grammar()` gives the chapters of the grammar to programs that show it, such as an editor (decision 205).
  On the page of the grammar every chapter links to the chapters that describe the rules it uses.
- 2027-01-01: the types of the language as rules, [types.rules](types.rules) and [types.md](types.md), compared with the check by the tests,
  for the simple types (decision 204). Corrected on the way: `$date ?? $datetime` and a conditional expression with these two are a `datetime`; before, a
  variable of type `date` could hold a time. A program that puts such a value into a `date` is now refused.
- 2027-01-01: the schema file is in the [grammar](grammar.md) too (decision 203). Corrected on the way: `--` starts a comment also in a table named
  `sql`; the engine in quotes, `constraint Name` before a column and `not` as a value in a `check` are now errors.
  A size that is too large, `numeric(1000001)`, gives one message and no longer a second one about the closing parenthesis.
- 2026-12-31: `grid [Rows] for sqlmeta.rows($table);` shows the rows of a table the program does not know, in a grid with
  `columns="program"` (decisions 196, 201). New code `grid.columns`. It needs gosformgo v0.2.0.
- 2026-12-31: the grammar of the language in EBNF with syntax diagrams, [grammar.md](grammar.md), compared with the parser by the tests
  (decision 202).
- 2026-12-31: three corrections of the parser, for programs that were wrongly refused: `[Field] = …;` right after the block of `open` or
  `new`, `add` with a value that has braces (`add (if $a { 1 } else { 2 }) to $list;`), and a brace in a text two insertions deep.
- 2026-12-31: `library sqlmeta;` switches on functions that read the structure of the database, also of one the program does not know
  (decisions 192 to 198): `sqlmeta.tables()`, `fields`, `indexes`, `tableExists`, `fieldExists`. New code `run.no-table`, new example
  `structure`. For tools: `syntax.Vocab().SQLMeta`, `syntax.Source.Call`, `check.Loaded.SQLMeta`, `run.Structure`.
- 2026-12-31: a grid shows new rows when an event sets a variable of the window that its query reads; before, only a change of a
  field did it (decision 199).
- 2026-12-31: `as $row` for an event of the whole grid, such as `on click in [Orders] as $row`, is the error `name.no-row`; before, the row
  was empty when the program ran (decision 200). Write `on select` or `on open`.

## v0.2.0 – 2026-12-31

Text functions, a counting loop, leaving a loop early and arrays. Programs written for v0.1.0 keep working; only `substring` in a
query with a start below 1 or a negative count gives another result (see below).

- 2026-12-30: the `Insert` patterns of `syntax.Vocab()` and `form.Form.Events()` mark every place to fill in: `syntax.Cursor` the first
  one, the new `syntax.Next` (`‸`) the following ones. A tool that inserts a pattern has to remove the new mark or stop at it.
- 2026-12-30: arrays (decisions 186 to 191): the types `text[]`, `int[]`, `decimal[]` and so on, `let $names: text[];`, `list(…)`,
  `repeated(value, count)`, `$names[1]`, `add … to $names;`, `.count`, `for $name in $names`; `split` and `join`. New codes
  `type.index` and `run.index`.
- 2026-12-30: the counting loop `for $i = 1 to 10 step 2 { … }`, `break` and `continue` in every loop (decisions 184, 185). New codes
  `syntax.outside-loop`, `type.step`, `run.loop` and the warning `warn.unreachable`.
- 2026-12-30: `substring(text, start, count)` in code, also with commas in a query, and `position(text, searched)` in both (decisions
  182, 183). In a query a start below 1 or a negative count now means the same on every engine as in code; before, SQLite and MySQL
  counted from the end and PostgreSQL refused.
- The new words are not reserved, so programs written for v0.1.0 keep working, also with functions of these names. New example `months`.

## v0.1.0 – 2026-12-30

The first release. What the language is, is in [spec.md](spec.md); what is still missing before 1.0, in the README. The entries below
are the changes made on the way to it, the newest first.

- 2026-12-30: the module depends on gosformgo v0.1.0; the build tag `sform` is gone, so `go build ./cmd/slogic` gives the whole
  command. It also requires gomdgo and gomermaidgo, which only that command uses. `slogic compile` takes the source of slogic from
  the release it was built from; `-source` and `SLOGIC_SOURCE` still name a directory, and gosformgo no longer has to lie next to it.
- 2026-12-30: the column filter works in a `detail` grid; before, the grid showed all rows whatever the user asked for. Rows whose
  rules read a field of the window are computed again when that field changes, also when a script changes it, and a grid with a query
  shows new rows when a script changes a field the query uses.
- 2026-12-30: a new test writes every name with every word in every place of a statement and runs what the check accepts. It found,
  and the check now rejects: the value of a button, a group or a grid (`[Go].isSet`, `let $x = [Box];`), `.count` of anything but a
  grid, a column of a counted value, a loop over a property, `fill` into a row nobody holds, and in a function `close`, `delete`,
  `cancel` and an action after which a block closes the window (`type.close`). `save` and the other actions stand only in the file of a
  window. `$record.isSet` and `$record.isEmpty` work; before, the event stopped with `run.internal`. A value put into a row that was
  not found stops with the new code `run.no-record`.
- 2026-12-30: the check rejects the name of the window used as a value or with a property (`[W].Foo`), a column in quotes of a control
  that points to no record (`[Save]."Qty"`), and in `[Group].*` a property that no control of the form has. A property that only some
  of the controls have stops the event with the new code `run.no-property`; before, it was `run.not-supported`. Found by fuzzing.
- 2026-12-29: a check box over a column with no value no longer makes an untouched record look changed, and `save` leaves `NULL` and
  an empty text in untouched columns as they were; before, it wrote false and `NULL`.
- 2026-12-29: `.old` and `.changed` work on a field of the record of the window and on its columns (decision 181); before, the
  program stopped with `run.not-supported`, or gave an empty value when the field was empty. Deleting an invoice in
  `examples/invoices` stopped because of it. In rows of a grid they are a mistake of the check for now.
- 2026-12-29: the check rejects more of what the machine cannot run (decision 181): a window over a query or a variable, rows of a
  grid without a source, a loop over rows or controls kept in a variable, a value put into `@Table(key).Name` or `[Lookup].Name`,
  another record put in place of the record of the window, `.count` and `.value` of a plain value, a column of a property
  (`[Name].visible.A`). Parentheses around a grid,
  a query or a record no longer stop the program.
- 2026-12-29: the check rejects a grid filled from a variable and `detail … of [Grid]` with the new code `grid.not-supported`
  (decision 180); before, the program stopped there with `run.not-supported`.
- 2026-12-29: the check rejects a row taken by its number (`[Lines][0]`) with the new code `type.row-number` (decision 179);
  before, the program stopped there with `run.not-supported`.
- 2026-12-29: `language en|pl;` in `app.slogic` chooses the language of the texts the program does not write itself and of
  numbers and dates (decision 178); `check.Loaded.Language` and `check.Languages` carry it, new code `program.language`.
  **A program without the line is now in English; before, it was in Polish**: add `language pl;` to a Polish program. `-lang` of `slogic run` and
  `slrun embed`, `program.Program.Lang` and the `lang` argument of `sformbind.App` replace the file; empty, the file decides.
- 2026-12-29: godecimalgo v0.1.1, in the main module and in `libraries`. Nothing changes for programs.
- 2026-12-29: `sqlimport` turns a precision, a scale or a length that the schema file does not take (`numeric(0,0)`,
  `numeric(2,4)`, `numeric(5,-2)`, `varchar(10485760)`) into a type that it takes, with a note; the schema it wrote could not be
  read. A default number written as `0.` or `.5` becomes `0` or `0.5`, and one with an exponent is skipped with a note.
  Tables and columns whose names differ only in the case of letters outside ASCII (`"ł"` and `"Ł"`) keep their own keys, foreign
  keys and indexes. Found by fuzzing.
- 2026-12-29: the check rejects a number the machine cannot hold (`type.number`, new `check.MaxNumberDigits`); before, the event
  that reached it stopped. The variables of a window whose `create` failed are empty; before, the next event stopped with
  `run.internal`. Found by fuzzing.
- 2026-12-28: `sqlimport` skips, with a note, a default value that holds a line break; the schema it wrote could not be read.
  Found by fuzzing.
- 2026-12-28: `program.Program.Lang` and `slrun embed -lang` choose the language of the form library and of the messages of the
  machine; empty is Polish, as before. A program built in English after a Polish one in the same process no longer keeps
  the Polish messages. `LICENSES.txt` finds the licence of a module in a subdirectory of any repository on the disk, not only of slogic.
- 2026-12-27: the decimal arithmetic of the machine comes from github.com/polestorm/godecimalgo (decision 176);
  `run.Decimal` is an alias of `decimal.Decimal`. `Quo` and `Round` now take the number of places and the way of
  rounding. Nothing changes for programs.
- 2026-12-27: libraries written in Go (decision 176, [libraries.md](libraries.md)). `library label;` in `app.slogic`, calls
  as `label.draw(…)`, the new type `file`, package `library`, `check.Options.Libraries`, `check.Loaded.Libraries`,
  `deploy.Options.Libraries`, `deploy.CheckLibraries`, `run.UserError.Texts` and `program.Program.Libraries`. A package records the
  versions in `libraries.txt`. The program slrun is package `tools/slrun/runner` and has the commands `check` and `build`.
- 2026-12-27: `slogic` compiles the libraries of a program in (decision 176). New in `app.slogic`:
  `library x from "…" version "…";` and `binary "…";`. New command `slogic compile`; `slogic check` and `slogic build` do it by
  themselves, and `-os` takes several systems. `slrun describe` writes the libraries as JSON and `slrun embed`
  runs a program under an editor; new `library.Set.Describe`,
  `library.FromDescription`, `check.ReadBuild`, `check.Loaded.Binary` and package `cmd/slogic/compile`.
- 2026-12-28: a package with a runner has `LICENSES.txt`, the licences of the software inside it (decision 177). `release` and
  `slogic build` write it; new `compile.Licenses`, `Compiler.Licenses` and `deploy.LicensesFile`.
- 2026-12-28: the check rejects two mistakes that stopped a running program with `run.internal`: `save`, `delete`, `new` or
  a move in a window without a record (`name.no-record`), and `@Table` without a key (`name.key-count`). `sqlimport.Convert`
  writes a readable schema also from a script that is not valid UTF-8. The limit of problems for one file also holds when the
  parser reaches it before the other checks. Setting a whole row (`[Lines][0] = …`) and `[…]` after a value that has no rows are
  `type.mismatch`, so is a column of a field that points to no record (`[Name].[City]`), and an error in a rule or in the first
  value of a window variable names its place. `[CustomerId]."Name"` and `[CustomerId].[Name]` read the column when the program
  runs, as the specification says, and the check knows the columns of a lookup whose table comes from `source`. Found by the new fuzzers.
- 2026-12-28: libraries that come with slogic (decision 176): `library barcode;` needs no `from`. Their layers are the new
  module `github.com/polestorm/goslogicgo/libraries` ([its README](../libraries/README.md)); the first one is `barcode`, over
  gobarcodego. New `check.IncludedLibraries` and `check.LibrarySource.Included`.
- 2026-12-27: a decimal number written to a column is rounded to its places on SQLite too, by insert, update and save
  (decision 114). `sqltext.Param` has the new field `Column`.
- 2026-12-27: a number field rounds an assigned value to its places at once (sform), so the script and the rules go on
  with the number the user sees (decision 114). Fields take numbers of up to 200 digits.
- 2026-12-20: repository layout of the go*go family (requirements with the coverage test, CI) and package
  `syntax`: the lexer and the parser of slogic files, error codes in [docs/errors.md](errors.md), the command
  `slogic check`. The parser checks the shape of a file only: no names, no types, and `sql( … )` is kept as text.
- 2026-12-20: the contents of `sql( … )` are parsed (select, insert, update, delete within the scope of decision 74,
  `.isEmpty` and `.isSet` on columns, the fixed list of functions); constructs outside the scope are reported by
  name. New package `schema` reads the schema file. `slogic check` accepts `.sql` files. Names of tables and
  columns are not checked against the schema yet.
- 2026-12-20: new package `check` and `slogic check DIR`: a program directory is checked as a whole. Tables and
  columns of queries, `@Table`, the number of key values, windows, functions and the rules for `app.slogic` are
  compared with the schema file and the files of the directory. The example forms follow the new sform layout
  (`caption` instead of `label`, groups instead of `<fields>`).
- 2026-12-20: decisions 111 to 124 on numbers, empty values, windows, lookups, grids and queries. In `sql( … )`
  `insert` must list its columns (`sql.columns-required`), `exists (select …)` is accepted, and `div` and `mod`
  join the functions. The example grids leave out `source` on lookup columns (gosformgo `515555f`).
- 2026-12-20: decisions 125 to 131. The schema file accepts `on delete cascade`, `set null` and `restrict`
  (`schema.on-delete`). A name in double quotes is a name of data everywhere: `$row."Count"` after a dot,
  `select "Order"` in `sql( … )`, `create table "Order"` in the schema file.
- 2026-12-20: control names. New package `form` holds what the compiler knows about a form; `check.Options.Forms`
  takes a reader of form files, and `check.Program` then compares controls, events, kinds, properties and `var`
  with them (`name.unknown-control`, `name.unknown-event`, `name.unknown-kind`, `name.not-a-grid`,
  `name.unknown-property`, `name.not-variable`, `program.form-file`). Package `sformbind` reads sform files; it
  is built with the tag `sform` until gosformgo has a release.
- 2026-12-20: types. `check.Program` checks the types of expressions, assignments and conditions, variables and
  their scope, columns after a dot, the results of functions and windows, rules (one for a property, no circles,
  no queries) and a block that changes data and then waits for a window. New codes `type.*`, `rule.*`,
  `run.write-before-window`, `name.unknown-variable`, `name.duplicate-variable`, `name.no-link`. A value whose
  type is not known gives no error.
- 2026-12-20: form attributes and warnings. The form model carries the literal attributes of controls, and
  `check.Program` uses them: `grid.read-only`, `name.source-mismatch`, `name.no-list`, `rule.not-readonly`, and
  the type of a number field from `decimals`. `Problem.Warning` marks a warning: `warn.idle-button` and
  `warn.spelling`. Warnings do not change the exit code of `slogic check`.
- 2026-12-20: insert and update values are checked against the types of their columns.
- 2026-12-20: the machine. Package `run` executes a checked program on a window given through an interface:
  exact decimal arithmetic, expressions, statements, functions, window rules, `fail`, `close`, and counted
  limits of steps and memory. `check.Load` returns the program that was read. With the tag `sform`,
  `sformbind.App` makes a program an sform application and `slogic run DIR` serves it; the calculator example
  works in a browser. Queries, records, actions, opening windows and grids do not run yet.
- 2026-12-20: package `sqltext` writes the query of `sql( … )` for SQLite, MySQL and PostgreSQL. Every value
  and every text literal is a parameter; names are quoted in their declared spelling. The SQLite text was run
  on a local database, the MySQL and PostgreSQL text was not run yet.
- 2026-12-20: the machine works with a database. An event has one transaction; `sql( … )`, loops over query
  rows, `@Table(key)`, the record of a window with `save` and `delete` and their `before` and `after` blocks,
  read-only grids over a table or a query, and `new`/`open` of other windows with the `as` block and the
  result of the window. Package `sqldb` connects the machine to `database/sql`; the module still links no
  driver. `tools/demo`, a module of its own with a SQLite driver, serves a program in a browser. New examples
  that run: `contacts`, `holidays`, `issues`.
- 2026-12-20: lookup fields. In a script the field is the key of the chosen record, the window shows the
  record; the list comes from the table the foreign key of the column names. `[Field].Column` reads a column
  of the chosen record. New example that runs: `products`. An empty date field is empty for the script.
- 2026-12-20: function `sha256(text)` in scripts (a proposal, see open question 20d). New examples that run:
  `hello` and `login`.
- 2026-12-20: seven decisions after the running examples (ADR 0001, 134–140). An `open` or `new` statement
  waits for the window to close. An empty text field written straight into a query is the empty text and an
  empty check is false. A rule may read the database. New functions `date(year, month, day)` and
  `weekday(d)`. Computed columns of a query get their type from the check of the program. `like` ignores the
  case of letters in every alphabet (`ILIKE` on PostgreSQL, `sqldb.Like` to register on SQLite). A language
  word used as a function name gets a message that says so.
- 2026-12-20: a rule is counted again only when something it reads may have changed (ADR 0001, 141): rules
  run in the order of their dependencies, in one pass, and a rule that reads the database asks it only when
  the window opens, after a write and after a window the block waited for.
- 2026-12-20: `save` and `delete` refuse when someone else changed the record since the window read it
  (ADR 0001, 142; codes `run.conflict` and `run.record-gone`). The machine's own messages for the user carry
  a code, and the form binding shows them in the language of the program.
- 2026-12-20: a value an `insert` or `update` stores as it is reaches the database the way `save` writes it:
  empty as null, and as the empty text in a text column that cannot be null (ADR 0001, 135).
- 2026-12-20: functions `passwordHash(password)` and `passwordVerify(password, stored)` (PBKDF2 with
  HMAC-SHA-256 from the standard library; ADR 0001, 143). The program that runs the script gives the random
  bytes for the salt (`Options.Random`). The `login` example uses them and can change a password.
- 2026-12-20: function `md5(text)`, for reading old databases only.
- 2026-12-20: the machine edits the rows of a grid (ADR 0001, 144): a `detail` grid keeps its rows in the
  window until `save` writes them with the record in one transaction; a grid bound to a table writes a row
  when it is posted. Row rules, `on change in [Grid] as $row`, `fill`, a lookup column, `[Grid].count` and
  `for $row in [Grid]`. The examples `shop`, `orders` and `invoices` run in a browser.
- 2026-12-20: `slogic run -watch` and `demo -watch` read the program again when one of its files changes;
  a program with errors leaves the running one in place. The `products` list shows amounts with
  `format="money"`.
- 2026-12-20: `slogic run -debug` and `demo -debug` show the debugging log (gosformgo `<debug>`, 356e641): one
  line for every event with its arguments, and the files of the program at the start. Every example form
  has a `<debug>` element, which shows nothing without the flag.
- 2026-12-20: with `-watch` a tool also starts its own new version when it was built again in the same
  place (not on Windows). Numbers and dates in grids use Encode Sans Condensed, served by the tools from
  `sformbind/fonts` (SIL Open Font License 1.1, see NOTICE).
- 2026-12-20: the start window of every example has the application bar of the form library (`<appbar>`,
  gosformgo 02bcb42): the name of the program, the choice of a style and closing. The name is the caption
  of the start window until `app.slogic` has a way to give one.
- 2026-12-20: `program "Name" version "1.0";` in `app.slogic` names the program and its version
  (ADR 0001 point 145); the application bar shows them. New error code `program.name`.
- 2026-12-21: prototype of a project editor, `tools/studio` (proposal in ADR 0003): the files of a program,
  a new window by name, editors with highlighting for slogic, sform and SQL, a live preview of the form,
  problems as you type, the running program, a palette with drag and drop into the preview, a property list
  and the events of a control. A database view: a new SQLite database for a program, a table designer that
  rewrites one `create table` of the schema file, a preview of the rows, and a list window and a record window
  made from a table. The code
  that builds a program for a browser moved from `tools/demo/main.go` to the package `tools/demo/program`,
  shared by both tools. New: `syntax.Keywords()`.
- 2026-12-21: project editor: a Run button (F9) saves, checks and opens the program in its own tab; save and
  copy buttons on the title bar of each text editor; panel buttons look pressed and are underlined; icon
  buttons with hints. A form file with an error dims the preview and puts an exclamation mark on it; it no longer takes a row for a note.
  The problems bar has a copy button. Dropping a table asks first; the question has an optional "do not show
  this again" box, remembered by the browser, and the table list offers to bring the questions back.
- 2026-12-21: the expression `ask "…"` asks the user in the middle of a block and gives true or false (ADR 0001
  point 146). Options mirror the `confirm` attribute of sform: `answers yesno|okcancel`, `yes "…"`, `no "…"`,
  `skip`. New in the API: `run.Question` and the method `Ask` of `run.Window`; `ask` is a reserved word.
- 2026-12-21: `runmode browser|window|server;` in `app.slogic` says how the program wants to be shown, and
  `check.Loaded.RunMode` carries it (`browser` when the file does not say). `slogic run` and `tools/demo` now open
  the browser after they start to listen, or an Edge or Chrome application window for `window`; `-runmode`
  overrides the file, and `-runmode server` keeps the old behaviour of opening nothing. New code `program.runmode`.
- 2026-12-21: in `runmode window` a program takes one of the next twenty ports when its port is taken and runs
  once per directory: a second start opens the window of the running program and ends. It ends a few seconds after the user closed its
  last window (needs `App.LastPageClosed` of gosformgo).
- 2026-12-21: in `runmode window` the close button of the application bar closes the window and ends the program
  (`App.QuitCloses` of gosformgo); the `invoices` example asks before it closes.
- 2026-12-21: `slogic run` and `tools/demo` keep what the user set up (answers not to be asked again, the layout of
  tables) in files under the user's configuration directory, one directory per program directory.
- 2026-12-21: the project editor moved to its own repository, `gostudiogo`, with its commit history; `tools/studio`,
  decision record 0003 and the `STUDIO` requirements are no longer here.
- 2026-12-21: the machine answers `run.not-supported` to `detail … of [Grid]` (rows that belong to a row of another
  grid) instead of an internal error: the form is in the language, the machine does not run it yet.
- 2026-12-21: the schema file takes `check ( … )` with a simple condition, `constraint Name` and
  `create [unique] index`; a SQLite database made from the schema keeps them, and now also `unique (a, b)` of a
  table, which was read but not written before. New code `schema.check`.
- 2026-12-21: a program can sign people in: `login key as name;` and `logout;` in a script, `user.id`, `user.name`,
  `user.isEmpty` and `user.isSet`, and `login [Window];` in `app.slogic`, which sends everybody who is not signed in
  to that window. `slogic run` and `tools/demo` keep a session for every browser. The `login` example uses it.
  New codes `program.login`, `type.no-login`, `type.logout`, `run.login`.
- 2026-12-21: a date field with `as="datetime"` has the type datetime in the check.
- 2026-12-21: the session store of a program that signs people in is `program.Sessions` in `tools/demo/program`
  (`NewSessions(path)`, `Owner`, `Use`, `Wrap`), so that the editor can use it; the cookie takes a path.
- 2026-12-21: the examples write `width="fill"` where gosformgo used to take `grow="true"`.
- 2026-12-22: `seed.sql` holds rows only: `program.Seed` reads `insert into … values …` statements itself and gives
  the values to the database as parameters, so a seed file cannot attach a file or change the engine.
  `sqldb.NewLimited` and `Program.QueryLimit` interrupt a query that takes too long; `Watcher.Stop` ends `Run`.
- 2026-12-22: `program.Open` removes the database file it has just made when the schema or `seed.sql` fails, so
  the next start reports the error again instead of running on empty tables.
- 2026-12-22: `Program.EveryBrowser` tells browsers apart also in a program that signs nobody in, for a tool that
  serves a program to many people; off unless the tool asks.
- 2026-12-22: slogic code in the examples and documents is indented by two spaces, like the form files (decision 151).
- 2026-12-22: every example form has a `*.sdata.xml` file with the values of its window, for a preview in the
  editor; `TestExampleData` in `tools/demo` writes and checks them. `sqldb.CreateSQLite` takes a program without
  a schema.
- 2026-12-22: the examples follow one order in a window script: declarations, rules, events of the window,
  events of controls by control, functions (decision 152).
- 2026-12-22: package `sqlimport` reads a database script written for SQLite, MySQL or PostgreSQL and gives its
  tables as a slogic schema, with notes about everything it skipped or changed. It comes unchanged from the
  editor (gostudiogo), with its tests on the Chinook and Sakila scripts (decision 153).
- 2026-12-22: `fill` fills the fields of a group, a panel or the window, not only a row of a grid, and never
  writes the key of its target. The checker reports a `fill` that cannot work (`type.fill`): no list of
  columns without `matching`, a column without a field, one control as the target. The example `invoices` fills
  the window from the customer.
- 2026-12-22: `first`, `prior`, `next` and `last` work: a record window walks the rows of its table in the order
  of the primary key (decision 154). A window with unsaved changes refuses to move (`run.unsaved`). The example
  `contacts` has the four buttons.
- 2026-12-22: the query of a grid no longer sorts twice: the author's `order by` goes to the database only when
  the user has not sorted the grid, and never for the count of rows. A sort by the user ends with the primary
  key, so rows with equal values keep their place between pages (decision 155).
- 2026-12-22: `form [X] for @Table autosave;` makes `first`, `prior`, `next` and `last` save a changed record
  before they move, instead of refusing (decision 156).
- 2026-12-22: the example `cards` shows a record window with navigation and `autosave`.
- 2026-12-22: the examples run on live MySQL and PostgreSQL servers in the tests of `tools/demo`
  (`SLOGIC_TEST_ENGINE`). `sqldb.Create` writes the tables for the three engines. Found and fixed on the way: a
  new row on PostgreSQL got no key back (now `insert … returning`), and `like` on MySQL treated letters with and
  without marks as equal (now an explicit collation). Decision 158.
- 2026-12-22: `syntax.Vocab()` gives tools the vocabulary of the language: words with their kind, description and
  insertion pattern, built-in functions with signature, result and where they may be called, the events of a
  window and the properties written after a dot. Tests keep it in step with the parser and the checker.
- 2026-12-22: a program runs on a MySQL or PostgreSQL server. `app.slogic` writes `database schema "…";` without a
  database name, and the file `connection.ini` of the machine names the server (new package `connection`). The
  password in the file is replaced by a form encrypted with a key of the machine on the first start; the
  environment variable `SLOGIC_DATABASE_PASSWORD` comes first. A server database without the tables of the program
  gets them on the first start, as a new SQLite file does. New error `program.connection`, new example `server`. Decision 159.
- 2026-12-23: the debugging log as data for a tool. `sformbind.Debug` gets `Sink func(DebugEvent)` and `Quiet`;
  a `DebugEvent` carries the kind, time, window, element, event, the text of the line, the blocks of the script
  the event ran (`run.Block`: name, file, line; from the new `run.Instance.Ran`) and the error or refusal with
  the file and line of its statement (`run.UserError` gets `File` and `Line` for `fail`). `tools/demo/program`
  passes it on as `Program.Trace`, which works with or without `Debug`.
- 2026-12-23: `form.Form.Events()` lists the events the controls of a form raise (name, kinds, controls, row
  event, insert pattern), for editors that complete `on … in [ … ]`. The list comes from the form library, so
  `syntax.Vocab()` keeps only the events of the window and of data actions.
- 2026-12-23: the statement `log "text {expression}";` (decision 161) writes a line to the debugging log with the
  file and line of the statement: `syntax.LogStmt`, `run.Logger` for hosts, `sformbind.DebugLog` entries with
  `DebugEvent.File` and `Line`. `log` is now a reserved word: a function can no longer have this name.
- 2026-12-23: decision 162. New statement `message "…";`: a modal window with one button, shown when the event
  has finished and its data is saved (`syntax.MessageStmt`, `run.Message`, `run.Window.Message`). `ask` takes a
  kind before its text (`info`, `warning`, `error`, `question`), `title "…"` and three answers (`answers
  yesnocancel`, `cancel "…"`), where cancelling gives an empty value. Incompatible for hosts: `run.Window.Ask`
  now returns `run.Answer` (`Yes`, `No`, `Cancel`) and the interface has `Message`.
- 2026-12-23: decision 163. The module depends on `github.com/polestorm/gosqldiffgo v0.1.0`. `sqldb.Create`
  writes the tables with it (the statements are laid out differently and mean the same), and the new
  `sqldb.Compare` reads a live database and gives the changes and the script that would turn it into the schema
  of the program; nothing runs the script. `tools/demo/program.Ensure`: a program no longer starts on a database
  whose tables differ from its schema, also on an existing SQLite file, and says what differs.
- 2026-12-23: a database whose tables differ from the schema no longer stops the start: the program runs on it
  as before and the list of changes with the script is a warning (`Program.Log`). `program.Ensure` returns the
  warning as a second result.
- 2026-12-23: decision 164. A database that differs from the schema stops the start again, and now there is a
  way on: the tool writes `migration.sql` (every change with its id, class, reason and statements; changes that
  lose data as comments), `demo migrate DIR` runs the file after a person has read or corrected it and compares
  again, `-schema apply` makes the changes that lose no data without asking and `-schema ignore` starts with a
  warning. New: `sqldb.Difference.Steps`, `Difference.Migration`, `sqldb.Migrate`, error codes `migration.*`;
  `program.Program.Schema`, `Program.Migrate`, `program.SchemaError`. `program.Ensure` returns the difference.
- 2026-12-23: decision 165. A migration that changed the database is kept: the file as it ran goes to
  `migrations/` in the directory of the program, named by date, time and database, with a `-- done:` line.
  New: `program.MigrationsDir`.
- 2026-12-23: a migration reads better and fails with a name. Every change has a title in words
  (`Step.Title`, "new column Phone in Customers") and its code, table and object as fields; the file shows the
  title above the technical line, which no longer repeats the class. A failed statement names its change
  (`sqldb.Error.Step` and the message). New `sqldb.ReadMigration` reads a file back into steps, with `Off` for
  a change whose statements are still comments.
- 2026-12-23: a running program (`-watch`, the editor) compares its database again when a build finds the
  schema changed; decision 166 puts off databases kept by someone else.
- 2026-12-23: decision 168. `sqlimport` reads scripts with `gosqldiffgo/sqlread`; its own statement parser is
  gone and the API is the same. Results differ in a few places: an INTEGER key of SQLite is `auto` also when
  the key is written under the columns, a single-column `unique` stands at its column, statements inside
  trigger and procedure bodies are not counted, full-text and other special indexes and `tsvector` columns are
  skipped with a note, and the notes of this package carry no line number.
- 2026-12-23: decision 167. A text that does not stop the work: the program fills a cell of the status bar
  (`[Info].text = "…"; [Info].tone = "success";`), shown in `examples/cards`; needs gosformgo `a7da0f9`.
  `message` in that example now warns about a card without a year.
- 2026-12-23: decisions 169 to 171. The tool that runs programs with a database is now `slrun` (module
  `tools/slrun`, before `tools/demo`; the import path of its package `program` changed with it). Without a
  directory it runs the program next to it or offers the programs in the directories next to it, and a program
  shown on the same machine takes the next free port when `-addr` is not given. New command `slogic build`: the
  checked files of a program for the person who will use it, in `dist`, with `-connection` a connection file
  and with `-os` the `slrun` of that system from the directory `runners`.
- 2026-12-23: `go run ./release` in `tools/slrun` builds the `slrun` files of every system for `slogic build`,
  with their checksums.
- 2026-12-23: new package `deploy` says what the package of a program holds (`slogic build` copies the files);
  its errors have the codes `deploy.*`. The session cookie is marked `Secure` when the browser came over HTTPS
  (`X-Forwarded-Proto: https` from a proxy). New page [deployment.md](deployment.md).
- 2026-12-23: decision 173. The session cookie has a name of its own for every program, so programs under one
  host name no longer sign each other's users out (`Sessions.For`).
- 2026-12-24: `slogic build` without `-connection` removes a `connection.ini` that an earlier build left in the
  package and says so, so that an old password does not travel. `sformbind` follows sform's `Window.Ask`.
- 2026-12-24: decision 174. Forms of a program may hold Markdown notes and Mermaid diagrams
  (`<note format="markdown">`, `<note format="mermaid">`): `slrun` and `slogic run` draw them with gomdgo v0.2.1
  and gomermaidgo v0.3.3 through the new hook `sformbind.Markdown`. `slrun` grows from 22.0 to 26.6 MB. The
  example `issues` shows the flow of an issue as a diagram.
- 2026-12-24: fixes after a code review (decision 175). `--` inside `sql( … )` is the error `syntax.sql-comment`
  and no longer a silent subtraction. A loop over a grid follows the order of the page. Deleting a grid row
  refuses when someone else changed the row. A value of the database that is not a number of its column stops
  the event (`run.database`) and is no longer read as 0. An alias of the select list in `having` is written as
  its expression, so the query runs on PostgreSQL. A dollar-quoted text in a check of an imported schema keeps
  its content.
- 2026-12-24: more fixes after the review (decision 175). `check` no longer reports a window variable read by a
  grid query as declared twice, reads a query in parentheses as rows, reports an unknown word after a grid or
  after a variable that names a control, and counts `sql(delete …)` used as a value as a write. The parser
  reports an invalid UTF-8 byte inside texts and comments too, once for a file, and gives one error for a wrong
  statement in `rules`.
- 2026-12-24: more fixes after the review (decision 175). The text a user searches for in a grid column or a
  lookup is literal (`%` and `_` no longer widen the search; new `sqldb.LikeEscape`). A window on a table
  without a primary key is an error of `check`. The key of the machine is created atomically. A check of the
  schema takes a quoted column name; a migration file for MySQL reads backslash escapes.
- 2026-12-24: a decimal with a fraction goes to MySQL and PostgreSQL as a text, so the server stores every digit
  (decision 175); it used to go as a floating-point number.
- 2026-12-24: `div` and `mod` take whole numbers only (decision 175); a decimal argument is a type error in code
  and in `sql( … )`, because the engines disagreed on how to make a whole number of it.
- 2026-12-24: `cast(x as bool)` and `cast(x as date)` mean the same on every engine (decision 175): a number
  other than zero is true, also a negative one and also on PostgreSQL, and a date loses its time on SQLite too.
- 2026-12-24: division by zero in a query (`/`, `div`, `mod`) gives an empty value on every engine (decision
  175); PostgreSQL used to stop the query and MySQL in strict mode stopped a write.
- 2026-12-24: `coalesce` checks the types of all its values, a second `database …;` line in `app.slogic` is the
  error `program.database`, and an insert for which the database gives no key stops the event (decision 175).
- 2026-12-24: one query returns at most 100 000 rows (`run.MaxRows`); a longer result stops the event with
  `run.limit` and is not read to the end (decision 175).
- 2026-12-24: a decimal parameter that is not stored into a column is cast to a number on MySQL and PostgreSQL,
  so two script values compare as numbers (`sqltext.RenderExact`); `cast(x as bool)` takes a number, not a text.
- 2026-12-24: an empty field of a new record leaves the column to the database, also a text field of a
  `not null` column with a default: the window of a record used to store an empty text there (decision 175).
- 2026-12-24: the module depends on `github.com/polestorm/gosqldiffgo v0.1.1` (signed tag). A quoted column name
  with a doubled quote (`"a""b"`) is no longer split into a name and a type when a script is imported.
- 2026-12-25: a program run through `sformbind.App` has every named style of sform (`styles.Install`, ADR 0066 of
  gosformgo): the styles and their fonts moved out of the core of sform into the package `sform/styles`.

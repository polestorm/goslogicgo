# Error codes

Every problem is reported with a stable code, an English message and the place in the file (`line:col`, counted
in characters). A code never changes its meaning, so a program may translate messages by code. The groups are `syntax.` for slogic source files, `sql.` for the contents of `sql( … )`, `schema.` for the schema
file, and `program.` and `name.` for the check of a whole program directory. The type check will add its own.

## Source files

| Code | Meaning |
|---|---|
| `syntax.not-slogic` | The file does not start with `form`, `function`, `database` or `start`. Lines `library …;` may stand before `database` or `start`. It is the only error reported for such a file. |
| `syntax.too-many-errors` | The error limit (20 unless changed) was reached; reading stopped. |
| `syntax.bad-char` | A character that cannot start any token, a lone `$` or `@`, or bytes that are not UTF-8. |
| `syntax.unterminated` | A text, a `/* … */` comment or an `sql( … )` without its end. |
| `syntax.unexpected` | A token other than the one the grammar needs here; the message names both. |
| `syntax.dollar` | A variable name written without `$`. |
| `syntax.bare-name` | A bare name where a value is needed; the message shows the three ways to write it (`$x`, `[x]`, `@x`). |
| `syntax.single-quote` | A text in single quotes outside `sql( … )`. |
| `syntax.sql-comment` | `--` inside `sql( … )`: SQL comments do not exist there; a comment is `//` or `/* … */`, and subtracting a negative number needs a space (`1 - -2`). |
| `syntax.sql-verb` | `sql( … )` that does not start with `select`, `insert`, `update` or `delete`. |
| `syntax.unknown-type` | A type name outside the fixed list. |
| `syntax.unknown-action` | `before` or `after` with a word that is not a data action. |
| `syntax.misplaced` | A declaration that does not belong in this kind of file, or a second `form` line. |
| `syntax.outside-block` | A command at the top level of a file. |
| `syntax.rule-not-assignment` | Something other than an assignment inside `rules { … }`. |
| `syntax.else-required` | A conditional expression without `else`. |
| `syntax.as-needs-block` | `new [Window] as $name` without the block that uses the name. |
| `syntax.let-needs-value` | `let` without an initial value. Only an array may leave it out: `let $names: text[];`. |
| `syntax.outside-loop` | `break` or `continue` outside a loop. The block `as $w { … }` of a window belongs to no loop around it. |
| `syntax.not-statement` | An expression whose value is not used. |
| `syntax.bad-target` | An assignment to something that cannot hold a value. |
| `syntax.too-deep` | Nesting deeper than 100 levels, or more than 5000 operations in one chain. |

## Queries

Reported for the contents of `sql( … )`. A query with an error gives one error.

| Code | Meaning |
|---|---|
| `sql.unexpected` | A token other than the one the query grammar needs, a function called with the wrong number of values, `==`, a text in double quotes that is not one name or a table written with `@`. |
| `sql.out-of-scope` | A construct of SQL that slogic does not support; the message names it (`union`, `with`, window functions, `right join`, `offset`, `insert … select` and others). |
| `sql.unknown-function` | A function outside the fixed list of functions of a query. |
| `sql.where-required` | `update` or `delete` without `where`. Every row is written out: `where true`. |
| `sql.columns-required` | `insert` without its list of columns. |

## Schema file

Reported by package `schema`. A schema file can also give `syntax.bad-char`, `syntax.unterminated` and
`syntax.too-many-errors`.

| Code | Meaning |
|---|---|
| `schema.no-dialect` | The file does not start with `schema for sqlite;`, `schema for mysql;` or `schema for postgresql;`. |
| `schema.unknown-dialect` | An engine other than those three. |
| `schema.unexpected` | A token other than the one the grammar needs here. |
| `schema.unsupported` | A statement other than `create table` and `create index`, or something the schema file does not have: `on update`, an engine's own word for `auto`, a function or arithmetic in a `check`, an index with a condition, and others. |
| `schema.unknown-type` | A column type outside the list. |
| `schema.duplicate` | A table or a column named twice (names are compared without regard to case). |
| `schema.primary-key` | A second primary key, or a key or constraint naming a column the table does not have. |
| `schema.unknown-reference` | `references` a table or column that the file does not have. |
| `schema.auto` | `auto` on a column that is not an `int` column forming the whole primary key. |
| `schema.decimal` | `decimal` without its precision, or with a scale larger than the precision. |
| `schema.on-delete` | `on delete set null` on a column that cannot be empty. |
| `schema.check` | A `check` that names a column the table does not have. |

## Program directory

Reported by package `check` (`slogic check DIR`), together with the errors of every file in the directory.

| Code | Meaning |
|---|---|
| `program.start-required` | The directory has several windows and `app.slogic` does not name the first one with `start [Window];`. |
| `program.start` | `start [Window];` stands twice in `app.slogic`; a program has one start window. |
| `program.unknown-window` | `start`, `open`, `new` or `form` names a window whose `.sform.xml` file does not exist. |
| `program.no-database` | A table or a query is used, but `app.slogic` has no `database …;`. Reported once for a file. |
| `program.schema-file` | The schema file named in `app.slogic` cannot be read. |
| `program.connection` | `connection.ini` has a mistake (the message names the line), or the database is named twice: a program with `connection.ini` writes `database schema "…";` without a file name, a program on SQLite names its file and has no `connection.ini`. Also: `engine` in the file differs from the schema. |
| `program.database` | `database …;` stands twice in `app.slogic`; a program has one database. |
| `program.runmode` | `runmode …;` names a mode other than `browser`, `window` and `server`, or the line stands twice. |
| `program.language` | `language …;` names a language other than `en` and `pl`, or the line stands twice. |
| `program.name` | The name or the version in `program "…" version "…";` is empty or holds `{…}`, or the line stands twice. |
| `program.login` | `login [Window];` stands twice in `app.slogic`, or names the start window. |
| `program.library` | `library …;` names a library the tool was not built with, one library twice, or a library with the name of a `.slogic` file of the program. A program with libraries is checked by the `slrun` of its application, or by `slogic check` when the line says `from` or names a library of slogic. |
| `program.library-source` | In `library x from "…" version "…";` the text after `from` is neither the path of a Go package nor a directory that starts with `./` or `../`, or the version is missing, wrong, or given for a directory. |
| `program.binary` | `binary "…";` is not a name of a file (letters, digits, dots, hyphens and underscores, without `.exe`) or stands twice. |
| `program.file-name` | `form [Name]` stands in a file with another name. |
| `program.form-file` | A form file that the form library does not accept; the message gives its reason. |
| `name.unknown-table` | A table the schema does not have, or a table or alias the query does not have. |
| `name.unknown-column` | A column that no table of the query has, a column of `insert` or `update` that its table does not have, or a number of values that does not match the columns of `insert`. |
| `name.ambiguous-column` | A column without its table that several tables of the query have. |
| `name.autosave` | `autosave` after `form` in a window that shows no record of a table. |
| `name.no-record` | `save`, `delete`, `new`, `first`, `prior`, `next` or `last` in a window that shows no record of a table (`form [W] for @Table;`), or a window over a query or a variable: it holds one record of a table. |
| `name.key-count` | `@Table(…)` or `open [Window](…)` with a number of values other than the columns of the primary key, on a table without a primary key, or on a window that shows no record. |
| `name.unknown-function` | A function, a file of shared functions or a function of a library that does not exist, or a library that `app.slogic` does not name. |
| `name.arg-count` | A function called with the wrong number of values. |
| `name.unknown-control` | A control that the form of the window does not have, or a control named in a file that is not a window. |
| `name.unknown-event` | An event that the control, or the form itself, does not raise; the message lists the ones it does. |
| `name.no-row` | `as $row` for an event that concerns the whole grid: `on click in [Orders] as $row`. The message lists the events that bring a row: `on select` when the user goes to a row, `on open` for a double click or Enter. |
| `name.unknown-kind` | A kind of control in `[Box].kind` that the form library does not have. |
| `name.not-a-grid` | `grid`, `detail`, `rules in` or `before`/`after … in` naming a control that has no rows, or the rows of a grid used in the script that never says where they come from. |
| `name.unknown-property` | A word after a control that is neither a word of the language nor an attribute of that kind of control. Also `.old` and `.changed` anywhere but on a field or a column of the record of the window, and `.count` or `.value` of a plain value. |
| `name.not-variable` | A property set by the script that the form file does not name in `var`. |
| `name.unknown-variable` | A variable that is not declared where it is used; a variable lives to the end of its block. |
| `name.duplicate-variable` | A variable declared twice in one block; the case of letters does not tell names apart. |
| `name.no-link` | `detail` rows of a table that has no foreign key to the table of the window, or has several and names none with `by`. |
| `type.mismatch` | A value of one type where another is needed: in an assignment, an operation, a call, a loop or `fail`. |
| `type.number` | A number in the script that does not fit: a whole number above 9223372036854775807, or a decimal longer than 200 digits. |
| `type.row-number` | A row taken by its number: `[Lines][0]`. Walk the rows with `for $row in [Lines] { … }`, or take the row the event gives. |
| `type.narrowing` | A decimal where an int is needed; the message suggests `round(…)` or `div(…, …)`. |
| `type.condition` | A condition of `if` or `while` that is not true or false. |
| `type.null-needs-type` | `let $x = null;` or `let $x = list();` without a type. |
| `type.step` | A counting loop with `step 0`. |
| `type.index` | A constant number of an element that no array has, such as `$a[0]`: the elements are numbered from 1. |
| `type.return` | `return` that does not fit the function, or a function with a result that may end without `return`. |
| `type.close` | A window that closes with values of different types. Also `close`, `delete`, `cancel` or an action after which a block closes the window, inside a function: a function cannot end the event of a window. |
| `type.no-login` | `user.id` in a program where no `login` statement says what the key of a person is. |
| `type.logout` | `login` or `logout` inside a function; they end the event of a window. |
| `type.fill` | `fill` that cannot work: the target is one control and not a row, a group or the window; the source is not a row; without `matching` the source has no list of columns (`*`, `@Table(key)`), a column has no name or no field in the target. |
| `rule.duplicate` | Two rules for one property. |
| `rule.assigned` | A command that sets a property a rule sets. |
| `rule.cycle` | Rules that depend on each other in a circle; the message lists them. |
| `rule.query` | A rule that changes the database, opens a window or asks the user, or calls a function that does. A rule may read the database. |
| `run.write-before-window` | A block that has changed data and then waits for the result of a window or for the answer to `ask`. |
| `grid.read-only` | The form lets the user change the rows of a grid, and its query joins tables or does not give the primary key. |
| `grid.columns` | A grid of `sqlmeta.rows(…)` without `columns="program"` in the form file, or a grid with `columns="program"` and another source. |
| `grid.not-supported` | A grid the machine does not run yet: filled from a variable (`grid [Lines] for $rows;`), or `detail … of [Grid]`, rows that belong to a row of another grid. |
| `rule.not-readonly` | A rule for the value of a field or column the user can change; the form file needs `readonly="true"`. |
| `name.source-mismatch` | `source` of a lookup names another table than the foreign key of its column. |
| `name.no-list` | A lookup on a column that has no foreign key, in a form that gives no `source`. |
| `warn.idle-button` | Warning: a button with no `type`, no `result` and no `on click`. |
| `warn.unreachable` | Warning: statements right after `break` or `continue` in the same block, which never run. |
| `warn.spelling` | Warning: a name written in other letter case than where it is declared. |

## Errors of a running program

The machine (package `run`) stops the event and reports one of these. What `fail` says is not in the list: it
is a message for the user, shown as the script wrote it.

| Code | When |
|---|---|
| `run.limit` | The event took more steps than allowed, functions called each other too deep, or a text, a number or a file grew too long. The limit is counted, never timed, so the program stops at the same place on every machine. |
| `run.divide-by-zero` | `/`, `div` or `mod` by zero. |
| `run.overflow` | A whole number or a date that does not fit. |
| `run.window` | The window refused to read or to set a property, or the machine was given no date for `today()`. |
| `run.not-supported` | A part of the language the machine does not run yet and the check did not stop. Also `login`, `logout` and `user` in a host that does not know who is signed in. |
| `run.no-property` | A control taken from `[Group].*` has no such property, for example `.enabled` of a number field. Walk one kind instead: `[Group].button`. |
| `run.no-record` | A value put into a row that was not found: `let $c = @Customers(7); $c.Name = "x";` when there is no customer 7. Ask `$c.isSet` first. |
| `run.no-table` | `sqlmeta.fields` or `sqlmeta.indexes` was asked about a table the database does not have. Ask `sqlmeta.tableExists` first. |
| `run.index` | An element of an array that is not there, an empty number of an element, `repeated` with a count that is empty or below 0, or `split` with an empty separator. |
| `run.loop` | A counting loop with an empty bound or step, one that is not a whole number, or a step of 0. |
| `run.login` | `login` with an empty key. |
| `run.library` | A function of a library failed for a reason the user cannot correct; the message names the function and gives its error. A library reports data the user can correct with a code of its own, such as `label.text`. |
| `run.no-value` | A function of a library needs a value and got an empty one. A message for the user, at the field when the value comes straight from one. |
| `run.no-database` | The program asks the database, and the machine was given none. |
| `run.database` | The database refused a query or a transaction; the event's changes are rolled back. |
| `run.conflict` | Someone else changed the record since the window read it; `save` or `delete` wrote nothing. A message for the user, with the changed fields. |
| `run.record-gone` | The record the window was to show or save is no longer in the database. A message for the user. |
| `run.unsaved` | `first`, `prior`, `next` or `last` in a window with changes that were not saved; the window stays on its record. A message for the user. |
| `run.internal` | A program that the check should have rejected. |

## Errors of writing a query

Package `sqltext` writes the query of `sql( … )` for one engine.

| Code | When |
|---|---|
| `sqltext.no-query` | The expression has no parsed query. |
| `sqltext.unsupported` | A part of a query the package cannot write for the engine. |


## Errors of a migration

Package `sqldb` runs the file that changes a database into the schema of the program (`Migrate`).

| Code | When |
|---|---|
| `migration.not-a-migration` | The file does not start with the two heading lines `Difference.Migration` writes. |
| `migration.stale` | The database or the schema changed since the file was written; nothing ran. |
| `migration.failed` | A statement failed, or a check query gave rows. Where the engine has transactions, nothing was changed. |

## Errors of building a package

Package `deploy`, which the command `slogic build` uses.

| Code | Meaning |
|---|---|
| `deploy.system` | The target system is not `windows`, `macos` or `linux`. |
| `deploy.processor` | The processor is not `amd64` or `arm64`, or it was given without a system. |
| `deploy.program` | The program, read as the package will hold it, has errors; they are returned next to this one. |
| `deploy.connection` | The connection file for the package cannot be read. |
| `deploy.libraries` | The package was built with other versions of its libraries than this `slrun` has, or without one of them; the message lists the differences. |
| `deploy.sealed` | The password of the connection file is sealed with the key of the author's machine, so no other machine can read it. |


## Errors of the libraries of slogic

| Code | Who sees it | Meaning |
|---|---|---|
| `barcode.text` | the user, in English or Polish | the barcode does not take this text; the message says what it takes |
| `barcode.too-long` | the user, in English or Polish | the text does not fit in the barcode |
| `barcode.kind` | the log | the program names a kind of barcode that does not exist |
| `barcode.size` | the log | the program asks for a module outside 0.1–10 mm or 1–40 pixels |

The codes for the log stand at the start of the message of a `run.library` error.

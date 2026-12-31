# Examples

Each directory is one small, complete program: a pair of files per window (`Name.sform.xml` for the form,
`Name.slogic` for its logic) and, when the program needs them, a database schema and an `app.slogic` file. The examples are the reference for the
syntax while the language is being designed, and later the material for learning it.

| Example | Shows |
|---|---|
| [`hello/`](hello/) | the hello-world program: one window, one rule and an `app.slogic` that only names the language (`language pl;`) |
| [`calculator/`](calculator/) | a small program: one window, no database; rules that recalculate fields |
| [`months/`](months/) | text functions, a counting loop and arrays: lines typed as `month: amount` are split, checked and added up by month (`substring`, `position`, `split`, `join`, `for … to`, `continue`, `add … to`) |
| [`structure/`](structure/) | **runs with SQLite**: a browser of the structure of a database, also one the program knows nothing about (`library sqlmeta;`): a list of tables, the fields and indexes of the chosen one, the way to the table a field points to, and the rows themselves |
| [`contacts/`](contacts/) | **runs with SQLite**: a list with search and a filter (`CustomersWindow`), a record window with defaults, checks before saving and deleting, buttons that go to the first, previous, next and last record (`CustomerForm`) |
| [`server/`](server/) | **runs with PostgreSQL**: the program of `cards/` on a database server. `app.slogic` says `database schema "schema.sql";` and names no database; `connection.ini` on the machine does (copy `connection.example.ini`). The first start makes the tables in the database the file names |
| [`barcodes/`](barcodes/) | **runs with a file `slogic compile` makes** (it needs the Go compiler): a barcode for a typed text, with a library that comes with slogic (`library barcode;`). A text the barcode does not take gives a message to the user. The functions are listed in [libraries/README.md](../libraries/README.md) |
| [`labels/`](labels/) | **runs with a file `slogic compile` makes** (it needs the Go compiler; by hand: `go run ./labels ../../examples/labels` in `tools/slrun`): a program that calls functions written in Go. `app.slogic` names the library and its place (`library label from "./label";`), `label.draw(…)` gives a picture as a value of the type `file`, `<viewer>` shows it, and `<file>` gives the script a file of the user. The library is [`labels/label/label.go`](labels/label/label.go); how to write one is in [docs/libraries.md](../docs/libraries.md) |
| [`cards/`](cards/) | **runs with SQLite**: one record window that walks the rows of its table with `first`, `prior`, `next` and `last` (`CardForm`); `autosave` saves a changed card on the way, a cell of the status bar says that the card was saved (`[Info].text = …`, a text that does not stop the work), `message` warns about a card without a year, and `before save` can stop the move |
| [`holidays/`](holidays/) | **runs with SQLite**: Polish public holidays of a year computed in the script, with Easter by whole-number arithmetic (`Calendar`), inserts in a loop, a counter of working days between two dates |
| [`issues/`](issues/) | **runs with SQLite**: a register of nonconformities, a first exercise for a quality system: numbers from a counter inside the save transaction (`Numbering`), states changed by buttons, rules for what is visible, a `log` line for the debugging log, a list that waits for the record window and then recounts, a Markdown note with a Mermaid diagram of the flow |
| [`products/`](products/) | **runs with SQLite**: a lookup field filled from a foreign key (`ProductForm`), a rule that reads a column of the chosen record (`[CategoryId].Vat`), a list over a query with a join and a computed column, a total that is counted again when the record window closes |
| [`login/`](login/) | **runs with SQLite**: signing in against password records in the database (`passwordVerify`), a message for the whole window when it fails, `login` when it succeeds, a program closed to everybody who is not signed in (`login [LoginWindow];`), `user.id`, `logout`, changing the password (`passwordHash`); test logins in [`login/README.md`](login/README.md) |
| [`shop/`](shop/) | **runs with SQLite**: a record form read from and written to a table (`ProductForm`), browsing a large table with search, sorting and paging (`ProductsWindow`), editing a table in place (`CategoriesWindow`) |
| [`orders/`](orders/) | **runs with SQLite**: master-detail: an order with its lines in one window (`OrderForm`), a calculated column, a default for a new record, saving both in one transaction; a list with a value computed by the database (`OrdersWindow`) |
| [`invoices/`](invoices/) | **runs with SQLite**: a whole small application: a main window with a menu (`MainWindow`), lists and record forms, a master-detail invoice with rules (`InvoiceForm`), a window that returns a value (`CustomerForm`), files with shared functions (`Pricing`, `Numbering`), document numbering inside the save transaction, date arithmetic, the engine-neutral schema file |

Every example passes `slogic check DIR`: syntax, names against the schema and the form files, types and rules.

## Running an example

All the examples run in a browser; `hello` and `calculator` need no database. The tool that serves the others links
a SQLite driver and is a
module of its own, `tools/slrun`:

```
cd tools/slrun
go run . ../../examples/contacts
```

With `-watch` (before the directory, also in `slogic run`) the tool reads the program again when a script, a
form or a SQL file changes: reload the page to see the change. A program with errors does not replace the
running one, open windows lose what was typed, and a changed `schema.sql` does not change a database that
already exists: the tool compares the two again, as described below. In the same mode a tool that was built again in the same place starts its new version by
itself, at the same address (not on Windows).

A database whose tables differ from `schema.sql` (the schema changed after the database was made) stops the
start: the tool lists the changes and writes them to `migration.sql` in the directory of the program, every
change with its statements and the ones that lose data as comments. Read the file, correct it if needed, and
run it with `go run . migrate ../../examples/contacts`; the tool compares again and says what is
left. A file that ran is kept in `migrations/`, named by date and time. `-schema apply` makes the changes that lose no data without asking, and `-schema ignore` starts the
program on the database as it is.

With `-debug` the windows show a debugging log where their forms have a `<debug>` element: one line for every
event with its arguments, and the files of the program when it starts. Without the flag the element takes no
room.

The database file is created next to the program on the first run, from `schema.sql` and `seed.sql` (rows only: `insert into … values …` with plain values); delete it
to start again.
The form files pass `sform check`.
Comments inside the files are in English; the texts the user sees are in Polish.

## Giving a program to someone

The person who uses a program needs one file, `slrun` (the tool above, built for their system), and the
directory of the program next to it. `slogic build` makes that package:

```
slogic build examples/contacts                 # examples/contacts/dist/contacts/: the files of the program
slogic build -os windows examples/contacts     # examples/contacts/dist/windows/: slrun.exe and contacts/
slogic build -connection client.ini -o pack examples/server
```

It checks the program first and copies the scripts, the forms and the SQL files only: the database, the
author's `connection.ini`, `migration.sql`, the sample data of the forms and anything else stay, and the command names what it left. With
`-os` it adds the `slrun` of that system, taken as a ready file from the directory `runners` next to `slogic`
(`slrun-windows-amd64.exe`, `slrun-macos-arm64`, `slrun-linux-amd64`) or named with `-runner`; how to build
those files is in [docs/testing.md](../docs/testing.md). The program travels as text files that can be read
and changed.

`slrun` started without a directory runs the program in its own directory or, when the directories next to it
hold several programs, shows a list of them. Several programs run side by side: each takes the next free port.
As a server (`-runmode server`) one `slrun` serves one program at the address given with `-addr`, to all its
users; it speaks HTTP only, so HTTPS needs a proxy in front of it.

## Editing an example

The project editor lives in its own repository, `gostudiogo` (until 2026-12-21 it was `tools/studio` here): the
files of a program on the left, a live preview of the form with its source below, the script on the right,
problems as you type, a property list and the running program. It writes files in the directory it is given, so
work on a copy of an example. How to build it is in its `docs/testing.md`.

## Sample data of the forms

Every form has a `*.sdata.xml` file next to it: the values of its window, as a form data document of gosformgo.
An editor shows a form with them without running the program; the running program does not read them. They are
written from the example's own database: `SLOGIC_WRITE_SDATA=1 go test -run TestExampleData ./runner` in
`tools/slrun`, and the same test checks that every file fits its form.

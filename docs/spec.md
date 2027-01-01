# Specification of the slogic language

As of 2026-12-20, working version. This document describes the language as it is after the decisions in
[ADR 0001](adr/0001-scope-and-language.md): without history and without rejected variants. A number in brackets is the point
of the ADR that a rule comes from. It is a link to that point. The mark **(P)** means a proposal that
the owner has not confirmed yet.
Questions without an answer are in [`adr/open-questions.md`](adr/open-questions.md), an overview of the notation
is in [`syntax.md`](syntax.md), the grammar with diagrams in [`grammar.md`](grammar.md), and programs that work on paper are in [`../examples/`](../examples/).

The check and the machine are built from this specification, and their tests are checked against it ([13](adr/0001-scope-and-language.md#13)).

## 1. What the language is for

slogic is a small, strictly typed language for programming windows described in sform files (`*.sform.xml`)
and for connecting them with a database ([1](adr/0001-scope-and-language.md#1), [2](adr/0001-scope-and-language.md#2)). Two engines with different tasks work in it ([92](adr/0001-scope-and-language.md#92)):

- **slogic** works on the data of the window: fields, rows of grids, variables;
- **the database** works on many rows at once, and its work is written inside `sql( … )`.

The parentheses of `sql( … )` are the border between them, visible in writing.

## 2. The program and its files

| File | Content |
|---|---|
| `app.slogic` | the name of the program, its database and the start window: `program "Sklep" version "1.0";` ([145](adr/0001-scope-and-language.md#145)) `database "shop.sqlite.db" schema "schema.sql";` (a program on a server: `database schema "schema.sql";`, [159](adr/0001-scope-and-language.md#159)) `start [MainWindow];` ([125](adr/0001-scope-and-language.md#125)) `language pl;` ([178](adr/0001-scope-and-language.md#178)) `runmode window;` ([147](adr/0001-scope-and-language.md#147)) `login [LoginWindow];` ([150](adr/0001-scope-and-language.md#150)) `library label;` or `library label from "./label";` and `binary "etykiety";` ([176](adr/0001-scope-and-language.md#176)); needed only when it has something to say ([102](adr/0001-scope-and-language.md#102)) |
| `Name.sform.xml` | the look of the window (sform format); there is no logic in it |
| `Name.slogic` | the logic of the window `Name`; it begins with the statement `form [Name] …;` ([35](adr/0001-scope-and-language.md#35)) |
| `Name.slogic` without a window | a shared file: functions only ([83](adr/0001-scope-and-language.md#83), [84](adr/0001-scope-and-language.md#84)) |
| `schema.sql` | the schema of the database in a neutral notation (chapter 13) |

A window and a shared file are included just by using the name: `open [ProductForm];`, `Pricing.gross(…)`.
The exception is a library in Go, which `app.slogic` names (chapter 14).
There are no words `uses`, `import`, `include` ([78](adr/0001-scope-and-language.md#78), [83](adr/0001-scope-and-language.md#83)). A file is found regardless of the case of letters. Two files
that differ only in case are an error ([67](adr/0001-scope-and-language.md#67)).

When `app.slogic` is needed ([102](adr/0001-scope-and-language.md#102)):

- `start [Name];` is required when the directory has more than one `.sform.xml` file. When there is one window, that
  window is the start window. The compiler never chooses a window by itself. The line names a window, never a function; what
  has to happen at the start goes into `on create` of that window.
- The lines stand in any order, each at most once; only `library` may stand several times, once for each library.
- `database …;` is required when any file uses `@` or `sql( … )`.
- A program on SQLite names the database file in this line. A program on MySQL or PostgreSQL does not name the database in it
  (`database schema "schema.sql";`): the server, the account and the database are given by the file `connection.ini` in the
  directory of the program. The file belongs to the computer, not to the program: it does not travel with the scripts. The same
  thing given in both places is the error `program.connection` ([159](adr/0001-scope-and-language.md#159)).

  ```
  [connection]
  host = 127.0.0.1
  user = shop
  pass = tajne
  base = shop
  ```

  Fields: `host` (127.0.0.1 by default), `port` (by default the usual port of the engine), `user`, `pass`, `base` and
  the optional `engine`, which must agree with the schema. The password is typed in plain text. At the first
  start the program replaces it with a form encrypted with the key of the computer (`pass = sealed:1:…`). The environment
  variable `SLOGIC_DATABASE_PASSWORD`, when it is set, takes precedence over the file.
- `runmode browser;`, `runmode window;` or `runmode server;` says how the program wants to be shown after it starts:
  in a tab of the default browser, in an application window without bars and tabs (Edge or Chrome; when there is neither, as
  `browser`) or not at all (the program only listens). Without this line it is `browser`. The flag `-runmode` of the command
  that starts the program takes precedence ([147](adr/0001-scope-and-language.md#147)).
- `language pl;` or `language en;` chooses the language of the texts that the program does not write itself (buttons of questions,
  error messages) and the notation of numbers and dates. Without this line it is `en`. The flag `-lang` of the command that starts
  the program takes precedence ([178](adr/0001-scope-and-language.md#178)).
- `program "Name" version "1.0";` is optional, at most once; `version` can be left out. Both texts are
  constant (without `{…}`) and not empty. The application bar shows them as "Name 1.0". Without this line the name is the title
  of the start window ([145](adr/0001-scope-and-language.md#145)).

The smallest program is two files: `Calculator.sform.xml` and `Calculator.slogic`.

The file of a window consists of declarations (bindings, window variables, functions) and blocks (`rules`, `on`, `before`, `after`).
Commands stand only in blocks and in functions ([72](adr/0001-scope-and-language.md#72)).

## 3. General notation

- A statement ends with a semicolon. Spaces and line breaks have no meaning ([15](adr/0001-scope-and-language.md#15)).
- A block stands in braces `{ … }`, also when it has one statement ([23](adr/0001-scope-and-language.md#23)).
- Comments: `// to the end of the line` and `/* block */`, also inside `sql( … )`. There are no SQL comments
  (`--`, `#`) ([25](adr/0001-scope-and-language.md#25)).
- **Case of letters** ([67](adr/0001-scope-and-language.md#67)): the words of the language are written in any case (standard: lower case). Names are found
  regardless of case, but a spelling different from the declaration gives a warning. The database and sform always get
  the spelling from the declaration. `$total` and `$Total` are one variable.
- When a choice is needed, clarity takes precedence over brevity ([66](adr/0001-scope-and-language.md#66)).
- The indent is two spaces per level, as in `*.sform.xml` files. This is a custom of the examples and the editor. The compiler
  does not check it ([151](adr/0001-scope-and-language.md#151)).
- The order in the script of a window ([152](adr/0001-scope-and-language.md#152)): declarations (`form`, `grid`, `detail`), then the rules in one block
  (`rules`, below it `rules in [Grid]`), then the events of the window in the order of the life of a record (`on create`, `on show`,
  `after new`, `before save`, `after save`, `before delete`, `after delete`), then the events
  of controls, control by control in the order of the form, and functions at the end. This is a custom too: the compiler
  does not check the order.

## 4. Names: three sources, three signs

| Notation | Source | Examples |
|---|---|---|
| `[x]` | sform file: window, control, grid ([16](adr/0001-scope-and-language.md#16), [49](adr/0001-scope-and-language.md#49)) | `[Price]`, `[Lines]`, `[OrderForm]` |
| `@x` | database: table ([42](adr/0001-scope-and-language.md#42)) | `@Orders`, `@Products($id)` |
| `$x` | script: variable, parameter, name given by `as` ([93](adr/0001-scope-and-language.md#93), [101](adr/0001-scope-and-language.md#101)) | `$total`, `$row`, `$record` |

Bare names are code, not data: words of the language, functions (`today()`, `gross(…)`, `Pricing.gross(…)`) and, inside
`sql( … )`, tables and columns.

**A name is given by `as`** ([101](adr/0001-scope-and-language.md#101)): to the record of the window (`form [X] for @T as $record;`), to the row of a grid or the
sender of an event in the header of a block (`on change in [Lines] as $row { … }`), to a new record (`new [X] as $inv { … }`).
Parentheses always contain values: the arguments of a function, the key in `open [X](…)` and in `@T(…)`.

After a dot a name is written without a sign: `$row.Price`, `[Lines].count`. When a column has the same name as a word of the
language, the word wins, and the column is written with the sign of its source: `$row.@count` (database), `$row.[count]`
(form) ([65](adr/0001-scope-and-language.md#65)).

`[` in the place of a value begins a name from the form; `[` after a value is an index ([16](adr/0001-scope-and-language.md#16)).
A row of a grid is not taken by its number: `[Lines][3]` is the check error `type.row-number`. Rows come from the loop
`for $row in [Lines] { … }` or from an event ([179](adr/0001-scope-and-language.md#179)).

## 5. Types and values

Simple types ([62](adr/0001-scope-and-language.md#62)): `text`, `int`, `decimal`, `bool`, `date`, `datetime`, `file` ([176](adr/0001-scope-and-language.md#176)). There is no floating-point type;
`decimal` is exact. In addition there are a row and a list of rows ([7](adr/0001-scope-and-language.md#7)). The type of a row of a table is written with the name of
the table, `$c: @Customers`, and it accepts the record of the window, a row of a grid bound to that table and a row from the
database ([105](adr/0001-scope-and-language.md#105)). A row from `sql( … )` has no type name.
**An array** is written with `[]` after the type of its elements: `text[]`, `decimal[]` ([186](adr/0001-scope-and-language.md#186)). Its elements have one simple type.
The author does not declare types of their own.

Types are strict ([3](adr/0001-scope-and-language.md#3)): there are no silent conversions between text and number. An `int` used next to a `decimal` becomes
a `decimal`. In the other direction `round(…)` must be written ([111](adr/0001-scope-and-language.md#111)). A decimal value
that goes to a field or a column is rounded to its number of decimal places, half away from zero ([114](adr/0001-scope-and-language.md#114)):
after `sql(insert into Prices (Price) values (10 / 3));` a `decimal(12,2)` column holds 3.33 on every engine.
A field
with two decimal places after `[Amount] = 10 / 3;` gives the script and the rules 3.33, that is, what the user sees. A variable keeps
the full precision, and a field without a number of decimal places in the form file keeps all digits. The compiler takes the types of fields and columns from the form file and from the schema of the database ([5](adr/0001-scope-and-language.md#5)).

**A file** (`file`) is a name and content: a document or a picture. It comes from a `<file>` field and from a library function. It is
accepted by a `<file>` field, a `<viewer>` preview and a library function. A variable with a file has `$file.name`, `$file.size` (in
bytes), `.isSet` and `.isEmpty`. Two files are equal when they have the same name and content. A file does not go into a text or into
a query. After a form field `.name` means the name of the control, so the file must first be taken into a variable.

### Arrays

```
let $names: text[];                    // an empty array
let $days = list("pn", "wt", "śr");    // three texts
let $sums = repeated(0.00, 12);        // twelve zeros
add "czw" to $days;                    // a new element, always at the end
$sums[3] = $sums[3] + 150;             // the third element
let $first = $days[1];
for $day in $days { … }                // every element
for $i = 1 to $sums.count { … }        // every element with its number
```

- The elements are numbered from 1 ([187](adr/0001-scope-and-language.md#187)). A number that no element has stops the event with `run.index`, when reading and when setting;
  a constant one below 1 is a compile error ([188](adr/0001-scope-and-language.md#188)).
- Only an array may be declared without a value; it starts empty ([191](adr/0001-scope-and-language.md#191)). An array is never `null`: without elements `.isEmpty` is true and
  `.count` is 0.
- A whole number put into a `decimal[]` becomes a decimal. An element itself may be empty.
- An array is a value: `let $b = $a;` makes a copy, and a function changes only its own copy; it gives an array back as its result
  ([189](adr/0001-scope-and-language.md#189)). A loop walks the elements as they were when it started.
- An array does not go into a field, a text, a comparison or a query. `join` makes a text of it.
- An array has at most 100 000 elements and 64 MB; beyond that the event stops with `run.limit`.

### The empty value

Every value can be empty; the notation is `null`. The rule ([68](adr/0001-scope-and-language.md#68)): **empty is equal only to empty, it is neither
greater nor less than anything, and arithmetic with empty gives empty.**

- `==` and `!=` always give true or false: `empty == empty` is true.
- `<`, `>`, `<=`, `>=` with an empty value give false.
- `empty + 1` is empty.
- An empty logical value used as a condition counts as false, so `not empty` is true ([115](adr/0001-scope-and-language.md#115)).

**Text** ([55](adr/0001-scope-and-language.md#55)): there is one empty text. `NULL` and `''` from the database are the same, and in concatenation the empty text
behaves like an empty string.

Emptiness is checked with a dot ([54](adr/0001-scope-and-language.md#54)): `.isEmpty` and `.isSet` (`isSet` is `not isEmpty`). A fallback value is given by
`$a ?? $b`. Inside `sql( … )` the rules of SQL apply (chapter 12).

## 6. Variables

```
let $count = 0;                  // int
let $total = 0.00;               // decimal
let $limit: decimal = null;      // empty, with an explicit type
```

- `let` introduces a variable; one variable per `let` ([61](adr/0001-scope-and-language.md#61)).
- An initial value is always required, except for an array, which starts empty ([191](adr/0001-scope-and-language.md#191)). The type follows from it and is set once ([61](adr/0001-scope-and-language.md#61)).
- A variable can be changed: `$total = $total + 1;`. A second `let` of the same name in the same scope is an error.
- A variable in a block lives until the end of the block. **A window variable** is a `let` at the top of the file, outside blocks: it
  lives from the opening to the closing of the window, every open window has its own, and rules can read it ([80](adr/0001-scope-and-language.md#80)).

## 7. Expressions

| Kind | Notation |
|---|---|
| Arithmetic | `+`, `-`, `*`, `/` |
| Comparison | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| Logic | `and`, `or`, `not` ([60](adr/0001-scope-and-language.md#60)) |
| Fallback value | `$a ?? $b` |
| Conditional expression | `if $a { $x } else { $y }`; `else` is required, both branches have the same type ([59](adr/0001-scope-and-language.md#59)) |
| Insertion in a string | `"Klient ma {$used} faktur"`; any expression in the braces ([97](adr/0001-scope-and-language.md#97)) |
| Function call | `today()`, `gross($net, $rate)`, `Pricing.gross($net, $rate)` |
| Row with a key | `@Products($id).Price` (chapter 12) |
| Query | `sql(select …)` (chapter 12) |
| Opening a window with a result | `new [CustomerForm]` (chapter 9) |

A condition must be a logical value: a number, a date or a string does not stand alone in `if` ([54](adr/0001-scope-and-language.md#54)). An assignment is not
an expression.

Properties of a field and a column:

| Notation | Meaning |
|---|---|
| `.isEmpty`, `.isSet` | emptiness ([54](adr/0001-scope-and-language.md#54)) |
| `.old` | the value last read from the database or last saved to it; empty in a new record; works on a field of the record of the window and on its column (`$record.Price.old`), not yet in rows of grids ([57](adr/0001-scope-and-language.md#57), [181](adr/0001-scope-and-language.md#181)) |
| `.changed` | the same as `x != x.old`; a change from a to b and back to a is not a change, and an empty text and no value are the same; works where `.old` works ([57](adr/0001-scope-and-language.md#57)) |
| sform attributes | `.visible`, `.readonly`, `.enabled`, `.caption`, `.editable` and the others from the form file ([50](adr/0001-scope-and-language.md#50)) |
| `[Grid].count` | the number of rows of the grid |

A bare name after a dot that equals one of these words is always the word of the language. A column with the same name
is written in double quotes: `$row."Count"`, `[CustomerId]."Value"` ([131](adr/0001-scope-and-language.md#131)).

## 8. Statements

```
[Price] = 0.00;                              // assignment
if $a > $b { … } else { … }                  // condition
for $row in [Lines] { … }                    // loop over rows
for $e in [Inputs].number { … }              // loop over the controls of a container, by kind ([107](adr/0001-scope-and-language.md#107))
for $x in $names { … }                       // loop over the elements of an array ([186](adr/0001-scope-and-language.md#186))
for $i = 1 to 10 { … }                       // counting loop; also: for $i = 10 to 1 step -1 { … } ([184](adr/0001-scope-and-language.md#184))
while $a > $b { … }                          // loop with a condition
break;                                       // leave the nearest loop ([185](adr/0001-scope-and-language.md#185))
continue;                                    // go to its next turn
add $name to $names;                         // a new element of an array ([189](adr/0001-scope-and-language.md#189))
return $net * 2;                             // result of a function
fail "Komunikat";                            // stop with a message
fail [Price], "Komunikat przy polu";         // stop with a message at a field
log "cena = {$row.Price}";                   // entry in the debug log ([161](adr/0001-scope-and-language.md#161))
```

In a counting loop both bounds belong to the loop. The bounds and the step are computed once, at the start. When the start already lies
beyond the end, the loop does not run at all. The variable of the loop is a whole number and only the loop changes it. An empty bound
or a step of 0 stops the event with `run.loop`.

`fail` stops the current run and undoes everything that the run changed in the database ([72](adr/0001-scope-and-language.md#72)). `log` writes a line to the debug log (the `<debug>` control, the log tab in the editor) together with the file
and the line of the statement. In a run without debugging it shows nothing, so it can stay in the code. It stands
in blocks and functions, not in `rules`. The other statements are
described in chapters 9–12: `open`, `close`, `fill`, `sql( … )` as a command and the actions on data.

## 9. The window and its data

### Bindings

A binding has one shape: a thing on the screen, `for`, data ([48](adr/0001-scope-and-language.md#48), [69](adr/0001-scope-and-language.md#69)).

```
form   [OrderForm] for @Orders;              // the window shows one record of the table
detail [Lines]     for @OrderLines;          // grid: the rows that belong to the record of the window
grid   [Products]  for @Products;            // grid: the whole table
grid   [Products]  for sql(select … );       // grid: the result of a query
form   [Calculator];                         // a window with no link to the database (79)
```

- A field of the form is joined with a column only when it has the same name; another name is given by `as` in the query ([73](adr/0001-scope-and-language.md#73)).
- A grid from a variable (`grid [X] for $rows;`) and `detail … of [Grid]` do not work yet. The check rejects them with the code
  `grid.not-supported` ([180](adr/0001-scope-and-language.md#180)).
- The compiler takes the link between `detail` and the record of the window from the foreign key in the schema ([48](adr/0001-scope-and-language.md#48)).
- The list of a lookup field (`<lookup>`) comes from the foreign key in the schema. A field without a foreign key gives the table in
  the form file: `source="Warehouses"`. A contradiction between the two is an error ([117](adr/0001-scope-and-language.md#117)).
- The grid adds sorting, column filters and the page to the query. The query of a binding is computed again by itself when
  a field that it uses changes, or a variable of the window is set ([199](adr/0001-scope-and-language.md#199)). There is no refresh command ([118](adr/0001-scope-and-language.md#118)).
- A grid with a query is editable when the query reads one table and returns its primary key. A query with
  a join gives a read-only grid, and `editable` on it is an error ([119](adr/0001-scope-and-language.md#119)).

### The name of the record

```
form [CustomerForm] for @Customers as $record;
```

`as $record` gives a name to the record of the table `@Customers` that the window shows ([96](adr/0001-scope-and-language.md#96), [101](adr/0001-scope-and-language.md#101)), as `as` gives a name
to a table in SQL. It is optional. `$record.Name` and `[Name]` are the same value; `$record` also reaches columns
that are not on the form (`$record.Id`). The other way to such a column is an invisible field in the form
file (`<number name="Id" visible="false"/>`) and the ordinary `[Id]`.

### Opening and closing

```
open [ProductForm]($row.Id);                 // an existing record: the key in parentheses
open [ProductForm]($row.Id) readonly;        // read-only
open [CategoriesWindow];                     // a window without a given record
new  [ProductForm];                          // a new record
new  [InvoiceForm] as $inv {                 // a new record with initial values
  $inv.CustomerId = $record.Id;
}
open [SalesReport] as $r {                   // a window with values from the opener
  $r.From = $start;
  $r.To   = $end;
}
open [CustomerReport]($id) as $r { $r.From = $start; }   // the key in parentheses, the rest in the block
let $id = new [CustomerForm];                // the window as an expression: waits for closing and gives the result
close;                                       // closing without a result
close $record.Id;                            // closing with a result
```

- `open` opens an existing record or a window without a record; the parentheses contain the key. `new` opens the window on a new
  record ([63](adr/0001-scope-and-language.md#63), [101](adr/0001-scope-and-language.md#101)).
- `new [X] as $name { … }` names the record being created for the time of the block. The block sets its columns after `after new`
  of the window being opened and before the window is shown. Only `save` in that window saves them to the database ([101](adr/0001-scope-and-language.md#101)).
- The order at opening, for `open` and `new`: the record (read, or new from `after new`), the block of the opener,
  `on show`, the window on the screen ([129](adr/0001-scope-and-language.md#129)).
- The parentheses after the name of a window contain only the key of the record. With a composite key the values go in the order of the
  columns of the key in the schema, the same as in `@Counters("FV", 2026)` ([103](adr/0001-scope-and-language.md#103)). A window without a database has no parentheses.
- There are no window parameters. Values for the window being opened are given by the block `as $name { … }`, after `open` the same as
  after `new`: `$name.Field` is a field of that window, and the block runs before the window is shown. No semicolon is needed after
  the closing brace ([104](adr/0001-scope-and-language.md#104)).
- `new;` without the name of a window begins a new record in the current window ([36](adr/0001-scope-and-language.md#36)).
- `readonly` locks the fields and the actions that change data, without any line in the script of the window ([63](adr/0001-scope-and-language.md#63)).
- Closing without a value (the cross, Cancel, `close;` alone) gives an empty result ([76](adr/0001-scope-and-language.md#76)).
- All `close value;` statements of a window return the same type. The type of the result of the window follows from it ([116](adr/0001-scope-and-language.md#116)).

### Question and message

Two modal windows with a common look and common options: `ask` asks and gives an answer, `message` informs
([162](adr/0001-scope-and-language.md#162)).

```
if ask "Usunąć fakturę {[Number]}?" { delete; }           // "Yes" / "No"
let $ok = ask "Zamknąć miesiąc?" answers okcancel;         // "OK" / "Cancel"
if ask "Usunąć tabelę?" yes "Usuń" no "Anuluj" skip { … }  // own texts and "Don't show again"
if ask warning "Termin minął. Zapisać?" title "Termin" { save; }   // the kind and the title of the window
let $a = ask "Zapisać zmiany?" answers yesnocancel;        // three answers: true, false or empty

message "Zapisano {$count} pozycji";                       // information with an OK button
message warning "Stan poniżej minimum" title "Magazyn";    // kind and title
message error "Nie udało się wysłać" ok "Rozumiem" skip;   // own text of the button and "Don't show again"
```

- The kind of the window stands before the text: `info`, `warning`, `error` or `question`. Without it `message` is `info`
  and `ask` is `question`. The kind chooses the icon and the colour from the current theme.
- `title "…"` gives the title of the window; without it the title is the name of the program.
- `message` is a statement without a result. The block does not wait for the user: the window appears after the
  event ends, when the data is already saved, in the order of the statements. That is why it can be written after `save`, and after
  `fail` or an error no message of the event appears. Options: `title`, `ok "…"` (the text of the button), `skip`.
- A text that does not stop the work has no statement of its own: the program writes it to a field of the status bar of the window,
  `[Info].text = "Zapisano kartę {[Title]}"; [Info].tone = "success";`, when the form has `<status><cell
  name="Info" var="text tone"/></status>`. The text stays until the program changes it
  ([167](adr/0001-scope-and-language.md#167)).
- A question with three answers (`answers yesnocancel` or an own text `cancel "…"`) gives an empty value when
  the user cancels: `if $a.isEmpty { return; }`. Esc in a question with two answers is a refusal, with three answers
  it is a cancel, and in a message it is the same as OK.
- `message` is not a reserved word: the statement is recognised by the text that stands after it.

- `ask` is an expression: true on consent, false on refusal. Refusal is the default button, so Enter
  does not confirm ([146](adr/0001-scope-and-language.md#146)).
- The options stand after the question in any order, each at most once: `answers yesno` (default) or
  `answers okcancel`, `yes "…"` and `no "…"` with an own text of the answer, `skip`. These are the same options that the
  attribute `confirm` in the form file has, and the same window.
- The question and the texts of the answers are texts in double quotes, with insertions `{…}`.
- `skip` adds the check box "Don't show this message again". The check box remembers only consent. A question to which
  the user has agreed for good is not asked and gives true. The consent is for the question in this window, not for the values
  inserted in its text. The action `type="askagain"` in the form brings the questions back.
- A question is asked before data is changed: `ask` after a change of data in the same block is an error, just like waiting for
  a window ([133](adr/0001-scope-and-language.md#133)). A rule does not ask ([52](adr/0001-scope-and-language.md#52)).
- `ask "…";` alone, without using the answer, is an error.

### The logged-in person

```
login [LoginWindow];                      // app.slogic: the login window

login $user.Id as $user.FullName;         // script: this person is logged in
logout;                                   // nobody is logged in
let $id = user.id;                        // the key given in login
[Hello] = "Witaj, {user.name}";
if user.isEmpty { … }                     // also user.isSet
```

- The password is checked by the script, in its own table and in its own way (`passwordVerify`). `login key as name;` tells the program
  who is logged in. The key is an `int` or a `text`, always of the same type, and `user.id` has that type. The name is visible
  on the application bar ([150](adr/0001-scope-and-language.md#150)).
- `login` and `logout` end the block and stand only in an event of the window, not in a function. The data changes of the block are saved
  before them. Then the windows of this browser close and the program begins from the start: after `login` from the start
  window, after `logout` from the login window.
- `login [Window];` in `app.slogic` protects the program: without a logged-in person every other window, also one typed as an address,
  leads to the login window. The login window is not the start window. Without this line the windows are open to
  everyone, and `login` only names the person.
- A person is logged in in one browser; the same person in another browser logs in separately. The user's settings
  (point 148) follow the person.
- Inside `sql( … )` a name with a dot is a column, so the key of the person is passed through a variable: `let $id = user.id;`.

## 10. Events and actions

### Events

```
on click in [Calculate] { … }                // an event of a control
on open in [Products] as $row { … }           // an event of a grid gets the row
on change in [Lines] as $row { … }
on show { … }                                // without "in": an event of the window
```

- Events are not declared in the sform file; the handler points to the control by name ([38](adr/0001-scope-and-language.md#38), [64](adr/0001-scope-and-language.md#64)).
- The list of events of every kind of control comes from the sform vocabulary ([51](adr/0001-scope-and-language.md#51)). The compiler checks that the control exists
  and raises such an event.
- **Only the interface raises events.** An assignment from code (`[CustomerId] = $id;`) does not run `on change` ([94](adr/0001-scope-and-language.md#94)).

**Container** ([81](adr/0001-scope-and-language.md#81), [82](adr/0001-scope-and-language.md#82)): `on click in [Digits].* as $b { … }` handles all controls inside `[Digits]`,
at any depth, that raise this event; the container itself is not one of them. `$b` is the control that
raised the event. Available are the properties common to all the caught controls (`$b.caption`, `$b.name`)
and the comparison `$b == [Clear]`.

Instead of the asterisk there can be a kind of control, that is, the name of an sform element ([100](adr/0001-scope-and-language.md#100)):
`on click in [Digits].button as $b { … }`. All the caught controls are then of one kind. This is
needed because most controls raise `click`, `enter`, `exit` and `hover` ([99](adr/0001-scope-and-language.md#99)), so `[Digits].*` with `click`
catches fields too. Containers raise only `enter` and `exit`.

### Actions on data

Actions are words of the language ([36](adr/0001-scope-and-language.md#36)): `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`. They are started
by code or by a button with the attribute `type` in the form file (`<button type="save"/>`) ([37](adr/0001-scope-and-language.md#37)).

```
before save { … }                            // before the action; fail stops it
after save  { close; }                       // after a successful action
before delete in [Lines] as $row { … }        // an action of a grid gets the row
```

- An action has `before` and `after`; an event has only `on` ([41](adr/0001-scope-and-language.md#41)).
- The interception is for the action, not for the button: it does not matter what started the action ([36](adr/0001-scope-and-language.md#36)).
- `save` starts only when the form is valid, so in `before save` a `required` field is not empty ([37](adr/0001-scope-and-language.md#37)).
- `save` saves only the columns whose value differs from the one that was read ([56](adr/0001-scope-and-language.md#56)). A field that was cleared goes to the database
  as `NULL` when the column allows it, otherwise as `''`.
- The rows of a `detail` grid wait in the window until `save`: `save` saves the record, then the rows with its key, in one
  transaction, and "Cancel" drops them. A grid bound directly to a table (`grid … for @Table`) saves a row at once
  when the row is confirmed ([46](adr/0001-scope-and-language.md#46), [144](adr/0001-scope-and-language.md#144)).
- `save` does not close the window.
- `first`, `prior`, `next` and `last` go to another record of the table of the window in the order of the primary key
  ([154](adr/0001-scope-and-language.md#154)). At the end of the table the window stays on its record. A window with unsaved changes refuses to move:
  first `save` or cancel. The word `autosave` at the end of the declaration (`form [X] for @T as $r autosave;`)
  turns the refusal into a save: the move first does an ordinary `save` ([156](adr/0001-scope-and-language.md#156)). `before next { … }` can stop the move, `after next { … }` already sees
  the new record.

## 11. Rules

```
rules {
  [Rate].visible   = [Currency] != "PLN";
  [DueDate]        = addDays([IssueDate], [PayDays]);
  [Lines].editable = [PaidDate].isEmpty;
}

rules in [Lines] as $row {
  $row."Value" = $row.Quantity * $row.Price;
}
```

A rule is not a command that runs once, but a statement that always holds ([52](adr/0001-scope-and-language.md#52)). The program computes it
after the window opens, after every event and action, and on reading.

- Rules stand only in a `rules` block; only assignments are allowed inside. The order of the lines does not matter,
  and there can be several blocks ([52](adr/0001-scope-and-language.md#52)).
- A rule is only an expression: it does not save, does not ask, does not report an error and **does not change the database** ([52](adr/0001-scope-and-language.md#52)). It may read the database ([136](adr/0001-scope-and-language.md#136)).
- A rule can set an attribute of a control or the value of a field; a field with a rule on its value must be read-only ([58](adr/0001-scope-and-language.md#58)).
- `rules in [Grid] as $row` is a rule for every row; this is how a computed column is made ([77](adr/0001-scope-and-language.md#77)).
- A rule can read the fields of the window and the window variables ([77](adr/0001-scope-and-language.md#77), [80](adr/0001-scope-and-language.md#80)).
- A property with a rule does not accept a command. Two rules for one property and rules that depend on each other in a circle are
  compile errors ([58](adr/0001-scope-and-language.md#58)).

**Attributes and `var`** ([50](adr/0001-scope-and-language.md#50), [51](adr/0001-scope-and-language.md#51)): a script, with a rule or a command, can change only those attributes that the form
file lists in `var` (`<number name="Rate" var="visible"/>`, `var="all"`). The rest of what is written in the file is
constant. Reading always works.

## 12. The database

### Query

```
let $used  = sql(select count(*) from Invoices where CustomerId = $id);   // a value
for $r in sql(select Id, Name from Customers where City = [City]) { … }   // rows
sql(update Orders set Status = 'closed' where OrderDate < [Until]);       // a change of data
```

- A query is not a string: the compiler reads it with its own parser, checks names and types against the schema
  and translates it to the notation of the chosen engine ([19](adr/0001-scope-and-language.md#19), [24](adr/0001-scope-and-language.md#24)).
- Values from the script stand directly in the query and become parameters: `[Field]`, `$variable`, `$row.Column`.
  A bare name in a query is always a table or a column ([93](adr/0001-scope-and-language.md#93)). A value cannot be glued into the text of a query.
- `select` stands where a value or rows are needed; an unused result is an error. `insert`, `update`,
  `delete` stand only as a separate statement in a block ([70](adr/0001-scope-and-language.md#70)).
- Inside a query the rules of SQL apply, also for emptiness ([68](adr/0001-scope-and-language.md#68)).

**The scope of SQL** ([74](adr/0001-scope-and-language.md#74)). In scope: `select` with a list of columns, `as`, `distinct`; `inner join`, `left join`; `where`
with `and`, `or`, `not`, comparisons, `like`, `in (…)`, `between`, `is null`; `group by`, `having`; `order by`,
`limit`; subqueries in `where` and in the list of columns; `insert … values`, `update … set … where`, `delete … where`;
`case when … then … else … end`; `||`. Not in scope: `union`, `intersect`, `except`, `with`, window functions,
`insert … select`, `right join`, `full join`, `replace`, commands that change the schema. A construct outside the scope
is a compile error that names it.

`update` and `delete` without `where` are a compile error. A change of all rows is written explicitly,
`delete from Log where true` ([109](adr/0001-scope-and-language.md#109)).

**Details of the notation** ([124](adr/0001-scope-and-language.md#124)):

- `join` without the word `inner` and `left outer join` are accepted; tables after `from` separated by a comma are not.
- `!=` means the same as `<>`; `==` is an error with a hint.
- `select` may have no `from` (`select 1`); `limit` has no `offset`, because the grid does the paging.
- `insert` inserts one row and always gives the list of columns: `insert into Log (Line) values ('x')`.
- `exists (select …)` and `count(distinct x)` are accepted.
- `case` only in the form `case when … then … end`, without a value after the word `case`.
- Precedence of operators: `or`, `and`, `not`, comparisons with `like`, `in`, `between`, `is`, then `||`, `+ -`,
  `* /`, unary minus.
- Text stands in single quotes, and a single quote in the text is written twice. Double quotes contain a name: a table or
  a column with the same name as an SQL word is written `"Order"`, `"Group"` ([131](adr/0001-scope-and-language.md#131)).

**Our own additions inside a query:**

- `Column.isEmpty` and `Column.isSet` ([88](adr/0001-scope-and-language.md#88)): "empty in any form". For text in a column that accepts
  `NULL` it is `(C = '' or C is null)`, in a `not null` column it is `C = ''`; for the other types `C is null`.
  The notations `C = ''` and `C is null` keep the exact meaning of SQL.
- An empty text variable goes to the database as `NULL`, and when it is saved to a `not null` column as `''`. When it stands
  in a comparison `=`, the compiler warns ([88](adr/0001-scope-and-language.md#88)).
- The functions of chapter 14 work the same in a query and in code ([95](adr/0001-scope-and-language.md#95)).

### Row with a key

`@Products($id)` gives the row of the table with the given primary key; the schema knows the key column ([45](adr/0001-scope-and-language.md#45)). One notation
with parentheses is one query, so several fields are taken once: `let $p = @Products($id);`, then `$p.Price`.

### Copying by names

```
fill $row from sql(select Price, VatRate from Products where Id = $row.ProductId);
fill matching [Address] from @Customers([CustomerId]);
```

The target is always there: a row, a group or a panel, a window ([71](adr/0001-scope-and-language.md#71)). Without `matching` a list of columns is required and each one
must have a field in the target (`*` is an error). With `matching` the fields with matching names are filled and the rest is skipped.
The key of the target row is never overwritten.

### Transaction

**One run of code is one transaction** ([72](adr/0001-scope-and-language.md#72)). A run is an event or an action together with its
interceptions. Everything that it changed in the database is committed after it ends successfully, and after `fail` or an error
it is undone completely. A function works in the transaction of its caller. The author writes nothing.

## 13. The schema file

The compiler knows the database from a file in the repository and does not connect to the database ([85](adr/0001-scope-and-language.md#85)). At start the program compares the database
with the file and refuses to work when they differ.

```sql
schema for mysql;

create table Products (
    Id        int primary key auto,
    Name      text not null,
    Price     decimal(12,2),
    Active    bool,
    Withdrawn date native varchar(10)
);
```

- The grammar with diagrams is in [`grammar.md`](grammar.md#the-schema-file).
- The notation is neutral to the engine: a standard `create table` with the six slogic types ([86](adr/0001-scope-and-language.md#86)). Standard type names
  (`integer`, `boolean`) are accepted too.
- The first line gives the engine: `sqlite`, `mysql` (also MariaDB) or `postgresql` ([22](adr/0001-scope-and-language.md#22), [87](adr/0001-scope-and-language.md#87)).
- A table or a column named like an SQL word stands in double quotes: `create table "Order" (…)` ([131](adr/0001-scope-and-language.md#131)).
- `auto` means a key given by the database ([87](adr/0001-scope-and-language.md#87)).
- `native …` stands at a column that the database keeps differently than in the default mapping of the type ([87](adr/0001-scope-and-language.md#87)).
- **Own database:** the file is the source of truth, and a tool prints the `create table` of the engine from it. **External
  database:** the file is made from the catalogue of the database, and we neither create nor change the tables ([86](adr/0001-scope-and-language.md#86)).
- Constraints of a column: `primary key`, `auto`, `not null`, `unique`, `default value`, `references Table (Column)`
  (without a column: the primary key of that table), also with `on delete …`. Constraints of a table: `primary key (a, b)`, `unique (a, b)`,
  `foreign key (a) references Table (b)`. Comments: `/* … */`, `//` and `--` to the end of the line.
- Equivalent type names are `integer`, `boolean`, `numeric(p,s)`, `timestamp` and `varchar(n)` (text
  with a length limit). `decimal` requires a precision: `decimal(12,2)`. A default value is a number, a text
  in single quotes, `true`, `false`, `null`, `current_date` or `current_timestamp`. `auto` stands only on an
  `int` column that is the whole primary key ([126](adr/0001-scope-and-language.md#126)).
- A foreign key can say what the database does with a row when the record it points to disappears: `on delete cascade`
  (deletes the row), `on delete set null` (clears the column) or `on delete restrict` (refuses; leaving it out works the
  same). The database does the deleting, so `before delete in [Grid]` does not run when the record of the window is deleted ([126](adr/0001-scope-and-language.md#126)).
- `check ( condition )` stands at a column or in a table. The condition is simple, so that it means the same in every
  engine: comparisons of columns and values (`=`, `<>`, `<`, `<=`, `>`, `>=`), `and`, `or`, `not`, `in ( … )`,
  `between … and …`, `is null`, `is not null` and parentheses. Functions and arithmetic are an error. The database guards
  the condition; the program gets its refusal as a database error ([149](adr/0001-scope-and-language.md#149)).
- `constraint Name` can stand before a key, `unique`, a foreign key and `check`. The file keeps the name of a `check`
  (it comes back in the message of the database); with the others the name is read and changes nothing.
- Index: `create index Name on Table (a, b);` or `create unique index …`, after the table it is for. Only
  a list of columns, without a direction, expressions or a condition.
- The file does not accept: `on update`, a foreign key of several columns, an index written inside a table (`index`,
  `key`) or commands other than `create table` and `create index`. Each gives an error that names it.
- In SQLite, in an own database, `decimal` is an integer in the smallest units; the compiler converts it by itself ([89](adr/0001-scope-and-language.md#89)).

## 14. Functions

### Own

```
function gross($net: decimal, $rate: decimal): decimal {
  return round($net * (1 + $rate / 100), 2);
}
```

The type of a parameter and the type of the result stand after a colon; a function without a result has no type ([75](adr/0001-scope-and-language.md#75)). A function from the same file
is called by its bare name, and one from a shared file with the name of the file: `Pricing.gross(…)` ([83](adr/0001-scope-and-language.md#83)).
A comma may stand after the last parameter and the last argument ([202](adr/0001-scope-and-language.md#202)).

**A shared file** contains only functions ([84](adr/0001-scope-and-language.md#84)). They can query the database. There are no `[Control]` references, no blocks and no
`let` at the top of the file in it. A shared constant is written as a function without parameters: `Pricing.vatRate()`.

A function in the file of a window knows the controls of that window by name and can change their properties like the block of an event;
a control cannot be passed as an argument ([106](adr/0001-scope-and-language.md#106)).

### From a library in Go

A program can use functions written in Go ([176](adr/0001-scope-and-language.md#176)). `app.slogic` names the library, and a function is called
like a function of a shared file:

```
library label;                             // app.slogic

on click in [Draw] {                       // the script of the window
  [Preview] = label.draw([Number]);
}
```

- The library is inside the `slrun` that the application was built with; a `slrun` without it refuses to start (`program.library`).
  The way of building is described in [libraries.md](libraries.md).
- `library barcode;` is a library that belongs to slogic ([list](../libraries/README.md)); where to get it from is not given.
- `library scale from "example.com/go/scale" version "v1.0.0";` says where to get the Go package of another library from: a module in the given
  version or a directory (`from "../go/qms"`, without a version). In both cases `slogic check`, `build` and `compile` compile the file
  with the libraries of the program by themselves. A Go compiler is needed, but only at the author of the program.
- `binary "qms";` names the file that starts the program in the deployment package (`qms.exe` on Windows). Without this line it is `slrun`.
- The arguments and the result have simple types. An empty value where the function does not accept one stops the event
  with a message for the user, so a rule that calls such a function is written with a condition for an empty field.
- A failed function stops the event and undoes the changes in the database: for data that the user can correct like
  `fail`, and for any other cause like an error of the program. When the script is to decide by itself, the library gives a separate
  checking function, like `label.fits`.

### The structure of the database

`library sqlmeta;` in `app.slogic` lets a program ask the database it is connected to about its structure, also about tables its schema
does not know ([192](adr/0001-scope-and-language.md#192), [193](adr/0001-scope-and-language.md#193)). The library is built in, needs no Go compiler and only reads.

```
let $table: text = null;

grid [Tables] for sqlmeta.tables();
grid [Fields] for sqlmeta.fields($table);      // no rows for null

on select in [Tables] as $row { $table = $row.Name; }
```

| Function | Result |
|---|---|
| `sqlmeta.tables()` | rows with `Name` |
| `sqlmeta.fields(table)` | rows with `Name`, `Type`, `Length`, `Scale`, `NativeType`, `Required`, `Key`, `Auto`, `RefTable` |
| `sqlmeta.indexes(table)` | rows with `Name`, `Fields` (with commas), `Unique`; a unique constraint is here too |
| `sqlmeta.tableExists(table)`, `sqlmeta.fieldExists(table, field)` | `true` or `false` |

- Rows stand in a grid and in a loop, `for $f in sqlmeta.fields("Clients") { … }` ([194](adr/0001-scope-and-language.md#194)). `Type` is a type of slogic, or `null` when
  slogic has no such type; `NativeType` is what the engine writes ([195](adr/0001-scope-and-language.md#195)). SQLite keeps `bool` and dates as numbers and texts, and that is what one sees.
- Letter case in names counts as in the engine ([197](adr/0001-scope-and-language.md#197)). A table that does not exist stops the event (`run.no-table`).
- `grid [Rows] for sqlmeta.rows($table);` shows the rows of a table the program does not know ([196](adr/0001-scope-and-language.md#196), [201](adr/0001-scope-and-language.md#201)). In the form file the
  grid has no columns: `<grid name="Rows" columns="program"/>`. It only shows: the code does not know the columns, so it does not read them.
- To look at a database without describing it, a schema file with the one line `schema for sqlite;` is enough ([198](adr/0001-scope-and-language.md#198)).
- The program can show every table the account of the database may read; who may open the window is for the program to check.

### Built-in

The list with descriptions and the number of arguments is given to tools by `syntax.Vocab()`. One list, the same in code and in `sql( … )`, with the same result ([90](adr/0001-scope-and-language.md#90), [91](adr/0001-scope-and-language.md#91), [95](adr/0001-scope-and-language.md#95)):

| Group | Functions |
|---|---|
| Empty values | `coalesce(a, b)`, `nullif(a, b)` |
| Text | `upper(t)`, `lower(t)`, `trim(t)`, `length(t)`, `replace(t, a, b)`, `substring(t, 1, 3)`: three characters from the first one, without the last number to the end ([182](adr/0001-scope-and-language.md#182)), in a query also `substring(t from 1 for 3)`; `position(t, searched)`: the place of the first occurrence, 0 when there is none ([183](adr/0001-scope-and-language.md#183)) |
| Arrays, only in code | `list(a, b, …)`, `repeated(value, count)` ([186](adr/0001-scope-and-language.md#186)); `split(t, ";")` gives the pieces of a text, `join(texts, ", ")` puts them together ([190](adr/0001-scope-and-language.md#190)) |
| Numbers | `abs(n)`, `round(n, 2)`, `div(a, b)`, `mod(a, b)` (integers only, [175](adr/0001-scope-and-language.md#175)); `/` always gives a decimal number ([112](adr/0001-scope-and-language.md#112)), with 10 decimal places ([113](adr/0001-scope-and-language.md#113)); division by zero stops the event in a script, and in a query it gives an empty value ([175](adr/0001-scope-and-language.md#175)) |
| Dates | `today()`, `date(year, month, day)`, `weekday(d)` (1 = Monday, 7 = Sunday; [137](adr/0001-scope-and-language.md#137)), `year(d)`, `month(d)`, `day(d)`, `addDays(d, n)`, `addMonths(d, n)`, `addYears(d, n)`, `daysBetween(a, b)`; a day that does not exist is an error in a script, and in a query it gives an empty value on SQLite and MySQL and an error on PostgreSQL ([175](adr/0001-scope-and-language.md#175)) |
| Only in code | `passwordHash(password)`: the form of a password to keep in a column; `passwordVerify(password, hash)`: yes or no ([143](adr/0001-scope-and-language.md#143)); `sha256(t)`: the SHA-256 digest of a text in UTF-8, 64 lower-case hexadecimal digits, for checksums and old databases; `md5(t)`: the MD5 digest, 32 digits, only for reading old databases |
| Only in a query | `current_date`, `current_timestamp`, `extract(year from d)`, `cast(x as type)`, `count`, `sum`, `min`, `max`, `avg` |

When the day does not exist in the target month, `addMonths` and `addYears` give its last day: 31 January plus a month
is 28 or 29 February. For `datetime` the functions change only the date, and `daysBetween` counts the difference of calendar
dates ([120](adr/0001-scope-and-language.md#120)).

## 15. What the compiler checks

**Errors:**

- the name of a control, table, column, variable or function that does not exist;
- a type mismatch; a condition that is not a logical value;
- an event that the control does not raise;
- an assignment to an attribute outside `var`; a command for a property that has a rule;
- two rules for one property; rules that depend on each other in a circle; a rule that changes the database, opens a window or asks;
- a rule on the value of a field that is not read-only;
- a query that changes data where a value is expected; a `select` whose result is not used;
- an SQL construct outside the scope;
- `fill` without `matching` with `*` or with a column that has no field;
- a property of the sender that one of the caught controls does not have;
- a change of data before a window is opened: `open` and `new` always wait for it to close ([133](adr/0001-scope-and-language.md#133), [134](adr/0001-scope-and-language.md#134));
- `let` without an initial value; a second declaration of the same name.

The compiler reports at most 20 errors per file (the limit can be changed at compilation), one per statement.
A file that does not begin like slogic is rejected with one message ([ADR 0002](adr/0002-readiness-criteria.md)).

**Warnings:**

- a spelling of a name different from the declaration ([67](adr/0001-scope-and-language.md#67));
- a value that can be empty in an `if` condition ([68](adr/0001-scope-and-language.md#68));
- an empty text variable in a comparison `=` inside a query ([88](adr/0001-scope-and-language.md#88));
- a named button without a handler (also a collective one), without `type` and without `result` ([121](adr/0001-scope-and-language.md#121)).

A required field that is hidden, disabled or read-only does not hold back the save: the form checks
only what the user can change now ([122](adr/0001-scope-and-language.md#122)).

## 16. What the language does not have

Classes, pointers, own types and records, floating-point numbers, parameters by reference, files,
a console, dynamic execution of code, dictionaries, exceptions (`try` / `catch`; there is only `fail`) or
variables shared by several windows ([123](adr/0001-scope-and-language.md#123)). The supported databases are SQLite, MariaDB/MySQL and PostgreSQL ([22](adr/0001-scope-and-language.md#22), [98](adr/0001-scope-and-language.md#98)).

**Postponed**, with an entry in the open questions or in the ADR: an explicit transaction block; a list of field and column pairs
in a binding; the number of rows changed by a query; a suggestion that the user can overwrite; a word for a shared constant; reading SQL
files in dialects; limits of steps and memory for one run ([12](adr/0001-scope-and-language.md#12)).

## Decisions of 2026-12-20 after the working examples

- The command `open [X](…);` waits for the window to close; the code after it runs after the return ([134](adr/0001-scope-and-language.md#134)).
- An empty text field written directly in a query is an empty text, an empty check box is false. A value
  saved directly in a column goes to the database as with `save` (`NULL`, and in a `not null` text an empty text) ([135](adr/0001-scope-and-language.md#135)).
- A rule can read the database; it cannot change it or open a window ([136](adr/0001-scope-and-language.md#136)).
- A column computed in a query has a type derived from the schema and the query ([138](adr/0001-scope-and-language.md#138)).
- `like` ignores the case of letters in every alphabet ([139](adr/0001-scope-and-language.md#139)).
- A word of the language cannot be the name of a function ([140](adr/0001-scope-and-language.md#140)).
- A rule is computed again only when something that it reads could have changed ([141](adr/0001-scope-and-language.md#141)).
- `save` and `delete` refuse when somebody else has changed the record since it was read ([142](adr/0001-scope-and-language.md#142)).

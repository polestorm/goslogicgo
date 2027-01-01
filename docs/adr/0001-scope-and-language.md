# 0001 Scope and language

Status: **draft** · 2026-12-18 (a conversation of Michał with Claude, the session "XFORM"). **[U]** was decided by
Michał, **[P]** is Claude's proposal to be confirmed, **[O]** is open. Every decision has a heading with a number, so
that a link can point to it (`0001-scope-and-language.md#92`).

## Context

`gosformgo` (sform) describes a window in a `*.sform.xml` file, and today the logic is written in Go. For logic outside
Go the plan was `gopasgo` (a Pascal modelled on Delphi, without objects) and a separate bridge (ADR 0036 of sform). The
conversation of 2026-12-18 showed that this combination would be correct, but a poor fit:

- Pascal has no empty value in simple types, and a form field and a database column are sometimes empty;
- an `sform.Decimal` amount fits in `Currency` only up to 4 places;
- the result of a query with columns known from the database is awkward in a Pascal without objects;
- a script of three lines needs `unit … interface … implementation`;
- compatibility with Delphi (ADR 0001 of gopasgo, point 1) does not allow this to be fixed in the language itself;
- Pascal is less known than the syntax of the C family, and the language is meant for everyone.

Michał: both projects „były tworzone do innych celów i trochę przypadkowo się spotkały […] zawsze będzie widać, że
coś jest jedynie poprawne, ale nie idealne” ("were made for other purposes and met somewhat by accident […] it will
always show that something is merely correct, but not ideal"). Hence a separate language, fitted to one use.

## Decisions

#### 1

**[U] A separate, small language `slogic`** in the repository `goslogicgo` (the go*go family). The names `xform` (the
W3C standard XForms) and `sformx` (easily confused with `gosformgo`) were rejected.

#### 2

**[U] Goals:** programming sform forms, connecting them to databases, safety through types, logical and arithmetic
expressions. The language is „bezpośrednio i ściśle powiązany z sform, bazami danych oraz reprezentacją na stronie
HTML” ("directly and closely tied to sform, databases and the representation on an HTML page").

#### 3

**[U] Strict types.** The variant without types (variables with `$` as in PHP) was rejected: it moves errors from
compilation to the moment when the user clicks, and it harms the ability to validate. **[P]** Types are inferred, so
there are almost no declarations (`let x = Amount`).

#### 4

**[U] Direction of the dependency:** slogic depends on `gosformgo` (a released, signed tag; until sform v0.1.0 is
released, local work through `go.work`). sform knows nothing about slogic and works with plain Go as before. There is no
separate bridge. The script compiler reads the form file through the public API of sform and takes the contract from it.
The compiled script is the "program" of the form in place of a Go structure (ADR 0003 of sform, point 10). What will be
needed from sform is a general binding of a target that is not a Go structure.

#### 5

**[P] Types come from the contract.** The names of controls, their kinds, the columns of tables and the names of events
come from the form file. Tables and columns come from the database schema. A typo in a name is a compile error.

#### 6

**[P, replaced by point 53] The empty value at the foundation, strict.** Every type has an empty variant (`decimal?`).
A field with `required` and a `NOT NULL` column give a non-empty type, the others an empty one. An empty value has to be
handled before a calculation (`??`, a condition that narrows the type). Leaving this out is a compile error. This is not
the three-valued logic of SQL. Rejected patterns from Delphi: `nil` (no address), `Null` of variants (removes types),
`TField.IsNull` (emptiness outside the type).

#### 7

**[P] Types (7):** `text`, `int`, `decimal` (decimal, no floating point), `bool`, `date`, `datetime`, a row and a list of
rows. The user does not declare types of their own.

#### 8

**[P] Statements (8):** variable declaration, assignment, `if`/`else`, `for … in`, `while`, `return`,
`fail` (an error for a field, ADR 0005 of sform, point 26), call. In addition functions and event procedures.

#### 9

**[P] What is not there:** classes, pointers, modules with sections, a console, files, sets, subranges, floating point
numbers, records of one's own, parameters by reference, dynamic execution of code.

#### 10

**[P] The database only through queries with parameters.** Values are never glued into the text of a query. The shape of
the notation is the subject of the sketches (`docs/sketches.md`).

#### 11

**[P] Core and bindings.** The core packages (types, compiler, machine) do not import sform. The bindings (sform,
database, later for example `gogridgo`) are separate packages of this repository: each gives names and types to the
compiler, and execution to the machine. This is the way to „dodatkowe możliwości dostosowania, gdyby sform było za mało”
("additional options for customisation, should sform not be enough", Michał).

#### 12

**[P] Safety of execution:** limits of steps and memory for one event, no input or output outside the bindings
(pattern: K6 of gopasgo).

#### 13

**[P] No reference compiler.** The language is defended by the specification and the tests, so it has to be small enough
for the specification to fit on a few pages and for every rule to have a test.

#### 14

**[P] From gopasgo we take experience, not code:** limits, the layout of tests and fuzzers, the way the host is bound. We
do not carry the machine over directly, because emptiness and `decimal` change the representation of a value. gopasgo
remains a Pascal for standalone programs.

#### 15

**[U] A semicolon ends a statement, spacing and the division into lines have no meaning** (Michał, 2026-12-18), as in C,
PHP and Pascal. Reasons: the meaning of a program does not depend on invisible characters (validation), the audience
knows the semicolon, after an error the compiler resumes from the next semicolon. Rejected: the end of a line as the end
of a statement (BASIC, Go) and indentation (Python). **[P]** Blocks in braces (to be confirmed against `begin`/`end`).

#### 16

**[U] A name from the form in square brackets: `[Rate]`** (Michał's idea, accepted 2026-12-18). An element of the form is
explicitly distinguished in the code from a variable of the script. `[` in a place where a value is expected starts a
name from the form. `[` after a value is an index (`a[7]`, `[Lines][3]`), with or without a space, as in C, PHP and
Pascal. The rule "a space before the bracket changes the meaning" was rejected. A forgotten semicolon (`x = a [Rate] = 1`)
is a compile error, because an assignment is not an expression. **[P]** Consequence: a list is not written with a square
bracket (for example `list("PLN", "EUR")`).

#### 17

**[U] Script variables are bare** (`id`, `total`), without `$` (Michał, 2026-12-18). Controls are distinguished by the
bracket, so a variable needs no sign. **[P]** Declaration with a word (`let`). A variable with the name of a column used
in the query is a compile error.

#### 18

**[P] To be confirmed when names are settled:** a name without qualification is always the form of the script, another
form on the same page is `[Form.Name]`. With a window opened separately the script talks through parameters and
a result.

#### 19

**[U] The basis of access to the database is SQL, with our own parser** (Michał, 2026-12-18: „każdy zna SQL, nikt nie
zna naszego dialektu”, "everyone knows SQL, nobody knows our dialect"; „lepiej teraz więcej pracy i niższy próg wejścia”,
"better more work now and a lower barrier to entry"). We do not create a new query language similar to SQL. SQL is always
available. Any shortcuts beside it have to be easy and intuitive. This replaces the proposal of our own query syntax
(variant B1 from the sketches) and changes point 10: the SQL parser serves to check the names of tables and columns
against the schema, to determine the types and emptiness of the result columns and to find the parameters. Michał
reserves the right to change their mind, „jeśli zostanie czymś oczarowany” ("if enchanted by something").

#### 20

**[P] SQL is written into the language directly, not in a string:** `let other = select Name from Customers where
NIP = [NIP] and Id <> id;`. A name in brackets and a script variable inside a query become parameters. A value cannot be
glued into the text of the query, because there is no text. Patterns: PL/SQL, PL/pgSQL, xBase.

#### 21

**[O] A "data aware" form** (Michał's idea, 2026-12-18, modelled on `DataSource`/`Field` from Delphi): names of form
fields equal to names of columns, without a translating layer. **[P]** The binding is declared by the script, not by the
sform file (sform does not know the program, ADR 0003 of sform, point 6): one query as the data of the form, controls
with the names of columns bind by themselves, and the compiler lists fields without a column and columns without a field.
When a translating layer is needed, it is an SQL alias (`select client_since as Since`).

#### 22

**[U] Databases: SQLite, MariaDB/MySQL and PostgreSQL; the language is independent of the database** (Michał,
2026-12-18). At first the common part, conforming to the SQL standard. Differences between databases come later or through
adapters that handle them. Uses: SQLite for single-user, portable programs and for tests; PostgreSQL among others for
QMS.Studio; MariaDB/MySQL for hosting services and Michał's existing programs.

#### 23

**[U] A condition and a loop header without parentheses, the body in braces** (Michał, 2026-12-18: „chyba mi to
pasuje”, "I think this suits me"): `if x > 1 { … }`, `for c in … { … }`, `while … { … }`. **[U]** Braces are mandatory
also with a single statement (Michał, 2026-12-18). They are what ends the condition. Pattern: Go, Rust, Swift.

#### 24

**[U] SQL is set apart in the code by its own delimiter** (Michał's remark, 2026-12-18: written directly it is harder to
read; braces remain for blocks). This changes point 20: a query is still not a string and is still checked, but it stands
in a delimiter. Candidates: `sql( … )`, bare `( select … )`, a separate pair of characters. **[U] The delimiter is
`sql( … )`** (Michał, 2026-12-19: „czytelny i w miarę krótki”, "readable and fairly short"): the word says that the rules
of SQL apply inside (also emptiness, point 68), and the query ends at the parenthesis that closes the first one.

#### 25

**[U] Inside SQL there are no SQL comments** (`--`, `#`); the comments of the language apply (Michał, 2026-12-18).
**[P]** The comments of the language are `//` to the end of the line and `/* … */`, also inside a query. Thanks to this
`#` and `--` have no meaning in a query and the SQL delimiter is unambiguous.

#### 26

**[U] General principle: the language is to be intuitive and similar to others wherever possible.** Only two "treats" are
its own: form fields and SQL (Michał, 2026-12-18).

#### 27

**[O] A short reference to the database without full SQL** (Michał's idea, 2026-12-18): for example `$(products.id)`,
`$(name)`, beside the full `sql( … )`. To be settled: what exactly it means (which row) and where the limit is beyond
which SQL has to be written, so that a second query language does not arise (point 19).

#### 28

**[P] The reference example: `examples/shop/`** (2026-12-18, at Michał's request to anchor the conversation in code):
a database (`schema.sql`), a program file (`app.slogic`) and three windows, each as a pair `*.sform.xml` + `*.slogic`:
a form from the database and to the database (`ProductForm`), a view of a large table (`ProductsWindow`), a table for
editing (`CategoriesWindow`). The sform files pass `sform check`; nothing checks the slogic files yet. We judge the syntax
on this example and correct it after every decision. Michał's principle: simple intentions are to have a simple notation
("show the first row of the table in the form"), complex ones are to be as easy to read as possible.

#### 29

**[P] Three special signs:** `[Name]` is a name from the form, `@Name` is a name from the database (without a bracket:
a path of names ends by itself; `@Products`, `@Products.byKey(id)`, `@Products.byKey(id).Name`), `sql( … )` is a whole
query. In `$…` there are only names and a key; a condition, an order and a join need `sql( … )`.

#### 30

**[P] Data of a form and of a table:** `data …;` binds the form to a row or to a set of rows (then the form stands on the
first one, and `first`, `next`, `prior`, `last` change the current one). `[Table].source = …;` gives the source of
a table of the form, and the table adds sorting, filters and the page to the query. `save;` saves the data of the form.

#### 31

**[P] A lookup field of the record (`<lookup>`) without a separate description:** the relation comes from the foreign key
in the database schema, the columns of the list and the displayed field come from the sform file, and the script gives
only the exceptions (for example narrowing the list). There is no fourth document.

#### 32

**[U] The window of a record declares the intention: `form ProductForm for @Products;`** (Michał, 2026-12-18: „chyba
podoba mi się”, "I think I like it"). It reads "a form for the table". It replaces the pair `form X(id: int?);` +
`data @Products.byKey(id);`, in which the parameter served only one row. The separate line `data …;` remains as a second
notation for those who need room (a long query): `form X;` and below it `data sql( … );`.

#### 33

**[P] Opening a window:** `open ProductForm(7);` (the record with key 7), `open ProductForm(new);` (a new record),
`open ProductForm;` (the first record, then `next`, `prior`). The value is checked against the type of the table's key.
`let r = open …;` waits for the window to close and gets the result from `close(result);` or from `result="…"` of an sform
button.

#### 34

**[P] Ordinary parameters of a window are like parameters of a function, with default values:** `form SalesReport(from: date,
to: date = today());`. They can be combined with `for`. A database table can be a value (`form AnyTable(t: table);`,
`open AnyTable(@Products);`), which gives one window for editing any table without macros.

#### 35

**[P] The file name as in Delphi:** `ProductForm.slogic` starts with `form ProductForm …;` and belongs to
`ProductForm.sform.xml` with `<form name="ProductForm">`. The letter case has to match exactly (file systems differ in
this), a mismatch is a compile error. (The requirement of exact letter case was replaced by point 67.) `form` is the first
statement of the file of a window.

#### 36

**[U] Actions on data are words of the language, and events intercept them** (Michał, 2026-12-18, the Delphi pattern:
„zdarzenia to interceptory, bez których i tak proces zajdzie”, "events are interceptors, without which the process will
take place anyway", stopped by `Abort`). Actions: `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`,
available in a window with data. `before save { … }` runs before the action and `fail` stops it. `after save { … }` runs
after a successful one. They concern the action, not the button: it does not matter what started it. `save` does not close
the window (`after save { close; }`). The name is `save`, not `post`.

#### 37

**[U] A button names the action by its type: `<button type="save"/>`** (way B; Michał, 2026-12-18), like
`type="submit"` in HTML: the form file says that this is a standard action, and the script does not have a single line
about the button. The meaning of the action lies in the definition of the language, not in the files of the project. The
attribute has been in sform since 2026-12-18 (gosformgo `065fcc9`, ADR 0041 of sform): on `<button>`, `<menuitem>` and
`<tool>`, the list `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`. `type` with `onclick` is an error.
`save` starts only when the form is correct (constraints from the file), so in `before save` a field with `required` is
not empty. sform also has `confirm="Pytanie?"` and `confirmdelete` (ADR 0040 of sform): a Yes/No question before the
action without code. The substitute way, which works without changes in sform, is `onclick="SaveClick"` and
`on SaveClick { save; }`.

#### 38

**[U] Events are not declared in the sform file; the handler appears only in the script, or not at all** (Michał,
2026-12-18: „czy w ogóle potrzebujemy dopisywać onclick w sform, aby go obsłużyć? uważam, że nie”, "do we need to add
onclick in sform at all in order to handle it? I think not"). The button is `<button name="Calculate"/>`, and the script
writes `on click in [Calculate] { … }`. Invented names of procedures (`CalculateClick`) written in two files disappear.
Michał's reason: the sform file shows the visual part, not the intentions and the programming of events, so it stays tidy.
`onclick` in the file gave no certainty that the button does anything anyway. Controls have many events and declaring all
of them would clutter the form. What a control does is said by slogic. sform has a beginning of the same:
`<form events="by-name">` (ADR 0004 of sform, point 18, for now only the click, the name `{Name}Click`).

#### 39

**[P] One shape of events and interceptions:** `on <event> [in [Control]] [(arguments)] { … }` and
`before|after <action> [in [Table]] [(row)] { … }`. The part after the name is optional: without `in` the form itself and
its data are meant (`on show { … }`, `before save { … }`), without the parentheses the script does not need the arguments.
Michał leans towards this notation („before i delete stanowią całość”, "before and delete form a whole"), without a final
decision against `before [Lines].delete`. The compiler checks that the control exists and has such an event. **[P]**
A compiler warning for a named button without a handler, without `type` and without `result` (the button does nothing).

#### 40

**[U] We do not rewrite the sform controls in slogic** (Michał, 2026-12-18, after considering their own idea). Reasons: the
language would have to grow into a general one (building HTML, lists, types of one's own, state), a control is mostly not
HTML (checking the file, values, validation, behaviour in the browser), and sform already has tested elements. A door left
open for later, without a date: (a) a control composed of existing ones, like `TFrame` (a fragment of sform and a slogic
file, used as an element of its own), (b) a control with its own look through an HTML template filled in and secured by
sform. Both need a decision on the side of sform.

#### 41

**[U] The order of the words `on`, `before`, `after`** (Michał, 2026-12-18: „zgoda na ten czas”, "agreed for now"). An
action on data (eight words from the list of `type`: `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`)
has `before` and `after`, because it has a default course that one steps into. Everything else is an event and has only
`on` (`on click`, `on change`, `on show`, `on calc`). There is no `after click` and no `on save`.

#### 42

**[U] The sign of a name from the database is `@`, not `$`** (Michał's remark, 2026-12-18: `$` gets mixed up with PHP
variables). It changes point 29. In this document and in the examples the notation is already corrected. **Inside
`sql( … )` there is no sign:** tables and columns are written as in SQL. MySQL session variables (`@x`) are not available.

#### 43

**[U] The current record of the window in a query is the name of its table: `where OrderId = Orders.Id`** (Michał's idea,
2026-12-18), like the reference of a correlated subquery to the outer row. The window `for @Orders` is that row. When the
query itself has this table in `from`, it gives it an alias, as in SQL.

#### 44

**[U] A master-detail relation is an ordinary `source` with such a query** (Michał, 2026-12-18: „podoba mi się”, "I like
it"): `[Lines].source = sql(select * from OrderLines where OrderId = Orders.Id);`. The compiler reads the equalities from
`where`: a new row gets its values from them (also from constants, `Active = true`), and an equality with the current
record makes the table a detail table. A composite key is further equalities after `and`. There is no separate property
`detail`. **[P]** The compiler checks conformity with the foreign key from the schema and warns. The shortcut
`[Lines].source = @OrderLines;` with the relation taken from the foreign key is possible later.

#### 45

**[U] The row with a key: `@Products(key)`** (Michał, 2026-12-19, after being put on hold on 2026-12-18: „argumentem jest
klucz, tak jak element tablicy”, "the argument is the key, just like an element of an array"). Only the value of the key
stands in the parentheses. The schema catalogue knows the key column. It gives one row: `@Products(row.ProductId).Price`.
One notation with parentheses is one query, so several fields are taken once into a variable:
`let p = @Products(row.ProductId);`, then `p.Price`, `p.Unit`. There is no search by other fields in the parentheses
(`@Products(Name = x)` was rejected: it would be a separate query syntax, and the condition does not guarantee one row).
The full `sql( … )` serves for that. Round parentheses as in `open [ProductForm](key)`; square brackets mean a name from
the form. Rejected: `.byKey(…)`.

#### 46

**[P] When a table with a query is editable:** the query reads one table and returns its primary key. A mandatory column
without a default value has to be in the result or get a value from an equality in `where`. The compiler checks this.
A query with a join gives a read-only table, and `editable`, `insertable` or `deletable` on it is a compile error. With
a new, unsaved master record the rows wait in the window. `save` saves the master record, then the rows with its new key,
in one transaction. **[P]** A compiler command that lists what it understood from each source (a detail table of what, by
which columns, what a new row gets).

#### 47

**[U] The schema catalogue** (Michał's idea, 2026-12-18): a mechanism that knows tables, columns, types, primary and
foreign keys for the whole life of the program and allows data to be bound without queries in the script. SQL remains the
„po staremu” ("the old way") notation for untypical cases. **[P]** The source at compilation is the schema file in the
repository (repeatability), and the live database is compared with it when the program starts (a discrepancy is one error
at the start). What the catalogue does not know: which column is the "name" of a record to be shown instead of the key.

#### 48

**[U] Binding to data has one shape: a thing from the screen, `for`, the data** (Michał's notation, 2026-12-18, after the
remark that `[Lines].source = …` „sięga lewą ręką do prawej kieszeni”, "reaches with the left hand into the right
pocket"): `form [OrderForm] for @Orders;` (the window shows one record), `detail [Lines] for @OrderLines;` (a table on the
screen: rows that belong to the record of the window, the key from the catalogue, with several keys `by OrderId`),
`table [Categories] for @Categories;` (a whole database table), and after `for` there can be `sql( … )`. This replaces
`.source =` (points 30, 44) and `data` from point 32. The rules about equalities in `where` from point 44 and about
editability from point 46 remain. The third level: `detail [Parts] for @LineParts of [Lines];`. Rejected: `sub form`
(a table is not a form), a separate property `.detail`, the notation `@OrderLines of @Orders` (the parser does not need the
master).

#### 49

**[U] The name of a window also stands in brackets: `form [OrderForm] for @Orders;`** (Michał, 2026-12-18, for symmetry:
the name of a window comes from the sform file). **[P]** Without exceptions, also `open [ProductForm](7);` and
`start [ProductsWindow];`. The rule of names then has three cases and no exception: in brackets what comes from the sform
files; with `@` what comes from the database; bare are variables and words of the language.

#### 50

**[U] Attributes written in the sform file are constant by definition; changing them from the program needs an explicit
move in the file** (Michał, 2026-12-18, a change of an earlier decision of the same day after a remark of the SFORM
session: until now the file always showed what is constant and what comes from the program, because a value from the
program stands in braces, `editable="{CanEdit}"`). Today's sform files work without changes. The same names as in the file
are properties in the script (`[Categories].deletable`), but an assignment to an attribute that the file did not hand over
to the program is a compile error. Whoever reads the file alone sees what the script can control (validation). Considered
and rejected on that day: "the value from the file is the initial one, and `const` freezes it" (the opposite default),
"the script only narrows", the notations `editable="false:strict"`, `editablefixed`, `editable*`.

#### 51

**[U] The script can change only those attributes that the form file lists in `var`** (Michał, 2026-12-18: „wszystko ma być
prosto i zrozumiale”, "everything is to be simple and understandable"). `var="all"` or a list of names on an element:
`<table name="Categories" editable="true" deletable="false" var="deletable"/>`, `<number name="Rate" var="visible"/>`,
`<form name="Scratch" var="all">` (covers everything inside; a group does the same). One rule for every attribute, without
a division into capabilities and state. An attribute with a value in the file starts from it, without a value from the
default one. An assignment to an attribute outside `var` is a compile error. The meaning in sform is general: "the program
may change these attributes". Braces (`visible="{IsCompany}"`) remain in sform for programs in Go and today's files. slogic
handles them, but the examples and the teaching of the language show only `var`. Rejected names: `changeable` (the ending
`-able` in sform means what the user can do), `logiccontrol` (sform does not know slogic). State in sform: `var` has worked
since 2026-12-18 (gosformgo `d4e1326`, ADR 0043 of sform; the description of the vocabulary and the XSD: `22f6007`,
ADR 0042). There: `var` works downwards and only adds; braces are accepted by every value attribute, also `-able`, and they
are calculated at every drawing, and an assignment on such an attribute is an error; always constant are `name`, `type`,
`multiple`. The slogic compiler takes the list of variable attributes of each control from `Contract.Variables`, and events
and default values from `sform.Vocabulary()`, without its own copy of the list.

#### 52

**[U] Rules** (Michał, 2026-12-18: „tak, wprowadź reguły”, "yes, introduce rules"). An assignment of a control's property
in a `rules` block is not a command executed once, but a statement that always holds:
`[Rate].visible = [Currency] != "PLN";`. The program recalculates the rule after the window is opened and the data are
loaded, after every event and action (before the screen is refreshed) and when the script reads it. The author does not
name the moment. A rule is only an expression: it does not save, does not ask the user, does not report an error, and its
recalculation is not an event. A property with a rule does not accept a command (a compile error). Rules that depend on
each other are calculated in the order of dependency, and a circular dependency is a compile error. Commands in blocks
remain for state that follows from the user's actions ("unlock after a click"). Reason: state that depends on data and is
written with commands has to be repeated in every event that can change it, and a missed place is a window in a wrong state.
Calling `on change` for every control at the start was rejected (it overwrites the loaded data, gives messages without
a reason). It corresponds to braces in sform (a value calculated at every drawing), without inventing a name. The attribute
has to be in `var` (point 51). **[U]** Rules stand only in a `rules { … }` block (Michał, 2026-12-18; the block is Michał's
idea): all rules of the window in one place, inside only assignments of properties are allowed, the order of lines has no
meaning, there can be several blocks. There is no single word `rule`. An assignment of a property outside blocks is an
error with a hint. **[U] A rule cannot contain a query to the database** (Michał, 2026-12-19: „nie na początek”, "not for
the beginning"): recalculated after every event, it would connect to the database also when moving between controls. Data
from the database are fetched by a command in an event into a variable, and the rule reads the variable. The ban can be
loosened later without breaking scripts.

#### 53

*(Comparisons and negation changed by point 68: rules as in C#, not as in SQL.)* **[U] An empty value passes through
calculations, and a condition with an empty value is not met** (Michał, 2026-12-18; replaces the strict emptiness of
point 6). Reason: a mandatory field is non-empty only at saving, and events (`on change`, `on calc`) run before the user
fills it in. An empty field during work is an ordinary state, not an error. Rules as in SQL: a calculation on numbers and
dates with an empty component gives an empty result (different for text, point 55)
(`row.Value = row.Quantity * row.Price;` is empty as long as a component is missing). A condition whose result is not true
leads to `else` (`and`, `or`, `not` are calculated with three values, so `empty or true` is true, and the negation of an
empty condition is not met either). `??` gives a substitute value, `== null` checks emptiness. Being mandatory is guarded
by saving: sform does not allow `save` with an empty `required` field, the database does not allow an empty value in
a `not null` column. The compiler warns (without an error) when a value that can be empty goes into an `if` condition.
Types still catch typos in names and a mismatch of kinds of values.

#### 54

**[U] A condition has to be a logical value.** A date, a number or a string do not stand alone in `if` (a compile error
with a hint). There is no rule "non-empty means true", because `if [Stock]` at zero would mean something else than in C and
PHP. **Emptiness is checked with a dot: `.isSet` and `.isEmpty`** (Michał's idea, 2026-12-18). `x.isSet` is
`not x.isEmpty`. A comparison with `null` remains correct (`null` is needed to clear a field), but the examples show the
notation with a dot. **[P]** After a dot a capital letter is data (`[Customer].NIP`, `row.Price`), a small one is the
language (`[Customer].visible`, `.isSet`, `.count`), so there is no collision of names.

#### 55

**[U] In the script there is one empty text** (Michał, 2026-12-18): `NULL` and `''` from the database become the same, and
`.isEmpty`, `== ""` and `== null` mean the same for text. In joining, an empty text behaves like an empty string (it adds
nothing, it erases nothing). The rule "an empty component gives an empty result" concerns numbers and dates.

#### 56

**[U] `save` saves only the columns whose value differs from the loaded one** (Michał, 2026-12-18). A field left untouched,
also one typed in and cleared again, is not saved, so `NULL` remains `NULL`, and `''` remains `''`. A window without
changes does not perform a save. A field that was really emptied goes to the database as `NULL` when the column allows it,
and as `''` when it is `not null`. Side effects: fewer collisions in simultaneous work, a clean history of changes. It is
based on tracking changes of values in sform (ADR 0030 of sform).

#### 57

**[U] The value before the change: `[Price].old`** (Michał, 2026-12-18: „podoba mi się”; pattern `TField.OldValue`). Rules
compare the new value with the loaded one: `if [Price] > [Price].old * 1.10 { fail … }`. In a new record `.old` is empty,
so such a condition is not met (point 53) and the rule by itself does not concern new records.
**[U]** `.changed` (Michał, 2026-12-19) is a shortcut for `[DueDate] != [DueDate].old`. After point 68 both give the same
also for empty values. Accepted, because the question "was the field changed" comes up often in rules, and the notation
with a word is easier to understand (point 66).
**[U]** (Michał, 2026-12-18) `.old` is the value last loaded from the database or last saved in it, not the value from
before the last key press: a change from a to b and back to a is not a change. The event `on change` (something has just
happened) is something different from the property `.changed` (differs from what is saved). After `save` the saved value
becomes the value of `.old`. In an editable table this happens for a row when it is saved. The name `.old` was confirmed
by Michał after considering `.initial`, `.genuine`, `.source`, `.saved` and `.original`. Pattern: `OLD.column` in SQL
triggers and `OldValue` in Delphi.

#### 58

**[U] A rule can also set the value of a field** (Michał, 2026-12-18): `rules { [GrossTotal] = [NetTotal] +
[VatTotal]; }` gives a calculated field, always up to date. A field with a rule on its value has to be read-only
(otherwise the user's entry would be overwritten); the compiler requires this. **[U] Circular rules are forbidden.** The
compiler builds a graph of dependencies (a rule reads a property or a value set by another rule), calculates the rules in
the order of dependency and reports a cycle as an error that names all the rules in the loop. It also detects: two rules
for the same property, a rule and a command for the same property, an attribute outside `var`, a wrong kind of value. It
will not detect contradictions that depend on data (for example a `required` field hidden by a rule). **[P]** It warns
when a mandatory field has a visibility rule. The state of a container wins over the state of a control inside, as in
sform.

#### 59

**[U] A conditional expression: `if a { x } else { y }`** (Michał, 2026-12-19; replaces `if a then x else y` accepted on
the same day). The same construction as the statement, in the role of a value, as in Rust and Swift:
`[TaxId].label = if [Kind] == "company" { "NIP" } else { "PESEL" };`. In the role of a value `else` is mandatory, and each
branch is one expression of the same type. The notations `a ? x : y` and `then` were rejected.

#### 60

**[U] The core of the syntax comes from one family: Go, Rust, Swift** (Michał, 2026-12-19, after a comparison of where each
element comes from; the comparison: `docs/syntax.md`). Every deviation from the family has a recorded reason. Today there
is one: `and`, `or`, `not` instead of `&&`, `||`, `!`, because SQL is a part of the language and the same words are to
work in `sql( … )` and outside it. This also confirms **[U]**: the declaration `let`, the type after the name
(`from: date`), the default value of a parameter, `=` as assignment and `==` and `!=` as comparison, the comments `//` and
`/* */`, the insertion `{name}` in a string, the loop `for row in [Lines] { … }`.

#### 61

**[U] One variable per `let`** (Michał, 2026-12-19). The notation `let a, b, c = 12;` was rejected, because in JavaScript
only the last name gets the value. The notation `let a = 12, b = 12;` was postponed (the ban can be lifted without
breaking scripts). **[P]** The type of a variable follows from the initial value and is set once (`let count = 0;` is
`int`, `let total = 0.00;` is `decimal`). It can be given explicitly (`let total: decimal = 0;`). There are no silent
conversions between text and a number. `int` enters a calculation with `decimal` without asking. A variable from `let` can
be changed, as in JavaScript (in Rust and Swift `let` is a constant value; we do not introduce a second word). **[U] The
initial value is always required** (Michał, 2026-12-19): every `let` has `=`, so there are no variables empty because of
forgetting. An empty one is written explicitly, with a type: `let total: decimal = null;`.

#### 62

**[U] Simple types: `text`, `int`, `decimal`, `bool`, `date`, `datetime`** (Michał, 2026-12-19). The names are dictated by
SQL, because slogic is made for a database and a form. SQL is not one of several equal patterns of the syntax, but a part
of the language, and where data are concerned it takes precedence over the family Go, Rust, Swift (the same reason as with
`and`, `or`, `not`, point 60). `int` and `bool` are abbreviations accepted in C, PHP, Go and Rust. There is no floating
point type: money and quantities are calculated exactly, and `float` and `double` columns are read as `decimal`.

#### 63

**[U] Opening a window: `open [ProductForm](row.Id);`, `open [ProductForm](new);`, `open [CategoriesWindow];`** (Michał,
2026-12-19: „na razie zostaje, z możliwością przyszłej zmiany, jeśli coś nie zadziała”, "it stays for now, with the
possibility of a future change if something does not work"). The parentheses say which record: the key of an existing one,
`new` or nothing. Considered and postponed: the intention as a word before the window (`edit [X](k)`, `new [X]`) and after
the window (`open [X] for k`). **[U] The read mode as an addition: `open [ProductForm](row.Id) readonly;`** (Michał,
2026-12-19; the idea of an opening mode is Michał's). An ordinary `open` opens for editing, because a window bound to
a table usually serves to change data. In the read mode the fields are locked, and the actions that change data (`save`,
`delete`, `new`) are unavailable, without a single line in the script of the window. Naming the record (parentheses) and
the mode (addition) are two independent matters. The word `readonly` is the same as the attribute in sform. Postponed:
both modes explicitly (`for edit`, `for view`).

#### 64

**[U] An event and an interception are written with `in`** (Michał, 2026-12-19: „`in` jest ok, nie mam lepszego pomysłu
obecnie”, "`in` is ok, I have no better idea at present"): `on <event> [in [Control]] [(arguments)] { … }` and
`before|after <action> [in [Table]] [(row)] { … }`. Without `in` it concerns the whole window. The notation with a dot
(`on [New].click`) was rejected, because it separates `before` and the name of the action with the name of a control.

#### 65

**[U] After a dot data are written without a sign; the sign only at a collision** (Michał, 2026-12-19): `row.Price`. When
a column is named like a word of the language (`count`, `old`), the word of the language wins, and the column is written
with the sign of its origin: `row.@count` for a column from the database, `row.[count]` for a column from the sform file.
The compiler suggests this notation. The signs have a fixed meaning (Michał's remark): `[…]` is a name from the sform file
(or an index), `@` is a name from the database. Neither means in general "a name from outside". Rejected: the sign always
(`row.@Price`: noise, and a row of a table also has columns that are not in the database), `@row.Price`, `row@Price`.
**Letter case is not a rule** that distinguishes data from the language (replaces the proposal from point 54).

#### 66

**[U] When a choice has to be made, clarity takes precedence over brevity** (Michał, 2026-12-19): a brief notation speeds
up writing, a clear one makes it easier to enter the language, and the latter is more important.

#### 67

**[U] Letter case: names are found regardless of it, and a spelling different from the declaration gives a warning**
(Michał, 2026-12-19, after a conversation about carelessness and about MyISAM tables that stopped opening after being
moved to Linux). Three layers:
- words of the language: letter case has no meaning (`LET`, `Let`, `let`); the standard is lower case;
- names from the form and the database: `[price]` finds the field `Price`; the database and sform always get the spelling
  from the declaration (the compiler knows it from the schema catalogue and the contract of the form), so the script does
  not depend on how the database or the file system treats letters;
- variables: `total` and `Total` are one variable; declaring both is an error.

A spelling different from the declaration is a warning ("`[price]` was written, the field is named `Price`"), not an
error. When a form or a database has two names that differ only in letter case, those two need the exact spelling. The
compiler finds the file of a window regardless of letter case, and two files that differ only in it are an error (replaces
the requirement of exact match from point 35). **[P]** A tidying command corrects the spelling by itself.

#### 68

**[U] An empty value outside `sql( … )` works as in C#, not as in SQL** (Michał, 2026-12-19: „SQL jest mylący, idźmy
w C#”, "SQL is confusing, let us go for C#"; changes point 53). The rule in one sentence: **empty is equal only to empty,
it is neither greater nor smaller than anything, and a calculation with empty gives empty.**
- `==` and `!=` always answer: `empty == empty` is true, `empty != 15 January` is true;
- `<`, `>`, `<=`, `>=` with an empty value give an ordinary false;
- every comparison gives true or false, so "unknown" does not exist outside a query:
  `not ([Stock] > 0)` with an empty stock is true (in SQL it would not be);
- calculations without changes: `empty + 1` is empty; text according to point 55.

Reason: the rule of SQL fails silently in form rules (`[DueDate] != [DueDate].old` was not met when the due date was empty
and was then filled in), it needs the notion of "unknown" and confuses also those who know SQL. Cost: the same comparison
inside `sql( … )` works the old way, according to SQL. The compiler's warning about a value that can be empty in
a condition remains. **[P]** An empty logical field used as a condition counts as false.

#### 69

**[U] A table on the screen is named `grid`, not `table`** (Michał, 2026-12-19; the decision was made in the SFORM session
and passed on from there: the element `<table>` in sform changes to `<grid>`, without an alias). Reason: the word `table`
means something different in SQL and in a form, and it was confusing when reading `table [Products] for sql( … from
Products … )`. The Delphi pattern: `TDBGrid` on the form, `TTable` in the database. The binding: `grid [Products] for
@Products;` or `grid [Products] for sql( … );`; `form` and `detail` without changes. Rejected: giving controls names
different from the database tables only to avoid confusing them. Older points of this document still write `table`. In
sform: commit `c69354b`, ADR 0044 of sform; names in the Go API changed too (`Grid[R]`, `GridContract`, `Contract.Grids`,
`Finder.Grid`). The examples are corrected.

#### 70

**[U] `sql( … )` can change data (`insert`, `update`, `delete`), but only as a command** (Michał, 2026-12-19): a separate
statement in the block of an event or an interception, for example
`sql(update Orders set Status = 'closed' where OrderDate < [Until]);`. The compiler checks it like `select` (names, types,
mandatory columns). A query that changes data is a compile error wherever the program runs the query by itself or where it
expects a value: in bindings (`grid`, `detail`, `form … for`), in `rules` (there is no query there at all), as a value in
an expression (`let x = sql(update …)`, an `if` condition), as the source of a `for` loop. Reason: bulk operations
(closing a period, recalculating prices) are an ordinary need, and a change of data is to happen only when the author has
explicitly ordered it, once, at a known moment. **[U]** (Michał, 2026-12-19) These are two separate cases, like a function
and a procedure: `select` gives a value or rows and stands where they are needed; `insert`, `update`, `delete` give
nothing and stand alone. A `select` whose result is not used is an error. One `sql( … )` for both. A separate word for
changing data (`exec( … )`) was rejected, because the first word of the query says the same. `replace` does not come in
(it is not in PostgreSQL), neither do commands that change the schema (`create`, `alter`, `drop`). **[P]** The number of
changed rows is given by a separate notation, to be settled.

#### 71

**[U] Copying by names: `fill`** (Michał, 2026-12-19; the idea of "casting" the result of a query onto fields, the two
forms and the target are Michał's). The target always stands: a row of a grid (`row`), a group or a panel (`[Address]`) or
a window (`[OrderForm]`). There is no form without a target.
- `fill <target> from sql(select Price, Unit …);` needs a list of columns; each has to have a field in the target (a typo
  is a compile error); `*` here is a compile error.
- `fill matching <target> from sql(select * …);` fills those fields of the target whose names match and leaves out the
  rest; the word `matching` is the explicit consent of the author. The same with the source `@Customers([CustomerId])`,
  which has no list of columns. The key of the target row is never overwritten.

The reason for the list as the default form: with `*` a column with an accidentally matching name (or one added to the
table later) overwrites a field silently. The word `full` was replaced by `matching`, because the matching fields are
filled, not all of them. `fill` is a command, so it stands in a block.

State: done 2026-12-22 for all three targets. The check reports `type.fill`. [P] A calculated column without a name
(`select A + B`) is also `type.fill`. The type of the column has to match the field as in an assignment.

#### 72

**[U] One run of the code is one transaction** (Michał, 2026-12-19). A run is an event or an action with its interceptions
(`save` together with `before save` and `after save`), and in the future also the start of the program, a periodic task and
a script without a window. Everything that the run changed in the database is committed after a successful end, and after
`fail` or an error it is rolled back completely: `fail` means "stop and nothing has happened". The author writes nothing.
Commands stand only in the blocks `on`, `before`, `after` (the top of the file is declarations, a function is called by
a block), so there is no place where a change of data would work outside a transaction. Braces themselves do not mean
a transaction. **Postponed:** an explicit block (working name `transaction { … }`) for three known cases: bulk processing
in a loop (one error does not roll back the rest, short locks), a save that is to survive an error (a log of attempts),
assigning document numbers. Adding the block does not break scripts.

#### 73

**[U] A field is joined with a column only when it has the same name** (Michał, 2026-12-19), apart from letter case
(point 67). The column `issue_date` needs the field `issue_date`. The compiler does not remove underscores or guess
anything („żadnych usuwań podkreślników”, "no removing of underscores"). A different name on the screen is given by `as`
in the query: `select issue_date as IssueDate`. Pattern: data-bound controls in Delphi. **Postponed:** an explicit list of
pairs in the binding (`form [OrderForm] for @Orders (IssueDate = issue_date, …);`) for databases whose names cannot be
used directly.

#### 74

**[U] The scope of SQL in the first version** (Michał, 2026-12-19). Everything below works the same in SQLite,
MariaDB/MySQL and PostgreSQL, without adapters.
- In: `select` with a list of columns, `as`, `distinct`; `from` with `inner join` and `left join`; `where` with `and`,
  `or`, `not`, comparisons, `like`, `in (…)`, `between`, `is null`; `group by`, `having`, `count`, `sum`, `min`, `max`,
  `avg`; `order by`, `limit`; subqueries in `where` and in the list of columns; `insert … values`,
  `update … set … where`, `delete … where`; `case when … then … else … end`; `||`.
- Out: `union`, `intersect`, `except`; `with`; window functions; `insert … select`; `right join`, `full join`; functions
  specific to a database outside a short common list (to be settled separately).

A construction outside the scope is a compile error with its name. We extend the scope when a need appears.

#### 75

**[U] The author's own functions are in the first version, within one file** (Michał, 2026-12-19): the author writes
a function once and uses it in the blocks of this window. A function is called by a block, so its queries belong to the
transaction of the run (point 72). Functions shared by several windows and joining scripts: a separate conversation,
announced by Michał. **[U] The word `function`** (Michał, 2026-12-19):
`function gross(net: decimal, rate: decimal): decimal { return net * (1 + rate / 100); }`. The family itself differs here
(`func` in Go and Swift, `fn` in Rust), so clarity decides (point 66); the word is known from PHP, JavaScript and Delphi.
**[P]** The type of the result after a colon, like the type of a parameter. A function without a result does not have it.
The result is returned by `return`.

#### 76

**[U] A window returns a result: `open` is an expression, and a window is closed with `close value;`** (Michał,
2026-12-19). In the picker window: `on open in [Customers] (row) { close row.Id; }`; in the calling window:
`let id = open [CustomerPicker];`. Closing without a value (the cross, Cancel, bare `close;`) gives an empty value, so
`id.isSet` handles giving up. A window works like a function: it takes arguments and returns a value, and the compiler
checks the type of the result. `open` without using the result remains an ordinary command. A block after closing
(`open … then (id) { … }`) was rejected. **[P]** The type of a window's result follows from its `close` statements. All of
them have to return the same type. The relation to `result="…"` on a button in sform: to be agreed with the SFORM session.

#### 77

**[U] A calculated column in a grid is a rule for the row; there is no event `on calc`** (Michał, 2026-12-19: „reguła jako
pierwszy wybór i jedyny”, "a rule as the first choice and the only one"):
`rules in [Lines] (row) { row.Value = row.Quantity * row.Price; }`. The same `rules` block with the addition
`in [Grid] (row)` known from events. The same principles as in points 52 and 58 (only an expression, without queries,
cycles are an error). A rule of a row can read fields of the window, so a calculation that depends on the user's switch
(Michał's case) is written with a conditional expression and is recalculated after every change of the switch. No
justification for `on calc` was found: data from another table come from a `join` in the query of the binding or from
a command in `on change`, and the event would allow a query for every row at every refresh.

#### 78

**[U] A window is included just by using its name; there is no `uses` or `import` for windows** (Michał, 2026-12-19).
`open [ProductsWindow];` is enough: the name of the window is the name of the file (point 35), so the compiler itself finds
`ProductsWindow.sform.xml` and `ProductsWindow.slogic`, checks the parameters and includes the window. The menu of an
application is an ordinary form with the sform element `<menu>` (`Main.sform.xml`, `Main.slogic` with
`on click in [Products] { open [ProductsWindow]; }`): the menu knows the windows, the windows do not know about the menu.
A word like `uses` will be needed only for files with shared functions, which no `open` points to (to be discussed).

#### 79

**[U] Direction: a general window for any table** (Michał, 2026-12-19, „OK”): `form [Crud](t: table);
grid [Rows] for t;`, the call `open [Crud](@Categories);`. Columns, types, the key and lookup lists come from the schema
catalogue. It needs the type `table` as a parameter and a grid in sform without columns listed in the file (to be agreed
with the SFORM session). **Postponed beyond the first version** (Michał's wish): listing the tables from the catalogue in
the code instead of writing out their names. A window without `for` has no relation to the database
(`form [Calculator];`).

#### 80

**[U] A variable of the window is a `let` at the top of the file, outside blocks** (Michał, 2026-12-19). The same word as
in a block. The place decides about the lifetime: a variable in a block lives until the end of the block, a variable
outside blocks from the opening to the closing of the window. Every open window has its own variables. Rules can read them,
and a change of a variable in a block recalculates the rules like a change of a field:
`let unlocked = false; rules { [Lines].readonly = not unlocked; } on click in [Unlock] { unlocked = true; }`. A separate
word (`state`) was rejected.

#### 81

**[U] One event for the controls of a container: `on click in [Digits].* (b) { … }`** (Michał, 2026-12-19).
`[Container].*` means all controls inside the container, at any depth, that report the given event. The notation with an
asterisk shows that the children are meant, not the container itself (Michał's remark). The block gets the control that
the event concerns (`b.caption`), as the block of a grid gets a row. There are no levels and paths in the style of XPath:
names in a form are unique, so the container in question is pointed to by name (`[TwoCalc].*` is both calculators,
`[Digits1].*` one). The compiler knows from sform which controls report which event, and reports an error when there is no
such control in the container. Rejected: `any button of [Digits]`, `each [Digits]`, only direct children. **Note:** Michał
wants every control in sform to report `click`, `hover`, `enter`, `exit` (passed on to the SFORM session 2026-12-19). When
that happens, the event alone will stop selecting the kind of control and `[Container].*` with `click` will also cover
fields, so narrowing to a kind may be needed.

#### 82

**[U] The sender of an event is an argument of the block; it exposes the common properties and can be compared** (Michał,
2026-12-19). In `on click in [Digits].* (b) { … }` the name `b` means the control that reported the event. The compiler
knows from the sform file the exact list of controls caught by `[Digits].*`, so the sender is not an unknown like `Sender`
in Delphi and there is no casting. Allowed: (1) properties that all the caught controls have (`b.caption`, `b.name`); when
one of them does not have the given property, it is a compile error that points to this control by name; (2) a comparison
with a specific control: `if b == [Clear] { … }`. Only an attribute that every caught control has in `var` (point 51) may
be changed. Reading always works. The container itself does not belong to `[Digits].*`: its event is handled by a separate
block `on click in [Digits]`. Postponed: narrowing to a kind at the selection (`[Digits].button`, question 1a) and checking
the kind in the code (`if b is button { … }`), which needs a separate rule of types.

#### 83

**[U] A function from a shared file is called with the name of the file: `Pricing.gross(net, rate)`** (Michał, 2026-12-19:
„krótka, jasna”, "short, clear"). The file `Pricing.slogic` without a window contains functions shared by several windows.
It is included just by using the name, like a window in `open [ProductForm];` (point 78). There is no word `uses`, `import`
or `include`. The call shows where the function comes from, and two files can have functions with the same name. A function
from the window's own file is called with a bare name (`gross(…)`), so the notation distinguishes one from the other.
Rejected: `uses Pricing;` with a bare call (a second way of including beside windows, the origin is not visible),
visibility of all functions of the directory without the name of the file.

#### 84

**[U] A shared file contains only functions; functions can query the database** (Michał, 2026-12-19). A function from
a shared file can use `sql( … )` and `@Table(key)`. It works in the transaction of the run that called it (point 72). In
a shared file there are no references `[Control]`, no blocks `on`, `before`, `after`, `rules` and no `let` at the top of
the file: the function gets everything from the window as a parameter, so the file can be understood without knowing the
windows. Rejected: `let` at the top of a shared file (state shared between windows), a file without access to the database
(numbering of documents, for example, drops out). A shared constant is written as a function without parameters
(`Pricing.vatRate()`). A separate word for an unchangeable value is postponed.

#### 85

**[U] The compiler knows the database from a schema file in the repository** (Michał, 2026-12-19). Compilation does not
connect to the database, so it gives the same result for everyone and in CI, and a change of the schema is in the history
next to the change of the scripts. At the start the program compares the database with the file and refuses to work when
they differ. The file is made by hand or with a command that writes it out from an existing database. This command covers
Michał's wish („w przyszłości chciałbym również czytać z bazy”, "in the future I would also like to read from the
database", for example when there is no script that creates the database, but there is access to it). Rejected: reading
from a live database at every compilation (the result depends on the connected database), declarations of tables in
scripts. The format of the file and the place of the tool that reads the database: open questions 10 and 12.

#### 86

**[U] The schema file is neutral towards the engine: `create table` with the six slogic types** (Michał, 2026-12-19). None
of the three engines covers the others and none is more important, so the compiler works on one internal notation („super
SQL”). It is the standard `create table` (SQL-92) wherever the standard is enough and the engines understand it. In places
where they differ (a key assigned by the database, the logical type, text without a limit, a date with time) the file has
one fixed word and the types from point 62. A database can come from two sides. **Our own database:** the file is written
by the programmer and it is the source of truth; a tool writes out from it the `create table` of the chosen engine. **An
external database:** the source of truth is the database; the file is made from its catalogue (`information_schema`, in
SQLite `pragma`), we do not create or change tables, and we read and save data in the form that the database imposes.
Therefore the file always gives the dialect from which it was made or for which it is meant, and remembers the native type
of a column where it differs from the default mapping of the slogic type (for example a date kept in SQLite as text,
a logical value in MySQL as `tinyint(1)`). Postponed: reading SQL files in dialects (whoever has only a script loads it
into an empty database and reads from that). Rejected: the real SQL of the target database as the schema file, XML, our own
notation unlike SQL.

#### 87

**[U] The schema file gives the dialect in the first line, and the native type with the addition `native` at exceptions**
(Michał, 2026-12-19):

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

A column without the addition has the default mapping for the given engine (`bool` in MySQL is `tinyint(1)`). `native …`
stands only where the database keeps data differently, so the file of one's own database usually does not have it at all.
The file also accepts the standard names of types as equivalent to ours (`integer` beside `int`, `boolean` beside `bool`).
**[U]** A key assigned by the database is marked by the word `auto` (Michał, 2026-12-19); rejected: `identity`,
`auto_increment` (a word of one engine) and the full notation of the standard. Rejected: the pure SQL standard as a file
loaded directly into databases (the standard `generated … as identity` is accepted only by PostgreSQL, and the standard
text without a limit by none of the three engines; an assessment from memory, to be checked on live databases during
implementation), information in comments with an agreed syntax (a typo in a comment is not an error, and tools lose
comments), native types in a separate file, a native type at every column.

#### 88

**[U] In `sql( … )` a column accepts `.isEmpty` and `.isSet`; the rest is pure SQL** (Michał's idea, 2026-12-19).
`where LastName.isEmpty` means "empty in any form" and says directly that the author does not distinguish `NULL` from `''`
and knows it. The compiler knows the column from the schema and sends `LastName = ''` for a `not null` column, and
`(LastName = '' or LastName is null)` for a column that accepts `NULL`. `.isSet` is the negation. For numbers, dates and
logical values `.isEmpty` is `is null`. The notations `LastName = ''` and `LastName is null` keep the exact meaning of SQL,
so a database that distinguishes both forms (for example `NULL` = "take the default value", `''` = "empty on purpose") is
handled without loss. It is also allowed to write the full `A = '' or A is null` (Michał's remark). **An empty text
variable as a parameter** goes to the database as `NULL`, and when saved to a column that does not accept `NULL`, as `''`
(like `save`, point 56). When such a variable stands in a comparison `=`, the compiler warns and suggests `.isEmpty`. What
`NULL` serves for in slogic: one meaning, "not filled in", because a form does not know the difference between "unknown"
and "empty". Limitation: a form field has one empty state (point 55), so a window will not show this difference or allow it
to be chosen; an untouched value remains in the database without changes. Rejected: always `''`; a silent equating of `NULL`
and `''` by the compiler at every reading of a text column (it loses the distinction and changes the query behind the
author's back).

#### 89

**[U] `decimal` in SQLite is an integer in the smallest units** (Michał, 2026-12-20). SQLite does not have an exact decimal
type (it stores fractions as floating point), so in one's own database a `decimal(12,2)` column keeps `19.99` as `1999`.
The compiler knows the scale from the schema and converts by itself: in the script and in the query one writes `19.99`, and
`sum` and comparisons calculated by the database are exact. Cost: another tool will see `1999` in the database, and the
compiler has to convert multiplication, division and different scales inside queries correctly. In an external database the
existing form applies, written with `native` (point 87). Rejected: floating point storage with rounding at reading (only
practical correctness), text (the database sorts it like strings, and `sum` calculates in floating point anyway).

#### 90

**[U] Functions available in `sql( … )` in the first version** (Michał, 2026-12-20), in the notation of the standard,
translated by the compiler into the notation of each engine: empty values `coalesce(a, b)`, `nullif(a, b)`; text `upper`,
`lower`, `trim`, `length`, `substring(t from 1 for 3)`, `replace(t, a, b)`; numbers `abs`, `round(n, 2)`; dates
`current_date`, `current_timestamp`, `extract(year|month|day from d)`; type conversion `cast(x as type)` with the six
slogic types; and the aggregate functions from point 74. A new function is added when needed, together with the translation
for the three engines. Outside the list: calculations on dates (a separate decision), functions specific to an engine
(point 74), regular expressions, formatting of numbers (belongs to the form).

#### 91

**[U] Calculations on dates are the functions `addDays`, `addMonths`, `addYears`, `daysBetween`** (Michał, 2026-12-20), the
same in the code and in `sql( … )`: `[DueDate] = addDays([InvoiceDate], 14);`,
`sql(select count(*) from Invoices where addDays(IssueDate, 30) < current_date)`. The unit is in the name. A function with
our own name costs the same as a standard one: one translation for each engine, written once in the compiler (Michał's
question about the sense of our own functions). **[P]** The behaviour at the end of a month is one for all engines
(31 January plus a month is the last day of February). The compiler evens out the differences between engines. Rejected:
`+` and `-` on dates (the unit is not visible, a month cannot be added), the notation of the standard
`d + interval '30' day` (a new kind of value for one use).
**Michał's remark (2026-12-20):** a concern that an "Esperanto" is being created, that is, a language that joins many
others and that nobody uses. No alternative. The measure is the short list of our own elements in `docs/syntax.md`
(table 2) and whether the examples in `examples/` can be read without learning.

#### 92

**[U] `sql( … )` remains an explicit boundary between two engines** (Michał, 2026-12-20). slogic works on the data of
a window, the database on many rows at once. The parentheses `sql( … )` show in writing where the database works. Our own
parser serves for small additions inside SQL (`.isEmpty`, `addDays`, `[Field]`, `$variable`), not for replacing it.
Rejected: a syntax in the ORM style instead of queries (with joins and sums it needs anonymous functions, an object
notation and navigation along relations, that is, more new syntax than the rest of the language, and the reader already
knows SQL); no distinction, with the compiler deciding what goes to the database (like LINQ: not everything can be
translated, and the author does not see where the database works). The part in the ORM style is already there:
`form … for @T`, `detail`, `grid … for @T`, `@T(key)`, `save`, `delete`. Further shortcuts are added one at a time, when
a simple case repeats in the examples (a candidate: counting rows before a deletion).

#### 93

**[U] The sign `$` always stands before a variable, in the code and in `sql( … )`** (Michał, 2026-12-20; changes point 17).
It concerns everything that arises in the script: variables from `let` (`let $id = …;`), parameters of functions
(`function gross($net: decimal, $rate: decimal): decimal`), arguments of blocks (`($row)`, `($b)`). A field after a dot is
bare (`$row.Price`), names of functions too. Three sources have three signs: `[x]` the form, `@x` the database, `$x` the
script; words of the language, functions and columns inside a query remain bare. `@` remains, because `Customers($id)`
without a sign looks like a function call. `let` remains: `$` says "this is a variable", `let` says "from now on it exists"
(it protects against a typo, sets the type and the scope). Reason: a larger example (`examples/invoices/`) showed that
a variable `id` next to a table with a column `Id` is an ordinary case, and without a sign the only way out was to rename
the variable. `$` gives one notation in the code and in the query. Cost: denser row rules
(`$row.Net = $row.Quantity * $row.Price;`) and a second deviation from the family Go, Rust, Swift (point 60). Earlier
points of this ADR write variables without a sign; the notation from here applies. Rejected: `$` mandatory only in a query
and optional outside it (accepted and withdrawn on the same day: the same name looked different a few lines apart, two
schools arose and one had to remember where the sign is necessary); `$` optional everywhere (in a query a bare ambiguous
name would be a silent trap); a colon `:id` in a query; an error at a collision.

#### 94

**[U] Events are reported only by the interface, not by code** (Michał, 2026-12-20: „są sklejone z kontrolkami”, "they are
glued to the controls"; „jeśli się nie sprawdzi, będziemy poprawiać”, "if it does not work out, we will correct it"). An
assignment from code (`[CustomerId] = id;`) does not start `on change in [CustomerId]`: an event means that the user has
done something. The code does what is written, without chains and loops of events. What is always to hold belongs to the
rules (`rules`), which are recalculated after every run of the code. An action shared by an event and by code is moved out
to a function. Rejected: every change of a value reports `change` (events call each other, like `OnChange` after an
assignment in Delphi).

#### 95

**[U] One list of functions, the same in the code and in `sql( … )`** (Michał, 2026-12-20). The functions from points 90
and 91 (`round`, `length`, `upper`, `lower`, `trim`, `replace`, `abs`, `coalesce`, date functions) work in both places with
the same result. Parts of a date are `year(d)`, `month(d)`, `day(d)`; the standard `extract(year from d)` remains in
a query as an equivalent notation. The principle as with `.isEmpty` and `addDays`: one word, one meaning on both sides of
the boundary. Cost: each function has an implementation in slogic and in every engine, and the results have to agree
(rounding of halves, letter case outside ASCII). Comparing tests check this. Rejected: two separate lists.

#### 96

**[U] The current record of the window is named in the `form` line: `form [CustomerForm] for @Customers ($record);`**
(Michał, 2026-12-20; replaces point 43). The name is given by the author, like `($row)` in the header of a block (it can be
`($customer)`). The part in parentheses is optional and needed only by a window that reaches for the record in the code.
`$record` is a binding to the record that the window shows, not a copy: `$record.Name` and `[Name]` are the same value, but
`$record` reaches every column of the table, also without a field on the form (`close $record.Id;`,
`where CustomerId = $record.Id`). **[P]** Through `$record` a column without a field can also be set
(`$record.ModifiedAt = today();`), and `save` saves it. `$row` is the row that the block concerns (changed, being deleted,
each in turn in a rule and in a loop), not the row under the cursor. Rejected: `Customers.Id` from point 43 (a bare name for
a datum; in a query about the table of the window, for example `select count(*) from Customers where … and Id !=
Customers.Id`, the database reads it as a column of the row being checked); `@Customers.Price` modelled on `TDataSet` from
Delphi (there the name meant a cursor, with us `@Customers` means a table: it fails when the table is in the window twice,
when the code concerns a row other than the one under the cursor and in a general window; it gets confused with
`@Customers($id)`; `@` would mean once the database, once the window).
**A second way, equal in rank** (Michał, 2026-12-20: „już jest i nie wymaga niczego”, "it is already there and needs
nothing"): an invisible field in the form file, `<number name="Id" visible="false"/>`, and then the ordinary `[Id]`, like
a hidden form field in HTML (`sform check` accepts such a file; it was not checked whether the value reaches the browser).
It fits when the window often reaches for the column. `$record` fits when we do not want to touch the form file or the
column is confidential. Rejected: `[Id]` for a column that is not in the form file (it breaks the rule "`[x]` is an element
of sform", gives an `[x]` without the properties of a control and weakens the detection of typos).

#### 97

**[U] An insertion in a string stays in braces: `"Klient ma {$used} faktur"`** (Michał, 2026-12-20), although a variable
already has the sign `$`. One rule for variables, fields and operations (`{$current + 1}`, `{[Lines].count}`), the end of
the insertion is always visible (`"Masz {$used}."`), and `$` in ordinary text does not need marking. Rejected:
`"Klient ma $used faktur"` as in PHP (two forms of an insertion; it is not known whether the dot after the name ends the
sentence or starts a field).

#### 98

**[U] DuckDB does not enter the list of supported databases** (Michał, 2026-12-20, „na razie”, "for now"). Reasons: the
engine serves for analysis and reports, not for saving records by many users, and its driver for Go needs cgo, which the
go*go family does not use (both from Claude's knowledge, not checked). The list remains: SQLite, MariaDB/MySQL,
PostgreSQL.

#### 99

**State in sform: the common events `click`, `enter`, `exit`, `hover`** (a message of the SFORM session, 2026-12-20;
gosformgo `a544c5a`, ADR 0045 of sform; Michał's decisions were made there). Controls with a cursor (fields, buttons,
a grid, a tree, a calendar) report all four; passive elements (`note`, `progress`, `history`) `click` and `hover`;
containers (`group`, `fields`, `row`, panels, `buttons`) only `enter` and `exit`; `menuitem`, `submenu`, `tool` and the
action of a grid row stay with their own click. `hover` is one event after about 0.5 s of the mouse at rest, without an
event of leaving. The order: `change` before `exit`, leaving a field before the click of a button. The page sends an event
only when the program listens to it. The contract gives the nearest named container of a control (`Field.Parent`), from
which the compiler will work out `[Container].*`. **Consequences for slogic:** (1) `on click in [Digits].*` now also catches
fields that lie in the container, so narrowing to a kind (question 1a) is no longer a matter for later; (2) the block
`on click in [Container]` for the container itself (point 82) has nothing to handle, because a container does not report
`click`; (3) there is still no entry for a program without a Go structure: at the start it is to give the list of events it
listens to (the compiler knows it from the `on` blocks) and to receive an event as control, event, arguments. ADR 0045 of
sform records this as the next step to be agreed with slogic.

#### 100

**[U] Narrowing to a kind of control: `on click in [Digits].button ($b) { … }`** (Michał, 2026-12-20). After the dot,
instead of the asterisk, stands the name of an sform element (`button`, `edit`, `check` and the others). All caught
controls are of one kind, so they have the same properties (`$b.caption` always works). `[Digits].*` remains and means
"everything in the container that reports this event". The notation does not get confused with a property of a control
(`[Digits].visible`), because after `in` there can be only a control or a selection of controls. Rejected:
`on click in button of [Digits]` (a new word and a second shape of the header), no narrowing. Still postponed: checking the
kind in the code (`if $b is button { … }`).

#### 101

**[U] A name is given by `as`; a new record is opened by `new [Window]`** (Michał, 2026-12-20; changes points 63, 64 and
96).
- **`as $name` wherever a name is given:** `form [CustomerForm] for @Customers as $record;` (the name of the record of the
  table that the window shows, like a table alias in SQL), `on change in [Lines] as $row { … }`,
  `rules in [Lines] as $row { … }`, `on click in [Digits].button as $b { … }`. From now on round parentheses always contain
  values: arguments of a function, the key in `open [X](…)` and in `@T(…)`, parameters of a window. It replaces `($row)`,
  `($b)`, `($record)`. Reason (Michał): parentheses with a name read like an argument, and `open [X](k)` and `new [X]($n)`
  would have too similar a notation with a different meaning of the parentheses; a significant space was rejected.
- **`new [InvoiceForm];`** opens the window on a new record and replaces `open [InvoiceForm](new);`, in which a word of the
  language stood in the place of a value. `open` remains for an existing record and a window without a record. `new;`
  without the name of a window is still a new record in the current window; `after new` of the opened window works in both
  cases. `let $id = new [CustomerForm];` returns a result like `open`.
- **Initial values:** `new [InvoiceForm] as $inv { $inv.CustomerId = $record.Id; }`. `$inv` is the record that is just being
  created in the window being opened; the name works only in the braces. The block runs after `after new` of the opened
  window and before it is shown; the values are in the buffer of the window, and only `save` in that window saves them to
  the database. The compiler checks columns and types from the schema. `as` without a block, a value instead of a name and
  a name already taken are errors. `open` has no block: an existing record comes from the database.
- Confirmed after consideration (Michał, 2026-12-20): `new [InvoiceForm] as $inv` remains. Rejected:
  `$inv = new [InvoiceForm]` (`=` with `new [Window]` already means the result of the window from `close`, and an
  assignment suggests that the name lives after the statement), `new as $inv [InvoiceForm]` (`as` would stand before what
  it names, unlike everywhere else and unlike in SQL).

#### 102

**[U] The file `app.slogic` is needed only when it has something to say** (Michał, 2026-12-20). Two parts:

- **The start window.** When there is one `.sform.xml` file in the directory of the program, it is the start window and
  `app.slogic` is not needed. When there are more, `start [Name];` in `app.slogic` is mandatory, and its absence is
  a compile error. The compiler never chooses a window by itself („pierwszy z brzegu”, "the first one at hand", rejected by
  Michał: we lose repeatability). When `app.slogic` exists, what is written in it applies, also with one window. What counts
  is `.sform.xml` files, not `.slogic`, because a window without logic is also a window.
- **The database.** `database …;` is required only when some file uses `@` or `sql( … )`; its absence gives an error at the
  first such use. A program without a database (`form [Calculator];`) needs neither this line nor a schema file.

So the smallest program is two files: `Calculator.sform.xml` and `Calculator.slogic` (`examples/calculator/`). Rejected:
`app.slogic` always mandatory (a file with one line that contributes nothing), and no such file with the database and the
start window given at launch (the information about the database disappears from the repository, against point 85). The
notation of the lines `database "…" schema "…";` and `start […];` itself remains a proposal. Open are the address of
a database on a server, the dialect given in two places and a program with more than one database (open questions, 10a).
A program without a window remains open question 20.

#### 103

**[U] A composite key: values in the order of the key columns from the schema** (Michał, 2026-12-20):
`@Counters("FV", 2026)`, `open [CounterForm]("FV", 2026)`. The order is given by `primary key (Series, Period)` in the
schema file. The compiler checks the number and types of the values. The notation is the same as with a simple key. A known
limitation: when the key columns have the same type, the compiler will not detect a swapped order. Rejected: values with
the names of columns (`@Counters(Series: "FV", Period: 2026)`, a new and longer notation) and a composite key only through
`sql( … )` (joining tables would not have a record window).

#### 104

**[U] A window gets values from the opener in the block `as $name { … }`; there are no window parameters** (Michał,
2026-12-20; replaces the proposal from point 34). The parentheses after the name of a window contain only the key of
a record, just as in `@Customers($id)`, so:

- a window without a database has no key and no parentheses: `open [Calculator];`
- a record window has a key: `open [InvoiceForm]($row.Id);`
- values for the window are given by the block, with both:

```
open [SalesReport] as $r { $r.From = $start; $r.To = $end; }
open [CustomerReport]($customerId) as $r { $r.From = $start; $r.To = $end; }
```

This is the same notation as `new [InvoiceForm] as $inv { … }` (point 101). In the block `$r.Name` is a field of the window
being opened. The block runs after the record is loaded and before the window is shown **[P]**. So a "parameter" is an
ordinary field of the window (invisible when the user is not to see it, as in point 96), and the default value is what the
window inserts by itself. The block can be written in one line; after the closing brace a semicolon is not needed. With
`readonly` the order is `open [X](key) readonly as $w { … }`.

Michał's remark: the notation is lengthy, but „w miarę się broni” ("it holds up fairly well"); in essence it is a second
pair of parentheses with named parameters. Known costs: the compiler will not enforce a mandatory value (the window checks
the field itself), and writing a value into a field bound to a column marks the record as changed right after opening.
Rejected: parameters in the `form` line given in the same parentheses as the key (two meanings of one pair of parentheses)
or after the word `with` (a second pair of parentheses beside the first, two ways to the same thing). Consequence for
point 79 (a window for any table, outside the first version): the notation `form [Crud](t: table)` drops out together with
the parameters and will need a decision of its own; the parser no longer accepts window parameters or the type `table`.

#### 105

**[U] The type of a row is written with the name of the table: `$c: @Customers`** (Michał, 2026-12-20; makes point 7 more
precise). It concerns a parameter and a result of a function and `let` with a type. Such a parameter accepts the record of
the window (`$record`), a row of a grid bound to a table (`$row` from `detail [Lines] for @InvoiceLines`) and a row taken
from the database (`@Customers($id)`), so one function calculates both from what is on the screen and from what is saved:

```
function discount($c: @Customers): decimal { … }

Pricing.discount($record);                    // the customer window: values from the screen
Pricing.discount(@Customers([CustomerId]));   // the invoice window: values from the database
```

Reason: passing the key alone makes the function query the database, and the values just being edited are not there yet
(a new row does not even have a key). Without the type of a row what remained was listing the columns in every call. The
parameter is read-only, like every other. A row from `sql( … )` still has no name of a type, and its columns are passed to
a function.

**Direction, without a decision** (Michał's idea): a type written with a name from the form, `$c: [CustomerForm]` (the
fields of a window), `$r: [Invoices]` (a row of a grid, also one based on a query). Names in a window are flat (sform
rejects the same name in two containers), so it would be `$c.From`, not `$c.Dates.From`. To be settled then: a function
tied to one window, an exception to point 84 (a shared file without controls) and writing to such a parameter. We take it
up when an example demands it. Rejected: a row with listed columns (this is declaring one's own types, against point 7) and
only the type `[X]` (the function could not be called with a record from the database).

#### 106

**[U] A function in the file of a window knows the controls of this window by name** (Michał, 2026-12-20: „możesz”, "you
may"; an addition to points 75 and 84). It can read their values and change properties in the same way as an event block:
`function lockAll() { [Price].readonly = true; [Name].readonly = true; }`. The same restrictions apply as in a block: the
attribute has to be handed over to the script with `var` (point 51), and a property with a rule does not accept a command
(point 52). The ban on controls concerns only a shared file (point 84). A control cannot be passed as an argument, so the
function works on controls mentioned by name.

**A direction for the future, without a decision** (Michał, 2026-12-20): general-purpose functions that „rozmawiają”
("talk") with the controls of any form, for example a button on every page that changes all `tabbed` groups to `horizontal`
or gives a background to all text fields. Today the script does not know colours, and at this stage that may be good. What
it would need: open question 20a.

#### 107

**[U] A loop over the controls of a container: `for $e in [Container].kind { … }`** (Michał, 2026-12-20). The same notation
as narrowing an event to a kind (point 100); the kind is the name of an sform element:

```
on click in [Clear] {
    for $field in [Inputs].number {
        $field.value = null;
    }
}
```

In the loop the name has the properties of this kind of control from the vocabulary of sform, just like the sender of an
event (point 82). The container can also be a window: `for $e in [InvoiceForm].edit`. Reason: "the same for many controls"
without a line for each, and a field added to the container later is covered without a change of the script. This is also
the first building block of the general functions from point 106 (open question 20a). **[P]** The loop covers controls
nested more deeply, like `in [Container].*` in events; `for $c in [Container].*` goes over all of them and gives only the
common properties; the value of a field is the property `.value` (the attribute `value` in sform), and `[Net] = 1;` is its
shortcut; a change of a property in the loop is subject to `var` (point 51) and to rules (point 52) like every assignment.
Rejected for now: a control as a parameter of a function (it comes back with general functions).

#### 108

**The state of sform on 2026-12-20 and the announced change of the layout** (a message of the SFORM session; information,
not a decision of slogic). Since `a544c5a` the format has not changed. Confirmed and with no plans to change:

- the name of a control and of a named container is unique in the whole form (exception: columns within their grid), so the
  flat names in slogic remain;
- `enabled` and `readonly` of a container lock everything inside, and the controls' own state comes back after unlocking;
  `readonly` protects values, not actions (buttons work), `enabled="false"` also disables buttons; a hidden container hides
  its whole interior (ADR 0034 of sform). So `[Address].enabled = …;` in rules is enough to disable a group of fields.

The plan of sform (Michał's decisions of 2026-12-20, still without ADR 0046 and code; the SFORM session will let us know
before the commit): `label` disappears, `caption` everywhere; `<fields>`, `<panels>`, `<tabs>`, `<tab>` disappear and are
replaced by `<group>` with the attributes `as="family|area"`, `layout="auto|vertical|horizontal|tabbed"`, `fixed`,
`captions`; the fate of `<row>` is not settled. Consequences for slogic after it is introduced: rewriting all `.sform.xml`
files in `examples/` (`<fields name="X">` → `<group as="area" name="X">`, `label` → `caption`), the property `.label` in
the specification becomes `.caption`, and the kind of container in `[Container].kind` and in events remains `group`. The
change does not touch `.slogic` files. `layout` can stand in `var`, which is a step towards the general functions from
point 106.

#### 109

**[U] `update` and `delete` without `where` are a compile error** (Michał, 2026-12-20). A lost condition will not change or
delete a whole table. Whoever wants all rows writes it directly: `delete from Log where true`. The only rule of slogic's own
in this place; apart from it a query means what it means in the database. Rejected: pure SQL (the mistake comes out only on
the data).

#### 110

**The new sform layout is in place** (message from the SFORM session, 2026-12-20; gosformgo `805fdb6`, sform ADR 0046;
information, not a decision of slogic). What point 108 announced is now in force: `label` does not exist (it is `caption`
everywhere), `<fields>`, `<panels>`, `<tabs>` and `<tab>` are gone; `<row>` stays. The containers are `form`, `group`,
`row`, `buttons` and `split`. New attributes: `layout="auto|vertical|horizontal|tabbed"` on `<form>` and `<group>`
(it may be handed to the script with `var`), `fixed`, `captions="beside|above"`, `<group as="family|area">`.
Events, the inheritance of `enabled` and `readonly` and the uniqueness of names have not changed. The forms in `examples/`
were moved over the same day: `label` → `caption`, `<fields>` without a name removed (the fields stand one below another as
before), `<fields name="Inputs">` → `<group as="area" name="Inputs">`. Two forms had
`<fields columns="2">`; two columns are now written as `<group as="area" layout="horizontal">` with two
`<group as="area">` inside, each with half of the fields (Michał's choice; the SFORM session gave the notation).
`layout="horizontal"` alone, with fields and no inner areas, does not give two columns. The change did not touch the
`.slogic` files; in the documents the property `.label` became `.caption`.

#### 111

**[U] Numbers: widening happens by itself, narrowing never** (Michał, 2026-12-20; confirms the proposal from point 61).
An `int` used next to a `decimal` becomes a `decimal` (`[Net] * 2` gives a `decimal`). In the other direction nothing happens
by itself: `let $count: int = [Net];` is a compile error, one writes `round([Net])`, because only the author knows whether
they want to round. Text and a number never mix: `"Razem: " + [Total]` is an error, one writes
`"Razem: {[Total]}"`. Rejected: no conversions at all (an addition in almost every calculation that protects
nothing) and conversions both ways (19.99 becomes 20 with no trace in the code).

#### 112

**[U] `/` always gives a decimal number; integer division and the remainder are the functions `div` and `mod`** (Michał,
2026-12-20). `7 / 2` is 3.5 in code and in `sql( … )`; `div(7, 2)` is 3, `mod(7, 2)` is 1. The engines compute `/`
differently (PostgreSQL and SQLite divide integers without a remainder, MySQL gives a fraction; from memory, to be checked
during implementation), so the compiler levels them to this rule (point 95). It follows from point 111: nothing is lost
silently, so `[Half] = [Count] / 2;` with an `int` field is a type error and one writes `div([Count], 2)` or
`round(…)`. Rejected: `int / int` gives `int` as in Go (it loses the half with no sign in the code, and the result depends on
the type of the field, which the line does not show) and a ban on `/` between integers. To be decided: the precision of the
result of division and the behaviour of `div` and `mod` for negative numbers.

#### 113

**[U] The result of division has 10 decimal places** (Michał, 2026-12-20). Addition, subtraction and multiplication
of decimal numbers are exact; division is the only operation that has to be cut, and it is always cut the same
way: `1 / 3` is 0.3333333333 in code and in every database. The last digit is rounded „jak w szkole” (as at school):
a half goes up in absolute value (0.5 → 1; −0.5 → −1). The result does not depend on the types of the operands.
The number 10 is a convention (Claude's proposal, accepted). The compiler enforces the rule in every engine, because the
engines cut differently (from memory: MySQL adds 4 places to the precision of the dividend, PostgreSQL keeps a dozen or so
significant digits, SQLite computes in floating point; to be checked during implementation). Rejected: precision
from the types of the operands (`1 / 3` and `1.00 / 3` would give different results) and precision given at every division
(`1 + [VatRate] / 100` would need an addition).

#### 114

**[U] A decimal value is rounded when it enters a field or a column** (Michał, 2026-12-20). Variables
and expressions keep full precision; rounding happens in one place, when the value goes into a form
field or a database column, to as many places as it has, by the same rule as in point 113 (a half goes up in
absolute value). `$row.Net = $row.Quantity * $row.Price;` with a quantity of 1.255 and a price of 19.99 gives
25.08745, and a column with two places gets 25.09. Where the moment of rounding matters (the sum of
rounded lines against the rounded sum), the author writes `round(…, 2)` explicitly. The difference from point 111: there
the type would change, here the type stays and the field has its own precision of storage. Rejected: a compile error when
the result may have more places than the target (a `decimal` parameter does not carry the number of places, so `round` would be
needed almost everywhere) and an error at run time (the program only fails on the user's data).

Addition of 2026-12-27: SQLite does not round by itself, so all the digits went into the column there. Now the machine rounds
a value of the script, and an expression in `insert` and `update` on SQLite gets `ROUND` (RUN-049).
An sform field rounds at the moment of assignment (sform CTL-077), so rules compute on the value visible on the screen (RUN-050).

#### 115

**[U] An empty logical value used as a condition counts as false** (Michał, 2026-12-20). This concerns a check
box the user has not touched and a `bool` column with `NULL`: `if [OnlyUnpaid] { … }` does not enter, and
`not [Locked]` with an empty `[Locked]` gives true. Consistent with point 68 (a comparison with an empty value gives false).
Empty and false cannot be told apart in conditions; whoever needs the difference asks `[Locked].isEmpty`. Rejected: a compile
error until the author writes `?? false` (an addition at every check box), and three-valued logic
as in SQL (`not` of an empty value would be neither true nor false).

#### 116

**[U] The result type of a window follows from its `close` statements** (Michał, 2026-12-20; confirms the proposal from
point 76). All `close value;` statements in a window must return the same type; otherwise there is a compile error in that
window. `close;` without a value, the cross and Cancel give an empty value and conflict with nothing. Rejected: the result type
in the `form` line (it repeats what the compiler sees in `close`) and a result that is always text (a record's key
would pass through text). The relation to `result="…"` on a button in sform stays open question 2.

#### 117

**[U] The list of a lookup field comes from the foreign key; `source` in the form is the exception** (Michał, 2026-12-20;
replaces the proposal from point 31). A `<lookup>` field bound to a column that has `references` in the schema writes nothing:
the list is the referenced table, and the saved value is its key. The columns of the list are given by the form file
(`<column field="Name"/>`), and the compiler checks that the table has them. A field without a foreign key (a window without
a database, a field not bound to a column) gives the table with the attribute `source="Warehouses"`, as a grid column does today.
When there is both a foreign key and `source`, and they point to different tables, it is a compile error. Narrowing the list
stays a matter for the script and a separate decision. Michał's remark: the form carries names from the database anyway (field
names are column names, typed in by the designer), so the reason is not the „czystość” (purity) of the file, only not writing
the same information twice. Rejected: the list always in the script (`lookup [CustomerId] for @Customers;`, repeats
the schema) and `source` required in the form (a second copy of the foreign key). A request to sform: `source`
optional on a grid column `type="lookup"` and allowed on a `<lookup>` field (open question 14).
**Clarification after the answer of the SFORM session (2026-12-20):** in sform `source` names a finder procedure
(`Contract.Finders`), not a table, and it is already allowed on a `<lookup>` field (sform ADR 0013 point 8); sform
only checks that it is an identifier. In slogic the runtime understands the name in `source`: it is
a table of the schema, from which it builds the search itself. A grid column without `source` needs a change of a rule in sform
(an entry in `Contract.Finders` with an empty name, recognised by the grid and the field), which Michał confirms in the
SFORM session, and an entry point for programs outside Go, which does not exist yet.
**State after the change in sform** (gosformgo `515555f`, sform ADR 0013 point 10, confirmed there by Michał):
a column `type="lookup"` without `source` passes `sform check`, and `Contract.Finders` has an entry for it with an empty
name and the key `<Grid>.<Field>`. The slogic examples no longer write `source` on columns whose list comes from
a foreign key. Searching in such a column will start to work when sform gets an entry point for programs outside Go.

#### 118

**[U] The query of a binding is recomputed by itself when a field it uses changes** (Michał, 2026-12-20).
The compiler sees `[Search]` and `[OnlyUnpaid]` in the query of the grid, so a change of either of them fetches the list
again; the author writes nothing. Sorting, column filters and the page are added to the query by the grid itself. It is the same
idea as rules (point 52): a dependency is written once. How often the query goes out depends on the field
(`update="typing"` in the form means a query after every character, without it after leaving the field). There is no `refresh`
statement; we add it when a case appears that recomputing by itself does not cover (the first
candidate: a list after closing a window in which something was saved; open question 6a). Rejected: refreshing only
on a statement (a line for every field in the condition, and a forgotten one gives a list that does not match the fields).

#### 119

**[U] A grid with a query is editable only when the query reads one table and returns its primary
key** (Michał, 2026-12-20; confirms the proposal from point 46). A query with a join gives a read-only
grid, and `editable`, `insertable` or `deletable` in the form on such a grid is a compile error, so
there is no grid that looks editable and does not save. When a row is added, a required column without
a default value must be in the result of the query or get its value from an equality in `where`
(`where CategoryId = [Category]` gives it to the new row); the compiler checks this. Rejected: a grid
with a query always read-only (a narrowed list of one table loses editing for no reason) and editing the columns
of the main table in a join (a difficult rule, and some columns cannot be clicked with no visible cause).

#### 120

**[U] `addMonths` and `addYears` give the last day of the month when the day does not exist** (Michał, 2026-12-20; confirms
the proposal from point 91). 31 January plus a month is 28 February (29 in a leap year), 29 February plus a year is
28 February. The result does not leave the month that was asked for. The operation is not reversible (31 January plus
a month minus a month is 28 January). `addDays` adds calendar days and always hits an existing date.
For `datetime` the functions change only the date and the time stays: `addMonths(2027-01-31 14:30, 1)` is
2027-02-28 14:30; `daysBetween` for `datetime` counts the difference of calendar dates, not of full days. The rule is
the same for code and the three engines (point 95). Rejected: overflow into the next month (31 January plus a month
is 3 March) and an error when the day does not exist.

#### 121

**[U] A warning about a button that does nothing** (Michał, 2026-12-20; confirms the proposal from point 39).
A named button without `type`, without `result` and without a `click` handler in the script gives a warning, not an error:
compilation goes on, so a window with a button that is drawn but not programmed yet can be run.
A group block is a handler too: a button caught by `on click in [Toolbar].button` or `[Toolbar].*` does not
give a warning. Rejected: an error (an unfinished window cannot be run) and no remark at all (a dead button
only shows when clicked).

#### 122

**[U] A warning about a required field with a visibility rule** (Michał, 2026-12-20; confirms the proposal
from point 58). A field with `required` in the form and a rule on `visible` in the script gives a warning: a hidden field may
block saving with a message about something that cannot be seen. The correct notation makes the requirement depend on the same
condition (`[TaxId].required = [Kind] == "company";`); when `required` has a rule too, there is no warning.
The compiler cannot settle this for certain, because it depends on the data, so it is not an error. The warning
loses its point if sform skips hidden fields when saving (open question 15, asked of the SFORM session
2026-12-20); then we remove it. Rejected: an error (it would reject windows that work) and no remark at all.

**Withdrawn the same day** after the answer of the SFORM session: a hidden required field does not stop saving. sform
checks only the controls that the user can change now (the whole chain of containers visible, `visible`,
`enabled`, not `readonly`); the browser checks nothing. So there is no warning. The effect for the author: a required
field hidden by a rule simply stops being required, without an additional rule on `required`. A field on
a tab that is not open or in a collapsed group is checked (sform opens the tab and puts the cursor there).

#### 123

**[U] What the language does not have** (Michał, 2026-12-20; confirms the proposal from point 9 and three additions): classes,
pointers, own types and records, floating point numbers, parameters by reference, files,
a console, dynamic execution of code (code from a string), modules with sections, sets and subranges; and also
**arrays and dictionaries** (the only list is the rows of a query or a grid), **exceptions** (`try` / `catch`; there is
only `fail`, which ends the run and rolls back the transaction) and **variables shared by several windows** (windows
exchange values with the block `as $w { … }` and with `close value;`). Each item can be added by a separate
decision when an example demands it; removing something from the language would be much harder. Michał's remark: arrays, even
one-dimensional ones, will probably come in useful; it depends on how much slogic will serve to build
applications and how much will have to be done locally, outside the database. They are not needed for the MVP
(open question 20b).

#### 124

**[U] Details of the notation of queries** (Michał, 2026-12-20; supplements point 74). Accepted: `join` without the word
`inner` and `left outer join`; `!=` as `<>`; `select` without `from`; `count(distinct x)`; `exists (select …)`
(all three engines support it, and "customers who have at least one invoice" is an ordinary need).
Rejected by name: `insert` with several rows at once, `limit` with `offset` (the grid does the paging),
`case x when …` with a value after `case`, a list of tables after `from` separated by commas. `==` in a query is
an error with a hint. Names in quotation marks: changed in point 131.
**`insert` always gives the list of columns** (`sql.columns-required`): without it the values would depend on the order
of columns in the schema, and adding a column in the middle of the table would shift them silently; the same idea as the
required `where` (point 109).

#### 125

**[U] The notation of `app.slogic` stays: `database "…" schema "…";` and `start [Window];`** (Michał, 2026-12-20). The engine is given by the first line of the schema file, not by the `database` line. The string after
`database` is a file for SQLite, and for MariaDB and PostgreSQL the name of a connection, which the launching program
turns into an address and login data. There is no password in the script. **Direction for the password** (Michał): a separate
file of the INI kind, into which the user types the password in the clear; at the first read, after confirming that the
password works, the program rewrites it in encrypted form, so that it does not have to be given at every
start. The encryption does not have to be strong. Claude's remark: since the program decrypts the password without asking,
the key is on the same machine, so this protects against accidental reading, not against someone with access to the
files; the file is read by the launching program, not by the core (ADR 0002: the library does not reach for files). The details
are open question 10a. Rejected: the engine in the `database` line (written twice) and always a connection name
(a database in a file next to the program would need configuration).

#### 126

**[U] Details of the schema file** (Michał, 2026-12-20; supplements points 85–87). The first line: `schema for
sqlite;`, `schema for mysql;` (also MariaDB) or `schema for postgresql;`. Equivalent type names:
`integer`, `boolean`, `numeric(p,s)`, `timestamp`, `varchar(n)` (text with a length limit). `decimal` requires
a precision: `decimal(12,2)`. A default value is a number, text in apostrophes, `true`, `false`, `null`,
`current_date` or `current_timestamp`. `auto` stands only on an `int` column that is the whole primary
key. A foreign key has one column; `references Customers` without a column means the primary key of that table.
**A foreign key accepts `on delete cascade`, `on delete set null` and `on delete restrict`.** The database deletes:
deleting an invoice deletes its lines, and the interceptions of grid rows (`before delete in [Lines]`) do not
run when the parent record is deleted; they concern deleting a row in the grid, and the whole is covered by
`before delete { … }` without `in`. Without `on delete` the database refuses to delete a record that has child rows.
`set null` on a column that cannot be empty is the error `schema.on-delete`. Rejected by name: `check`,
`on update` (primary keys are not changed), named constraints (`constraint`), indexes, statements other
than `create table`, and a foreign key of several columns, which waits for its first example (open question 10c).
To be checked during implementation (from memory): SQLite enforces foreign keys only after they are switched on at every
connection, and MySQL only in InnoDB tables; the launching program must ensure this.

#### 127

**[U] The type of a variable follows from its initial value and is fixed once, and a variable may be changed** (Michał,
2026-12-20; confirms the proposal from point 61). `let $count = 0;` is an `int`, `let $total = 0.00;` is a `decimal`;
the type is written only where it does not follow from the value or is to be wider (`let $limit: decimal = null;`,
`let $total: decimal = 0;`). There is one word: `let`; there is no constant. A consequence of point 111: `let $total = 0;`
and later `$total = $total + [Price];` is an error, and the message should suggest `0.00` or `: decimal`.
Rejected: the type always written (an addition also where it is obvious) and a second word for a value
that does not change.

#### 128

**[U] Details of the loop over controls** (Michał, 2026-12-20; confirms the proposals from point 107). The loop covers
controls nested deeper, just like `in [Container].*` in events: `[Inputs].number` also catches a field
in a group inside, and whoever wants only one group names it (`[Rates].number`). `for $c in [Container].*`
goes over all controls, containers too, and gives only the common properties (`visible`,
`enabled`, `caption`); `$c.value` is an error there. The value of a field is `.value`, and `[Net] = 1;` is short for
`[Net].value = 1;`. Rejected: a loop over direct children only (moving a field into a subgroup would silently
take it out of the loop, and the loop and the group event would mean different things).

#### 129

**[U] The order when a window opens: the record and `after new`, then the opener's block, then `on show`**
(Michał, 2026-12-20; confirms the proposal from point 104). The window reads the record or starts a new one and runs
`after new`; then the opener's block `as $w { … }` runs (`open` and `new` alike); then `on show`;
at the end the window appears on the screen. So the opener wins over the default values of the window, and `on show`
sees what the opener gave. An assignment in the block does not raise `change`, like every assignment from code, so the window
writes logic that depends on the given value in `on show` or in rules. Rejected: the block after `on show` (the window has
no moment to use the given values) and the block before `after new` (the default values would overwrite the given ones).

#### 130

**[U] Through `$record` one may set a column that has no field on the form** (Michał, 2026-12-20;
confirms the proposal from point 96): `$record.ModifiedAt = today();`. The value lives in the record of the window like any
other: `cancel` takes it back, and it reaches the database only through `save`, in the same transaction. The compiler checks
the column name and the type against the schema. Rejected: `$record` read-only (the form file would grow hidden
technical fields) and saving such columns only with a query (a second write of the row after every `save`).

#### 131

**[U] A bare name after a dot that equals a word of the language is always the language; a data name that reads the same is
written in quotation marks** (Michał's idea, 2026-12-20; replaces the proposal from point 54 about upper and lower case, which
stopped working after point 67). The words of the language after a dot are a fixed list: `isSet`, `isEmpty`, `old`, `changed`,
`value`, `count` and the control properties from the sform vocabulary. A column `Count` in the schema is not an error: one writes
`$row."Count"`, `[CustomerId]."Value"`, `$record."Old"`, and `[Lines].count` stays the number of rows. A bare
name that makes no sense as a word of the language in a given place gives an error that suggests quotation marks. So adding
a column to a table never changes the meaning of a script. Quotation marks may be written at every column,
but they are needed only in a collision; there is one name inside (letters, digits, underscore).

**The same notation in `sql( … )` and in the schema file** (changes a sentence of point 124): `select "Order", Name from
Items where "Group" = $g`, `create table "Order" (…)`. In a query text stands in apostrophes, so the quotation mark
is free, and the SQL standard says the same; the compiler turns the notation into the one proper for the engine. So a table and
a column may be called like a word of SQL. A known cost: `where Name = "Kowalski"` is no longer a syntax error,
only the name of a column that does not exist; the check against the schema reports it with a hint about apostrophes.
Rejected: reserving the words of the language in the schema file (somebody else's database would need a column renamed), letter
case as the way to decide (the only place where it would change the meaning) and priority of data (a new
column could silently change the meaning of a script).

#### 132

**[U] The result type of a function stands after a colon, like the type of a parameter; a function without a result writes
nothing** (Michał, 2026-12-20; confirms the proposal from point 75): `function gross($net: decimal, $rate: decimal): decimal { … }`.
A function with a result type ends every path with `return value;`, and a function without a type cannot return
a value; the compiler checks both. Rejected: the result type taken from `return` (the header of a function is a contract
for other files, so it should not change through a fix in the body; unlike the window in point 116) and a required
type with a word for "nothing".

#### 133

**[U] Changing data before opening a window whose result the block waits for is a compile error** (Michał,
2026-12-20: „ok, dziś B” (ok, B today), that is a decision for now). A block that wrote `sql(insert …)`, `update`,
`delete` or called `save` cannot then write `let $id = new [X];` or `let $x = open [X];`: it would wait
for the user with an open transaction, and in SQLite the window could not save anything. The block may read, open the window
and only then change data. A plain `open [X];` without use of the result does not wait and is not subject to the rule. The rule
from point 72 ("one run is one transaction; `fail` means that nothing happened") stays without exceptions.
The compiler counts this through function calls too, cautiously: a loop that changes data and waits for a window is also
an error. Michał's remark: an implicit transaction makes the programmer know a rule that cannot be seen in the code;
that is why silently committing the first part of the block when the window opens was rejected (a second hidden rule,
`fail` after the return would take back only half). Also rejected: a transaction lasting to the end of the block (locks for
the time the user works). An explicit block `transaction { … }` stays postponed (point 72); this decision does not close it.

#### 134

**[U] The statement `open [X](…);` and `new [X];` waits until the window closes**, just as when it is used as a value
(Michał, 2026-12-20: „1.A”). The code after the statement runs only after the return, so recomputing after the window
closes no longer needs the notation `let $id = open …;`. The effect: the rule from point 133 now covers every opening of a window,
so a block that changed data cannot then open a window. This changes the sentence of point 133 "a plain `open [X];`
without use of the result does not wait". An independent window, for which the block does not wait, has no notation for now; when
it is needed, it will get a separate word (proposal: `show [X](…)`). Rejected: a warning about code after `open;` and
an explicit word `wait`.

#### 135

**[U] An empty text field enters a query as an empty text, and an empty check box as false**
(Michał, 2026-12-20: „2.A – rozumiem, że to ciche rzutowanie null na ""; zgoda” (2.A – I understand this is a silent cast of
null to ""; agreed)). `'%' || [Search] || '%'` with an empty field finds everything, and `not [OnlyActive]` with a field that is
not set is true, without `coalesce`. The rule concerns a field written directly in the query (`[Field]`); an empty number, date,
lookup field and variable stay `NULL`. **Exception [U]** (Michał, 2026-12-20: „zgoda” (agreed) to an exception
aligned with `save`): a value that `insert` or `update` writes directly into a column (`values ([Notes])`,
`set Notes = [Notes]`) goes to the database just as with `save`: an empty one stays `NULL`, and in a
`not null` text column it becomes an empty text. This concerns every value written directly, a variable too.
Reasons: one form of empty in a column whatever the way it was saved; `unique` columns with an optional
value and text foreign keys accept many `NULL`s, and would reject a second empty text; decision 135
was about reading (search boxes, filters), not about data in the database.
Rejected: leaving `NULL` as in SQL; a separate
operator for joining text.

#### 136

**[U] A rule may read the database** (Michał, 2026-12-20: „3.A”): `[Open] = sql(select count(*) from …);` and
`@Table(key).Column` are allowed in a rule. Rules are recomputed after every event of the window, also after
the return from a window the block waited for, and after a change of a field used in the query of the rule. A rule still may
not change the database (`insert`, `update`, `delete`), open windows or call a function that does so
(`rule.query`). This changes point 58 in the part "a rule does not ask the database".

#### 137

**[U] The functions `date(year, month, day)` and `weekday(d)`** in code and in a query (Michał, 2026-12-20:
„4.A”). `weekday` counts by ISO 8601: 1 is Monday, 7 is Sunday. In code a day that does not exist
in the calendar (`date(2026, 2, 30)`) is the error `run.overflow`; in a query the engines answer differently (SQLite
moves it to 2 March, MySQL gives `NULL`, PostgreSQL an error), so putting a date together from unchecked numbers is done
in code.

#### 138

**[U] The type of a column of a query result is derived by the check of the program**, like the type of an expression in code, and
the machine uses it (Michał, 2026-12-20: „5.A”). So a computed column in the query of a grid has the type of
a number or a date without `cast`; when the type cannot be established (for example `case` with branches of different types), the
column stays text and `cast` states the type explicitly.

#### 139

**[U] `like` ignores letter case in every alphabet** (Michał, 2026-12-20: „6.A”): "ż" finds
"Żywność". PostgreSQL gets `ILIKE`; MySQL does so with its default collation; SQLite by itself equates only
the letters a–z, so a program that runs slogic on SQLite registers with the driver the function `like` from the package
`sqldb` (`sqldb.Like`). The module does not link a driver (ADR 0002 point 2), so the registration belongs to the launching
program; `tools/demo` does it. The same applies to searching in a lookup field and to the filter of a grid.

#### 140

**[U] The words of the language stay reserved as names of functions, with a message that says so** (Michał,
2026-12-20: „niech będzie A” (let it be A)): „"next" is a word of the language and cannot be the name of a function”.
Rejected: words of actions allowed after the dot of a file (`Numbering.next`).

#### 141

**[U] A rule is computed again only when what it reads may have changed** (Michał, 2026-12-20, to
Claude's proposal: „Tak” (Yes)). Reason: after point 136 a rule may ask the database, and computing all rules after every
event meant queries at every key press in the search field. The check of the program tells
the machine what each rule reads. The machine orders the rules once by dependency (a cycle is an error, point 58),
so it computes them in one pass, and for each it compares the values of the properties it reads with those the rule
saw last. A rule that reads the database is also computed: when the window opens, after an event that wrote
something to the database, and after the return from a window the block waited for. A rule that reads a variable or the record of
the window, or calls a function of the program, is computed after every event (cautiously, until reads are analysed through calls).
A known limitation: a rule does not see a change in the database made by another session until the next save of its own
or the opening of a window; refreshing every so often is a separate matter (open question 20e).

#### 142

**[U] `save` and `delete` check that nobody has changed the record since it was read: a second read and a comparison
in the machine** (Michał, 2026-12-20: „zgoda, ponowny odczyt i porównanie w maszynie” (agreed, a second read and a comparison in
the machine)). Until this decision the last save won: the second person silently overwrote the change of the first, because
a transaction lasts one event and between the opening of the window and the save the database holds nothing. Now the window
remembers the record as it came from the database. Before `UPDATE` and before `DELETE`, in the transaction of the event, the
machine reads it again by the key (on MySQL and PostgreSQL with `FOR UPDATE`) and compares it column by column on its own types.
A difference stops the event with a message for the user with the code `run.conflict` and the names of the changed fields;
nothing is saved. A record that no longer exists: `save` stops with `run.record-gone`, `delete` ends as if it succeeded.
It works on every table, with no changes in the schema; the cost is one query per save. The messages of the machine have
an English text and a fixed code; the binding to sform gives them in the language of the program. Rejected: a version column
(needs a change of the schema, does not see changes from outside slogic) and a condition on the old values in `UPDATE`
(the database compares, so the binary fractions of SQLite and `NULL` come back, and the message cannot name the field).
After a refusal the user gets the message alone (Michał, 2026-12-20: „zgoda, sam komunikat” (agreed, the message alone)): they
close the window and open the record again. Rejected for now: a button "Read again" in the message and merging of fields
(the save would put together a record that the rules and `before save` never saw as a whole).

#### 143

**[U] The functions `passwordHash(password)` and `passwordVerify(password, stored)`; `sha256` stays** (Michał, 2026-12-20:
„zgoda, dodajemy passwordHash i passwordVerify, nie usuwamy istniejących funkcji” (agreed, we add passwordHash and
passwordVerify, we do not remove existing functions), because old databases run together with their data may have passwords
in SHA-256, MD5 and similar hashes). `passwordHash` returns one text to be
saved in a column: `pbkdf2-sha256$600000$salt$key` (PBKDF2 with HMAC-SHA-256 according to RFC 8018, a salt of 16
bytes, a key of 32 bytes, salt and key in base64 without padding). The function draws the salt, so the script does not see it,
and the number of iterations is in the stored text and can be raised without changing the old ones. `passwordVerify` always
answers yes or no, compares in constant time, and does not accept a stored text of an unknown form. An empty password has no
stored text (`passwordHash` then returns an empty value) and matches none. Dependencies: none outside
the standard library (`crypto/pbkdf2` since Go 1.24, `crypto/sha256`, `crypto/subtle`). The machine draws nothing
by itself: the bytes of the salt are given by the launching program (`Options.Random`), like the date for `today()`. One
computation costs 10,000 steps of the limit of an event. The functions exist only in code, not in a query.
`md5(text)` was added the same day (Michał: „dodaj md5 jeśli to nie wymaga kolejnych zależności” (add md5 if it needs no
further dependencies); `crypto/md5` from the standard library, vectors from RFC 1321): it serves only to read old databases, we
do not save new passwords with it. Postponed: other old hashes (SHA-1 and similar, when a database appears that
needs them), Argon2id (needs
a dependency outside the standard library or our own implementation; the name of the algorithm at the start of the stored text
allows adding it without a change of the language), recording failed login attempts (`fail` rolls back the transaction of the event).

#### 144

**[P] Editing grid rows in the machine** (2026-12-20, after Michał agreed to „edycję wierszy w siatce” (editing rows in the
grid); the details below are Claude's proposal, except the first point). Two kinds of grids save differently:

- **[U] `detail`: the rows wait in the window** (Michał, 2026-12-20: „ok, niech będzie A” (ok, let it be A); rejected: saving
  a row at once when the record exists, because "Cancel" would not take back the lines and `before save` would not
  protect the whole; a choice at the binding with a word like `immediate` postponed until first needed)
  until `save`, also for a record that is already in the database (point 46
  said this only about a new record). `save` saves the record, then the deleted, changed and new rows
  with the key of the record, in one transaction; a refusal in `before save` or a database error rolls everything back, and
  "Cancel" drops the changes of the rows together with the changes of the fields. One rule for both cases and one moment of saving.
- **`grid … for @Table`** (or a query on one table, point 119) has no `save`, so committing
  a row saves it at once, and deleting deletes at once; a new row gets the key given by the database.
- Saving a row covers only the columns that differ from those read and goes through the overwrite check from point 142.
- `on change in [Grid] as $row` gets the row being edited; an assignment to `$row.Column` and `fill $row from …`
  change the cells on the screen. Row rules (point 77) are computed after every change of a cell and at every
  showing of a page; they may call functions of the program.
- A new row starts empty, with those default values from the schema that are constants.
- A lookup column (`type="lookup"`) is a key in the script, and the list comes from the foreign key of the column (point 117).
- `[Grid].count` and `for $row in [Grid]` see committed rows; a row being edited not yet.

An empty number and date in a cell are an empty value in both directions (gosformgo `4be4c29`, its ADR 0050), so
`$row.Price.isEmpty` means the same as for a field of the window; the earlier guessing of "a zero that was empty"
was removed the same day.
What remains: a row rule that reads a field of the window does not recompute the rows shown after that field changes;
`before`/`after save` for a row; the column filter in a `detail` grid. **Done 2026-12-30** except `before`/`after save` for a row.

#### 145

**[U] The name and version of the program in `app.slogic`** (Michał's decision of 2026-12-20): `program "Faktury" version "1.0";`.

- The line is optional and stands at most once; `version "…"` may be left out.
- Both texts are constant: not empty and without `{…}`, because the program file has no data to build them from
  (`program.name`).
- `program` and `version` are not keywords; they mean something only at the start of a line of the program file, like
  `database` and `start` (point 125).
- The sform application bar (`<appbar>`, its ADR 0052) shows "Faktury 1.0 [af35]": the name, the version and four characters
  of the commit from which the tool was built. Without this line the name is the title of the start window.
- The author of the program raises the version; the commit hash concerns the tool, not the scripts, and does not say which version
  is newer.

What remains: the default style and the list of styles (`App.Theme`, `App.Themes`), the person on the bar (`App.User`), ending
the program after closing (`App.Quit`).

#### 146

**[U] A question in the script: the expression `ask`** (Michał, 2026-12-21, variant A). The attribute `confirm` in the form
file always asks before a click; a script needs a question in the middle of a block, depending on the state. `ask` is
the mirror of that attribute: the same sform window and the same options under the same names (gosformgo ADR 0040).

```
if ask "Usunąć fakturę {[Number]}?" {
    delete;
}
let $ok = ask "Zamknąć miesiąc?" answers okcancel;
let $go = ask "Usunąć tabelę?" yes "Usuń" no "Anuluj" skip;
```

- The result is true on consent and false on refusal. Refusal is the default button, so Enter does not confirm.
- `answers yesno` (the default, "Tak" / "Nie") or `answers okcancel`; `yes "…"` and `no "…"` give own texts,
  each separately; `skip` adds the check box "Nie pokazuj więcej tego komunikatu". The check box remembers only consent, and
  a skipped question returns true.
- `ask` does not stand in a rule, because a rule does not ask (point 52).
- Rejected: `ask` with any number of answers returning text (variant B; it can be added later) and no
  word in the language (variant C).

- The question and the texts of the answers are texts in quotation marks (with insertions), not arbitrary expressions: the constant
  text of the question together with the name of the window is the key of the consent with `skip`, so the consent does not depend
  on the inserted values.
- **[P]** `ask` after a change of data in the same block is an error (`run.write-before-window`), just like waiting for
  a window (point 133): the transaction does not stand open while the user is thinking.

State: done 2026-12-21 (parser, check, machine, binding to `Window.Confirm` in sform).

#### 147

**[U] How the program is shown: the line `runmode` in `app.slogic`** (Michał, 2026-12-21).

```
runmode window;
```

- Values: `browser` (a tab in the default browser), `window` (an application window without bars and tabs: Edge or
  Chrome with `--app=`, and when neither exists, like `browser`), `server` (the program opens nothing, it only listens).
- The line says how the program wants to be shown when the person launching it does not say otherwise; a launch flag
  overrides it. So the same program directory works on a desk and on a server without a change of the sources.
- The word is a noun, like `program` and `database`, and fits all three values. Rejected: `show`
  (a verb), `display`, `ui`, `gui` (do not fit `server`), `interface` (means a type in other languages),
  `environment` (suggests dev/test/prod), `output`, an addition to `start`, a flag alone without a line in the language,
  a separate settings file.
- Opening the window belongs to the tools (`cmd/slogic`, `tools/demo`), not to the packages of the library, which do not import
  `os/exec`.

Without the line the program works as with `runmode browser` (Michał, 2026-12-21).

**[U] `window` works like a desktop program** (Michał, 2026-12-21, „tak” (yes) to the scope as in ksefbridge):

- when the port from the address is taken, the program takes one of the next twenty; in the other modes the address is
  exact;
- the program runs once per directory: a second launch opens the window of the first and ends. The instance file lies
  in the user's cache directory and counts only when the saved address answers with the saved token;
- the program ends a few seconds after the last window is closed. The signal comes from sform (`App.LastPageClosed`, its
  ADR 0053); reloading the page and moving between windows of the program do not raise it;
- the cross of the application bar (`<close>` in `<appbar>`) closes the window and ends the program (`App.QuitCloses` in sform, its
  ADR 0052 point 8). The effect: in this mode the window has no history, so Alt+← does not go back to the previous form.

State: done 2026-12-21: parser, check (`program.runmode`),
`check.Loaded.RunMode`, the flag `-runmode`, opening, spare ports, one instance and the end after the window closes in `slogic run`
and in `tools/demo` (the file `show.go`, the same in both).

#### 148

**[U] User settings lie in files, outside the program directory** (Michał, 2026-12-21).

User settings are what the user has set up for themselves in the program and what is not data: consents "Nie pokazuj
więcej tego komunikatu" (do not show this message again), the layout of tables, the state of pinned forms. sform saves them
through `App.Settings`, under the key "owner and form"; the tools (`slogic run`, `tools/demo`) give it a file store
(`sform.FileSettings`).

- Place: the settings directory of the system user (`os.UserConfigDir`), in it `slogic/settings/<key>/`. So a program on
  a shared disk has separate settings for every system user.
- The key of the program is a hash of the path of its directory, the same as in the instance file (point 147): every copy of
  the program has its own settings, and moving the directory loses them (Michał, 2026-12-21).
- The language has no settings line today: the file store always works, in every `runmode`. In the `server` mode the files
  lie on the server side and are shared by everybody, until the language knows the user.

**[U] A store in the database of the program only on an explicit order of the author** (Michał, 2026-12-21). Without a separate
line in `app.slogic` slogic never touches the structure of the database: the database may not be ours, and the account may not have
the rights. No default mode and no `auto` chooses the database. When the notion of a user arrives, the line `settings database;`
will be the author's consent: the tool will then create a settings table under a reserved name if it is not there, and when the
account cannot create tables, the program will not start and will give ready SQL for the administrator (without silently going over
to files). Until then we do not introduce the `settings` line.

State: the file store done 2026-12-21 (`settingsDir` in `show.go`, the field `Settings` in `program.Program`);
the store in the database waits for users.

#### 149

**[U] The schema file accepts indexes, named constraints and simple `check`** (Michał, 2026-12-21). Reason:
real SQL scripts almost always have them, and an import (the editor, the STUDIO session) would lose them silently.

- `check ( … )` at a column and in a table, with a condition limited to what means the same in the three engines:
  comparisons of columns and values, `and`, `or`, `not`, `in`, `between`, `is null`. Functions and arithmetic are
  `schema.unsupported`; a column the table does not have is `schema.check`. Rejected: a condition passed to the database
  without reading it (the schema would stop being neutral) and a condition written as a slogic expression (a lot of work, and an
  import could not always rewrite a condition from a dialect); the way to the latter stays open.
- The database enforces the condition. A refusal comes back to the program as a database error, without pointing to a field [P];
  a message at the field would need the machine to check the condition before saving.
- `constraint Name` before a primary key, `unique`, a foreign key and `check`. The model keeps only the name of
  a `check`, because that one comes back in the message of the database; the other names change nothing in the program [P].
- `create [unique] index Name on Table (columns);` after the table. Without direction, expressions and a condition.
- Still outside the file: `on update`, a foreign key of several columns, an index written inside the table.

State: done 2026-12-21 (package `schema`: `Table.Checks`, `Schema.Indexes`; `sqldb.CreateSQLite` writes conditions,
indexes and, which was missing before, `unique (a, b)` of a table). The notation for MySQL and PostgreSQL will be made together
with running those engines.

#### 150

**[U] The logged-in person: `login`, `logout`, `user` and the line `login [Window];`** (Michał, 2026-12-21).

- **A statement in the script, not a declaration.** The script itself checks the password in its own table and writes
  `login $user.Id as $user.FullName;`; `logout;` logs out; `user.id`, `user.name`, `user.isEmpty`, `user.isSet`
  read the current person. Rejected for now: a declaration in `app.slogic` with a ready login window (rigid, a lot of
  work); it may come later as a shortcut built on the statement.
- **The names `login` and `logout`** (reserved words). Rejected: `signin`/`signout`, the single word `user`.
- **Protection of windows by the line `login [LoginWindow];` in `app.slogic`.** Without a logged-in person every other window
  leads to the login window; after `login` the program opens the start window; `logout` closes the windows and goes back to
  the login. Rejected: guarding in every script (a window is easily forgotten) and marking every window separately.
  Reason: a window could be opened from its address, bypassing the login.

Decisions made during implementation, to be confirmed [P]:

- `login` and `logout` end the block and do not stand in a function (`type.logout`); the block's changes of data are saved before
  them. After both the program starts from the beginning (the windows of this browser close).
- The type of `user.id` is the type of the key from the `login` statements of the program (`int` or `text`, the same everywhere);
  `user.id` in a program without `login` is `type.no-login`.
- The login window cannot be the start window (`program.login`).
- A person is logged in within a browser session (a cookie, with the identifier replaced at login and logout),
  not globally: the same person in two browsers is two sessions. Sessions live in the memory of the tool: 12 hours
  without requests or the end of the process logs out.
- User settings (point 148) follow the person (`user:<key>`); without a person they are shared.
- `user.id` does not work inside `sql( … )`, because a name with a dot is a column there; it is passed through a variable.
- Without the line `login [Window];` the `login` statement works, but protects nothing.
- Out of scope: roles and permissions, a lock after many failed attempts, sessions more durable than the process.

State: done 2026-12-21 (parser, check, machine with the interface `run.Session`, binding in `sformbind` to
`App.Owner`, `Guard`, `SettingsOwner`, `Window.Restart` and `Window.Owner` from sform ADR 0058; sessions in `session.go` of
both tools; the example `login`). Checked in Chrome: a guest is taken to the login also from the address of a window, after
logging in the bar shows the name, logging out goes back to the login.

#### 151

**[U] Indentation in slogic code is two spaces per level** (Michał, 2026-12-22), as in the `*.sform.xml` files,
so that a script and a form open side by side in the editor look the same. Rejected: four spaces (the custom of the
examples so far). It is a custom, not a rule of the language: the compiler does not check indentation. The examples and the code
blocks in `docs/spec.md` and `docs/syntax.md` were rewritten 2026-12-22; the alignment inside `sql( … )` stayed. The files
`schema.sql` and the older points of this document stay as they were.

#### 152

**[U] The custom of order in the script of a window** (Michał, 2026-12-22): „rules mają być jednym blokiem przed zdarzeniami”
(rules are to be one block before the events), and the events of controls stand „według kontrolki” (by control).

1. declarations: `form`, `grid`, `detail`;
2. rules in one block: `rules { … }`, below it the rules of grid rows `rules in [Grid] as $row { … }`;
3. events of the window in the order of the life of a record: `on create`, `on show`, `after new`, `before save`,
   `after save`, `before delete`, `after delete`;
4. events of controls grouped by control, the controls in the order of the form file; an event
   of a container (`on click in [Digits].*`) in the place of the container;
5. own functions.

Rejected: grouping the events of controls by event (all `change`, then all `exit`), because the code
of one field would be scattered, and the author works from the control (the Properties panel of the editor); a layout entirely by
control, because the rules would have to be cut up. It is a custom, not a rule of the language: the compiler does not check the
order and does not warn. The examples keep to it (rewritten 2026-12-22), and the editor puts a new event in the right place.

Correction of 2026-12-22: the list in point 3 also named `after load`, which the language does not have (`load` is not
an action); removed. Interceptions of navigation (`before next`, `after next` and so on) stand after `after delete`.

[P] The order of the events of one control: as in the sform vocabulary. There is no automatic ordering of existing code:
a comment between blocks does not always belong to one of them.

#### 153

**[U] The reader of SQL scripts is a package of goslogicgo, next to `schema`, not inside it** (Michał, 2026-12-22,
a decision given in the STUDIO session and passed on from there). The package `sqlimport` reads a database script written for
SQLite, MySQL or PostgreSQL and returns the tables as a slogic schema; everything it left out or changed it reports
in notes. It was made in gostudiogo (`internal/sqlimport`, commit `daef3d0`) and moved here with no changes in the code
2026-12-22, together with the tests and the Chinook and Sakila scripts. Reason: it depends only on `schema` and the standard
library, and it will be useful to any tool, not only the editor. A separate package, because `schema` reads our own
notation and is to stay small; a reader of other people's SQL grows at its own pace. The import wizard and the generation of
windows, forms and scripts stay in the editor.

[U] (confirmed by Michał 2026-12-22, also the move of the package itself) The notes of the reader (`Note.Text`) are sentences in English without a fixed code, because they are not errors of the library:
a script with notes has been read. The package has no fuzzing yet, although it reads foreign input; it will come
with the first campaign of the library.

#### 154

**[U] The navigation `first`, `prior`, `next`, `last` walks the table of the window in the order of the primary key** (Michał,
2026-12-22: „nawigacja po tabeli w kolejności klucza, lista później” (navigation over the table in the order of the key, the list
later)). It concerns a record window (`form [X] for @Table`). Postponed: navigation over the list from which the window was opened
(its sorting and filter); it can be done with the same wrapped query that the grid uses, but the list changes over time and there is
no example yet that would need it.

[U] Details adopted during implementation, confirmed by Michał 2026-12-22:
- at the end of the table the window stays on its record, without a message; `before` runs, `after` does not;
- `before next { fail …; }` stops the move, `after next` already sees the new record; `detail` grids read
  the rows of the new record;
- **[U]** (Michał, 2026-12-22: „może być A” (A is fine)) a window with unsaved changes refuses the move with the message
  `run.unsaved` ("save or cancel"); this is the default behaviour, automatic saving is to be something one switches on
  (notation not decided yet); a change is
  a field other than as read (in a new record: other than after `after new`) and a changed row of a `detail` grid;
- from a new record `prior` goes to the last one, `next` does nothing; `first` and `last` work;
- a key of several columns is compared column by column.

State: done 2026-12-22 (machine, the test `TestNavigation`, buttons in the example `contacts`), checked
in Chrome on `contacts`.

#### 155

**[P] The query of a grid does not sort twice** (Michał's question of 2026-12-22, whether `(select … order by f1) order
by f2` does not do double work; the solution is mine). The author's query is still wrapped, but its `order by`
stays only when the user has not sorted the grid; it never goes into counting the rows. An exception:
a query with `limit`, because there the order chooses the rows. When the user sorts, the primary key of the table is added at the
end of `order by` (if the grid reads one table and has the key in the result), so that rows with the same value do not
change places between pages.

#### 156

**[U] Automatic saving during navigation is switched on by the word `autosave` in the declaration of the window** (Michał,
2026-12-22; the idea of the option is Michał's, the place of the notation was chosen from three):

```
form [ItemForm] for @Items as $record autosave;
```

With `autosave` the actions `first`, `prior`, `next` and `last` in a window with a changed record first perform
an ordinary `save` (with `before save` and `after save`), then move. Without this word the refusal from point 154 applies.
Rejected: an attribute `<form recordsave="auto">` in the form file (only slogic knows about records, the form file
describes the look) and a setting for the whole program in `app.slogic` (windows of one program want different behaviour).
A grid bound directly to a table saves a row on commit without this word (point 144); a `detail` grid
still waits for the `save` of the window.

[U] (confirmed by Michał 2026-12-22) `autosave` is a word only in this place (like `matching`), not a reserved word; it stands at the end
of the declaration, after `as $record`. In a window without a table record it is the error `name.autosave`. `fail` in `before save` also stops
the move, and `close` in `after save` closes the window instead of moving: a window with navigation writes `after save` without
`close`. Example: `examples/cards`.

#### 157

**[U] Live databases: servers installed on the computer, without containers; the target is MySQL, not MariaDB** (Michał,
2026-12-22). The tests on MySQL and PostgreSQL run on servers from Homebrew on the owner's Mac (2026-12-22:
PostgreSQL 19.0, the server MySQL 9.6.0); each test creates its own database and cleans up after itself. Containers with pinned
versions will come only in CI. MariaDB is close to MySQL, but it is a different engine (`RETURNING`, sequences, `CHECK`,
JSON); we will add it as a separate run when it is needed.

**[U] The second level of details (`detail … of [Grid]`, master → detail1 → detail2) is postponed** (Michał,
2026-12-22: „dziś nie potrzeba… zwykle da się to inaczej zrobić” (not needed today… usually it can be done another way)). The
notation stays in the language, the machine still reports `run.not-supported`. Foreign keys of several columns wait with it.

#### 158

**[P] What came out in the first run on a live MySQL and PostgreSQL** (2026-12-22; the tests of the examples
from `tools/demo` pass on PostgreSQL 19.0 and MySQL 9.6.0, run with `SLOGIC_TEST_ENGINE`).

- **The key of a new row on PostgreSQL.** The engine does not give the key of the last row, so `save` of a new
  record and of a new grid row ask for it in the statement itself (`insert … returning`). Without this the lines
  of a new invoice did not get the key of the invoice.
- **`like` on MySQL.** The default collation of MySQL equates letters with and without diacritics ("ń" with "n"), and SQLite
  and PostgreSQL do not. So a query for MySQL gives the collation explicitly: `like … collate utf8mb4_0900_as_ci`
  (ignoring letter case, telling diacritics apart), also in the filter of a grid and in the search of a lookup field.
  It requires a utf8mb4 connection and MySQL 8 or newer; MariaDB does not have this collation.
- **`=` on texts on MySQL** depends on the collation of the database: the default one tells apart neither letter case nor
  diacritics, unlike SQLite and PostgreSQL. A database we create ourselves is created with `utf8mb4_0900_as_cs`, and then
  `=`, `unique` and sorting behave as on the other engines. In somebody else's database its own
  collation applies; queries do not override it.
- **Tables for MySQL and PostgreSQL** are written by `sqldb.Create`: `int` is `BIGINT`, `bool` is `BOOLEAN`, dates are
  `DATE` and `DATETIME`/`TIMESTAMP`, a key given by the database is `AUTO_INCREMENT` or `GENERATED BY DEFAULT AS
  IDENTITY`, foreign keys are constraints of the table (MySQL ignores `references` at a column). A `text` column
  in a key, `unique`, an index or a foreign key gets `VARCHAR(255)` on MySQL, because MySQL does not index `TEXT`
  without a length.
- **The file `seed.sql`** gives logical values to MySQL and PostgreSQL as logical values, also those written as
  `1` and `0` in a `bool` column.
- Not checked: decimal numbers go to the database as floating point numbers (as for SQLite); with
  a very large precision this may cut digits. The tools (`slogic run`, `tools/demo`) still run only
  programs on SQLite: how `app.slogic` points to a server is a separate decision.

Drivers only in the module `tools/demo`: `github.com/go-sql-driver/mysql` (MPL 2.0) and `github.com/jackc/pgx/v5`
(MIT), both in pure Go (Michał's consent of 2026-12-22). The library still has no dependencies.

#### 159

**[U] Connection data of a database server: a file next to the scripts, the password encrypted with the key of the computer, an
environment variable takes precedence** (Michał, 2026-12-22).

- The program looks for the connection file in its directory. The password is typed there in the clear; at the first start
  the program replaces it with a form encrypted with the key of this computer. The key lies outside the program directory,
  in the user's settings directory, so a copied file does not give the password away, and on another computer the password is typed
  in again.
- An environment variable with the password, when set, wins over the file. This is the way for server deployments: a service,
  a container, a read-only directory.
- When the file cannot be rewritten, the program starts with the password in the clear and warns.
- Rejected: encryption with a fixed key built into the program (the code is public, so the protection would be
  only apparent) and the password in `app.slogic` (the program file travels to the repository).
- The file is called `connection.ini` and has a section `[connection]` (Michał, 2026-12-22). INI, not XML: the file is edited
  by hand by an administrator, and the program changes one line in it (the password) without touching the comments.
- The connection data do not stand in `app.slogic`. The same thing given in two places is an error, not an overlay, just
  like the data of a control given in a file and in the form (Michał, 2026-12-22).
- The name of the database in the `database` line is optional (Michał, 2026-12-22). A program on SQLite writes as before
  `database "shop.sqlite.db" schema "schema.sql";` and has no connection file. A program on a server writes
  `database schema "schema.sql";` and has `connection.ini`. A name in the line together with a connection file is an error.

**[P] Implementation details** (2026-12-22, to be confirmed):

- Fields of the file: `host` (default 127.0.0.1), `port` (default 3306 or 5432), `user`, `pass`, `base`
  (required) and the optional `engine`. The schema already gives the engine (`schema for …;`), so `engine` in the file
  only confirms it; one different from the schema is an error. An unknown field is an error, not a warning.
- An encrypted password has the form `pass = sealed:1:…` (AES-256-GCM, the number is the version of the notation). The program
  changes only this line in the file. The key of the computer is 32 random bytes in the file `machine.key` in the directory `slogic`
  in the user's settings directory (macOS: `~/Library/Application Support`, Linux: `~/.config`, Windows:
  `%AppData%`), created at the first encryption.
- The environment variable is called `SLOGIC_DATABASE_PASSWORD`. When it is set, the program neither reads nor encrypts
  the file with the password.
- A password encrypted on another computer or a missing key stops the program with the message "type the password
  again or set the variable".
- **[U] The program creates the tables in a database on a server itself** (Michał, 2026-12-22), just as in a new SQLite file: when
  the database has no table of the schema, the first start creates them and reads `seed.sql`. There is no flag and no
  prefix of the database name: whoever points to a database in `connection.ini` is responsible for it, and we do not
  protect the program from a wrong name, because it does not know the author's intentions. A forced prefix (`slogic_`) was
  rejected: it would exclude existing databases and names given by a hosting provider. The program creates neither the
  database itself (`CREATE DATABASE`) nor an account. When some of the tables are missing, it is an error with a list of them:
  adding tables to an existing database is a change of the schema, and on SQLite the program does not change an existing file either.
- **[U] Changing the schema of an existing database will be solved by a separate library `gosqldiffgo`** (Michał, 2026-12-23; the
  SQLDIFF session, directory `../gosqldiffgo`): it compares schemas of SQLite, MySQL and PostgreSQL, assesses the changes, writes an
  `ALTER` script and a report for other tools. It treats renaming a column as removing and adding. goslogicgo
  will use it after its release (comparing the schema of the program with the database at the start; in the end also the reader of
  scripts and the writing of `CREATE TABLE` from there); until then the error with the list of missing tables stays.
- The tool must agree to connecting to servers (`Program.Servers`). `tools/demo` agrees; a tool
  that runs other people's programs (the editor in its hosted version) by default does not, because a program could point to
  any address in its network.
- A missing `connection.ini` in a program on a server is not an error of the check (`slogic check`), only
  of the run: the file does not travel with the program, so on a computer where it is only checked the file may not
  be there.
- Example: `examples/server` with the template `connection.example.ini`; `.gitignore` leaves out `connection.ini`.

#### 160

**Withdrawn: the declaration `formfillfile sdata|sform;` in `app.slogic`.** Implemented 2026-12-23 (`5e99136`) on the basis of
decisions passed on by the STUDIO session and removed the same day, also according to its message (in the SLOGIC session
Michał neither confirmed nor withdrew the point personally).

- The reason, in Michał's words in the message from STUDIO: „wolę w tym miejscu przewidywalność kontra wygodę; każdy format
  niesie tylko jeden typ danych” (here I prefer predictability over convenience; each format carries only one type of data). Two
  ways to the same thing and one more place to decide are too much for such a small gain.
- State: `*.sform.xml` is the definition of a window, `*.slogic` is the logic, `*.sdata.xml` is optional values
  in a separate file. Neither the language nor the check is concerned: there is no `formfillfile`, `program.formfill`,
  `Loaded.FormFill` or `form.Form.Filled`. The element `<data>` in the form file is being removed by gosformgo.

#### 161

**[U] The statement `log "text {expression}";`: an entry in the debugging log** (Michał's decision of 2026-12-23,
variant A; the proposal came from the STUDIO session).

- What for: to look at a value while a block runs, without breakpoints, for example `log "cena = {$row.Price}";`.
- The entry goes where events go: to the control `<debug>` and to the sink of the tool (`sformbind.Debug.Sink`,
  kind `DebugLog`), with the file and line of the statement. Without debugging it shows nothing, so it may stay
  in the code.
- Where: in blocks and functions. Not in `rules`: rules stay a list of assignments, and they are recomputed by themselves, so
  the log would fill up quickly.
- The name is `log`, not `debug`, which gets confused with the control `<debug>` and the run mode. `log` is a reserved
  word, so a function cannot be called that.
- [P] The text is always computed, also without debugging, and counts towards the step limit like every statement:
  the program runs the same with the log and without it.
- [P] The message must be a text, as in `fail` (`type.mismatch`).

#### 162

**[U] Two modal windows with common options: `message` informs, `ask` asks** (Michał's decision of 2026-12-23,
variant A "pair"; rejected variant B: one word of the kind `alert question "…" answers yesno` instead of `ask`).

- The model: `ShowMessage` and `MessageDlg` from Delphi. There is one mechanism (the same window, the same options, the style of
  the current theme) and two words, because only `ask` gives a choice.
- Common options: a kind before the text (`info`, `warning`, `error`, `question`; by default `info` for `message`
  and `question` for `ask`), `title "…"` (by default the name of the program), `skip` ("Nie pokazuj więcej").
- `message "…";` has one button (`ok "…"` changes its text) and gives no result.
- `ask` gets a third set of answers: `answers yesnocancel` or an own text `cancel "…"`. The result is still
  true or false, and with three answers also an empty value for cancelling; the type does not change, so
  existing programs work without corrections.
- Esc: in `message` like OK, in `ask` with two answers a refusal, with three cancelling.
- [P] `message` does not stop the block: the windows appear after the event has ended and the data have been saved,
  in the order of the statements, and after `fail` or an error they are lost. Thanks to this "Zapisano" (Saved) after `save` is
  allowed, although `ask` after a change of data stays an error (point 133).
- [P] `message` is not a reserved word: the statement is recognised by the text (or a kind and a text) after
  the word, so a function and a column may be called that. `cancel "…"` with `answers yesno` or `okcancel` is
  an error: the second button is named by `no "…"`.
- Postponed: more than three buttons (they would need a different result type) and a non-modal element (a caption or
  progress on the screen), which is a separate subject.
- The window with a picture and colour of the kind, a title and one to three buttons comes from gosformgo `085bfd5`
  (`Window.Choose`); the safe button is the default one and is under Esc.

#### 163

**[U] goslogicgo uses `gosqldiffgo` (v0.1.0): the mechanical part** (Michał's decision of 2026-12-23: „zrób
część mechaniczną, wybór zostawmy na potem” (do the mechanical part, let us leave the choice for later)).

- The main module gets its first dependency: the released, signed tag `github.com/polestorm/gosqldiffgo v0.1.0`
  (a module of the family with no dependencies of its own). Only the packages `sqldb` and `sqlimport` import it (`TestImports`).
  Since 2026-12-24 it is `v0.1.1` (a signed tag): `sqlread` no longer splits a name with a doubled quotation mark
  (`"a""b"`) into a name and a type; we reported the bug ourselves, `TestDoubledQuoteInColumnName` guards it.
- `sqldb.Create` writes tables through `ddl.Create`; our own code for creating tables is gone. The notation of the statements is
  different than before (lines, `UNIQUE` and foreign keys as separate constraints), the meaning is the same.
- `sqldb.Compare` reads the schema of a live database and compares it with the schema of the program: a list of changes with a class
  (`safe`, `data`, `destructive`) and a script of the changes. It executes nothing. It looks only at the tables of the program:
  other people's tables in the same database stay.
- The start of a program (`tools/demo`, also the editor): a database without any table of the program gets the tables and `seed.sql`,
  as before. A database that has tables of the program different from the schema is not changed: **the program starts on it as
  before and warns** with the list of changes and the script (Michał's decision of 2026-12-23, after the first version,
  which did not start in that case, blocked existing databases, for example `orders` from before `check` and an index were added).
  This also concerns an existing SQLite file, which nobody checked before.
- Open, for Michał to decide: who executes the script and when (only show it and a separate command; execute the safe
  changes; execute all).
- `sqlimport` moved to `sqlread` in point 168.

#### 164

**[U] A difference between the database and the schema: one SQL file with comments, executed by a separate command** (Michał's
decision of 2026-12-23: „Zgoda na A” (Agreed to A); replaces the warning from point 163).

- **[U] Information and a stop.** When the tables of the program in the database differ from the schema, the program does not start
  and writes the file `migration.sql` in the program directory. The author reads it, corrects or cuts out changes and hands it over
  for execution with the command `migrate`; or changes `schema.sql`.
- **[U] The file is the answer.** There is no separate answer file: after the execution the program compares the database with the
  schema once more, and this comparison says what is left. So skipping a change is only a delay;
  skipping it for good is a change of the schema.
- **[U] A switch for the trusting**: `-schema apply` makes the changes without asking, `-schema ignore` starts on the database
  as it is, with a warning. The names of the switch and of the values are accepted too.
- [U] The file: a header with the name of the database, the engine and fingerprints of the state of the database and of the schema;
  then each change with a number, an identifier (the same for the same difference in every run), a class, a description, a reason and
  statements. A change of the class `destructive` is a comment: it will be executed after the two dashes are removed. The hint "looks
  like a rename" stands at a pair of remove and add.
- [U] Execution: the whole file in one transaction where the engine has them (SQLite, PostgreSQL); MySQL does not roll back
  changes of tables, and the file says so. A file written for another state of the database or the schema is not executed
  (`migration.stale`). After the execution the file disappears when nothing differs any more, or is written anew with what
  is left.
- [U] The program does not overwrite a file written for the same state (somebody may have corrected it already) and removes the file
  when the database agrees with the schema.
- [U] `-schema apply` does not make changes that lose data: it leaves them, warns and starts.
- [U] The command is today in the tool with the database drivers (`tools/demo`: `demo migrate DIRECTORY`), because
  `cmd/slogic` has no drivers (ADR 0002 point 2).
Michał confirmed the five points marked [P] earlier and the names `-schema stop|ignore|apply` and `migration.sql`
2026-12-23 („zgoda” (agreed)).

- A program that is already running (`-watch`, the editor) compares the database with the schema anew at the build after a change of
  `schema.sql`: when they differ, the new build fails, the previous one keeps running, and the file of changes is written.
- A schema taken from somebody else's database: point 166.

#### 165

**[U] Executed changes of the database stay in the directory `migrations/`** (Michał's decision of 2026-12-23: „Zgoda na A, niech
zostaną ślady, może komuś się przydadzą” (Agreed to A, let the traces stay, maybe somebody will find them useful)).

- After every execution that changed the database (`migrate` or `-schema apply`) the file of changes goes to
  `migrations/` in the program directory under the name `YYYY-MM-DD_HHMM_database.sql` (a second file of the same minute gets
  a number). It is the file as it was executed, that is with the author's corrections, with a line added in the header:
  `-- done: date time, N of M changes made`.
- After a partial execution `migration.sql` is written anew with the rest, as in point 164. A run that
  changed nothing (a stale file, a failed statement) leaves no trace.
- The directory is not in `.gitignore`: it is history, and the author decides what happens to it. A file from the history will not
  execute by itself on another database (the header has a fingerprint of the state); moving changes to a second database from the
  history is a separate subject.
- **[U] We do not keep the history in a table of the database** (variant C): a migration is a moment when the database may not come
  up, and then the table with the history cannot be reached. A file next to the program is always available.

#### 166

**[U] A database run by somebody else: postponed** (Michał's decision of 2026-12-23: „weź A” (take A)).

The question was how a program is to recognise a database it must not change (the word `external` in the schema file).
We postpone it, because such a case does not exist today: the import reads an SQL script, not a live database, renames tables
and columns to the slogic notation and says itself "change it freely", so it serves to create the program's own database. For
that one the behaviour from point 164 is right. Working on somebody else's database lacks the original names in the schema,
an import from a live database and a repeated import that does not destroy the author's additions; the word alone without these would
promise a repeated import that does not exist. We come back at the first program that is to work on a database run by
somebody else. Until then what exists protects: the program stops by default, changes that lose data are
a comment, and `-schema apply` has to be typed deliberately.

#### 167

**[U] A non-modal caption: through the status bar, without new syntax; `notice` and progress postponed** (Michał's decision
of 2026-12-23: „Ok” to variant C).

- A program shows a caption that does not stop the user by setting a field of the status bar of the window:
  `[Info].text = "Zapisano kartę {[Title]}"; [Info].tone = "success";` with `<status><cell name="Info"
  var="text tone"/></status>` in the form. It is an ordinary assignment of a control property (point 50), not a new notation.
  The caption stays until the program changes it.
- The notation worked in the compiler from the beginning, but the caption did not show: `Window.Set` in sform wrote
  the attribute, and the bar drew a field of a structure filled once at opening. Fixed in gosformgo `a7da0f9`
  (the same concerned `down` on `<tool>` and `pagesize` on `<grid>`). Example: `examples/cards`.
- Postponed: the statement `notice "…" [kind];` with a caption that disappears by itself (sform has no such element), until
  the status bar proves not convenient enough; and a progress bar (`<progress>` in sform is ready, slogic
  has no notation that would drive it), until the first program with a block that lasts longer than a moment.

#### 168

**[U] The import of SQL scripts reads through `gosqldiffgo/sqlread`** (Michał's decision of 2026-12-23: „Rób” (Do it)).

Our own reader of the statements `create table`, `alter table` and `create index` is gone from `sqlimport` (about 600 lines);
what remains is the mapping to the notions of slogic: six types, names, default values, simple `check` conditions, the schema
file, `Only`, `Cascade`, `Relations`. The API of the package has not changed. The results on the test scripts (Chinook
and Sakila in three flavours) differ in these places:

- an `INTEGER` key in SQLite is numbered by the database also when `primary key` stands separately below the columns
  (Sakila: 14 tables get `auto`); the engine does the same;
- `unique` on one column stands at the column also when the script wrote it separately;
- statements inside the bodies of triggers and procedures are not counted as data or objects of the script;
- a full-text index or one with another access method (`fulltext`, `gist`) is left out with a note;
- [P] a `tsvector` column is left out with a note, like a binary column: the database fills it, and slogic has no type
  for it (earlier it dropped out by accident);
- the notes of this package (a type changed to text, a default value left out) have no line number, because the model
  of the library does not carry it; the notes of the reader itself have the number;
- the order of indexes in the schema file goes by tables, not by the order of the script.

## Order of work

1. Sketches of programs and the choice of syntax (`docs/sketches.md`), together with Michał.
2. The specification of the language and the readiness criteria with a ROADIE column (a supplement to this ADR).
3. The go*go skeleton and the first code.

#### 169

**[U] The package for the recipient is built by `slogic build`; programs at the recipient's are run by one file `slrun`** (Michał's
decisions of 2026-12-23: „Wariant A mi się podoba” (I like variant A), then in turn about names, the output directory and the one
launching file).

- The file the recipient gets is called `slrun` (the module `tools/slrun`, earlier `tools/demo`). It has the drivers
  of three database engines, so it stays a separate module; `slogic` still has none. The recipient needs neither
  a database client nor the editor.
- The program goes to the recipient as a directory of text files, as in PHP: the recipient can read and change them.
  `slrun` is not renamed to the name of the program: one file serves all programs of the recipient, and a new
  program is one more directory next to it. The cost: all programs of the recipient must work on the same version of `slrun`.
- `slogic build DIRECTORY` is an action of the author: it checks the program, copies its files to `DIRECTORY/dist/<name>/`
  without what belongs to the author's computer (the database, `connection.ini`, `migration.sql`, `migrations/`, other files),
  and says what it left behind. `-connection FILE` adds a connection file for the recipient (the password in the clear; `slrun`
  encrypts it at the first start with the key of that computer). `-os windows|macos|linux` builds in `dist/<system>/`
  and adds `slrun` for that system; `-o` points to another directory.
- `slogic build` compiles nothing: it takes `slrun` for the target system as a ready file from the directory
  `runners/` next to the tool (`slrun-windows-amd64.exe`, `slrun-macos-arm64`, `slrun-linux-amd64`; `-arch` changes
  the processor, `-runner FILE` points to the file directly). The tool does not use the network; downloading files is a matter for
  the editor or the author. This also concerns the author's own system.
- The run mode, the database engine and the address are not build options: the program states the mode and the engine (`runmode`, the
  schema), and `-runmode` and `-addr` are given at launch.
- The editor (slstudio) is to be a graphical overlay on these commands (the "Deployment" window), as on other capabilities of
  slogic.
- Postponed: sources built into the executable (`-sources builtin`; appended to `slrun`, which hides them only
  from a casual reader) and an intermediate code of our own. The machine executes the syntax tree directly, without intermediate
  code.
- [P] The files `*.slogic`, `*.sform.xml` and `*.sql` (except `migration.sql`) from the program directory go into the package, without
  subdirectories and without sample data of forms (`*.sdata.xml`), which only the editor reads; when a program starts to have other resources (images), the list will grow.
- [P] The finished package is checked once more just as the recipient will read it (for example a connection file with
  a program whose database is in a file is an error).
- [P] Building without `-connection` removes from the package the `connection.ini` of a previous build and prints that, so that
  the package does not carry an old password (2026-12-24; the "Deploy" window in slstudio does the same).

#### 170

**[U] `slrun` without a directory shows a list of programs; a program on the same computer takes a free port by itself**
(Michał's decision of 2026-12-23: „zgoda, slrun bez argumentów pokazuje listę programów” (agreed, slrun without arguments shows
a list of programs)).

- `slrun` without a directory runs the program from its own directory, and when there is none there, it looks for programs
  in the subdirectories: a single one it runs at once, several it shows as a list (names from the line `program "…"`).
  The chosen program starts in its own process with the same flags, and the process of the list ends.
- Several programs at once are several processes. Without `-addr` a program in a window or in a browser takes the first
  free port from 8770 (until now only the `window` mode did this). The same program launched a second time in the
  `window` mode shows the window of the first (this was there before).
- [P] The list is an ordinary page of the tool, not an sform window: its look can be ordered in sform later.

#### 171

**[U] A server: one `slrun` process and one port per program** (Michał's decision of 2026-12-23: „wariant A
zdecydowanie teraz, i może na zawsze” (variant A definitely now, and maybe for ever)).

One process serves all browsers of one program (a session per browser, point 150). Several
programs on one server are several processes on separate ports; a common address and HTTPS are put together by a reverse
proxy. `slrun -runmode server` without a directory is an error. A common port for several programs is not
planned. Before the first deployment there remain: the `Secure` mark of the session cookie, a trial on Windows and a description
of deployment (a service, permissions, backups of the database).


#### 172

**[U] `slrun` stays a console program until the first trial on Windows** (Michał's decision of 2026-12-23:
„zgoda, zostawiamy konsolę do pierwszej próby na Windows” (agreed, we keep the console until the first trial on Windows)).

`slrun` has no window of its own: it prints the address and start errors (a database different from the schema, a program with errors,
no connection file) as text. So after a double click Windows and macOS open a console window next to the program. For now
it stays so, because a start error is then visible. Postponed: launching without a console on the three systems (a build flag
on Windows, an `.app` bundle on macOS, a `.desktop` shortcut on Linux) together with showing start errors in
a window instead of the console; we come back to it after the trial on Windows.

Addition of 2026-12-23 to points 169 and 171: the logic of the package is in the library (`deploy.Plan`: what goes, what stays,
which `slrun` file; it writes nothing), so that the editor can call it without a separate program; `slogic build` only
copies files. The session cookie has the `Secure` mark when the request came over HTTPS (directly or with the header
`X-Forwarded-Proto: https` from a reverse proxy). Description of deployment: `docs/deployment.md`. A packed program
with SQLite was run as a server on Linux (P16). A known limitation: two programs under one host name share
the session cookie (also on different ports), so each program gets its own host name.

#### 173

**[U] The session cookie has a name of its own for each program** (Michał's decision of 2026-12-23: „C”).

A browser assigns a cookie to the host name, not to the port, and every program called it `slogic-session`:
two programs with a login under one host name (also `127.0.0.1` on one computer) replaced each other's
sessions, that is they logged each other out. The name now contains a hash of the program directory
(`slogic-session-<16 characters>`), the same under which the user settings lie. Nothing has to be set. The cost:
the browser sends the cookies of all programs of the host to each of them; programs do not know those of others
and skip them. Rejected for now: an option for the path of the program on the server (`-path /faktury/`, the cookie limited
to the path); we come back to it when a trial of a program behind a reverse proxy under a path shows that it is
needed. The editor, which calls `program.NewSessions` with a path, keeps the name used so far.

The trial of 2026-12-23 (Chrome, a test proxy that cuts off the path, `login` under `/login/` and `cards` under `/cards/`
on one host): logging in, going to the other program and coming back work, the person stays logged in. The pages
address everything relatively, so the path option is not needed for now.

#### 174

**[U] Markdown notes and mermaid diagrams in programs** (Michał, 2026-12-24: „zgoda” (agreed) to variant A). The form of
a program may have `<note format="markdown">` (text with lists and emphasis, a diagram as a block
```` ```mermaid ````) and `<note format="mermaid">` (a diagram alone; gosformgo ADR 0021 points 8 and 9). They are drawn by
the tool that runs the program: `slrun` and `slogic run` connect gomdgo v0.2.1 and gomermaidgo v0.3.3 (released,
signed tags; v0.1.1 of gomdgo, which the sform demo uses, has no signature). The diagram is made on the server side as
SVG in the page; a diagram with an error is shown as code with a message.

- One `slrun` for all programs, always with the converter. Rejected: two files (lean and full), because a common
  `slrun` for several programs (points 169 and 170) would stop being obvious. A build tag for those who build
  it themselves is postponed until heavier modules come (printing to PDF, gosformgo ADR 0064).
- Cost, 2026-12-24, macOS arm64, `-trimpath -ldflags="-s -w"`: `slrun` 26.6 MB instead of 22.0 MB (4.6 MB more).
- [P] The library gets no dependency: `sformbind.Markdown` is a hook that the tool sets; the converter lies
  in `tools/slrun/program/markdown.go` (a copy in `cmd/slogic`, guarded by `TestSharedToolFiles`). The editor, which
  runs programs through the package `program`, gets it together with it.
- [P] The slogic language does not change: the content of a note coming from the program (`[Note].text`) is the source of markdown or
  of a diagram just as in sform.
- Example: `examples/issues` (the list, the group "Obieg zgłoszenia").

#### 175

Corrections after the code review of 2026-12-24 (the PGX session; every report reproduced with a test before the correction). Those
of them that change the behaviour of the language or the machine, and do not only remove a mistake, are recorded here as [P].

- **[P] `--` in `sql( … )` is the error `syntax.sql-comment`.** There are no SQL comments in a query (point 25), but
  two minuses were until now read as subtracting a negative number, so a pasted query with a comment silently gave
  a different query. The message gives both ways out: `//` for a comment and `- -` with a space for subtracting
  a negative number. The rest of the line is dropped, so that the content of the comment does not give further errors.
- **[P] An unreadable number from the database stops the event** with the error `run.database`: text in a numeric column, a fraction
  in an `int` column or a number larger than the machine can hold silently gave 0 until now (or a cut fraction).
  An integer written with a zero fraction (`3.00`) is still read as an integer. This does not concern dates:
  an unreadable date stays an empty value, as before.
- Deleting a grid row goes through the same overwrite check as saving (point 142 spoke of `save` and `delete`,
  and grid rows skipped it); the window remembers the row after its own change, so a second save or deletion of the
  same row does not take that change for somebody else's.
- A loop over a grid goes in the order of the page shown (it was the order of the keys as strings: 1, 10, 11, 2).
- An alias from the `select` list used in `having` goes into the query as its expression, because PostgreSQL does not know
  aliases there (SQLite and MySQL did, so a program worked only on them).
- The check of a program (`check`), corrections without a change of the language: a variable of the window read in the query of a grid
  no longer gives a false "declared twice"; a query in parentheses is still rows (`for $r in (sql(…))`); an unknown word
  after a grid (`[Grid].Column`) and after a variable that points to a control (`on change in [X] as $s`, `$s.colour`)
  is the error `name.unknown-property`; `sql(delete …)` used as a value counts as a write before a window
  (point 133). The report about comparing queries (`sql(…) < sql(…)`) was not confirmed: a query with one
  column is a value in an expression, so such a comparison is correct.
- Parser: a byte outside UTF-8 is reported also in a string and in a comment, once per file, and a correctly written
  character U+FFFD is not taken for such a byte; a statement in `rules` that has already given an error does not get a second one
  in the same place; too long a chain of names in a value of a query gives `syntax.too-deep`.
- **[P] The text the user searches for is literal.** The "contains" filter of a grid and a lookup field built the `like`
  pattern directly from the typed text, so `%` and `_` widened the search ("100%" found "1000X"). The machine
  now puts the escape character `!` before them and writes `LIKE … ESCAPE '!'` on every engine; the function `like` for
  SQLite (point 139) accepts a third argument (`sqldb.LikeEscape`). `like` in the queries of a program does not change:
  there the author writes the pattern.
- **[P] A window on a table without a primary key is an error of the check** (`name.key-count`): the record of a window is read,
  saved and deleted by the key, and without it the machine wrote statements without a condition.
- The tool: the key of the computer is made in a temporary file and gets its name only when complete; a schema that changed
  the engine between builds opens the database anew (the latter corrected from reading the code, without reproducing it: it needs
  a database server and the `-watch` mode).
- Schema and import: a `check` condition accepts a column with a name in quotation marks (`check ("Order" > 0)`); the import
  reads a doubled quotation mark as part of the name; the file of changes for MySQL reads a character after a backslash in a text
  literally.
- Not confirmed: a double replacement of the session identifier with two parallel requests
  (`Session.Changed` returns the change only once, under a lock).
- **[U] A decimal number goes to MySQL and PostgreSQL as text** (Michał, 2026-12-24: „zgoda, liczby dziesiętne
  jako tekst” (agreed, decimal numbers as text)). The machine computes exactly (point 113), but it sent a number with a fraction to
  the database as a floating point number, which loses digits after a dozen or so (`1234567890.12345678` in `decimal(20,8)`). The
  server reads a number from text exactly; the conditions of queries work as before (checked on MySQL 9.6 and PostgreSQL 19).
  SQLite stays unchanged, because it stores such numbers in binary anyway.
- **[U] `div` and `mod` take only integers** (Michał, 2026-12-24: variant "A"). A decimal argument is
  a type error, in code and in `sql( … )`, with the hint `round(…)`. Reason: each engine converted a fraction differently
  (`div(7.9, 2)` is 3 on SQLite and MySQL, 4 on PostgreSQL; `mod(7.9, 5)` is 2 on SQLite and 2.9 on the others).
  Rejected: cutting the fraction the same way on every engine (it happens silently) and only describing the difference. A number
  field of a form passes the check; whether its value is an integer is checked by the machine when computing.
- **[P] `cast(x as bool)` and `cast(x as date)` mean the same on every engine.** True is every number other than
  zero: MySQL wrapped negative numbers (`CAST AS UNSIGNED`), SQLite returned the number instead of 0 or 1, and PostgreSQL
  refused an `int` column (`cannot cast type bigint to boolean`). A column that is already `bool` passes without
  a change. `cast(x as date)` on SQLite cuts off the time (`DATE(x)`), as on the other engines.
- **[U] Division by zero in a query gives an empty value everywhere** (Michał, 2026-12-24: „tak” (yes)). It concerns `/`,
  `div` and `mod` in `sql( … )`. SQLite always gave it; PostgreSQL aborted the whole query, and MySQL in strict
  mode aborted the write (`update … set X = A / B`, error 1365). The divisor goes through `NULLIF(…, 0)`. In the
  script itself division by zero still stops the event (`run.divide-by-zero`).
- **[U] `date(year, month, day)` with a day that does not exist stays a known difference** (the same decision): in a query
  SQLite and MySQL give an empty value, PostgreSQL aborts the query. Levelling it would need a long condition
  in every query with this function, and it is a rare mistake of an author. In a script such a date is an error.
- **[P] Small corrections from the same review.** `coalesce` with three or more values checks the types of each
  (until now only for two, and the result had no type). A second line `database …;` in `app.slogic` is the error
  `program.database` (until now the second schema silently replaced the first). When the database does not give the key of a new row,
  the event stops (`run.database`), because the row would stay "new" and the next save would add it a second time.
  Text added to a value that is not text stops the event instead of losing the value. Not changed:
  `detail … of` without a check of the foreign key (the machine does not execute this notation yet, point 157; the check will come
  together with it).
- **[U] One query returns at most 100,000 rows** (Michał, 2026-12-24: „zgoda na stały limit 100 000
  wierszy, komunikat ma być jak każdy inny w kodzie” (agreed to a fixed limit of 100,000 rows, the message is to be like any other
  in the code)). A longer result stops the event with the error `run.limit`,
  and reading ends at the limit (`run.MaxRows`, `run.ErrTooManyRows`; `sqldb` guards it). It concerns the queries
  of the script and of a detail grid; a grid bound to a table reads by pages. Rejected: a limit set by the
  launching program (it can be added later) and no limit. A dictionary of translations of run errors is a separate idea.
- **[P] Corrections after the second PGX review (2026-12-24).** (1) A decimal number sent as text was compared
  as text where neither side was a column (`where $p > $q`: `'2.5' > '10.1'` on MySQL
  and PostgreSQL). So a parameter with a decimal number that does not go directly into a column gets a cast:
  `CAST(? AS DECIMAL(65,10))` on MySQL and `CAST($n AS NUMERIC)` on PostgreSQL (`sqltext.RenderExact`; the machine
  writes the query a second time when such a parameter occurs). (2) `cast(x as bool)` accepts a number or a logical
  value; text is a type error, because each engine read it differently. (3) The type rules of `div`, `mod` and `cast`
  are checked in every place of a query (`where`, `having`, `on`, subqueries, grids), not only in the `select`
  list. (4) The cast from (1) is not given to a value standing where the query wants text:
  an argument of `upper`, `lower`, `trim`, `replace`, `substring`, `length`, both sides of `like` and `||`. PostgreSQL
  has no `upper(numeric)`, and MySQL would add zeros to the number (`2.5000000000`). (5) `coalesce` and `nullif`
  in a query require values of one type, as in the script (until now `coalesce($number, 'x')` passed
  the check, and on PostgreSQL ended with a database error). A side effect of writing a number as text:
  on MySQL a text column with `'123.45abc'` is no longer equal to the number `123.45`.
- **[U] An empty field of a new row means the default value, in a record window and in a grid alike** (Michał,
  2026-12-24: variant "A"). A record window saved an empty text in a column `text not null default 'x'`, so
  the default value of a text never worked there; a grid left the column to the database. Now one place writes
  the insert for both (`insertText`): an empty value leaves the column to the database, and an empty text in a `not null`
  column without a default value goes as `''`. The change of an existing record is unchanged.

#### 176

**[U] slogic stays a general-purpose language: go*go libraries are added at the level of Go, when `slrun` is
built** (Michał, 2026-12-27: „Jestem za wariantem B: slogic jest językiem ogólnego przeznaczenia, a QMS jest
jednym z zastosowań - nie rozbudowujmy języka o specyfiki” (I am for variant B: slogic is a general-purpose language, and QMS is one
of its uses - let us not extend the language with specifics)). A library registers functions with slogic types in a registry,
and an application (for example QMS.Studio) builds its own `slrun` with a chosen set. Rejected: functions of one application
built into the language; postponed: a separate process with its own protocol. The syntax, the types and the hooks are the next
decisions.

**[U] A program announces a library in `app.slogic` and calls it like a shared file** (Michał, 2026-12-27: „A”):
`library barcode;`, then `barcode.qr(…)`. The announcement says what the program requires; an `slrun` without such a library
refuses to start. A library the program has not announced is not visible to it, so adding one to
`slrun` does not change existing programs. An announced library with the name of a file of the program is an error of the check.
This departs from the rule "included by using the name", because the library is not in the program directory. Rejected:
using the name alone (a typo and a missing library look the same, a new library may shadow a file of the program)
and a separate sign `barcode::qr(…)` (a new sign, and the list of libraries has to be collected from the whole code).

**[U] Files and drawings are carried by one new type `file`: a name and content** (Michał, 2026-12-27: „A”). It covers PDF, ZIP,
SVG and files from the user, and its counterpart in sform is `Attachment` (`<viewer>`, `<file>`, `<files>`). The type is general
and will also be useful to programs without libraries. A drawing is shown as an image from a separate address, not as code
pasted into the page. Rejected: separate `binary` and `svg` (every kind of result could demand another type, and `binary`
has no name) and content as text (nobody detects a mistake, and SVG text in the page is a way to inject
a script). Saving a file in a database column is a separate decision.

**[U] The versions of libraries are recorded by `slogic build` in the package, not by the author in the script** (Michał,
2026-12-27: „A”). In `app.slogic` only `library barcode;` stays. The package contains a list of the exact versions it was built with,
and an `slrun` with another version refuses to start and gives both. After a library is replaced the package is built anew; a program
under validation has to be checked again then anyway. A program run without a package (work on the code, Studio)
has no list, so the version is not checked. Rejected: the lowest version in the script (watched by hand, and a newer one may
work differently without a warning) and no version.

**[U] An own `slrun` is a short Go program in the repository of the application, with a list of libraries** (Michał, 2026-12-27: „A”).
It calls the running of slogic programs as a package and gives it the libraries; the versions are pinned by the `go.mod` of the
application. The ordinary `slrun` is the same program with an empty list. The application depends only on signed tags, so before use in
QMS goslogicgo needs its first release. Rejected: a command `slogic dist` with its own list file (a new tool
and format; it can be added later, because it would write the same program) and one `slrun` with all the libraries (every
program carries code it does not use, and validation covers more than needed). Names of the packages: [P]. (Who writes this program
is changed by the next decision: the tool does it; a hand-written one stays possible.)

**[U] A failed library function stops the event itself** (Michał, 2026-12-27: „A”). The library says which case
it is: bad data that the user can correct work like `fail` (a message in the window), and a failure like an error of the program
(the log, a fixed code, the place in the script). In both the changes in the database are rolled back. When the script is to decide
itself, the library gives a separate checking function, for example `barcode.fits(…)`. Rejected: a result together with an error (a
skipped check means going on without a signature or a code) and `try`/`catch` (exceptions were left out deliberately).

**[U] The launching file with libraries is compiled by the tool, and Studio uses it** (Michał, 2026-12-27: „tak” (yes)).
The ordinary `slrun` stays unchanged, and a program without `library` is packed as before, without the Go compiler. For a program
with `library …;` the tool (the command line or Studio) itself creates a short Go program with the list of libraries, runs
`go build` and gives one file under a name chosen for the project, for example `qms.exe`. Studio asks this file about the libraries and
functions (hints, the check) and runs the program through it, so it does not itself contain the libraries of any application. Go
is needed by the programmer, already when writing a program with libraries, and not by the user. The scripts and forms still lie
in the directory next to the file. Rejected: a separate Studio for every application, a library as a separate program (many files to
hand out), Go plugins (they do not work on Windows) and WebAssembly (a large dependency from outside the family). Where
the tool takes the address and version of a library from is said by the next decision.

**[U] The address and version of a library stand in the `library` line in `app.slogic`** (Michał, 2026-12-27: „tak idź w wersję B. Gdy będzie
coś przeszkadzać, zmienimy składnię” (yes, go for version B. When something gets in the way, we will change the syntax)):
`library barcode from "example.com/go/barcode" version "v1.0.0";` or a directory,
`library qms from "../go/qms";`. The name of the file is given by `binary "qms";`. This replaces the decision that the version is not
written in the script: the reason for the rejection was watching it by hand next to `go.mod`, and now the tool builds directly from this
line. The list `libraries.txt` in the package stays. Rejected: a separate `libraries.ini` (one `app.slogic` always goes with exactly
one such file, and the names in two files may drift apart) and a hand-written `go.mod` with a Go program. Adopted while building
(2026-12-27):

- **[P]** The words `from`, `version` and `binary`; a line without `from` stays for an `slrun` built by hand, and a program does not mix
  the two.
- **[P]** The Go package exports a variable `Library`.
- **[P]** The checksums of modules lie in `go.sum` next to `app.slogic` and do not go into the package.
- **[P]** Only `slogic` compiles (`compile`, `check`, `build`); the ordinary `slrun`, also at the user's, does not.
- **[P]** Until the first release of goslogicgo and gosformgo the tool takes the slogic sources from a directory (`-source` or
  `SLOGIC_SOURCE`); later it will take them from the tag. **Done 2026-12-30:** without a directory it takes the release from which
  `slogic` itself was built; `gosformgo` comes from the version in the `go.mod` of slogic.
- **[P]** Studio runs a program with the command `embed` of the compiled file: the address and the debugging log go through standard
  output as JSON, and the process ends with the end of standard input (this also works on Windows and after a crash of Studio).

**[U] Thin layers over the go*go libraries lie in the slogic repository, as a separate module `libraries/`** (Michał, 2026-12-28: „tak”).
A go*go module stays independent and knows nothing about slogic; the layer (about 200 lines for barcodes) says which functions a program
sees, with which types and messages. The main slogic module does not depend on the layers, and only those that `app.slogic`
names get into a program. `library barcode;` is enough, without an address: `from` stays for own and third-party libraries, for example
`library qms from "../go/qms";`. A package written only for slogic does not need a layer. This replaces the separate `slogic-*`
repositories of 2026-12-27; `slogic-barcode` was moved here. Rejected: a repository for every library (the same casing a dozen or so
times), one common `slogic-libraries` (the same, only outside slogic), the layer in the go*go repository (a change in slogic is a tag in
each of them), dependencies in the main slogic module and building all libraries into `slrun` (every program carries what it does not
use). Adopted while building:

- **[U]** The addresses of own and third-party libraries stay in `app.slogic`, also in the package for the customer (Michał,
  2026-12-28: „A”): usually it is a short path to a directory. Rejected: removing `from` from the copy in the package (it can be added
  later without changing the language) and a separate `libraries.ini`.
- **[P]** A slogic library has no version in `app.slogic`: it is the one that belongs to the slogic in use. The package records the
  exact one in `libraries.txt`.
- **[P]** All layers share the version number of the module `libraries`, with its own tags (`libraries/v0.1.0`).
- **[P]** `from` at the name of a slogic library points to another library of that name.
- **[P]** Decisions carried over from `slogic-barcode`: a function named after a kind gives SVG of the ordinary size, and `svg` and `png`
  take a kind and a size; a bad text is a message for the user, and a bad kind or size an error of the program; the SVG has a white
  background, because a black code on a dark window would be unreadable; the version of the library also contains the version of
  gobarcodego. Colours, the correction level and a caption on the drawing will come with the first program that needs them.

Built 2026-12-27 (the package `library`, the example `examples/labels`). Adopted while building:

- **[P]** A library function gets only its arguments: it does not see the database, the window or the logged-in person.
- **[P]** The arguments and the result have simple types and `file`; rows and lists will come with the first library that needs them.
- **[P]** An empty value where the function does not accept it stops the event with a message, at the field when
  the value comes directly from a field.
- **[P]** The slogic types follow from the signature of the Go function (a pointer is a value that may be empty), so the description
  cannot drift apart from the code.
- **[P]** The ordinary `slogic` has no libraries, so a program with a library is checked and packed by the `slrun` of the application: it
  got the commands `check` and `build`.
- **[P]** The list of versions in the package is `libraries.txt`. The library gives the version; `library.ModuleVersion` takes it from
  the `go.mod` of the built program.
- **[P]** A variable with a file has `.name` and `.size`; a file from a library has at most 64 MiB; one call costs 100 steps.

**[U] Decimal numbers are computed by the common module `godecimalgo`** (Michał, 2026-12-27: „jeżeli to pomoże w spełnieniu DRY
oraz zmniejszy podatność na błędy to tak, wprowadź” (if it helps to meet DRY and makes errors less likely then yes, introduce it)).
The decimal type will appear in the signatures of libraries, so it had to be made before the registry.

- `run.Decimal` is the same type as `decimal.Decimal`. The rules of slogic stay in `run`: 10 places after division
  and a half away from zero (point 113), at most 200 digits, results without trailing zeros.
- A reason besides DRY: slogic computes up to 200 digits, and an sform field held 18–19, so the result of `10000000000 / 7` stopped
  the event instead of going into the field. This disappeared 2026-12-27, when gosformgo moved to the same type.

#### 177

**[U] A package with the launching file has `LICENSES.txt`** (Michał, 2026-12-28: „A”). `slrun` contains other people's modules (database
drivers, Go, fonts), and their licences require passing the text on together with the program. The file lies next to `slrun`, and the
author of the program does not have to remember about it. Rejected: the texts in `slrun` itself (the recipient has to know how to call
them up) and nothing (every author collects them on their own).

- **[P]** The compiler collects the texts at the moment of building, from the same modules the file is made of; there is no hand-written
  list. One file covers the modules for all three systems. `slogic build` copies it from the directory of the ready file; when it is not
  there, it says so and goes on building.

#### 178

**[U] The language of a program is recorded in `app.slogic`: `language en;`** (Michał, 2026-12-29: „A”). This is about texts the program
does not write itself (buttons of questions, messages of the form library and of the machine), and about the notation of numbers and
dates. The language belongs to the program, so it goes together with it to the editor, to a trial and to the customer. Rejected: an
option when building the package (one has to remember it every time, and the editor has to keep its own setting) and leaving the choice
only at launch (the program at the customer's was always in Polish).

**[U] A program without this line is in English** (Michał, 2026-12-29: „B”). The change was made before the first release, because later
it would break other people's programs. Rejected: Polish as before (an author from outside Poland would see Polish texts) and a required
line (the smallest program would need `app.slogic`).

- **[P]** A word without quotation marks, because it comes from a closed list, as with `runmode`. The list is `en` and `pl`: the languages
  in which the texts of the machine and of the form library exist; another word is the error of the check `program.language`.
- **[P]** The flag `-lang` (`slogic run`, `slrun embed`) and `Program.Lang` take precedence over the file, like `-runmode`.

#### 179

**[U] A row by its number is rejected by the check** (Michał, 2026-12-29: „ok” to variant A). Point 16 gives `[Lines][3]` as the way to
write an index, the check let it through, and the machine had no such reading, so the program stopped with `run.not-supported` only
when a user reached that line. In v0.1.0 the check answers `type.row-number` and points to `for $row in [Lines] { … }`. The way of
writing it stays reserved, so it can be added later without breaking programs. Rejected: building it now (it needs decisions on
counting from 0 or 1, a missing row and sorting, and no example uses it) and leaving it (the user meets the mistake, not the author).

#### 180

**[U] The check also rejects a grid filled from a variable and `detail … of [Grid]`** (Michał, 2026-12-29: „ok”), for the reason of
point 179: the machine runs neither, and the user met it first. The code is `grid.not-supported` ([P]). The way of writing both stays
in the language. This replaces the sentence of point 157 that the machine answers `run.not-supported` to `detail … of [Grid]`; the
second level of details is still put off.

#### 181

**[U] `.old` and `.changed` work in v0.1.0 for the fields of the window and the columns of its record; in rows of a grid the check
rejects them for now** (Michał, 2026-12-29: „A”). Point 57 decided both words, but the machine did not have them, and the example
`invoices` could not delete an invoice because of it. The value comes from the record as it was read or last saved, which the machine
already keeps to notice changes by others (point 142). Rejected: taking the words out of v0.1.0, and rows of grids at once (they are
saved in several ways, and can be added without breaking programs).

- **[P]** An empty text and no value are the same for `.changed`, because a field gives an empty text back as no value. A field without
  a column in the table of the window has no earlier value: `name.unknown-property`.
- **[P]** The rules are counted again after a record is read or saved, because `.old` changes then and no field says so.
- **[P]** The check also rejects the rest of what stopped only in a running program: a window over a query or a variable
  (`name.no-record`), rows of a grid without a source (`name.not-a-grid`), a loop over rows or controls kept in a variable, a value put
  into `@Table(key).Name` or `[Lookup].Name`, another record put in place of the record of the window (`type.mismatch`), and `.count` or
  `.value` of a plain value (`name.unknown-property`).
- **[P]** For a check box no value and false are the same in `.changed`, because the box shows them alike. A save writes back what the
  database had in every untouched column, as point 56 says; before, `NULL` became false and an empty text became `NULL`.
- **[P]** The name of the window stands only for the container of its controls (`[W].edit`, `[W].*`) and for the target of `fill`; as a
  value, with a property or in `fail` it is `type.mismatch`. A property no control of the form has is `name.unknown-property` also in
  `[Group].*`; one that only some controls have stops the event with `run.no-property`, because the check does not know which control
  the loop has reached.
- **[P]** The test `TestCheckAgreesWithMachine` holds this point: what the check accepts never stops with `run.internal` or
  `run.not-supported`. From it: a button, a group and a grid hold no value; `.isSet` of the record of the window is always true, also for
  a new record; a function cannot end the event of a window, so `close`, `delete`, `cancel` and an action whose `before` or `after`
  block closes the window are `type.close` there, as `login` is `type.logout`; a value put into a row that was not found is
  `run.no-record`.

#### 182

**[U] A part of a text is taken with `substring(text, start, length)`, counted from 1; the length may be left out** (Michał, 2026-12-30:
„A”). Decided for the first work after v0.1.0 (stage 5a of the plan). `substring($code, 1, 3)` gives `MON` from `MON-04`,
and `substring($code, 5)` gives `04`. The same notation will be allowed in a query, beside `substring(t from 1 for 3)`, which stays.
Rejected: only the notation of SQL (the one function in code with words in place of commas) and `$code[1..3]` (a new notation, not
available in a query and easy to confuse with arrays).

- **[P]** Positions count characters, not bytes. A part outside the text gives what there is of it, possibly an empty text, and is no error.

#### 183

**[U] `position(text, searched)` gives the place of the first occurrence, counted from 1, and 0 when there is none** (Michał, 2026-12-30:
„tak, position zwraca 0, gdy nie ma szukanego tekstu” (yes, position returns 0 when the searched text is not there)). Decided for the
first work after v0.1.0 (stage 5a of the plan). SQLite, MySQL and PostgreSQL give 0 as well (checked the same day), and so
do `Pos` of Pascal and `INSTR` of BASIC, so the code and a query agree. Rejected: an empty value, because `position($t, "-") == 0`
would then never be true, although it looks right.

- **[P]** An empty text holds nothing, so the result is 0 also when the searched text is in a field with no value; in a query as well,
  where the databases give `NULL`.
- **[P]** The documentation shows that `substring($t, position($t, "-") + 1)` without a check gives the whole text when there is no `-`.

#### 184

**[U] A counting loop is written `for $i = 1 to 10 { … }`, with an optional `step`** (Michał, 2026-12-30: „tak, A jest najlepsze oraz
zasady są dobre” (yes, A is the best and the rules are good)). Decided for the first work after v0.1.0 (stage 5a of the plan). Counting down: `for $i = 10 to 1 step -1 { … }`. The rules, accepted with it:

- both bounds belong to the loop; the bounds and the step are computed once, at the start, so the loop always ends;
- when the start already lies beyond the end (`for $i = 5 to 1`), the loop does not run even once, and that is no error;
- a step of 0 is an error;
- `$i` is a whole number, lives only in the loop and cannot be changed in it.

Rejected: a range `for $i in 1..10` (it does not show whether 10 belongs to it, and a step and counting down need a notation of their
own) and the loop of C (long, easy to get wrong; `while` already does the same).

- **[P]** An empty bound or step stops the event with an error, because there is no telling how many times the loop should run.

#### 185

**[U] `break` leaves a loop and `continue` goes to its next turn** (Michał, 2026-12-30: „tak, break i continue z tymi zasadami” (yes,
break and continue with these rules)). Decided for the first work after v0.1.0 (stage 5a of the plan). The rules,
accepted with it:

- both work in every loop, `for … in`, `for … to` and `while`, and always concern the nearest one;
- outside a loop they are a compile error;
- the compiler warns about code that stands right after them in the same block, because it can never run.

Rejected: `break` alone (skipping an element would mean the rest of the loop in an `if`) and a name of the loop after the word, to leave
several loops at once (rarely needed, a function with `return` does it; it can be added later without breaking programs).

#### 186

**[U] There is one kind of array and it can grow: the type is `decimal[]`, and `list(…)` makes one** (Michał, 2026-12-30: „A”). Decided
for the first work after v0.1.0 (stage 5a of the plan). It changes point 123, which left arrays out until they were needed.
`let $names: text[] = list();` is an empty one, `let $days = list("pn", "wt", "śr");` has three texts. All elements have the same type
and the compiler checks it. The values stand in `list(…)` and not in square brackets, because `[Name]` is a control (point 16).
Rejected: a fixed length, like `DIM` of BASIC (no good for splitting a text or for collecting rows), and both kinds side by side (two
sets of rules and messages).

- **[U]** A second way makes an array of equal values, for example twelve zeros for the sums of months: `repeated(0.00, 12)`
  (Michał, 2026-12-30: „niech będzie repeated” (let it be repeated), confirmed with „tak” after the verbs were compared).
  Rejected: `listOf` (too close to `list(0.00, 12)`, which has two elements), `fillwith` (reads as filling an array that exists,
  while the function makes a new one) and `repeat` (a loop in Pascal, a function that repeats a text in MySQL and PostgreSQL).

#### 187

**[U] The elements of an array are numbered from 1** (Michał, 2026-12-30: „Tak”). Decided for the first work after v0.1.0 (stage 5a of the plan). Texts are counted from 1 as well (points 182 and 183), and the number of a month or of a weekday is an index at
once: `$sums[$m]`, `for $i = 1 to $sums.count { … }`. `.count` gives the number of elements, as for a grid, and
`for $sum in $sums { … }` walks them without a number. Rejected: numbering from 0 (two ways of counting in one language).

#### 188

**[U] Reading or setting an element that is not there stops the event with an error** (Michał, 2026-12-30: „Tak”). Decided for the first
work after v0.1.0 (stage 5a of the plan). A wrong number is nearly always a mistake of the program, and it is better seen
where it was made than in a wrong report. The rules, accepted with it:

- the message names the number and the count of elements, with the place in the file;
- an empty index is an error too;
- a constant index that is always wrong (`$sums[0]`) is reported by the compiler;
- an array grows only when an element is added to it, never by setting an element beyond its end.

An element that may be missing is asked about directly: `if $parts.count >= 2 { $parts[2] } else { "" }`. Rejected: an empty value when
reading (a mistake by one gives an empty field in silence) and an array that lengthens itself (a slip in the index makes hundreds of
empty places).

#### 189

**[U] `add "śr" to $days;` adds an element at the end of an array** (Michał, 2026-12-30: „Ok”). Decided for the first work after v0.1.0
(stage 5a of the plan). It reads like the statements the language has (`fill $row from …`, `login $id as …`) and shows
that the array changes. The rules, accepted with it:

- the new element always comes last;
- its type must fit the type of the array, and the compiler checks it;
- the number of elements has a limit, as the rows of a query have today (100 000);
- removing elements is left out for now; `remove $days[2];` can be added later without breaking programs.

Rejected: `$days[] = "śr"` (`[]` already means the type), `$days.add("śr")` (values have no methods) and `$days = append($days, "śr")`
(a forgotten `$days =` does nothing, in silence).
- **[P]** An array is a value: `let $b = $a;` makes a copy, and a function that adds to its parameter changes its own copy. This follows
  from point 123, which has no parameters by reference. A function that fills an array gives it back as its result (`: text[]`).

#### 190

**[U] `split($text, ";")` gives an array of texts and `join($parts, ", ")` puts one together** (Michał, 2026-12-30: „split i join jest
ok” (split and join are ok)). Decided for the first work after v0.1.0 (stage 5a of the plan). Both work only in code,
because a query has no arrays. The rules, accepted with it:

- empty pieces stay: `split("a;;b", ";")` gives three elements, so the numbers of columns do not move;
- an empty text gives an empty array;
- `split` does not remove spaces, `trim` does;
- an empty separator is an error;
- `join` takes only `text[]`.

Rejected: `concat` for joining (in SQL it joins texts, not an array) and `split` alone (joining with commas in a loop is a usual place
for a mistake).

#### 191

**[U] An array may be declared without a value and is then empty: `let $names: text[];`** (Michał, 2026-12-30: „poproszę o regułę z wyjątkiem
dla tablic; dopisanie =list() to utrudnienie” (a rule with an exception for arrays, please; adding =list() is a nuisance)). For every other
variable point 61 stays: a missing value could mean zero or "not given", while an array without elements has one meaning.

- **[P]** An array is never `null`: `let $a: text[] = null;` is an error, so there is one kind of emptiness to ask about.
- **[P]** The elements have a simple type; arrays of rows and of arrays wait for a program that needs them. An array does not go into
  a query, so `where Id in $ids` is not possible yet.
- **[P]** One array has at most 100 000 elements, like the result of a query, and 64 MB, like a file.

**Built 2026-12-30: points 182 to 191.** The places that a new element of the language touches, in the order in which they were changed; the list
is meant to make the next one (records, for example) cheaper:

1. `syntax`: the node in `ast.go`, reading it in `parser.go` (a new word is not reserved, so older programs keep their names), the word or
   the function in `vocabulary.go` (the editor and the documentation read it from there), `sql.go` when it works in a query;
2. `check`: the type in `types.go`, statements in `types.go` and expressions in `typeexpr.go`, and every walk over statements: `walk.go`,
   `effects`, `ends` and `hasLogin`;
3. `run`: `eval.go` and `builtins.go`, with a cost in steps and a limit of size; `sqltext/functions.go` for three engines when it works in a query;
4. tests: `TestCheckAgreesWithMachine` (the new names and statements in its lists find what the check forgets), the seeds of `FuzzRun`,
   one test on live engines in `tools/slrun/runner`;
5. documents: `spec.md`, `syntax.md`, `errors.md`, requirements, the changelog, an example in `examples/`, and a word to the editor's session.

#### 192

**[U] A program can read the structure and the rows of a database it does not know, through the built-in word `sqlx`; it only reads** (the word is `sqlmeta` since point 193)
(Michał, 2026-12-31: „tak, … ze względu na rozmiar (mały) można wbudować, ze względu na bezpieczeństwo też” (yes, … it can be built in
because of its size (small) and because of safety too)). `sql( … )` and `@Table` still mean "checked with the schema when the program is
compiled"; `sqlx` means "known only when the program runs". The first use is a browser: a list of tables to click, their fields and
indexes, and their rows. It continues point 79, which put the listing of tables off. Not built yet.

- Built in and not a library in Go: a library gets its arguments only and not the database (point 176). The size of the program does not
  grow noticeably, because `sqldb` already uses `livedb` of gosqldiffgo, which reads the structure of a live database.
- Rejected for now: changing the structure (`ALTER`, adding an index). In MySQL such a statement cannot be undone, while a failed event
  of ours undoes its changes. It can be added later. Also rejected: leaving the browser to a separate tool outside the language.
- To be decided, one at a time: whether a program has to switch it on (decided in point 193), the notation, and the choice of another database on the server.
- Needed from sform: a grid whose columns are known only when the program runs (open question 16a).

#### 193

**[U] The name is `sqlmeta`, and a program switches it on with the line `library sqlmeta;` in `app.slogic`** (Michał, 2026-12-31: „a co powiesz
na zapis "library sqlx;"” (what about writing "library sqlx;"), then „tak, zapisz library sqlmeta;” (yes, record library sqlmeta;)). Without
the line `sqlmeta` is a compile error that names the line to add. Reading breaks nothing, but it can show every table the account of the
database may read, so one line has to say which programs do it. It does not replace the rights of the account or the check of who opens a window.

- One rule stays for the author: a name before the dot comes from a `library` line. Inside it differs from `library barcode;`: the
  code is always in `slrun`, no Go compiler is needed, it reads the database and it may give rows.
- The name is taken: `library sqlmeta from "…";` is an error, so the line has one meaning.
- `library sqlmeta;` always means reading only. Changing the structure, if it comes, keeps the name and needs a separate consent in the
  program (for example `library sqlmeta write;`, not decided), so a newer slogic never gives an older program more rights.
- Rejected: `allow sqlx;` (a new word for what `library` already says), `sqlx` (says nothing, and is a well-known library in Go),
  `sqlmetadata` (longer), `metasql` (sounds like another language), `sqlinfo` (promises reading only, so writing would need another name).

#### 194

**[U] The functions of `sqlmeta` give rows, like a query: `grid [Tables] for sqlmeta.tables();`** (Michał, 2026-12-31: „A”). They work in the
binding of a grid and in a loop, `for $field in sqlmeta.fields("Clients") { … }`. A row has a fixed list of columns, so the compiler checks
their names and types, and an ordinary grid shows them. Only `sqlmeta.rows($table)` has columns known when the program runs.
Rejected: arrays of names (a grid does not take an array, and the type or the key of a field would need functions of their own) and both
kinds side by side (two notations for one thing). The columns of each row are still to be decided.

#### 195

**[U] The columns of the rows of `sqlmeta`** (Michał, 2026-12-31: „A”):

| Function | Columns |
|---|---|
| `sqlmeta.tables()` | `Name` |
| `sqlmeta.fields($table)` | `Name`, `Type`, `Length`, `Scale`, `NativeType`, `Required`, `Key`, `Auto`, `RefTable` |
| `sqlmeta.indexes($table)` | `Name`, `Fields`, `Unique` |

- `Type` is a type of slogic, the same on every engine, and `null` for a type slogic does not have; `NativeType` is what the engine
  itself writes, such as `varchar(50)`. `RefTable` is the table a foreign key leads to, or `null`. `Fields` holds the names in the order of
  the index with a comma between them, because a row does not hold an array.
- Only tables are listed: `livedb` of gosqldiffgo does not read views (a request to the SQLDIFF session when they are needed). There is no
  number of rows, because counting them takes long in a big table.
- Rejected: only `Name`, `Type`, `Required` and `Key` (no relations and no word about types slogic does not know) and everything the
  engine knows (columns that differ between engines). A column can be added later without breaking programs, but not removed.

#### 196

**[U] The rows of a table the program does not know are only shown in a grid: `grid [Rows] for sqlmeta.rows($table);`** (Michał, 2026-12-31:
„A”). The grid finds its columns when the program runs, sorts and filters; it is read-only. The code does not read the values, because
the compiler does not know their names.

- With `$table` equal to `null` the grid is empty. A table that does not exist stops the event with an error that names it.
- The name of the table is always compared with the list of tables in the database, so a text typed by the user never becomes a
  part of an SQL statement.
- A column with binary data is shown as its size.
- Rejected for now: reading in code by a name given as a text, `$row.value("Name")`; it can be added without changing the notation above
  when a program needs it (an export, a comparison). Rejected: `$row.Name` without a check, against the main rule of the language.

#### 197

**[U] `sqlmeta.tableExists("Clients")` and `sqlmeta.fieldExists("Clients", "Email")` give `true` or `false`** (Michał, 2026-12-31: „ok”). They
compare names by the rule of the engine (PostgreSQL tells `Clients` from `clients`, SQLite does not, in MySQL it depends on the system),
which a loop over `sqlmeta.tables()` would leave to the author. A field of a table that does not exist gives `false` and not an
error, and `null` gives `false` in both. Rejected: leaving them out.

#### 198

**[U] `sqlmeta` reads the database the program is connected to and no other** (Michał, 2026-12-31: „tak, tylko baza programu, zaczynaj budowę” (yes,
only the database of the program, start building)). It is the one named in `app.slogic` or in `connection.ini`, and it may be quite
unknown: a schema file with the one line `schema for sqlite;` is enough, because tables outside the schema are neither reported nor
changed. The account of the database decides what is seen. Put off: `sqlmeta.databases()` with a choice of a database on the same server
(PostgreSQL needs a connection of its own for each, SQLite has no such list). Rejected: a connection typed in a window, which would make
the program take addresses and passwords of other servers.

**Built 2026-12-31: points 192 to 195, 197 and 198**, with the example `structure`; `sqlmeta.rows` (point 196) waits for sform. What the
building settled:

- **[P]** `Type` is `decimal` for a floating-point column, as in `sqlimport`, and `null` for a time, binary data and types such as `json`.
- **[P]** `sqlmeta.indexes` gives the unique constraints too, because MySQL does not tell them apart; the primary key is in `fields` (`Key`).
- **[P]** `sqlmeta.fields` and `indexes` stop the event for a table that does not exist, like `rows` in point 196.

#### 199

**[P] A grid shows new rows also when an event sets a variable of the window that its binding or a rule of its rows reads.** Point 118 said it
of fields only, and point 80 that a changed variable counts the rules again like a changed field, so a grid that stayed with old rows was a
gap. The notation of point 192, `grid [Fields] for sqlmeta.fields($table);`, depends on it. Only the grids that read the variable are refreshed.

#### 200

**[P] `as $row` stands only at an event that brings a row.** `on click`, `enter`, `exit` and `hover` in a grid concern the whole grid, so the row was
empty when the program ran, and the check said nothing. Now it is the error `name.no-row`, whose message lists the events with a row:
`select` (the user goes to a row, also with one click), `open` (a double click or Enter) and those of editing. Without `as $row` such a
block works as before.

#### 201

**[P] How `sqlmeta.rows` shows values** (building point 196, 2026-12-31, on the grid with `columns="program"` of sform, its ADR 0068):

- Whole numbers and `bool` keep their type on MySQL and PostgreSQL. Everything else, and every column in SQLite, is shown as the engine
  writes it, because one value outside our types (`NaN`, `infinity`, a text in a number column) would hide the whole table. Sorting is still
  by the value and not by its text.
- A long text is cut to 1000 characters; binary data is its size, such as `3 B`.
- The columns change at the end of the event that changed the name of the table. A name of no table empties the grid and stops that event with
  `run.no-table`, once and not after every next event.
- A grid of `sqlmeta.rows` without `columns="program"`, and the other way round, is the error `grid.columns`.

#### 202

**[U] The notation of the language is written down as a grammar in EBNF, with diagrams made from it and a test that compares it with the
parser** (Michał, 2026-12-31: „tak, zbuduj gramatykę EBNF z diagramami i testem zgodności” (yes, build an EBNF grammar with diagrams and a
test of agreement)). The source is `docs/grammar.ebnf`; `docs/grammar.md` and the pictures in `docs/grammar/` are written from it by a
test, drawn by gomermaidgo. The parser stays written by hand. Rejected: diagrams alone, which would drift away from the parser unnoticed, and a
parser generated from the grammar, which would mean writing a working parser again and worse messages.

The queries of `sql( … )` are in the grammar. The schema file has a reader of its own and is not. What the building settled:

- Three mistakes of the parser came out and are corrected: `[Field] = …;` right after the block of `open` or `new`, `add` with a value that
  has braces, and a brace in a text inside an insertion inside an insertion.
- **[U]** A comma after the last argument or parameter is accepted, `f($a, );`, as in Go (Michał, 2027-01-01: „ok”). The parser already
  did it; forbidding it could break existing programs.

#### 203

**[U] The schema file is in the grammar too** (Michał, 2027-01-01: „dodaj też gramatykę pliku schematu” (add the grammar of the schema file as well)).
It has three chapters in the same `docs/grammar.ebnf`, because it is read with the same tokens, and the same kind of test compares it with
the package `schema`. What the reading for the grammar brought out is corrected:

- A comment with `--` in a table named `sql` was reported as a comment inside a query.
- Three notations that nobody meant were accepted and are now errors: the engine in quotes (`schema for "sqlite";`), a name before a column
  (`constraint C unique int` made a column named `unique`) and `not` as a value in a check (`A = not B`, before an unknown column).

#### 204

**[U] A trial: the types of the language as rules of inference in a file, compared with the check by the tests** (Michał, 2027-01-01: „tak,
zacznij próbę na osobnej gałęzi” (yes, start the trial on a separate branch)). The grammar says how a program looks; the rules say when it
makes sense: what type an expression has and which names are known. The source is `docs/types.rules`, and `docs/types.md` is made from it in
the notation of mathematics (Γ ⊢ e : T). The trial covers values, variables, `let`, assignment, operators, `??`, `if` and blocks of the
simple types. The check stays written by hand, for the same reason as the parser (point 202): two independent descriptions find each
other's mistakes, and messages for people do not come out of rules.

- **[U]** The notation is by position: a field begins a line and ends with a colon, and the code of the language stands only after `form:`, so
  the words of the rules cannot be mixed up with the words of the language, whatever language it is. Rejected: quoting every word of the
  language, as EBNF does, and signs in the place of field names.
- **[U]** The fields `types`, `rule`, `form`, `parts`, `if`, `known`, `new`, `type`, `add` and `relation`.
- **[P]** Fields the building needed besides: `group` (a name for several types), `holds` (a line of a relation), `check` (a part that must be
  right by itself, such as a block), `scope` (what forgets its names at its end) and `sign` (how the page writes a relation).
- **[P]** The reader of the rules, `internal/typerules`, knows nothing of slogic; the test of `check` translates the tree of slogic for it.
- Two rules that give different types for the same place are an error of the rules, and so is the name of a type that stands once in a rule.

The trial found one mistake of the check, corrected with it: `$date ?? $datetime` and `if … { $date } else { $datetime }` passed for a
`date`, so a variable of type `date` could hold a time and was then not equal to the same day. Now both are a `datetime`, as an `int` next to
a `decimal` is a `decimal`.

**[U]** The trial is accepted in this scope, with the correction (Michał, 2027-01-01: „ok”). Whether the rules grow to arrays, functions, rows
and queries is a separate decision.

#### 205

**[U] The grammar is a public package, `docs`, for programs that show it** (Michał, 2027-01-01: „tak” (yes), at the request of the editor,
which shows the grammar in its help). `docs.Grammar()` gives the chapters of `docs/grammar.ebnf`: title, description, rules, names of the rules
and whether a diagram makes sense; two constants explain how to read them. `docs/grammar.md` is written with the same package, so the page and
the help say the same. It stands in `docs/` because Go builds in only files next to the package. The reader `internal/ebnf` stays private.
Rejected: a package that gives the file as it is, because every reader would have to learn our comments, and a copy in the editor.

#### 206

**[U] The lines of `app.slogic` stand in any order, each at most once except `library`; a second `start` is an error** (Michał, 2027-01-01:
„tak” (yes), after the question whether `program` has to be first). The order was free before and nothing said so. A second `start` passed in
silence and the last one won; the new code is `program.start`. The grammar says „at most once” in words, because EBNF could say it only by
writing out every order.

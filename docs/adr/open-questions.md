# Open questions

State on 2026-12-19. A resolution goes into an ADR, and the entry disappears from here. The notation of the syntax is settled
as a whole (`docs/syntax.md`). What is left below are questions about behaviour and about the project.

## Language

1. **A word for a constant shared by several windows** (ADR 0001 point 84): today a function without parameters, `Pricing.vatRate()`.
1b. **Listing the tables from the schema catalogue in code** (ADR 0001 point 79, outside the first version). Direction decided
    2026-12-31: `library sqlmeta;`, built in and read-only (points 192 to 195); open are the rows of an unknown table (`sqlmeta.rows`), the functions that ask whether
    a table or a field exists, and the choice of a database.
2. **`result="…"` on a button in sform and `close value;`** (ADR 0001 point 76): to be agreed with the SFORM session.
3. **A suggestion that can be overwritten** (Michał's idea, 2026-12-18, „kiedyś” (some day)): a rule sets the value of a field
   as long as the user has not edited it. Notations: `[Salary] = [Hours] * [Rate] unless edited;` or Michał's variant
   without a new word `[Salary] = if [Salary].edited { [Salary] } else { [Hours] * [Rate] };`, which needs
   an exception to the ban on cycles (a rule may refer to its own value only as the whole result of one branch).
   To be settled: when the field goes back to being computed (clearing it?), how to treat a value read from the database, the difference
   between `.edited` and `.changed`.
5. **An explicit transaction block** (`transaction { … }`, ADR 0001 point 72): what `fail` does in the block and after it, whether a block
   in a loop is committed on every turn; to be designed on a concrete case.
6. **The number of rows changed** by `sql(update …)` (ADR 0001 point 70).
6a. **Refreshing a list after data changes elsewhere** (ADR 0001 point 118): the list of invoices after closing the window
    of an invoice in which something was saved. Does the grid fetch the data by itself after the return to the window, or is
    a statement `refresh [Grid];` needed.
7. **An explicit list of pairs of a field and a column in a binding** (ADR 0001 point 73, postponed).

## Database

10. **Details of the schema file** (ADR 0001 points 86 and 87): the default mapping of the six types in each engine, what the program compares with the database at the start.
    The schema parser (2026-12-20) took several details as proposals, described in `docs/spec.md` chapter 13:
    equivalent names of types, the obligatory precision of `decimal`, the list of constraints accepted and rejected
    (among others no `on delete`, `check`, indexes). To be confirmed.
12. **A separate module `gosqlgo`** (Michał's idea, 2026-12-19): an SQL parser and a tool that connects to a database
    (PostgreSQL, SQLite, MySQL/MariaDB) and prints its structure as SQL. To be settled: one module or two
    (the parser needs no dependencies, connecting to a database requires drivers from outside the family, that is exceptions
    from the letter "I" described in an ADR and in `NOTICE`), and whether the parser starts as a package of this repository.

## Agreements with sform

13. **A sform file with `onclick="Name"`** (written for a program in Go) used with slogic: does the script then handle
    `on Name { … }`, or does the compiler tell the author to remove the attribute (ADR 0001 point 38).
14. **Searching in a lookup column without `source`** (ADR 0001 point 117): sform already accepts such a column (`515555f`);
    it will start to work with the entry point for programs from outside Go (the same matter as point 17).
16. **A window opened for reading** (`open … readonly`, ADR 0001 point 63): locking the whole window from outside.
16a. **A grid without columns listed in the file** (columns from the schema, ADR 0001 point 79) and **the menu of the main window
     visible while windows are open** (point 78).
17. **A second way of binding in sform for a program that is not a Go struct** (variant B: slogic interprets,
    it follows from ADR 0002 K7). The SFORM session asked 16 questions, the answers were sent on 2026-12-20; it will propose an API in its
    own ADR. Agreed for now: one object of the program, one entry point (window, element, event, arguments),
    sform keeps the state of the controls, slogic reads and writes it through the window; `before`/`after` are done by slogic around its own
    `save`; a modal window blocks the call; the rows of a grid are given by slogic. Requests of slogic: a separate kind of error for
    `fail`, checking the fields on demand, opening a window in two steps (create, then show), changing the cells
    of a row in an event. For Michał in the SFORM session: who keeps the values of the fields, and the type of the result of a window.
    State on 2026-12-20: ADR 0047 of sform approved by Michał (sform keeps the state, the result of a window in its own type); step 1
    is in gosformgo `dd3bedb` (`AddProgram`, `Listens`, `Handle`, `Get`/`Set`, `UserError`), for now without grids,
    lookup fields and lists with a source; the next step is windows in two steps and `Validate`.
18. **Extensions of the HTML page** outside the sform vocabulary: how the binding reports its names and types to the compiler.
19. **The fate of the bridge sform ↔ gopasgo** (ADR 0036 of sform points 1–8): a second way or abandoned.
20. **A second consumer:** whether the language is to work without sform (a batch script on the database alone, a periodic task).
20a. **General functions working on the controls of any form** (Michał's direction, ADR 0001 point 106).
     It requires: the types "window" and "control" as a parameter through which properties may be changed (today parameters are
     read-only); going over controls by kind (`[Container].kind`, point 100); consent for a shared
     file to get controls through a parameter although it does not know them by name (point 84); a rule for attributes
     not handed over with `var` (point 51: a general function would work only where the form file allows
     it); on the side of sform, changes of the layout at run time and possibly of the look (colours).
20b. **One-dimensional arrays** (Michał's remark, ADR 0001 point 123): they will probably be useful when slogic does
     more locally, outside the database. Not for the MVP. Michał decided on 2026-12-30 that they are in the first work after v0.1.0 (stage 5a in `docs/roadmap.md`), with text functions and a counting loop. **Built 2026-12-30** (points 186 to 191).
10a. **The connection file and passwords** (ADR 0001 point 125): the name and the layout of the file (INI as the model), which fields (address, port, database,
     user, password), what the password is encrypted with after the first successful connection and where the key lies; whether
     `gosettingsgo` is suitable for this.
10c. **A foreign key of several columns** (ADR 0001 point 126): rejected by the schema file until the first example; it requires
     binding `detail` and the list of a lookup field by several columns.
10d. **Resolutions taken by the type check (P)** (2026-12-20, to be confirmed by Michał):
     `+` joins two texts; `round(x)` gives `int`, and `round(x, n)` gives `decimal`; `div` and `mod` give `int`;
     `date` goes into `datetime` and can be compared with it; a `<number>` field without a column in the database is a "number"
     that goes into `int` and into `decimal`; `let $x = sql(select …)` with one column gives a value, and with several
     a row; a column named `Value` on a row requires quotes (`$row."Value"`, a consequence of point 131, the example
     `orders` was corrected this way).
10e. **Resolutions taken by the machine (P)** (2026-12-20, to be confirmed by Michał): `div` and `mod`
     of negative numbers truncate towards zero (`div(-7, 2)` is -3, `mod(-7, 2)` is -1), as in database engines; texts
     are compared byte by byte, without the rules of a language; the limit is a million steps for an event, 200 levels of calls,
     a text up to 1 MiB and a number up to 200 digits; a whole number has 64 bits, and an overflow stops the event
     with the error `run.overflow`; an empty text read from a field is an empty value; `fail [Field], "…"` carries the name
     of the field, but sform does not yet have an entry point that would put the cursor on it.
10f. **Decimal numbers in SQLite** (2026-12-20, the result of a measurement in `docs/testing.md`): SQLite has no
     decimal type, so `/` and `round` in a query compute on binary fractions and `round(2.675, 2)` gives 2,67
     instead of 2,68. In the code of the script the arithmetic is exact. Possibilities: (a) accept and describe the difference for
     SQLite, (b) keep amounts in SQLite as whole numbers in the smallest unit and convert them in `sqltext`,
     (c) register our own decimal functions in the connection (requires a driver that allows it).
     This also concerns points 113 (10 decimal places) and 114.
     Since 2026-12-27 saving an expression in a column is also rounded by SQLite, so `1.005` written in a query gives 1,00,
     and the same number from a variable of the script 1,01.
10g. **The order in `update` on MySQL** (2026-12-27, from the test `TestColumnPlaces`): `update T set A = 1, B = A` gives
     in MySQL `B` equal to the new `A`, and in SQLite and PostgreSQL to the old one, as in the SQL standard. Possibilities: (a) describe
     the difference, (b) when checking a program for MySQL, report a column used after its change in the same `update`.
     Proposal: (b).
20c. **Gaps in the language that came out with working examples** (2026-12-20, for Michał to decide):
     (1) there is no function that puts a date together from a year, a month and a day, nor one for the day of the week; the example `holidays`
     gets around it with the functions `Calendar.day` and `Calendar.weekday`; (2) an empty text in a query is `NULL`, so
     `'%' || [Search] || '%'` with an empty field finds nothing and one has to write `coalesce([Search], '')`;
     (3) the statement `open [Window](…);` does not wait, so the code after it runs before the window is closed; to
     compute something again after the return, one has to write `let $id = open …;`; (4) the words of actions (`next`, `first`, …)
     cannot be the name of a function, and sform does not allow a control to be named `Action`; (5) a rule cannot query
     the database, so counters under a list require a function called by hand after every change.     (6) searching in a lookup field and `like` on SQLite do not treat Polish letters of different case as equal ("ż" does not find
     "Żywność"); (7) a computed column in the query of a grid has a type only when `cast`, `round` or
     `count` says it, otherwise the grid shows it like a text.
20d. **Password digests** (2026-12-20, Claude's proposal for Michał to decide). State: the script has the function
     `sha256(text)` (the standard library of Go, the result checked with the FIPS 180-4 vectors), added as
     a proposal so that the example `login` works; the database keeps the salt and `sha256(salt + password)`. The plan:
     (1) **no MD5 and no SHA-1**: both are broken as digests, and no fast digest is suitable for passwords;
     we add the function `md5` only when somebody else's old database has to be read, and then under a name that
     says so; (2) **passwords through a dedicated function, not through a bare digest**: `passwordHash(password): text` and
     `passwordVerify(password, stored): bool`, stored in one field as `pbkdf2-sha256$iterations$salt$digest`
     (PBKDF2-HMAC-SHA256 from RFC 8018 can be written on `crypto/hmac` and `crypto/sha256` without dependencies from outside
     the standard library; vectors from RFC 7914 §11); the salt is drawn by the function, so the script does not see it, and
     the number of iterations in the stored text lets us raise it without a migration; the comparison takes constant time
     (`crypto/subtle`); (3) **randomness and cost against the determinism of the machine**: `passwordHash` needs a source
     of randomness given from outside like `Today` (a fixed one in tests), and the cost of PBKDF2 has to be counted towards the step
     limit as a constant; (4) **failed attempts**: `fail` rolls back the transaction of the event, so today a script cannot
     save a failed attempt and refuse in the same event; locking an account after N attempts needs a decision
     (e.g. a write that survives `fail`, or a counter on the side of the host); (5) `sha256` stays as an ordinary
     function for checksums. Also to be resolved: `slogic check` does not report an `<edit>` field on
     a `datetime` column (the error comes out only when the window opens).
     **Resolved 2026-12-20** (point 20c): the seven gaps were closed by decisions 134–140 in ADR 0001. Two
     clarifications by Claude remain to be confirmed: the exception for a value saved directly in a column
     (point 135) and no notation for a window the block does not wait for (point 134).
20e. **Refreshing rules every now and then** (2026-12-20, Michał: „dodać jakąś składnię pozwalającą odświeżać
     pewne reguły również na bazie timera; nie wiem jeszcze jaka składnia” (add some syntax that allows certain rules to be
     refreshed also on the basis of a timer; I do not know yet what syntax)). The reason: after point 141 a rule
     that reads the database does not see the changes of another session until its own write or the opening of the window. Proposed notations
     (Claude): (A) an addition to a block of rules, `rules every 30s { … }`; (B) an addition to a single rule,
     `[Open] = sql(…) every 30s;`; (C) a clock event and a statement, `on timer 30s { refresh; }`. To be
     resolved together: whether the same thing refreshes grids, the smallest interval, what happens when the window is waiting
     for another window. It requires a clock on the side of sform (today there is none for a program; to be agreed with SFORM).
     **Postponed 2026-12-20** (Michał: „zgoda, odkładamy zegar” (agreed, we postpone the clock)). When it comes back, the starting point is notation B:
     `every` at a rule that reads the database; dependent rules are computed by themselves, and `every` at a rule without
     a query is an error. More important than the freshness of the view is the control of overwriting at `save` (today
     the last write wins); that matter goes first.
     The exception from point 135 was confirmed on 2026-12-20 in a form made equal with `save` (described in point 135).
     **Resolved 2026-12-20** (point 20d): decision 143 in ADR 0001. Still open: saving failed attempts
     to sign in despite `fail`, and `slogic check` for an `<edit>` field on a `datetime` column.


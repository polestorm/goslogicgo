# Names and the program directory

Source: [docs/spec.md](../docs/spec.md) chapters 2, 9 and 12 and decisions 45, 83, 85, 102, 103, 104 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| NAME-001 | Every program from `examples/` passes the check of the directory without remarks. |
| NAME-002 | A table that is not in the schema (`@Table`, the type `@Table`, a table in a query) gives `name.unknown-table`; so does a table or an alias the query does not have. A missing table gives one error, without separate errors for its columns. |
| NAME-003 | A column that no table of the query has gives `name.unknown-column`; a column without a table that is present in several tables gives `name.ambiguous-column`. A subquery sees the tables of the query it stands in; a name given with `as` is visible in `group by`, `having` and `order by`. The columns and the number of values in `insert` and the columns in `update` belong to the table of the statement. |
| NAME-004 | `@Table(…)` and `open [Window](…)` get as many values as the primary key has columns (point 103); a window without a record of a table takes no key (point 104). |
| NAME-005 | A window without a `.sform.xml` file, a function or a shared file that does not exist, and a call with a wrong number of values give an error with a stable code. |
| NAME-006 | The rules of the program directory from point 102: `start` required with more than one window, `database` required at the first use of a table or a query; also an unreadable schema file and a name in `form` other than the name of the file. `program "…" version "…";` (point 145) gives the name and the version of the program; an empty text, a composed one or a second such line is `program.name`. `runmode browser|window|server;` (point 147) says how the program wants to be shown, and without this line it is `browser`; another word or a second such line is `program.runmode`. `language en|pl;` (point 178) chooses the language of the texts of the library and the machine, and without this line it is `en`; another word or a second such line is `program.language`. Syntax errors of the files and of the schema are reported together with the rest. |
| NAME-007 | The errors of one file are ordered by place and limited as in the parser. |
| NAME-008 | With a form reader (`Options.Forms`) a name `[X]` must be a control of the form of the window or the window itself; in a file without a window it is an error (`name.unknown-control`). Without a reader the content of the forms is not checked. |
| NAME-009 | An `on` block must name an event that is reported by a control, by a kind from `[Container].kind` or by the window itself (`name.unknown-event`, `name.unknown-kind`); `grid`, `detail`, `rules in` and `before`/`after … in` require a control with rows (`name.not-a-grid`). |
| NAME-010 | A word after the dot of a control is a word of the language or an attribute of its kind (`name.unknown-property`); an assignment to an attribute requires `var` in the form file (`name.not-variable`); a name in quotes and a column of a lookup field are not reported. |
| NAME-011 | A form file rejected by the reader gives `program.form-file` with its reason. |
| NAME-012 | `login [Window];` in `app.slogic` names the sign-in window: the window must exist (`program.unknown-window`), the line stands once (`program.login`), and `Loaded.Login` gives the name; in the file of a window the line is out of place. |
| NAME-014 | The database is named in one place: a program with `connection.ini` writes `database schema "…";` without a file name, a program on SQLite names the file and has no connection file; a name in both places, a connection file with a SQLite schema, an `engine` other than in the schema and an error in the file give `program.connection`. A missing connection file in a program on a server is not an error of the check (point 159). |
| NAME-013 | `autosave` in a `form` declaration is accepted only in a window of a record of a table (`form [X] for @Table`); otherwise `name.autosave` (point 156). |
| NAME-015 | `save`, `delete`, `new`, `first`, `prior`, `next` and `last` in a window without a record of a table are the error `name.no-record`, and `@Table` without a key is `name.key-count`: the program would stop on them only when running. |
| NAME-016 | The lines of `app.slogic` stand in any order, each at most once except `library`; a second `start` is `program.start` (point 206). |

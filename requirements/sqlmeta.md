# The structure of the database

Decisions: ADR 0001 points 192 to 200.

Status: accepted

| Id | Requirement |
|---|---|
| META-001 | `library sqlmeta;` in `app.slogic` switches on the built-in functions `sqlmeta.tables`, `fields`, `indexes`, `tableExists` and `fieldExists`. Without it a call is an error that names the line. The name is taken: the line has no `from` and no version, and nothing is compiled for it. |
| META-002 | The rows of `sqlmeta` stand only in a grid and in a `for` loop, and the check knows their columns and types. Such a grid is never editable. |
| META-004 | `tables`, `fields` and `indexes` give the tables of the live database on SQLite, MySQL and PostgreSQL, also those outside the schema of the program; a type slogic does not have is null next to the type of the engine. A grid sorts, filters and pages these rows. |
| META-005 | Names are compared by the rule of the engine and never become a part of a statement. The table null gives no rows, and a missing table is `run.no-table`; `tableExists` and `fieldExists` give false in both cases. |
| META-006 | A grid whose binding, or a rule of whose rows, reads a variable of the window shows new rows after an event that sets the variable. |
| META-007 | `as $row` for an event that concerns the whole grid is `name.no-row`. |
| META-008 | `grid [Rows] for sqlmeta.rows($table);` shows the rows of any table in a grid with `columns="program"`: sorting, filters and pages work, a table without a key is shown, a value of any type does not hide the table, binary data is its size and a long text is cut to 1000 characters. The code does not read the values. A table that does not exist empties the grid and stops the event once. |

Status: withdrawn

| Id | Requirement |
|---|---|
| META-003 | `sqlmeta.rows` is `grid.not-supported` until the form library has a grid with columns known at run time. Replaced by META-008. |

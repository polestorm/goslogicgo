# The text of a query for an engine

Source: [docs/spec.md](../docs/spec.md) chapters 12 and 14, decisions 74, 88, 90, 91, 95, 112, 113 and 120 in ADR
0001, K7 and K9 in [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: accepted

| Id | Requirement |
|---|---|
| SQLT-001 | A query from `sql( … )` gives a fixed text for SQLite, MySQL and PostgreSQL: `select` with joins, grouping, sorting and a limit, `insert`, `update`, `delete`, subqueries, `exists`, `in`, `between`, `like`, `case`, `cast`, `.isEmpty` and `.isSet`, built-in functions. The same program gives the same text in every run (K9). |
| SQLT-002 | No value of the script and no text written in the query gets into the text for the database: they go as parameters, in the order of the question marks; the date `today()` and the time `current_timestamp` are parameters too, so that they mean the same as in code. A name with a quote character does not close the quotes (K7). |
| SQLT-003 | The names of tables, columns and aliases are written in the quotes of the engine, in the spelling of the declaration, whatever the spelling in the query (point 67). |
| SQLT-004 | A parameter saved directly in a column by `insert` or `update` is marked (`Param.Stored`), and when the column is a `not null` text, also `Param.EmptyText`, so that the machine saves an empty value as `save` does (point 135). |
| SQLT-005 | `cast(x as bool)` and `cast(x as date)` mean the same on every engine: a number other than zero (also a negative one) is true, and a date with a time loses the time (point 175). |
| SQLT-006 | Division by zero in a query (`/`, `div`, `mod`) gives an empty value on every engine, also when saving, and does not stop the query (point 175). |
| SQLT-007 | `substring` and `position` in a query give the same as in code on every engine, also for a start below 1, a negative count and an empty value (points 182, 183). |

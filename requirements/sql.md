# Queries

Source: [docs/spec.md](../docs/spec.md) chapter 12 and decisions 74, 88, 90, 91, 95 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| SQL-001 | Every construct in the scope of the first version (point 74), our own additions `.isEmpty` and `.isSet` (point 88) and the functions from the list (points 90, 91, 95) are read without an error. |
| SQL-002 | An SQL construct outside the scope gives the error `sql.out-of-scope` with its name. |
| SQL-003 | A mistake in a query gives one error with a place in the file; a function outside the list gives `sql.unknown-function`. |
| SQL-004 | The tree of a query gives the precedence of operations, the tables with their aliases, the values taken from the script (`$x`, `$row.Column`, `[Field]`) and our own additions. |
| SQL-005 | `update` and `delete` without `where` give the error `sql.where-required`; `where true` is accepted (point 109). |
| SQL-006 | `insert` without a list of columns gives the error `sql.columns-required`; `exists (select …)` is accepted (point 124). |
| SQL-007 | A name in quotes (`"Order"`) is, in a query, the name of a table, a column or an alias, also when it is an SQL word; a text in quotes that is not a single name gives an error with a hint about apostrophes (point 131). |

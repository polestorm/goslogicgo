# The reader of SQL scripts (`sqlimport`)

Source: decision 153 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| IMP-001 | `Convert` reads a database script written for SQLite, MySQL or PostgreSQL (`create table`, `alter table`, `create index`), also in the form given by `sqlite3 .dump`, `mysqldump` and `pg_dump`, and gives the tables in the terms of a slogic schema: columns with a type, a primary key, a foreign key, `unique`, `default` and `auto`. |
| IMP-002 | The text from `Result.Schema` is a correct schema file: the package `schema` reads it without errors. The same schema written in three flavours of SQL gives the same tables, keys and links. |
| IMP-003 | The name of a table and of a column from the script becomes a slogic name (words with a capital letter, only ASCII letters and digits, not starting with a digit); the name from the script stays in the field `Source`. |
| IMP-004 | What a slogic schema cannot hold (views, triggers, functions, procedures, types, partitions, temporary tables, binary columns, `check` conditions with a function) the reader leaves out or simplifies, and says so in `Result.Notes` with a line number; it counts the `insert` statements in `Result.Inserts` and does not execute them. |

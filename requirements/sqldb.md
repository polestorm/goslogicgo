# The connection with the database (`sqldb`)

Source: decision 139 in ADR 0001, point 2 in [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: accepted

| Id | Requirement |
|---|---|
| SQLDB-001 | `Like(pattern, text)` matches as `LIKE` does (`%` any string, `_` one character), regardless of the case of letters in every alphabet (point 139). |
| SQLDB-002 | `Create(schema, engine)` writes the statements `create table` and `create index` for SQLite, MySQL and PostgreSQL: the column types of the engine, a key assigned by the database, default values, `unique`, `check`, foreign keys as table constraints; on MySQL a `text` column in a key or an index is `VARCHAR(255)`. An unknown engine gives nothing (point 158). |
| SQLDB-003 | `Compare(database, schema, engine)` reads the schema of a live database and compares it with the schema of the program (through gosqldiffgo): it gives the number of tables of the program in the database, a list of changes with a class (`safe`, `data`, `destructive`) and a script of changes in which the changes that lose data are comments; it does not touch tables outside the schema. It executes nothing. The tool creates tables only in a database that has no table of the program, and what it does about differences is said in SQLDB-004 (point 163). |
| SQLDB-004 | A difference between the database and the schema (point 164): `Difference.Migration` writes a file of changes (a header with a fingerprint of the state of the database and of the schema, every change with an identifier, a class, a reason and statements; changes that lose data as comments), and `Migrate` executes the file after a person has corrected it, in one transaction where the engine has them, and compares again; it rejects a file for another state (`migration.stale`), and a failed statement leaves nothing behind (`migration.failed`). By default the tool does not start and writes `migration.sql` (it does not overwrite a corrected file), `-schema ignore` starts with a warning, `-schema apply` executes the changes that lose no data, and `migrate` executes the file. |
| SQLDB-005 | An executed file of changes stays in the directory `migrations/` of the program (point 165): as it was executed, under a name with the date, the time and the name of the database, with a line `-- done:` (when, how many changes out of how many). This applies to `migrate` and `-schema apply`; a run that changed nothing (a stale file, a failed statement) leaves no file. |

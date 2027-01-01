# The schema file

Source: [docs/spec.md](../docs/spec.md) chapter 13 and decisions 85–87 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| SCH-001 | Every `schema.sql` file from `examples/` is read without an error. |
| SCH-002 | The model gives the engine, the tables and columns in the order of the file, the type with its precision, `not null`, the primary key (also a composite one, in the order of the key), `auto`, `unique`, the default value, the foreign key and the native type after `native`. |
| SCH-003 | A mistake gives an error with a stable code from the group `schema.`; a file without `schema for …;` at the start, an unknown engine, an unknown type, a repeated name, a second key, a foreign key to nowhere and `auto` outside a whole `int` key are separate codes. |
| SCH-004 | An error in one column does not lose the next columns, and an error in one table does not lose the next tables. |
| SCH-005 | The error limit works as in slogic files: 20, changeable, with an entry about exceeding it. |
| SCH-006 | A foreign key takes `on delete cascade`, `set null` and `restrict` and gives them in the model; `on update` is rejected, and `set null` on a column that cannot be empty gives `schema.on-delete` (point 126). |
| SCH-007 | The file takes `check ( … )` at a column and in a table, with a simple condition (comparisons of columns and values, `and`, `or`, `not`, `in`, `between`, `is null`), a name after `constraint` before a key, `unique`, a foreign key and `check`, and `create [unique] index Name on Table (columns)`; the model gives the conditions and the indexes, and a SQLite database created from the schema enforces them. A function, an arithmetic operation or an unknown column in a condition is an error with a code (point 149). |
| SCH-008 | `docs/grammar.ebnf` describes the notation of the schema file too and says the same as the parser, tested like SYN-013; names, keys and the sizes of `decimal` are outside the grammar (point 203). |

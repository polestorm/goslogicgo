# Changelog

Versions follow semantic versioning. In 0.x the API may change; an incompatible change needs a decision record in
`docs/adr/`. Release tags will be signed from the first one on.

## Unreleased

- 2026-12-20: repository layout of the go*go family (requirements with the coverage test, CI) and package
  `syntax`: the lexer and the parser of slogic files, error codes in [docs/errors.md](errors.md), the command
  `slogic check`. The parser checks the shape of a file only: no names, no types, and `sql( … )` is kept as text.
- 2026-12-20: the contents of `sql( … )` are parsed (select, insert, update, delete within the scope of decision 74,
  `.isEmpty` and `.isSet` on columns, the fixed list of functions); constructs outside the scope are reported by
  name. New package `schema` reads the schema file. `slogic check` accepts `.sql` files. Names of tables and
  columns are not checked against the schema yet.
- 2026-12-20: new package `check` and `slogic check DIR`: a program directory is checked as a whole. Tables and
  columns of queries, `@Table`, the number of key values, windows, functions and the rules for `app.slogic` are
  compared with the schema file and the files of the directory. The example forms follow the new sform layout
  (`caption` instead of `label`, groups instead of `<fields>`).
- 2026-12-20: decisions 111 to 124 on numbers, empty values, windows, lookups, grids and queries. In `sql( … )`
  `insert` must list its columns (`sql.columns-required`), `exists (select …)` is accepted, and `div` and `mod`
  join the functions. The example grids leave out `source` on lookup columns (gosformgo `515555f`).
- 2026-12-20: decisions 125 to 131. The schema file accepts `on delete cascade`, `set null` and `restrict`
  (`schema.on-delete`). A name in double quotes is a name of data everywhere: `$row."Count"` after a dot,
  `select "Order"` in `sql( … )`, `create table "Order"` in the schema file.
- 2026-12-20: control names. New package `form` holds what the compiler knows about a form; `check.Options.Forms`
  takes a reader of form files, and `check.Program` then compares controls, events, kinds, properties and `var`
  with them (`name.unknown-control`, `name.unknown-event`, `name.unknown-kind`, `name.not-a-grid`,
  `name.unknown-property`, `name.not-variable`, `program.form-file`). Package `sformbind` reads sform files; it
  is built with the tag `sform` until gosformgo has a release.
- 2026-12-20: types. `check.Program` checks the types of expressions, assignments and conditions, variables and
  their scope, columns after a dot, the results of functions and windows, rules (one for a property, no circles,
  no queries) and a block that changes data and then waits for a window. New codes `type.*`, `rule.*`,
  `run.write-before-window`, `name.unknown-variable`, `name.duplicate-variable`, `name.no-link`. A value whose
  type is not known gives no error.
- 2026-12-20: form attributes and warnings. The form model carries the literal attributes of controls, and
  `check.Program` uses them: `grid.read-only`, `name.source-mismatch`, `name.no-list`, `rule.not-readonly`, and
  the type of a number field from `decimals`. `Problem.Warning` marks a warning: `warn.idle-button` and
  `warn.spelling`. Warnings do not change the exit code of `slogic check`.

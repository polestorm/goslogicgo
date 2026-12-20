# Error codes

Every problem is reported with a stable code, an English message and the place in the file (`line:col`, counted
in characters). A code never changes its meaning, so a program may translate messages by code. The codes below are
those of package `syntax`; later stages (names and types, queries) will add their own groups.

| Code | Meaning |
|---|---|
| `syntax.not-slogic` | The file does not start with `form`, `function`, `database` or `start`. It is the only error reported for such a file. |
| `syntax.too-many-errors` | The error limit (20 unless changed) was reached; reading stopped. |
| `syntax.bad-char` | A character that cannot start any token, a lone `$` or `@`, or bytes that are not UTF-8. |
| `syntax.unterminated` | A text, a `/* … */` comment or an `sql( … )` without its end. |
| `syntax.unexpected` | A token other than the one the grammar needs here; the message names both. |
| `syntax.dollar` | A variable name written without `$`. |
| `syntax.bare-name` | A bare name where a value is needed; the message shows the three ways to write it (`$x`, `[x]`, `@x`). |
| `syntax.single-quote` | A text in single quotes outside `sql( … )`. |
| `syntax.sql-verb` | `sql( … )` that does not start with `select`, `insert`, `update` or `delete`. |
| `syntax.unknown-type` | A type name outside the fixed list. |
| `syntax.unknown-action` | `before` or `after` with a word that is not a data action. |
| `syntax.misplaced` | A declaration that does not belong in this kind of file, or a second `form` line. |
| `syntax.outside-block` | A command at the top level of a file. |
| `syntax.rule-not-assignment` | Something other than an assignment inside `rules { … }`. |
| `syntax.else-required` | A conditional expression without `else`. |
| `syntax.as-needs-block` | `new [Window] as $name` without the block that uses the name. |
| `syntax.let-needs-value` | `let` without an initial value. |
| `syntax.not-statement` | An expression whose value is not used. |
| `syntax.bad-target` | An assignment to something that cannot hold a value. |
| `syntax.too-deep` | Nesting deeper than 100 levels, or more than 5000 operations in one chain. |

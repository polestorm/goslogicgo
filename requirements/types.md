# Types, variables and rules

Source: [docs/spec.md](../docs/spec.md) chapters 5–11 and 14 and decisions 54, 58, 61, 68, 105, 111, 112, 116, 127,
131, 132 and 133 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| TYPE-001 | The type check reports only what it is sure of: correct programs (the examples among them) give no remarks, and a value of an unknown type (a field without a form reader, a window without a database) gives no error. |
| TYPE-002 | A text and a number do not mix, and a decimal number does not go into a place of the type `int` (`type.mismatch`, `type.narrowing`); `int` next to `decimal` becomes `decimal`, and `/` always gives `decimal`. This applies to assignments, operations, comparisons, arguments and results of functions, branches of `if` and the message of `fail`. |
| TYPE-003 | The condition of `if` and `while` is a logical value (`type.condition`); `let $x = null;` needs a type (`type.null-needs-type`). |
| TYPE-004 | A variable must be declared in the scope where it is used, also inside a query (`name.unknown-variable`), and must not be declared twice in one block (`name.duplicate-variable`). |
| TYPE-005 | A column after a dot must exist: in the record of the window, a row of a grid, a row of a query, a row from `@Table(…)`, the record a lookup field points to and the window named by an `as` block (`name.unknown-column`, `name.unknown-control`); a word of the language on a row gives `name.unknown-property` with a hint about quotes. A `detail` grid requires one foreign key to the table of the window, or `by` (`name.no-link`). |
| TYPE-006 | A function with a result type ends every path with `return value;`, and a function without a type gives back no value (`type.return`); all the `close value;` of a window have the same type (`type.close`), and the result of the window has that type for the one who opens it. |
| TYPE-007 | Rules: one for a property (`rule.duplicate`), no statement for the same property (`rule.assigned`), no circular dependencies (`rule.cycle`), no change of the database, no question and no opening of a window (`rule.query`); a rule may read the database. A block that has changed data does not wait afterwards for the result of a window, also through a function and in a loop (`run.write-before-window`). |
| TYPE-008 | A grid whose form lets rows be changed (`editable`, `insertable`, `deletable` equal to `true`), while its query joins tables or does not return the primary key, gives `grid.read-only` (point 119). |
| TYPE-009 | A lookup field: a `source` that points to a table other than the foreign key gives `name.source-mismatch`, a `source` outside the schema `name.unknown-table`, and a column without a foreign key and without `source` gives `name.no-list` (point 117). |
| TYPE-010 | A rule on the value of a field or a column that the user can change gives `rule.not-readonly` (point 58); a field in a disabled container and a `readonly` column are fine. A number field with `decimals="0"` is of the type `int`, with another `decimals` of the type `decimal`. |
| TYPE-011 | A value put in by `insert` and `update` fits the type of the column by the same rules as an assignment (`type.mismatch`, `type.narrowing`); a text put into a date column is checked by the database. |
| TYPE-012 | `ask` gives a logical value; in a rule it gives `rule.query`, and after a change of data in the same block `run.write-before-window`, just like waiting for a window (point 146). |
| TYPE-020 | `login key as name;` takes a key `int` or `text` and a name `text`; all the `login` of a program give a key of the same type, and `user.id` has that type; `user.name` is `text`, `user.isEmpty` and `user.isSet` are `bool`; `user.id` in a program without `login` is `type.no-login`, and `login` or `logout` in a function is `type.logout`. |
| TYPE-021 | `fill` takes as its target a row, a group or a panel, or a window, and as its source a row. Without `matching` the source is `sql(select …)` with a list of columns (without `*`), and every column has a name and a field of a matching type in the target; otherwise `type.fill` or `type.mismatch` (point 71). |
| TYPE-022 | `div` and `mod` take only whole numbers: a decimal argument is a type error in code and in `sql( … )` (point 175). |
| TYPE-023 | A row cannot be taken by its number: `[Lines][0]`, read or set, also on the result of a query, is `type.row-number`, so the check stops it and not the running program (point 179). |
| TYPE-024 | A grid filled from a variable and `detail … of [Grid]`, which the machine does not run yet, are `grid.not-supported` in the check (point 180). |
| TYPE-025 | `.old` and `.changed` work on a field of the record of the window and on a column of that record; on another field, a variable or a row of a grid they are `name.unknown-property`, and they cannot be set (point 181). |
| TYPE-026 | What the machine cannot run does not pass the check: a window over a query or a variable (`name.no-record`), rows of a grid without a source (`name.not-a-grid`), a loop over rows or controls kept in a variable, a value put into `@Table(key).Name` or `[Lookup].Name`, another record put in place of the record of the window (`type.mismatch`), `.count` and `.value` of a plain value (`name.unknown-property`), the name of the window used as a value or with a property, a column in quotes of a control that points to no record (`type.mismatch`), a property that no control of the form has (`name.unknown-property`) (point 181). |
| TYPE-027 | A counting loop takes whole numbers; its variable cannot be changed (`type.mismatch`) and `step 0` is `type.step`. A statement right after `break` or `continue` gives `warn.unreachable` (points 184, 185). |
| TYPE-028 | The elements of an array have one simple type, checked in `list`, `add`, `$a[1] = …`, parameters and results; an array is never null, and it does not go into a field, a text, a comparison or a query (`type.mismatch`) (points 186, 189, 191). |
| TYPE-029 | A constant number of an element below 1 is `type.index`; an empty array without a type is `type.null-needs-type` (points 188, 191). |
| TYPE-030 | `docs/types.rules` gives the types of values, variables, operators, `if` and blocks of the simple types as rules, and says the same as the check: about every operator with every pair of types and about programs made up at random. `docs/types.md` is made from this file (point 204). |
| TYPE-031 | A `date` and a `datetime` in `??` or in the branches of a conditional expression give a `datetime` (point 204). |

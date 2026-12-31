# Syntax

Source: [docs/spec.md](../docs/spec.md) and the decisions in [ADR 0001](../docs/adr/0001-scope-and-language.md).

Status: accepted

| Id | Requirement |
|---|---|
| SYN-001 | Every `.slogic` file from `examples/` is read without an error. |
| SYN-002 | A mistake in the notation gives an error with a stable code that names its kind (e.g. a variable without `$`, a text in apostrophes outside `sql( … )`, `let` without a value). |
| SYN-003 | One wrong statement gives one error; reading goes on from the next statement (ADR 0002 point 4). |
| SYN-004 | A file that does not start like a slogic file (`form`, `function`, `database`, `start`) is rejected with one error, whatever its length. |
| SYN-005 | At most 20 errors are reported for a file; the number can be changed in the call; after the limit the last entry says that there are more errors. |
| SYN-006 | The syntax tree gives the bindings of the window, the names given with `as`, the precedence of operations, the insertions in strings and the content of `sql( … )` together with the values taken from the script. |
| SYN-007 | The case of letters in the words of the language does not matter (ADR 0001 point 67). |
| SYN-008 | After a dot a name in quotes (`$row."Count"`) is accepted and marked in the tree as a name of data (point 131). |
| SYN-009 | A word of the language used as the name of a function gives a message that says so directly (point 140). |
| SYN-010 | The question `ask "…"` is an expression with the options `answers yesno\|okcancel`, `yes "…"`, `no "…"` and `skip` in any order; the question and the texts of the answers are texts in quotes, and `ask "…";` alone, without using the result, is an error (point 146). |
| SYN-011 | In `sql( … )` two minus signs next to each other give the error `syntax.sql-comment` (there are no SQL comments, point 25) and the rest of the line gives no further errors; outside a query they are two minus signs. |
| SYN-012 | The words `to`, `step`, `break`, `continue` and `add` are not reserved: a function may have such a name, and `add (1) to $a;` is told apart from the call `add(1);`. `break` and `continue` outside a loop are `syntax.outside-loop` (points 184, 185, 189). |
| SYN-013 | `docs/grammar.ebnf` describes the notation of a `.slogic` file, queries included, and says the same as the parser: about every example, every text of the tests, programs made up from the grammar and all of these with one token changed. What the notation cannot say (a loop around `break`, options once each, the target of an assignment) is written next to the rule. `docs/grammar.md` and its diagrams are made from this file (point 202). |

# Warnings

Source: decisions 67 and 121 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| WARN-001 | A button without `type`, without `result` and without a `click` handler (also a collective one) gives the warning `warn.idle-button`. A warning has `Problem.Warning`, does not count towards the error limit and does not change the exit code of `slogic check`. |
| WARN-002 | The name of a table, a column, a control, a function or a variable written in another case of letters than in the declaration gives the warning `warn.spelling` with the spelling of the declaration. |

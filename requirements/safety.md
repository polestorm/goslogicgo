# Safety

Status: accepted

| Id | Requirement |
|---|---|
| SAFE-001 | The module has no dependencies other than released tags of modules of the family: `gosformgo`, `gosqldiffgo`, `godecimalgo`; database drivers are not a dependency of the module (ADR 0002 points 2 and 3). |
| SAFE-002 | The packages of the library do not import `os`, `net`, `os/exec`, `syscall`, `unsafe`, `plugin` or cgo (ADR 0002 point 6). |
| SAFE-003 | Any input ends with a tree and a list of errors: without a panic and without exhausting the stack. The limits are counted in levels of nesting and in the length of a chain of operations, not in time (ADR 0002 point 5). |
| SAFE-004 | A program accepted by the check does not break the invariants of the machine: an event ends without an error, with a message for the user or with an error that has a code and a place in the script, never with `run.internal`. |

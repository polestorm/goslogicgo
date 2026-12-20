# Code provenance

`goslogicgo` is written from scratch. This file says what we may use and what we may not.

## Sources we write from

- the language decisions in [docs/adr/](adr/) and the specification [docs/spec.md](spec.md): slogic is our own
  design, so its grammar has no outside source;
- the Go standard library, used as documented;
- for the later SQL stage: the published SQL standard texts and the public documentation of SQLite, MariaDB/MySQL
  and PostgreSQL;
- `gosformgo` through its public API and its command-line tool (`sform check`, `sform vocabulary`).

## What we do not read

Source code of other scripting-language implementations, SQL parsers and query builders. They may be run as black
boxes. No such tool was used or run for the parser.

## Data by other authors

None.

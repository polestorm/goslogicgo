# Code provenance

`goslogicgo` is written from scratch. This file says what we may use and what we may not.

## Sources we write from

- the language decisions in [docs/adr/](adr/) and the specification [docs/spec.md](spec.md): slogic is our own
  design, so its grammar has no outside source;
- the Go standard library, used as documented;
- for the later SQL stage: the published SQL standard texts and the public documentation of SQLite, MariaDB/MySQL
  and PostgreSQL;
- `gosformgo` through its public API and its command-line tool (`sform check`, `sform vocabulary`).

- `gobarcodego` through its public API, for the library `barcode`. Its tests run zbarimg (ZBar) and dmtxread (libdmtx) as
  black boxes.

## What we do not read

Source code of other scripting-language implementations, SQL parsers and query builders. They may be run as black
boxes. No such tool was used or run for the parser.

## Data by other authors

The tests of package `sqlimport` read the schema scripts of two sample databases, kept in `sqlimport/testdata`
with their licences; the `README.md` next to each gives the source, the commit and the checksums:

- Chinook Database, Copyright (c) 2008-2024 Luis Rocha, MIT License;
- Sakila Sample Database, Copyright (c) 2006, MySQL AB (BSD License), in the ports of jOOQ, Copyright (c) 2021,
  jOOQ Object Oriented Querying (BSD 2-Clause License).

They are input for the reader, nothing is copied from them into the code.

# 0002 Readiness criteria

Status: **accepted** · 2026-12-20. Claude proposed the table of criteria, and Michał accepted it after corrections to K2, K7
and K8 (decisions 4, 5 and 7 below).

## Context

The language is described in [`../spec.md`](../spec.md) and checked on paper with the examples in `examples/`. Before
any code is written, we have to settle how we will know that version 0.1.0 is ready. The model for the table: `gozipgo`. slogic has
no reference compiler (ADR 0001 point 13), so correctness rests on the specification, the examples
and a comparison of results with databases run as black boxes.

## Criteria

| # | Criterion | Where it is measured | ROADIE |
|---|---|---|---|
| K1 | Inventory of the language: every rule of the specification has a requirement and a test, including a test of rejection; nothing is accepted silently | `TestSpecInventory` | I |
| K2 | Diagnostics: every error and every warning from chapter 15 of the specification has a stable code, a test with the exact place in the file and a message in English; the compiler reports at most 20 errors for a file (the limit can be changed when compiling), one for a statement, and rejects a file that does not start like slogic with one message | `TestDiagnostics`, `TestErrorLimit`, `TestForeignFile` | R |
| K3 | Examples: all the programs from `examples/` compile without errors and without warnings; each has a scenario (events → the expected state of the window and the database) that passes | `TestExamples` | R |
| K4 | Agreement of engines: every SQL construct in the scope and every built-in function gives the same result in slogic, SQLite, MariaDB and PostgreSQL; every difference is described in `docs/differences.md` | `tools/compare` (a separate module, databases as black boxes) | R |
| K5 | Every requirement from `requirements/` has a test; the public API agrees with a stored golden copy | `TestRequirementsCovered`, `TestAPISnapshot` | R |
| K6 | Fuzzing ≥ 24 core hours for every fuzzer without a panic; a program accepted by the compiler does not break the invariants of the machine | `FuzzParse`, `FuzzSQL`, `FuzzCompile`, `FuzzRun` | I |
| K7 | Safety: the limit of steps and memory for one run is counted, never measured by a clock, so a script stops in the same place on every machine; a value from a script never gets into the text of a query, only into the parameters; a script has no access to files or the network, and its only ways out to the world are the form and the database | `TestLimits`, `TestNoSplicedValues`, `TestNoIOImports` | I, D |
| K8 | Performance: the time to handle an event without queries, the time to compile the example `invoices`, the time to reach the step limit and the memory of one window are measured on a named reference machine and recorded with a date and a commit; handling an event without queries ≤ 50 ms; the other thresholds after the first measurement, and a result more than two times worse than the recorded one stops the release | `tools/bench` | E |
| K9 | Repeatability: the same script and schema give the same result of compilation and the same text of queries in 10 runs and on every system in CI | `TestDeterministic`, `TestGolden` | D |
| K10 | A consumer: the example `invoices` works from beginning to end in a browser on a released, signed tag of `gosformgo`, on each of the three engines | a scenario in `tools/e2e` | O |
| K11 | The evidence package: requirements → tests → the result of the last run, the table K1–K11 with the source of every number | `tools/evidence` | R |

## Accompanying decisions

1. **[U] No table comparing us with competitors** (Michał, 2026-12-20). There is no similar language in Go with which measuring time or size
   would make sense. The README shows the differences from other approaches in a table of features without numbers (the common rule of 2026-12-07).
2. **[U] Database drivers are not a dependency of the module** (Michał, 2026-12-20). The kernel and the database binding use `database/sql` from the standard
   library. The driver is chosen and linked by the program that runs slogic. The drivers needed for the comparing
   tests are in separate modules in `tools/`. Thanks to this the main module depends only on `gosformgo`. Since 2026-12-23 also on `gosqldiffgo`
   (a released tag of the family, ADR 0001 point 163).
3. **[U] The dependency on `gosformgo`** (Michał, 2026-12-20) only from its released, signed tag. Until then local work goes through
   `go.work`, and K10 waits for the release of sform. **Done 2026-12-30** with gosformgo v0.1.0; the build tag `sform` is gone.
   **[P]** The module also requires `gomdgo` and `gomermaidgo` (released, signed tags): only the command `cmd/slogic` uses them, to
   draw the notes of a program. The library packages do not import them (`TestImports`).

4. **[U] The number of reported errors is limited** (Michał, 2026-12-20, after the question what the compiler will do
   with a long file in Pascal, C++ or XML). By default at most 20 errors for a file, then the message "too many
   errors, the first 20 are shown". The limit can be given when compiling (e.g. 2 or 100). After an error the compiler
   skips the rest of the statement and resumes from the next semicolon or brace, so one error does not give a cascade.
   A file that does not start with `form [Name] …;` or with a function declaration gets one error "this does not
   look like a slogic file" and is not read further. The limit does not apply to warnings. The time of compilation is
   limited also for meaningless input (K7).

5. **[U] No behaviour of a program depends on a clock** (Michał, 2026-12-20: „limitowanie czasem nie da
   determinizmu, bo zegary chodzą różnie w różnych komputerach” (limiting by time will not give determinism, because
   clocks run differently in different computers)). The machine counts the steps executed and the memory used.
   When the limit is exceeded, it stops the run with a stable error and rolls back the transaction. An endless loop ends
   on every computer after the same number of steps. Time is only a measurement (K8), never a condition.
   An exception outside our control: the time a query spends in the database is limited by the database or the driver. The script
   then gets an ordinary query error.
6. **What `TestNoIOImports` means.** The packages of the kernel (the compiler and the machine) must not import the Go packages `os`
   (files, processes, environment variables) or `net` (network). The test checks this mechanically and is the proof that
   a script has no way to reach files or the network other than through the bindings of the form and the database (ADR 0001
   point 12). The model: `gozipgo`.

7. **[U] K8 is a safeguard for the release, not a goal of optimisation and not a part of how a program works**
   (Michał, 2026-12-20). We do the measurement, before a release, on the reference machine. It serves to detect that something
   got broken (a window reacts with a noticeable delay, a change in the compiler slowed everything down), and to
   fix it before the release. The measurement has no influence on what a program does at the user's: on a slower
   computer the program works more slowly but gives the same result. Determinism is ensured by K7 and K9, not by K8.
   The threshold of 50 ms is the limit below which a reaction feels immediate. Numbers without a measurement
   (the earlier 1 ms and 100 ms) were removed.

8. **[U] An early v0.1.0, and the full K1–K11 before QMS is deployed at a client** (Michał, 2026-12-28: „A”). For v0.1.0 we need:
   fuzzing (K6), safety (K7), repeatability (K9) and a working CI on three systems. The other criteria still hold,
   but as a condition for deploying QMS.Studio at a client, not for the first tag. The README of the release says what is missing. The reason: QMS needs
   exact versions already while it is being built, and will probably force changes in the language, so the inventory of rules and the evidence package would have to be made twice.
   **CI** is turned off (a setting on GitHub) as long as the repositories are private. We turn it on when they are made public, and the tag
   is created after it passes. We make sform and slogic public after completing the README (without comparisons: these are specialised
   libraries), checking the Apache 2.0 licence and after fuzzing (Michał, 2026-12-28).
   Rejected: the complete set of criteria before the first release. K10 (an example on a released `gosformgo`) requires its tag, which
   is created earlier anyway.

## Consequences

- K4 requires working MariaDB and PostgreSQL databases in CI (container services) and locally. SQLite is enough for
  most of the tests.
- K10 depends on whether sform will give an entry point for a program that is not a Go struct (ADR 0001 point 99).

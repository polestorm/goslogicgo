# Test log

For every release: its date and commit, every fuzzing campaign on its code and every run of the test corpora.
Entries are appended, never corrected; a later finding about an earlier entry is a new entry that points back.
The dated measurements are in [docs/testing.md](testing.md).

| Release | Date | Commit | Fuzzing of its code | Modules of the family |
|---|---|---|---|---|
| v0.2.0 | 2026-12-31 | the tag `v0.2.0` | `FuzzRun`, `FuzzCompile`, `FuzzParse` and `FuzzSQL` 24 core hours each on f9b5621 without a finding; the code of the other three fuzzers is that of v0.1.0; 652 core hours in all, see below | the same as v0.1.0 |
| v0.1.0 | 2026-12-30 | the tag `v0.1.0` | each of the seven fuzzers at least 24 core hours without a finding; 556 core hours in all, see below | godecimalgo v0.1.1, gosformgo v0.1.0, gosqldiffgo v0.1.1, gomdgo v0.2.1, gomermaidgo v0.3.3 |

## Fuzzing

How fuzzing time is counted: core-hours per fuzzer (wall-clock time × processes, each process on a core of its
own); on stations with slower cores only the fast ones count; on the Synology server time is counted by the clock.
Only binaries built with coverage instrumentation count.

### Before the first release: 2026-12-28 and 2026-12-29

Stations: M5 Pro (darwin/arm64, Apple M5 Pro) and M6 (darwin/arm64, Apple M6), Go 1.26.6. Binaries were built on the station
with `-fuzz`; every log starts with `gathering baseline coverage`. A number in the last column points to the list below; a
fuzzer stops at its first finding.

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzParse` (`syntax`) | 5b9746e | M5 Pro | 2026-12-28 12:26 – 20:26 | 8.0 h | 3 | 24 | 4083.3 million | 1433 | none |
| `FuzzSQL` (`sqltext`) | 5b9746e | M5 Pro | 2026-12-28 12:26 – 20:26 | 8.0 h | 3 | 24 | 2821.9 million | 2166 | none |
| `FuzzCompile` (`check`) | 5b9746e | M5 Pro | 2026-12-28 12:26 – 12:28 | 132 s | 3 | 0.1 | 1.8 million | 319 | 1 |
| `FuzzRun` (`run`) | 5b9746e | M5 Pro | 2026-12-28 12:26 – 12:59 | 0.6 h | 3 | 1.7 | 94.2 million | 1134 | 2 |
| `FuzzCompile` (`check`) | 3dcdf25 | M6 | 2026-12-28 14:25 – 22:25 | 8.0 h | 3 | 24 | 602.6 million | 1799 | none |
| `FuzzRun` (`run`) | 3dcdf25 | M6 | 2026-12-28 14:25 – 16:09 | 1.7 h | 3 | 5.2 | 329.3 million | 1613 | 3 |
| `FuzzParse` (`connection`) | 5b9746e | M5 Pro | 2026-12-28 20:26 – 2026-12-29 02:26 | 6.0 h | 4 | 24 | 4978.5 million | 554 | none |
| `FuzzParse` (`schema`) | 5b9746e | M5 Pro | 2026-12-28 20:26 – 2026-12-29 02:26 | 6.0 h | 4 | 24 | 3849.2 million | 1177 | none |
| `FuzzConvert` (`sqlimport`) | 5b9746e | M5 Pro | 2026-12-28 20:26 – 20:32 | 398 s | 4 | 0.4 | 12.8 million | 1254 | 4 |
| `FuzzCompile` (`check`) | e76c246 | M6 | 2026-12-28 22:25 – 2026-12-29 06:25 | 8.0 h | 3 | 24 | 564.6 million | 1805 | none |
| `FuzzRun` (`run`) | e76c246 | M6 | 2026-12-28 22:25 – 2026-12-29 02:59 | 4.6 h | 3 | 13.7 | 868.9 million | 1842 | 5 |
| `FuzzCompile` (`check`) | 000ed60 | M6 | 2026-12-29 06:25 – 14:25 | 8.0 h | 3 | 24 | 528.1 million | 1811 | none |
| `FuzzRun` (`run`) | 000ed60 | M6 | 2026-12-29 06:25 – 14:25 | 8.0 h | 3 | 24 | 1496.1 million | 1954 | none |
| `FuzzConvert` (`sqlimport`) | ec56ff4 | M5 Pro | 2026-12-29 06:26 – 06:48 | 0.4 h | 4 | 1.5 | 73.2 million | 2341 | 6 |
| `FuzzConvert` (`sqlimport`) | adea1de | M5 Pro | 2026-12-29 07:02 – 07:12 | 628 s | 12 | 2.1 | 76.5 million | 2521 | 7 |
| `FuzzConvert` (`sqlimport`) | ee96142 | M5 Pro | 2026-12-29 07:20 – 07:24 | 218 s | 12 | 0.7 | 22.2 million | 1762 | 8 |
| `FuzzConvert` (`sqlimport`) | b837758 | M5 Pro | 2026-12-29 07:29 – 09:29 | 2.0 h | 12 | 24 | 1637.1 million | 3513 | none |
| `FuzzCompile` (`check`) | e348731 | M5 Pro | 2026-12-29 11:37 – 15:37 | 4.0 h | 6 | 24 | 435.2 million | 1719 | none |
| `FuzzRun` (`run`) | e348731 | M5 Pro | 2026-12-29 11:37 – 15:37 | 4.0 h | 6 | 24 | 1255.2 million | 1973 | none |
| `FuzzParse` (`syntax`) | faaeade | M5 Pro | 2026-12-29 15:37 – 19:37 | 4.0 h | 6 | 24 | 3809.9 million | 1449 | none |
| `FuzzCompile` (`check`) | faaeade | M5 Pro | 2026-12-29 15:37 – 19:37 | 4.0 h | 6 | 24 | 429.6 million | 1776 | none |

The findings. All are fixed, and every input is a seed in `testdata/fuzz` of its package:

1. The list of problems could grow past its limit of 20 when the parser had reached it first. Fixed in b393a25, seed
   `c54e866b15845671`.
2. The check let a rule set a whole row (`set [A][0]`), and the machine stopped without a line number. Fixed in 3dcdf25,
   seed `c6ec151648c6e5a1`.
3. The check let through a column of a field that holds no record (`let $A = [A].[A][0]`), and the machine stopped without a
   line number. Fixed in e76c246, seed `4ee1c02a130da19e`.
4. `sqlimport` wrote a default value with a line break, which the schema file does not take. Fixed in ec56ff4, seed
   `c4e6261e70980925`.
5. The check let through a number that the machine cannot hold (`let $total = 10000000000000000000`); `create` stopped, and the
   next event asked for a variable that did not exist. Fixed in 000ed60, seed `ab2161e726cc3df1`.
6. `sqlimport` wrote precisions, scales and lengths that the schema file does not take. Fixed in adea1de, seed
   `de50fb315febd1ec`.
7. `sqlimport` wrote default numbers such as `0.` and `.5`, which the schema file does not read. Fixed in ee96142, seed
   `1d5e220af8915008`.
8. `sqlimport` mixed up names that differ only in the case of letters outside ASCII. Fixed in b837758, seed
   `0531901bb4d8376d`.

Together 385 core hours; the longest run without a break took 8 hours. Each of the seven fuzzers has at least 24 core hours
without a finding. The commit of its latest clean run: `FuzzParse` of `syntax` and `FuzzCompile` faaeade, `FuzzRun` e348731,
`FuzzConvert` b837758, `FuzzSQL` and `FuzzParse` of `schema` and `connection` 5b9746e. Between those commits and faaeade the
code of the tested packages themselves (`run`, `sqlimport`, `sqltext`, `schema`, `connection`) did not change. What did
change: `syntax`, which all of them but `connection` use, and for `FuzzRun` also `check` (the line `language` in
`app.slogic`), and godecimalgo from v0.1.0 to v0.1.1, which the run of `FuzzRun` on e348731 already has.

### Before the first release: 2026-12-29 to 2026-12-30, after decisions 179 to 181

The same two stations, Go 1.26.6, binaries built on the station with `-fuzz`. Since 718af44 `FuzzRun` has a stricter rule: a program
that the check accepts must not end with `run.not-supported` either. The numbers of the findings go on from the list above.

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`check`) | 58fd709 | M5 Pro | 2026-12-29 22:34 – 2026-12-30 00:34 | 2.0 h | 12 | 24 | 436.3 million | 1647 | none |
| `FuzzRun` (`run`) | 718af44 | M6 | 2026-12-29 22:51 – 23:22 | 0.5 h | 6 | 3.1 | 199.5 million | 1413 | 9 |
| `FuzzRun` (`run`) | 4b69f0d | M6 | 2026-12-29 23:29 – 2026-12-30 02:43 | 3.2 h | 3 | 9.7 | 609.3 million | 1819 | 10 |
| `FuzzCompile` (`check`) | 4b69f0d | M6 | 2026-12-29 23:29 – 2026-12-30 02:50 | 3.3 h | 3 | 10 | 225.1 million | 1486 | none, stopped by hand |
| `FuzzRun` (`run`) | cfc7ff1 | M6 | 2026-12-30 02:50 – 07:29 | 4.6 h | 3 | 13.9 | 873.6 million | 1902 | 11 |
| `FuzzCompile` (`check`) | cfc7ff1 | M6 | 2026-12-30 02:50 – 07:38 | 4.8 h | 3 | 14.4 | 311.8 million | 1658 | none, stopped by hand |
| `FuzzRun` (`run`) | 53392dd | M6 | 2026-12-30 07:38 – 15:38 | 8.0 h | 3 | 24 | 1478.6 million | 2113 | none |
| `FuzzCompile` (`check`) | 53392dd | M6 | 2026-12-30 07:38 – 15:38 | 8.0 h | 3 | 24 | 526.0 million | 1703 | none |
| `FuzzRun` (`run`) | 4f9b780 | M5 Pro | 2026-12-30 12:40 – 16:40 | 4.0 h | 6 | 24 | 1221.2 million | 2140 | none |
| `FuzzCompile` (`check`) | 4f9b780 | M5 Pro | 2026-12-30 12:40 – 16:40 | 4.0 h | 6 | 24 | 423.8 million | 1899 | none |

9. The check let through a column of a property of a control (`[Name].Name.A`), and the machine stopped with `run.not-supported`.
   Fixed in 4b69f0d, seed `9d803e5f52abc252`.
10. The check let through a property of the window itself (`[W].X`). Fixed in cfc7ff1, seed `58f3bbf12e92de34`.
11. `.isEmpty` on the record of the window (`$rec.isEmpty`) stopped with `run.internal`. Fixed in 53392dd, seed `1f5518b3f9f60fa8`.
    Since then `TestCheckAgreesWithMachine` writes names and words in every place of a statement and runs what the check accepts;
    it found more of the same kind, fixed in the same commit.

Together 171 core hours, with the campaigns above 556; the longest run without a break took 8 hours. The code of `syntax`, `schema`,
`connection` and `sqltext` is that of faaeade, and of `sqlimport` that of b837758 (compared token by token without comments), so their
runs above still hold. `FuzzRun` and `FuzzCompile` ran on 4f9b780, the first commit on the released gosformgo v0.1.0; later commits
change only tests, documents, CI and sample data. Family modules: godecimalgo v0.1.1, gosformgo v0.1.0, gosqldiffgo v0.1.1, gomdgo v0.2.1,
gomermaidgo v0.3.3.

### For the version after v0.1.0: 2026-12-30 to 2026-12-31, decisions 182 to 191

Text functions, the counting loop, `break`, `continue` and arrays. M6 used Go 1.27.5 and M5 Pro Go 1.26.6 (read from the binaries),
built on the station with `-fuzz`.

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core hours | Executions | New inputs | Findings |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzRun` (`run`) | f9b5621 | M6 | 2026-12-30 19:34 – 2026-12-31 03:34 | 8.0 h | 3 | 24 | 1399.0 million | 2129 | none |
| `FuzzCompile` (`check`) | f9b5621 | M6 | 2026-12-30 19:34 – 2026-12-31 03:34 | 8.0 h | 3 | 24 | 520.9 million | 1806 | none |
| `FuzzParse` (`syntax`) | f9b5621 | M5 Pro | 2026-12-31 04:40 – 08:40 | 4.0 h | 6 | 24 | 3703.9 million | 1533 | none |
| `FuzzSQL` (`sqltext`) | f9b5621 | M5 Pro | 2026-12-31 04:40 – 08:40 | 4.0 h | 6 | 24 | 2473.4 million | 2260 | none |

Together 96 core hours, with the campaigns above 652. `schema`, `connection`, `sqlimport` and `go.mod` are unchanged since v0.1.0, so
the runs of their fuzzers above still hold. Up to d783a85 the later commits change only documents, tests and the templates an editor
inserts (`syntax/vocabulary.go`, `form`), which no fuzzer reads.

Not covered: the event server and the form parser, which are in gosformgo and have their own log there.

Short local checks are listed in [docs/testing.md](testing.md) and do not count as campaigns.

## Corpus runs

| Date | Commit | Corpus | Result |
|---|---|---|---|

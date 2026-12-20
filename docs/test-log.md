# Test log

For every release: its date and commit, every fuzzing campaign on its code and every run of the test corpora.
Entries are appended, never corrected; a later finding about an earlier entry is a new entry that points back.
The dated measurements are in [docs/testing.md](testing.md).

There is no release yet.

## Fuzzing

How fuzzing time is counted: core-hours per fuzzer (wall-clock time × processes, each process on a core of its
own); on stations with slower cores only the fast ones count; on the Synology server time is counted by the clock.
Only binaries built with coverage instrumentation count.

No campaign yet. Short local checks are listed in [docs/testing.md](testing.md) and do not count as campaigns.

## Corpus runs

| Date | Commit | Corpus | Result |
|---|---|---|---|

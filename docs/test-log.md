# Test log

Fuzzing campaigns and corpus runs for each version, oldest first. Entries are appended, not corrected. Fuzzing time
is counted in core-hours per fuzzer (processes × wall-clock time, each process on a core of its own); runs for the
full wall-clock time are marked as such. How campaigns are run: [fuzzing.md](fuzzing.md); how the other numbers are
measured: [methodology.md](methodology.md).

## Unreleased

No version is tagged yet. The entries below are for the commits named in them.

### Fuzzing

| Fuzzer | Commit | Station | From – to (local time) | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzCanonicalize` (`jcs`) | `66d3b24` | M6 (Mac mini, Apple M6, darwin/arm64, Go 1.26.6) | 2026-12-03 05:11 – 13:11 | 8 h | 3 | 24 | 4 148 985 692 | 875 | 0 |
| `FuzzVerify` (`verify`) | `66d3b24` | M6 (Mac mini, Apple M6, darwin/arm64, Go 1.26.6) | 2026-12-03 05:11 – 13:11 | 8 h | 3 | 24 | 5 015 726 256 | 632 | 0 |

Both fuzzers ran at the same time, with coverage instrumentation (the logs start with "gathering baseline
coverage"). Earlier short local runs (50 minutes in total, on older commits) are in [fuzzing.md](fuzzing.md) and are
not counted here. No run for the full 24 hours of wall-clock time has been made yet.

### Corpus runs

| Date | Commit | Run | Result | Raw result |
|---|---|---|---|---|
| 2026-11-30 | `a066241` | number serialization against Node.js v26.11.1 (`tools/compare`) | 12 028 136 values, 0 differences | [numbers-2026-11-30.tsv](results/numbers-2026-11-30.tsv) |
| 2026-11-30 | `a117de9` | tamper catalogue and single-bit changes of the golden export (`TestTamperCatalog`, `TestEveryByteOfTheExport`) | 32 of 32 scenarios detected; 12 839 of 12 867 single-bit changes detected, the other 28 in the unsealed end of validity of the root key | [testing.md](testing.md) |
| 2026-11-30 | `a117de9` | requirements and regulation points to tests (`tools/evidence`) | 27 points, 76 requirements, 87 tests passed, 0 failed | [evidence-2026-11-30.md](results/evidence-2026-11-30.md) |
| 2026-12-12 | `9010fd9` | size of an export (`tools/bench -export`): 2 500, 25 000 and 100 000 record versions with 4 signatures each | all valid; 12.8 MB / 128 MB / 512 MB, verified in 0.38 s / 3.8 s / 15.5 s with 232 / 2 263 / 8 749 MiB of heap | [export-2026-12-12.tsv](results/export-2026-12-12.tsv) |
| 2026-12-12 | `291939c` | requirements and regulation points to tests (`tools/evidence`) | 27 points, 77 requirements, 88 tests passed, 0 failed | [evidence-2026-12-12.md](results/evidence-2026-12-12.md) |

## v0.1.0

Released 2026-12-13. The tag is on the commit that adds this section; the library code is that of commit `1bc34e8`
(the commits after it change documents only). Release tags are signed from this version on. What the version
promises about the data formats: [formats.md](formats.md), "Stability". The corpus runs of the "Unreleased" section
above belong to this version too; the fuzzing campaign there ran on older code (before the fix for exports above
16 MiB) and is not counted for it.

### Fuzzing

| Fuzzer | Commit | Station | From – to (local time) | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `FuzzCanonicalize` (`jcs`) | `1bc34e8` | M6 (Mac mini, Apple M6, darwin/arm64, Go 1.26.6) | 2026-12-12 14:19 – 22:19 | 8 h | 3 | 24 | 4 090 157 888 | 928 | 0 |
| `FuzzVerify` (`verify`) | `1bc34e8` | M6 (Mac mini, Apple M6, darwin/arm64, Go 1.26.6) | 2026-12-12 14:19 – 22:19 | 8 h | 3 | 24 | 4 993 304 573 | 609 | 0 |

Both fuzzers ran at the same time, with coverage instrumentation (the logs start with "gathering baseline
coverage"). Total for this version: 24 core-hours per fuzzer, the longest run 8 hours of wall-clock time. No run for
the full 24 hours of wall-clock time has been made yet.

### Corpus runs

| Date | Commit | Run | Result | Raw result |
|---|---|---|---|---|
| 2026-12-12 | `1bc34e8` | tests on Go 1.26 and stable, on Linux, macOS and Windows (GitHub Actions) | all six jobs passed | workflow `test` |

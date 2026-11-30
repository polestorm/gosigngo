# How the measurements are made

Every number this repository publishes about itself comes from a tool in this repository, run on input that anyone
can obtain, and is stored with its date, commit and raw output. This page says how to repeat each one. The dated
results are in [testing.md](testing.md); the raw outputs are in `docs/results/`.

## Number serialization against ECMAScript (criterion K2)

RFC 8785 requires numbers to be written exactly as ECMAScript writes them (`Number::toString`, ECMA-262). The tool
`tools/compare` checks `jcs.AppendNumber` against a real ECMAScript engine used as a black box.

**Input.** Generated, not stored: a SplitMix64 generator with the fixed seed `0x8785202611300001` (flag `-seed`)
produces four classes of finite IEEE 754 doubles, always in this order:

| Class | Count (default `-n 10000000`) | What |
|---|---|---|
| `edge` | 28 136 | the table of RFC 8785 appendix B, every power of ten and of two in range with both neighbours, the boundaries where the form changes (1e21, 1e-6), subnormal and integer limits, small integers and hundredths; each also negated |
| `bits` | n | uniformly random 64-bit patterns, NaN and infinities skipped; this is the class the 10⁷ of K2 refers to |
| `decimal` | n/10 | integers below 10¹² divided by a power of ten up to 10⁹, signed: numbers as they appear in records |
| `integer` | n/10 | signed integers of 1 to 64 bits |

The generator and the list of edge cases are in `tools/compare/numbers.go`.

**Reference.** Node.js runs `tools/compare/reference.js`, which reads the doubles as 8 little-endian bytes each
from standard input and prints `String(value)` for each. No packages are used. The versions of Node.js and V8 are
written into the raw result. Any ECMAScript engine with the same command line can be substituted with `-node`.

**Candidate.** `jcs.AppendNumber` of the working tree; the commit is written into the raw result, with a note if
there were uncommitted changes (such a run is not published).

**Comparison.** Line by line, as strings. Any difference is a failure; the first 50 are listed in the raw result
and the exit status is 1. The raw result also holds the SHA-256 of the complete output of the reference, so two
runs with the same seed and count can be compared without storing 12 million lines.

**Commands.**

```sh
go -C tools/compare run .                                        # full run, summary on standard output
go -C tools/compare run . -raw ../../docs/results/numbers.tsv    # the same, raw result stored for publication
go -C tools/compare run . -n 100000                              # a short run
```

**Statistics and noise.** None: the result is exact and does not depend on time or load. The elapsed time in the
raw result is informational.

**Independent check of the tool.** The tests of the tool compare the reference with a second serializer written
separately inside the tool (`formatECMAScript`), check both against the table of RFC 8785 appendix B, and check
that a deliberately wrong candidate is detected.

## RFC vectors (criterion K2)

`TestJCSVectors` cuts the examples from the text of RFC 8785 as fetched by `tools/fetch` (the checksum of the file
is in `testdata/sources.json`): the sample of sections 3.2.2 to 3.2.4 (input, canonical text and canonical bytes),
the sorting sample of section 3.2.3 and the 26 rows of appendix B.

```sh
go -C tools/fetch run . -root ../..
go test ./jcs -run TestJCSVectors -v
```

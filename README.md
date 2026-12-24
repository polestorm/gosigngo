# gosigngo

Electronic signatures of records for regulated applications, in pure Go: a signature binds a person, a time,
a meaning and the exact content of one version of a record, is sealed so that any later change is detected, and can
be verified offline, years later, without the application. Written from 21 CFR Part 11, EU GMP Annex 11, RFC 8785
(JSON canonicalization) and RFC 8032 (Ed25519). No cgo, no dependencies outside the Go standard library.

## Comparison

There is no table of competitors here: no other library known to us does the same thing (a signature of a record
according to Part 11 and Annex 11 with a seal, a chain and verification without the application), and RFC 8785
canonicalizers are the counterpart of one package out of six. What is measured instead is `gosigngo` against its own
acceptance criteria; these are thresholds of this project, not a ranking:

| Criterion | Result (dates in the raw results) | Raw result |
|---|---|---|
| Number serialization equal to ECMAScript (RFC 8785) | 12 028 136 values, 10 000 000 of them random bit patterns: 0 differences from Node.js v26.11.1 ¹ | [numbers-2026-11-30.tsv](docs/results/numbers-2026-11-30.tsv) |
| Tampering detected | 32 of 32 catalogued scenarios; 12 839 of 12 867 single-bit changes of a stored export ² | [testing.md](docs/testing.md) |
| One signature with seal | 0.061 ms (threshold 1 ms) ³ | [bench-2026-11-30.tsv](docs/results/bench-2026-11-30.tsv) |
| Verifying 10 000 signatures | 385 ms (threshold 1 s) ³ | same |
| Canonicalizing 1 MiB of JSON | 5.3 ms (threshold 20 ms) ³ | same |
| Verifiable without this library | the golden export verifies in a short Node.js script that uses no code of `gosigngo`; eight tampered copies do not | [verify.js](tools/compare/verify.js) |
| Regulation points traced to tests | 27 points, 77 requirements, 88 tests passed ⁴ | [evidence-2026-12-12.md](docs/results/evidence-2026-12-12.md) |

¹ Input generated from a fixed seed; method in [methodology.md](docs/methodology.md#number-serialization-against-ecmascript-criterion-k2).
² The 28 changes that pass are all inside the end of validity of the entry of the root key, which no seal covers; see
"Where it is weak" below and [formats.md](docs/formats.md#key-registry).
³ Medians of 15 runs on one machine (Apple M4); a statement about that machine on that day. Method in
[methodology.md](docs/methodology.md#performance-criterion-k7).
⁴ 8 of the 27 points are entirely the calling application's responsibility; see
[caller-responsibilities.md](docs/caller-responsibilities.md).

## Why gosigngo

Applications for regulated industries replace the handwritten signature by an electronic one inside the program.
Usually that is a row in a table with a user identifier: nothing fixes what exactly was signed, and whoever can
write to the database can change the record, the meaning or the signer without a trace. `gosigngo` gives the
signature a canonical content digest, a seal with the key of the installation and a chain, so that such changes are
detected, also on a backup and also by somebody who does not have the application.

## Contents

| Package | What it does |
|---|---|
| [`jcs`](jcs) | canonical form of JSON (RFC 8785) and its digest |
| [`seal`](seal) | Ed25519 seals with a purpose label, registry of public keys with validity and revocation, chain of keys |
| [`signature`](signature) | the sealed signature of one record version, its stored JSON form, the chain of signatures |
| [`ceremony`](ceremony) | the signing itself: re-authentication, policy, signature, audit event; secrets that do not print |
| [`verify`](verify) | a verdict for every signature and chain, the export format, the report |
| [`manifest`](manifest) | what a display or printout of a signed record shows (name, date and time, meaning) |
| [`cmd/gosign-verify`](cmd/gosign-verify) | checks an export without the application and without a network |

`jcs` and `seal` know nothing about signatures of persons and are meant to be used on their own as well.

## Usage

```go
import "github.com/polestorm/gosigngo/jcs"

canonical, err := jcs.Canonicalize([]byte(`{ "title": "SOP-12", "version": 3.0, "approved": true }`))
// {"approved":true,"title":"SOP-12","version":3}

digest, err := jcs.Options{}.Digest(jcs.SHA256, content) // "sha-256:…", the same for every spelling of the same content
```

Signing one version of a record. The application supplies the authentication, the policy, the audit trail and the
clock; the complete example is in [ceremony/example_test.go](ceremony/example_test.go):

```go
signer := &ceremony.Signer{Key: installationKey, Reauthenticator: auth, Policy: policy, Events: auditTrail,
	Clock: time.Now, TimeSource: "server-clock/ntp", Meanings: meanings}

s, err := signer.Sign(ctx, ceremony.Request{
	Session: session, AccountID: accountID,
	Credentials: ceremony.Credentials{Password: ceremony.NewSecret(password), Code: ceremony.NewSecret(totp)},
	MeaningCode: "approval", Record: record, ContentRule: "document-content/1", Content: contentJSON,
})
stored, _ := signature.Marshal(s) // canonical JSON for the application's own table
```

Checking it later:

```go
result := verify.Record(keyRegistry, verify.Input{Record: record, Content: contentJSON, Signatures: signatures, Head: latestID})
// result.Valid; result.Signatures[i].Verdict: valid, content-changed, seal-invalid, key-revoked, wrong-record, …
```

Checking an export of records, signatures and keys without the application:

```sh
go run github.com/polestorm/gosigngo/cmd/gosign-verify -root <id of the first installation key> export.json
```

The exit status is 0 only when everything was checked and is valid; 1 means something is not valid, 2 that the export
cannot be read, and 3 that the check is incomplete: no `-root`, no records, or a record without signatures.

A signature can also be checked without this library, with an RFC 8785 canonicalizer, SHA-256 and Ed25519; the six
steps are in [docs/formats.md](docs/formats.md#checking-a-signature-by-hand).

## Where it is weak

- **It is not a compliance certificate.** The library covers the points of Part 11 and Annex 11 that software can
  cover; identity checks, credential policy, permissions, the audit trail itself and key custody remain with the
  application and the organisation ([caller-responsibilities.md](docs/caller-responsibilities.md)).
- **The seal is not a signature of the person.** It proves that the entry was made by a program holding the
  installation key and was not changed since. The person is bound by the re-authentication the application
  performs. Qualified signatures (eIDAS) are not supported.
- **The time comes from the application's clock.** There is no external timestamp; whoever steals the installation
  key can seal entries with an earlier time.
- **Three things only the application can prevent:** a signature removed from the end of a chain is detected only if
  the application stores the identifier of the latest signature with the record; a key registry replaced as a whole
  is detected only if the verifier knows the identifier of the first key from elsewhere; the end of validity and the
  revocation of a key in the registry are not sealed (they change after the key is introduced), so a copy of the
  registry must be kept outside the database.
- **Stricter than RFC 8785.** `jcs` rejects, by default, a number that an IEEE 754 double cannot hold without losing
  digits (for example `12345678901234567890`), because two different contents would otherwise have the same digest;
  such values go into strings. It also rejects Unicode noncharacters, as I-JSON (RFC 7493) requires. Content that
  other RFC 8785 tools accept may therefore be refused; `Options.AllowInexactNumbers` restores the plain RFC
  behaviour for numbers.
- **An export is one document in memory.** Verifying it takes about 17 times its size in memory; sets beyond tens of
  thousands of record versions have to be split into several exports. Content above 16 MiB cannot be signed.
- **Only Ed25519 and SHA-2.** No algorithm agility beyond SHA-256, SHA-384 and SHA-512 for the content digest.
- **Young.** Written in 2026, not yet used in production; fuzzed for 24 core-hours per fuzzer, never yet for a full
  day of wall-clock time.

## Status

2026-12-13: version v0.1.0, the first release; all six packages and the verifier exist and pass their tests. The data formats
are described in [docs/formats.md](docs/formats.md): from v0.1.0 the canonical form and the seal are fixed, while the
key registry, the signature, the export and the report stay provisional until v1.0.0 — do not keep production
signatures yet. Fuzzing of this version (commit
`1bc34e8`): 24 core-hours for each of the two fuzzers, the longest run 8 hours of wall-clock time, no failures
([docs/test-log.md](docs/test-log.md)). Still to come: the trial at the first user, a quality management system that does not exist yet. The stages are in [docs/roadmap.md](docs/roadmap.md), the changes in
[docs/CHANGELOG.md](docs/CHANGELOG.md).

Please report a vulnerability privately, not in a public issue:
[Report a vulnerability](https://github.com/polestorm/gosigngo/security/advisories/new) on the Security tab of the
repository.

## The test corpus

- **Specification texts with test vectors** (RFC 8785, RFC 8032, RFC 7493, RFC 8259) are fetched by
  `tools/fetch` from rfc-editor.org and checked against the SHA-256 in [testdata/sources.json](testdata/sources.json).
  The tests cut the vectors out of the RFC text; nothing is retyped and nothing comes from another implementation.
- **Golden files** of every data format are in [testdata/golden](testdata/golden): key registry, seal, signatures,
  export, reports. They are produced from keys derived from a fixed seed; there are no private keys in files.
- **The tamper catalogue** is data of the test `TestTamperCatalog` in [verify/verify_test.go](verify/verify_test.go):
  each scenario has a description, a mutation and the verdict it must get.
- **Generated input** for the number comparison and the benchmarks comes from deterministic generators in the tools.

```sh
go -C tools/fetch run . -root ../..   # fetch and check the RFC texts
go test ./...
```

## How the comparison was measured

Every number above comes from a tool in this repository run on public or generated input, and is stored with its
date, commit and raw output: [docs/methodology.md](docs/methodology.md) says how to repeat each one,
[docs/testing.md](docs/testing.md) lists the dated runs, [docs/results](docs/results) holds the raw outputs.

## Documentation

- what we build and how we know it is done: [docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md)
- the decisions: [docs/adr](docs/adr); questions still open: [docs/adr/open-questions.md](docs/adr/open-questions.md)
- how it is put together: [docs/design.md](docs/design.md)
- data formats and how to check a signature by hand: [docs/formats.md](docs/formats.md)
- error codes and verdicts: [docs/errors.md](docs/errors.md)
- what the library leaves to the calling application: [docs/caller-responsibilities.md](docs/caller-responsibilities.md)
- requirements and their tests: [requirements](requirements), evidence report in [docs/results](docs/results)
- what we may read and what we may not: [docs/provenance.md](docs/provenance.md)
- test log of fuzzing campaigns and corpus runs: [docs/test-log.md](docs/test-log.md); fuzzing journal: [docs/fuzzing.md](docs/fuzzing.md)

Not in scope: storing signatures (the application keeps them in its own tables), deciding who may sign what
(permissions), workflows, PKI signatures on files (see `gopadesgo` for PDF and `goxadesgo` for XML).

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).

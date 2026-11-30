# gosigngo

Electronic signatures of records for regulated applications, in pure Go: a signature binds a person, a time,
a meaning and the exact content of one version of a record, is sealed so that any later change is detected, and can
be verified offline, years later, without the application. Written from 21 CFR Part 11, EU GMP Annex 11 and
RFC 8785 (JSON canonicalization). No cgo, no dependencies outside the Go standard library.

**Status (2026-11-30): all six packages exist; not released.** `jcs` (RFC 8785 canonical form and digest), `seal` (Ed25519
seals, key registry, key chain), `signature` (the sealed signature of a record version and the chain of
signatures), `ceremony` (re-authentication, policy, events, then the signature) and `verify` (verdicts, export,
report, the command `gosign-verify`) and `manifest` (what a display or printout of a signed record shows) are
written and tested; the published benchmarks, the 24-hour fuzzing campaign and the trial at the first user are
still to come ([roadmap](docs/roadmap.md)). The data formats are not frozen until the
first release. There is no release and no comparison with other libraries yet; no number about
`gosigngo` appears in this file until a tool in this repository has produced it from public input.

## Usage

```go
import "github.com/polestorm/gosigngo/jcs"

canonical, err := jcs.Canonicalize([]byte(`{ "title": "SOP-12", "version": 3.0, "approved": true }`))
// {"approved":true,"title":"SOP-12","version":3}

digest, err := jcs.Options{}.Digest(jcs.SHA256, content) // "sha-256:…", the same for every spelling of the same content
```

Signing one version of a record and checking it later (the complete example is in
[signature/example_test.go](signature/example_test.go)):

```go
content, _ := jcs.Options{}.Digest(jcs.SHA256, contentJSON)
s, err := signature.New(installationKey, signature.Fields{ /* who, meaning, time, record, content, … */ })
stored, _ := signature.Marshal(s) // canonical JSON for the application's own table

s, _ = signature.Parse(stored)
err = s.Verify(keyRegistry)              // any field changed after signing: seal-invalid
err = s.CheckContent(record, content)    // record edited, or signature moved to another record or version
```

Checking an export of records, signatures and keys without the application:

```sh
go run github.com/polestorm/gosigngo/cmd/gosign-verify -root <id of the first installation key> export.json
```

It gives every signature a verdict (`valid`, `content-changed`, `seal-invalid`, `key-revoked`, …), checks the chain
of signatures of each record version and the chain of keys, and exits with 0 only when all of it is valid. What it
cannot detect, and what the application must do about it, is stated in
[ADR 0007](docs/adr/0007-export-and-report.md) and [caller-responsibilities](docs/caller-responsibilities.md).

A signature can be checked without this library: remove `id` and `seal`, canonicalize the rest (RFC 8785), prefix it
as [ADR 0004](docs/adr/0004-seal-format.md) says and verify the Ed25519 signature with the key from the registry.

Where `jcs` is stricter than RFC 8785: a number that an IEEE 754 double cannot hold without losing digits (for
example `12345678901234567890`) is rejected by default, because two different contents would otherwise have the same
canonical form and the same digest. Write such values as strings, or set `Options.AllowInexactNumbers` for the plain
RFC behaviour. Unicode noncharacters in strings are rejected as I-JSON (RFC 7493) requires.

## Documentation

- what we build and how we will know it is done: [docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md)
- the stages: [docs/roadmap.md](docs/roadmap.md)
- how it is put together: [docs/design.md](docs/design.md)
- error codes: [docs/errors.md](docs/errors.md)
- how the measurements are made and how to repeat them: [docs/methodology.md](docs/methodology.md), results in [docs/testing.md](docs/testing.md)
- what the library leaves to the calling application: [docs/caller-responsibilities.md](docs/caller-responsibilities.md)
- what we may read and what we may not: [docs/provenance.md](docs/provenance.md)
- decisions still open: [docs/adr/open-questions.md](docs/adr/open-questions.md)

Not in scope: storing signatures (the application keeps them in its own tables), deciding who may sign what
(permissions), workflows, PKI signatures on files (see `gopadesgo` for PDF and `goxadesgo` for XML).

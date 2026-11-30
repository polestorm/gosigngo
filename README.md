# gosigngo

Electronic signatures of records for regulated applications, in pure Go: a signature binds a person, a time,
a meaning and the exact content of one version of a record, is sealed so that any later change is detected, and can
be verified offline, years later, without the application. Written from 21 CFR Part 11, EU GMP Annex 11 and
RFC 8785 (JSON canonicalization). No cgo, no dependencies outside the Go standard library.

**Status: planning (2026-11-30). There is no library code yet and no measurement**, only the test and tool
scaffolding the library will be written against. No number about `gosigngo` appears in this file until a tool in
this repository has produced it from public input.

- what we build and how we will know it is done: [docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md)
- the stages: [docs/roadmap.md](docs/roadmap.md)
- how it is put together: [docs/design.md](docs/design.md)
- what the library leaves to the calling application: [docs/caller-responsibilities.md](docs/caller-responsibilities.md)
- what we may read and what we may not: [docs/provenance.md](docs/provenance.md)
- decisions still open: [docs/adr/open-questions.md](docs/adr/open-questions.md)

Not in scope: storing signatures (the application keeps them in its own tables), deciding who may sign what
(permissions), workflows, PKI signatures on files (see `gopadesgo` for PDF and `goxadesgo` for XML).

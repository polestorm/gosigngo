# Data formats

Everything `gosigngo` asks an application to store is JSON in canonical form (RFC 8785). This page describes the
formats so that a signature can be checked years later with nothing but this page, an RFC 8785 canonicalizer,
SHA-256 and Ed25519. The decisions behind the formats are in the ADRs 0004, 0005 and 0007; byte-exact samples are in
[testdata/golden](../testdata/golden).

**Stability.** From v0.1.0 two layers are fixed: the canonical form with its digest, and the seal (message, key
identifier, stored form). A change to them means a new version name, and the library keeps reading the old one.
The key registry, the signature, the export and the report are **provisional until v1.0.0**: in v0 releases they
may still change without a new version name, so do not keep production signatures yet. What v1.0.0 waits for is in
[ADR 0013](adr/0013-format-stability-by-layer.md).

Common rules: times are RFC 3339 in UTC with exactly three fractional digits (`2026-02-03T09:15:30.250Z`); binary
values are base64 with padding, digests and identifiers lowercase hexadecimal; an unknown or missing member is an
error when reading.

## Seal

A seal is an Ed25519 signature (RFC 8032, the plain variant) of this message:

```
"gosigngo-seal-v1"  0x00  purpose  0x00  payload
```

The purpose says what the seal is for (1 to 64 characters of `a-z`, `0-9`, `.`, `-`, `/`); a seal made for one
purpose does not verify for another. Purposes in use: `gosigngo.signature.v1` (signature of a record version),
`gosigngo.key.v1` (introduction of a key).

Stored form: `{"alg":"ed25519","key":"<key identifier>","value":"<base64 of the 64-byte signature>"}`.

## Key registry

The identifier of a key is the SHA-256 of its 32-byte public key, in hexadecimal.

```json
{"format":"gosigngo-keys/v1","keys":[
  {"id":"…","public_key":"<base64>","not_before":"…",
   "previous":"<the same id: the first key introduces itself>","introduction":"<base64 seal value>"},
  {"id":"…","public_key":"<base64>","not_before":"…","not_after":"…",
   "previous":"<id of the introducing key>","introduction":"<base64 seal value>",
   "revoked_at":"…","revocation_reason":"…"}
]}
```

- `not_before`, `not_after`: the period in which the key may seal; `not_after` is optional.
- `revoked_at` with `revocation_reason`: seals claiming this time or a later one are not trusted.
- `previous` with `introduction` (both required): every key is introduced by a seal of the key before it, with the
  purpose `gosigngo.key.v1`, over the canonical form of
  `{"id":…,"not_before":…,"previous":…,"public_key":…}` of the new key. The introducing key must be valid and not
  revoked at the `not_before` of the new key. The first key of the installation (the root key) introduces itself:
  its `previous` is its own `id` and the seal is made with its own key. No other key may introduce itself.

A seal is judged for the time the sealed data claims: the key must be inside its validity and not revoked at that
time. A seal made while the key was valid stays good after the key expires or is revoked later.

Not covered by any seal: `not_after` and the revocation of every key, because they change after the key was
introduced. Keep a copy of the registry, and the identifier of the first key, outside the database.

## Signature

```json
{"format":"gosigngo-signature/v1",
 "signer":{"id":"<immutable account identifier>","name":"<printed name at the time of signing>"},
 "meaning":{"code":"approval","text":"I approve this document"},
 "time":"2026-02-03T09:15:30.250Z","time_source":"server-clock/ntp",
 "record":{"type":"document","id":"SOP-12","version":"3"},
 "content":{"rule":"document-content/1","alg":"sha-256","digest":"<hex>"},
 "authentication":"password+totp","session":"<session identifier>",
 "previous":"<id of the preceding signature of this record version, or empty>",
 "id":"<hex>",
 "seal":{"alg":"ed25519","key":"…","value":"…"}}
```

- `content.digest` is the digest (`sha-256`, `sha-384` or `sha-512`) of the canonical form of the content of the
  record version; `content.rule` names the version of the application's rule for building that content.
- The **sealed bytes** are the canonical form of the object without `id` and `seal`. The seal has the purpose
  `gosigngo.signature.v1`.
- `id` is the SHA-256 of the sealed bytes.
- `previous` links the signatures of one record version into a chain: the first has an empty `previous`, each later
  one names the `id` of the one before it.

### Checking a signature by hand

1. Parse the stored JSON; remove the members `id` and `seal`; canonicalize the rest (RFC 8785). These are the
   sealed bytes.
2. `id` must equal the SHA-256 of the sealed bytes.
3. Find `seal.key` in the key registry; the SHA-256 of the entry's public key must equal that identifier; `time`
   must lie inside the validity of the key and before its revocation, if any.
4. Verify `seal.value` as an Ed25519 signature of `"gosigngo-seal-v1" 0x00 "gosigngo.signature.v1" 0x00` followed
   by the sealed bytes.
5. Canonicalize the content of the record version as it is today and hash it with `content.alg`; the result must
   equal `content.digest`, and `record` must name this record and version.
6. For all signatures of the record version, in order: the first has an empty `previous`, each next one names the
   `id` of its predecessor, and the last is the one the application recorded as the latest.

These steps are executed, without any code of `gosigngo`, by the script
[tools/compare/verify.js](../tools/compare/verify.js) (Node.js: its own canonicalization, SHA-2 and Ed25519 from the
Node.js standard library). The test `TestIndependentVerification` runs it on the golden export of this repository
and on tampered copies:

```sh
node tools/compare/verify.js testdata/golden/export-v1.json <identifier of the first key in the export>
```

## Export

A self-contained file for verification outside the application:

```json
{"format":"gosigngo-export/v1",
 "keys":{ …key registry… },
 "records":[
   {"record":{"type":"document","id":"SOP-12","version":"3"},
    "content":{ …the content of the record version, as a JSON value… },
    "head":"<id of the latest signature as stored with the record, or empty>",
    "signatures":[ …signatures in the order they were made… ]}
 ]}
```

The content is embedded as a JSON value, not as a string, so its canonical form is a slice of the canonical form of
the export.

## Report

`gosign-verify -json` and `verify.Report.JSON` return:

```json
{"format":"gosigngo-report/v1","valid":true,"keys":"keys-valid","keys_detail":"",
 "records":[
   {"type":"document","id":"SOP-12","version":"3","valid":true,"chain":"chain-valid","chain_detail":"",
    "signatures":[{"id":"…","verdict":"valid","detail":"","signer_id":"…","signer_name":"…",
                   "meaning_code":"…","meaning_text":"…","time":"…"}]}
 ]}
```

The verdicts are listed in [errors.md](errors.md#package-verify). The report has no date and nothing about the
machine: the same export and root key give the same bytes.

`"valid":true` means that nothing that was checked is invalid. It is also the result for an export without records
and for a record without signatures; `gosign-verify` reports these, and a missing root key, with exit status 3.

## What is standard and what is not

The building blocks are standards; the envelope around them is this project's own.

| Part | Standard | Note |
|---|---|---|
| Canonical JSON | RFC 8785 | stricter by default: numbers a double cannot hold exactly are rejected |
| Digest, signature | SHA-256 (FIPS 180-4), Ed25519 (RFC 8032) | no deviation |
| Times, binary values | RFC 3339, base64 (RFC 4648) | times narrowed to UTC with milliseconds |
| Seal envelope | own | the standard counterpart is JWS (RFC 7515); considered and not adopted |
| Key identifier | own (SHA-256 of the public key) | the counterpart is the JWK thumbprint (RFC 7638) |
| Key registry and chain of keys | own | the counterpart is X.509 certificates with revocation lists |
| Signature fields, chain of signatures, export, report, verdicts | own | no standard known to us covers them |
| External timestamp | none yet | RFC 3161, planned as an option the application turns on |

## Size of an export

An export is one JSON document and is read into memory as a whole: reading and verifying takes about 17 times the
size of the file in memory, and time grows linearly (measured: 25 000 record versions of 2 KiB with 100 000
signatures are 128 MB and verify in 4 s with 2.3 GiB; raw result in
[results/export-2026-12-12.tsv](results/export-2026-12-12.tsv)). Split larger sets into several exports; each
carries the key registry and verifies on its own.

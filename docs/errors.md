# Error codes

Every error the library returns has a fixed code. Messages are in English and may change between versions; codes
do not. A caller compares the code (`err.(*jcs.Error).Code`) and may translate it. The test `TestErrorCatalog` keeps
this page equal to the constants in the source.

## Package `jcs`

Errors are `*jcs.Error` with `Code`, `Offset` (byte offset in the input, or -1) and `Message`.

| Code | Constant | Meaning |
|---|---|---|
| `syntax` | `jcs.CodeSyntax` | the input is not a JSON text according to RFC 8259 |
| `unexpected-end` | `jcs.CodeUnexpectedEnd` | the input ends inside a value, or is empty |
| `trailing-data` | `jcs.CodeTrailingData` | something other than whitespace follows the JSON value |
| `byte-order-mark` | `jcs.CodeByteOrderMark` | the input starts with a UTF-8 byte order mark |
| `invalid-utf8` | `jcs.CodeInvalidUTF8` | a string holds a byte sequence that is not UTF-8 |
| `control-character` | `jcs.CodeControlCharacter` | a string holds an unescaped character below U+0020 |
| `invalid-escape` | `jcs.CodeInvalidEscape` | a string holds an escape sequence that JSON does not define |
| `lone-surrogate` | `jcs.CodeLoneSurrogate` | a `\u` escape names a surrogate that is not part of a pair |
| `noncharacter` | `jcs.CodeNoncharacter` | a string holds a Unicode noncharacter, which I-JSON forbids |
| `duplicate-name` | `jcs.CodeDuplicateName` | an object has two members with the same name (compared after unescaping) |
| `number-range` | `jcs.CodeNumberRange` | a number is outside the range of an IEEE 754 double, or is NaN or infinite |
| `number-inexact` | `jcs.CodeNumberInexact` | a number literal loses digits when held in an IEEE 754 double; write it as a string, or set `Options.AllowInexactNumbers` for the plain RFC 8785 behaviour |
| `limit-size` | `jcs.CodeLimitSize` | the input is longer than `Options.MaxSize` (default 16 MiB) |
| `limit-depth` | `jcs.CodeLimitDepth` | arrays and objects are nested deeper than `Options.MaxDepth` (default 128) |
| `unknown-algorithm` | `jcs.CodeUnknownAlgorithm` | the digest algorithm is not `sha-256`, `sha-384` or `sha-512` |

## Package `seal`

Errors are `*seal.Error` with `Code`, `Message` and, where there is one, the underlying error (`errors.Unwrap`).

| Code | Constant | Meaning |
|---|---|---|
| `invalid-purpose` | `seal.CodeInvalidPurpose` | the purpose is empty, longer than 64 characters or has characters outside `a-z`, `0-9`, `.`, `-`, `/` |
| `unsupported-key` | `seal.CodeUnsupportedKey` | the signer or the registry entry does not hold an Ed25519 public key |
| `signer-failed` | `seal.CodeSignerFailed` | the signer returned an error, or a signature that its own public key does not verify |
| `unsupported-algorithm` | `seal.CodeUnsupportedAlgorithm` | the seal names an algorithm other than `ed25519` |
| `key-unknown` | `seal.CodeKeyUnknown` | the registry has no key with the identifier the seal names |
| `key-mismatch` | `seal.CodeKeyMismatch` | the registry entry holds a public key that does not belong to its identifier (a replaced key) |
| `seal-invalid` | `seal.CodeSealInvalid` | the seal does not verify for this purpose and payload: the sealed data, the purpose or the seal was changed |
| `key-not-valid` | `seal.CodeKeyNotValid` | the time of the seal is outside the period of validity of the key |
| `key-revoked` | `seal.CodeKeyRevoked` | the key was revoked at or before the time of the seal |
| `key-chain-broken` | `seal.CodeKeyChainBroken` | a key is not introduced by a valid seal of the key before it, back to the root key |
| `invalid-format` | `seal.CodeInvalidFormat` | stored data (a seal or a key registry) is not in the documented format |

## Package `signature`

Errors are `*signature.Error` with `Code`, `Field`, `Message` and, where there is one, the underlying error. A
change of any sealed field after signing is reported by the seal: `*seal.Error` with `seal-invalid`.

| Code | Constant | Meaning |
|---|---|---|
| `missing-field` | `signature.CodeMissingField` | a required field of the signature is empty; `Error.Field` names it |
| `invalid-field` | `signature.CodeInvalidField` | a field has a value the format does not allow (length, characters, digest size, text that JSON cannot carry) |
| `invalid-format` | `signature.CodeInvalidFormat` | stored data is not a signature in the documented format: unknown or missing member, wrong kind or spelling of a value |
| `unsupported-format` | `signature.CodeUnsupportedFormat` | the stored signature names a format version this library does not know |
| `id-mismatch` | `signature.CodeIDMismatch` | the identifier of the signature is not the digest of its sealed fields |
| `content-mismatch` | `signature.CodeContentMismatch` | the digest of the content differs from the digest the signature carries: the record was changed after signing |
| `record-mismatch` | `signature.CodeRecordMismatch` | the signature belongs to another record or another version: it was copied or moved |
| `chain-broken` | `signature.CodeChainBroken` | the signatures of a record version do not form one chain in the given order: one was removed, replaced, inserted or reordered |

## Package `ceremony`

Errors are `*ceremony.Error` with `Code`, `Message` and the underlying error. `Error()` never includes the text of
the underlying error, because it may come from the application's own authentication code; use `errors.Unwrap` when
that text is wanted. A failed attempt is reported to the event sink with the same code as its outcome; a successful
one has the outcome `signed`.

| Code | Constant | Meaning |
|---|---|---|
| `not-configured` | `ceremony.CodeNotConfigured` | the `Signer` lacks a key, reauthenticator, policy, event sink, clock, time source or meanings; no event is reported |
| `invalid-request` | `ceremony.CodeInvalidRequest` | the request lacks the session, the account, the record or the content rule |
| `session-mismatch` | `ceremony.CodeSessionMismatch` | the person in the request, the owner of the session and the person the re-authentication confirmed are not the same |
| `unknown-meaning` | `ceremony.CodeUnknownMeaning` | the meaning is not in the closed list of the `Signer` |
| `authentication-failed` | `ceremony.CodeAuthenticationFailed` | the re-authentication failed |
| `policy-denied` | `ceremony.CodePolicyDenied` | the policy of the application does not allow this person to sign this |
| `invalid-content` | `ceremony.CodeInvalidContent` | the content of the record version is not JSON that can be canonicalized (the `jcs` error is the underlying error) |
| `signing-failed` | `ceremony.CodeSigningFailed` | the signature could not be built or sealed (the `signature` or `seal` error is the underlying error) |
| `event-failed` | `ceremony.CodeEventFailed` | the event sink did not accept the event of a successful signature, so the signature was discarded |

## Package `verify`

Reading or writing an export fails with `*verify.Error`:

| Code | Constant | Meaning |
|---|---|---|
| `invalid-export` | `verify.CodeInvalidExport` | the data is not an export in the documented format, or cannot be written as one |

Verification itself does not fail: it gives every signature, every chain and the key registry a verdict. Verdicts
are fixed codes too (type `verify.Verdict`); the report carries them with the message of the check that failed.

| Verdict | Constant | Meaning |
|---|---|---|
| `valid` | `verify.Valid` | the signature is intact and is a signature of this content of this record version |
| `content-changed` | `verify.ContentChanged` | the signature is intact; the content of the record version differs from what was signed |
| `content-unreadable` | `verify.ContentUnreadable` | the content of the record version is not JSON that can be canonicalized |
| `wrong-record` | `verify.WrongRecord` | the signature is intact but belongs to another record or another version |
| `seal-invalid` | `verify.SealInvalid` | a field of the signature, or its seal, was changed after signing |
| `key-unknown` | `verify.KeyUnknown` | the key that sealed the signature is not in the registry |
| `key-replaced` | `verify.KeyReplaced` | the registry entry of the key holds another public key |
| `key-not-valid` | `verify.KeyNotValid` | the key was outside its period of validity at the time of the signature |
| `key-revoked` | `verify.KeyRevoked` | the key had been revoked at the time of the signature |
| `malformed` | `verify.Malformed` | the signature has fields outside the format, or its identifier does not fit its content |
| `chain-valid`, `chain-broken` | `verify.ChainValid`, `verify.ChainBroken` | the signatures of the record version do, or do not, form one complete chain |
| `keys-valid`, `keys-broken`, `keys-not-checked` | `verify.KeysValid`, `verify.KeysBroken`, `verify.KeysNotChecked` | the key registry is, or is not, one chain from the root key; or no root key was given |

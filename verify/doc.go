// Package verify checks the signatures of record versions against the content of the records and the registry
// of keys, and produces a report for an auditor.
//
// [Record] gives every signature of one record version a [Verdict] with a fixed code: valid, content changed,
// seal invalid, key unknown, key replaced, key not valid or revoked at the time of signing, signature of
// another record or version, malformed. It also checks that the signatures form one unbroken chain.
//
// [Export] is a self-contained file: records with their content and signatures, and the key registry.
// [ParseExport] reads it and [VerifyExport] checks all of it, including the chain of keys from the root key
// whose identifier the verifier obtains outside the file. The same code runs in the application, in the command
// gosign-verify and in a restore test of a backup. The report ([Report.JSON]) is canonical JSON: the same input
// gives the same bytes.
//
// The package performs no input or output.
package verify

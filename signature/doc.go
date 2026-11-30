// Package signature defines the electronic signature of one version of a record: who signed, when, with what
// meaning, which content, how the person was authenticated, and the seal of the installation over all of it.
//
// A [Signature] is built by [New] from [Fields] and a crypto.Signer that holds the installation key. Every field
// is covered by the seal, so a later change of any of them, in the database or in a backup, is detected by
// [Signature.Verify]. The signature names the record by type, identifier and version and carries the digest of
// the content of that version (computed by package jcs), which binds it to that one version: copied to another
// record or another version it no longer matches ([Signature.CheckContent], [CheckChain]).
//
// The signatures of one version of a record form a chain (author, reviewer, approver): each names the one before
// it by an identifier that is the digest of that signature, so an entry removed from the middle, replaced or
// reordered is detected by [CheckChain].
//
// This package does not authenticate anyone and does not decide who may sign; package ceremony does the first
// through an interface and asks the caller for the second. It stores nothing: [Marshal] gives the canonical JSON
// the application keeps, [Parse] reads it back, strictly.
package signature

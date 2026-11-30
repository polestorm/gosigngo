// Package seal seals bytes with the key of an installation and verifies such seals against a registry of public
// keys, years later and without the application that made them.
//
// A seal is an Ed25519 signature (RFC 8032). It is not the signature of a person: it shows that the sealed bytes
// were produced by a program that held the installation key and have not been changed since. The private key is
// reached only through crypto.Signer, so it can live in a file, an HSM or a key management service.
//
// What is signed is not the payload alone but [Message]: a fixed prefix, the purpose and the payload. A seal made
// for one purpose (a signature of a record, an audit trail checkpoint, a backup manifest) therefore does not
// verify as a seal for another, although the key is the same. Anyone can rebuild the message and check the seal
// with any Ed25519 implementation.
//
// Keys are identified by the SHA-256 of the public key ([KeyIDOf]), so an identifier cannot be given to another
// key. A registry entry ([Key]) has a period of validity and may be revoked; a seal is judged against the state
// of its key at the time the seal claims ([Verify]). Each key is introduced by a seal of the key before it and the
// first key of the installation by its own seal ([Introduce], [Keys.VerifyChain]), so a key slipped into the
// registry, or a changed start of validity, is detected from the first key, whose identifier the caller keeps
// outside the database.
//
// The package reads no files, opens no connections and has no dependencies outside the Go standard library.
package seal

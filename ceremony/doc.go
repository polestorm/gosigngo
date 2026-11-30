// Package ceremony executes the signing of a record version: it makes the signer authenticate again, asks the
// application whether this person may sign, builds and seals the signature and reports every attempt.
//
// The package does not authenticate by itself and stores nothing. The application supplies, through a [Signer]:
// the installation key (crypto.Signer), a [Reauthenticator] that checks the credentials (for example a password
// and a one-time code), a [Policy] that decides who may sign what, an [EventSink] that writes the audit trail, a
// clock, and the closed list of meanings a signature may have.
//
// [Signer.Sign] performs the steps in a fixed order: request and session, re-authentication, policy, digest of
// the content, signature and seal, event. A failure at any step returns an [*Error] with a fixed code, creates no
// signature, and is reported to the event sink. A successful signature is returned only after the event sink
// accepted its event: there is no signature without an audit trail entry.
//
// By default every signature requires all authentication components (21 CFR 11.200(a)(1)(ii)). The series mode
// of 11.200(a)(1)(i), in which later signings of one continuous period of controlled access need only one
// component, is switched on by setting [Signer.Series].
//
// Secrets travel in [Secret] values, which do not reveal their content when printed, formatted or serialized,
// and are handed only to the Reauthenticator. They never enter a signature, an event or an error of this package.
package ceremony

package ceremony

// Code identifies the reason of an [Error] and the outcome of a failed attempt in an [Event]. Codes are stable:
// callers may compare them and translate them.
type Code string

// The codes of all errors this package returns.
const (
	// CodeNotConfigured: the Signer lacks a required part (key, reauthenticator, policy, event sink, clock,
	// time source or meanings).
	CodeNotConfigured Code = "not-configured"
	// CodeInvalidRequest: the request lacks the session, the account, the record or the content rule.
	CodeInvalidRequest Code = "invalid-request"
	// CodeSessionMismatch: the person in the request, the owner of the session and the person the
	// re-authentication confirmed are not the same.
	CodeSessionMismatch Code = "session-mismatch"
	// CodeUnknownMeaning: the meaning is not in the closed list of the Signer.
	CodeUnknownMeaning Code = "unknown-meaning"
	// CodeAuthenticationFailed: the re-authentication failed.
	CodeAuthenticationFailed Code = "authentication-failed"
	// CodePolicyDenied: the policy of the application does not allow this person to sign this.
	CodePolicyDenied Code = "policy-denied"
	// CodeInvalidContent: the content of the record version is not JSON that can be canonicalized.
	CodeInvalidContent Code = "invalid-content"
	// CodeSigningFailed: the signature could not be built or sealed.
	CodeSigningFailed Code = "signing-failed"
	// CodeEventFailed: the event sink did not accept the event of a successful signature, so the signature was
	// discarded.
	CodeEventFailed Code = "event-failed"
)

// Error is the error type of this package.
type Error struct {
	// Code is the stable reason.
	Code Code
	// Message is a short English description. It never contains text from the underlying error.
	Message string
	// Err is the underlying error, if any: the error of the Reauthenticator, the Policy, the EventSink or of the
	// packages jcs, signature and seal. It is reachable through errors.Unwrap but is not part of Error(), because
	// an error of the application's own code may carry text this package cannot vouch for.
	Err error
}

// Error returns the message with the code, without the text of the underlying error.
func (e *Error) Error() string {
	return "ceremony: " + e.Message + " [" + string(e.Code) + "]"
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

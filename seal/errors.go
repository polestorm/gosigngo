package seal

// Code identifies the reason of an [Error]. Codes are stable: callers may compare them and translate them.
type Code string

// The codes of all errors this package returns.
const (
	// CodeInvalidPurpose: the purpose is empty, too long or has characters outside a-z, 0-9, '.', '-' and '/'.
	CodeInvalidPurpose Code = "invalid-purpose"
	// CodeUnsupportedKey: the signer or the registry entry does not hold an Ed25519 public key.
	CodeUnsupportedKey Code = "unsupported-key"
	// CodeSignerFailed: the signer returned an error or a signature that its own public key does not verify.
	CodeSignerFailed Code = "signer-failed"
	// CodeUnsupportedAlgorithm: the seal names an algorithm other than "ed25519".
	CodeUnsupportedAlgorithm Code = "unsupported-algorithm"
	// CodeKeyUnknown: the registry has no key with the identifier the seal names.
	CodeKeyUnknown Code = "key-unknown"
	// CodeKeyMismatch: the registry entry holds a public key that does not belong to its identifier.
	CodeKeyMismatch Code = "key-mismatch"
	// CodeSealInvalid: the seal does not verify for this purpose and payload.
	CodeSealInvalid Code = "seal-invalid"
	// CodeKeyNotValid: the time of the seal is outside the period of validity of the key.
	CodeKeyNotValid Code = "key-not-valid"
	// CodeKeyRevoked: the key was revoked at or before the time of the seal.
	CodeKeyRevoked Code = "key-revoked"
	// CodeKeyChainBroken: a key is not introduced by a valid seal of the key before it, back to the root key.
	CodeKeyChainBroken Code = "key-chain-broken"
	// CodeInvalidFormat: stored data (a seal or a key registry) is not in the documented format.
	CodeInvalidFormat Code = "invalid-format"
)

// Error is the error type of this package.
type Error struct {
	// Code is the stable reason.
	Code Code
	// Message is a short English description.
	Message string
	// Err is the underlying error, if any (for example the error of the signer).
	Err error
}

// Error returns the message with the code.
func (e *Error) Error() string {
	s := "seal: " + e.Message
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s + " [" + string(e.Code) + "]"
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func fail(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

package signature

// Code identifies the reason of an [Error]. Codes are stable: callers may compare them and translate them.
type Code string

// The codes of all errors this package returns. Errors of the seal are returned as *seal.Error.
const (
	// CodeMissingField: a required field of the signature is empty.
	CodeMissingField Code = "missing-field"
	// CodeInvalidField: a field has a value the format does not allow.
	CodeInvalidField Code = "invalid-field"
	// CodeInvalidFormat: stored data is not a signature in the documented format.
	CodeInvalidFormat Code = "invalid-format"
	// CodeUnsupportedFormat: the stored signature names a format version this library does not know.
	CodeUnsupportedFormat Code = "unsupported-format"
	// CodeIDMismatch: the identifier of the signature is not the digest of its sealed fields.
	CodeIDMismatch Code = "id-mismatch"
	// CodeContentMismatch: the digest of the content differs from the digest the signature carries.
	CodeContentMismatch Code = "content-mismatch"
	// CodeRecordMismatch: the signature belongs to another record or another version.
	CodeRecordMismatch Code = "record-mismatch"
	// CodeChainBroken: the signatures of a record version do not form one chain in the given order.
	CodeChainBroken Code = "chain-broken"
)

// Error is the error type of this package.
type Error struct {
	// Code is the stable reason.
	Code Code
	// Field names the field the error is about, in the spelling of the stored JSON; empty when not applicable.
	Field string
	// Message is a short English description.
	Message string
	// Err is the underlying error, if any.
	Err error
}

// Error returns the message with the code.
func (e *Error) Error() string {
	s := "signature: " + e.Message
	if e.Field != "" {
		s += " (" + e.Field + ")"
	}
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s + " [" + string(e.Code) + "]"
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

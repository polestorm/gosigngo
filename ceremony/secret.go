package ceremony

// Secret carries a password or a one-time code from the request to the Reauthenticator. Its content is reachable
// only through Reveal: printing, formatting with any verb and serializing a Secret, or a value that contains
// one, shows a fixed placeholder or nothing.
type Secret struct {
	reveal func() string // funkcja, nie napis: formatowanie struktury nie ma czego wypisać
}

// NewSecret wraps a secret value.
func NewSecret(value string) Secret {
	return Secret{reveal: func() string { return value }}
}

// Reveal returns the secret value. Only a Reauthenticator should call it.
func (s Secret) Reveal() string {
	if s.reveal == nil {
		return ""
	}
	return s.reveal()
}

// IsEmpty reports whether the secret is absent or empty.
func (s Secret) IsEmpty() bool { return s.Reveal() == "" }

const redacted = "[secret]"

// String returns a fixed placeholder.
func (Secret) String() string { return redacted }

// GoString returns a fixed placeholder.
func (Secret) GoString() string { return redacted }

// MarshalText returns a fixed placeholder, so that encoders (JSON, XML, loggers) never write the secret.
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }

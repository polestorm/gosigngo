package seal

import (
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/polestorm/gosigngo/internal/cjson"
)

// Ed25519 is the name of the only seal algorithm, as stored in [Seal.Algorithm].
const Ed25519 = "ed25519"

// messagePrefix zaczyna każdą pieczętowaną wiadomość; jest formatem danych (ADR 0004).
const messagePrefix = "gosigngo-seal-v1"

// Purpose says what a seal is for, for example "gosigngo.signature.v1". It is part of the sealed message. It has
// 1 to 64 characters from a-z, 0-9, '.', '-' and '/'.
type Purpose string

func (p Purpose) valid() bool {
	if len(p) == 0 || len(p) > 64 {
		return false
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '/') {
			return false
		}
	}
	return true
}

// KeyID identifies a key: the SHA-256 of the 32-byte Ed25519 public key in lowercase hexadecimal.
type KeyID string

// KeyIDOf returns the identifier of a public key.
func KeyIDOf(public ed25519.PublicKey) KeyID {
	sum := sha256.Sum256(public)
	return KeyID(hex.EncodeToString(sum[:]))
}

// Seal is a seal: the algorithm, the identifier of the key and the signature.
type Seal struct {
	// Algorithm is always Ed25519.
	Algorithm string
	// KeyID identifies the key that made the seal.
	KeyID KeyID
	// Value is the 64-byte Ed25519 signature of Message(purpose, payload).
	Value []byte
}

// Message returns the bytes a seal signs: the prefix "gosigngo-seal-v1", a zero byte, the purpose, a zero byte
// and the payload. A purpose that is not valid gives an error with [CodeInvalidPurpose].
func Message(purpose Purpose, payload []byte) ([]byte, error) {
	if !purpose.valid() {
		return nil, fail(CodeInvalidPurpose, "purpose must be 1 to 64 characters of a-z, 0-9, '.', '-', '/'")
	}
	m := make([]byte, 0, len(messagePrefix)+len(purpose)+len(payload)+2)
	m = append(m, messagePrefix...)
	m = append(m, 0)
	m = append(m, purpose...)
	m = append(m, 0)
	return append(m, payload...), nil
}

// Sign seals payload for a purpose with the key behind signer, which must be an Ed25519 key. The signature the
// signer returns is checked against its public key before it is accepted. Ed25519 is deterministic: the same
// key, purpose and payload give the same seal.
func Sign(signer crypto.Signer, purpose Purpose, payload []byte) (Seal, error) {
	message, err := Message(purpose, payload)
	if err != nil {
		return Seal{}, err
	}
	public, ok := signer.Public().(ed25519.PublicKey)
	if !ok || len(public) != ed25519.PublicKeySize {
		return Seal{}, fail(CodeUnsupportedKey, "the signer does not hold an Ed25519 key")
	}
	value, err := signer.Sign(nil, message, crypto.Hash(0))
	if err != nil {
		return Seal{}, &Error{Code: CodeSignerFailed, Message: "the signer returned an error", Err: err}
	}
	if !ed25519.Verify(public, message, value) {
		return Seal{}, fail(CodeSignerFailed, "the signer returned a signature its public key does not verify")
	}
	return Seal{Algorithm: Ed25519, KeyID: KeyIDOf(public), Value: value}, nil
}

// Verify checks a seal of payload for a purpose against the registry, for the time at which the seal was made
// (the caller takes it from the sealed data). It returns nil when the seal is good, or an [*Error] with one of:
// [CodeUnsupportedAlgorithm], [CodeKeyUnknown], [CodeKeyMismatch], [CodeSealInvalid], [CodeKeyNotValid],
// [CodeKeyRevoked]. A seal made while its key was valid stays good after the key expires or is revoked later.
func Verify(registry Registry, purpose Purpose, payload []byte, s Seal, at time.Time) error {
	message, err := Message(purpose, payload)
	if err != nil {
		return err
	}
	if s.Algorithm != Ed25519 {
		return fail(CodeUnsupportedAlgorithm, "seal algorithm is not ed25519")
	}
	key, ok := registry.Key(s.KeyID)
	if !ok {
		return fail(CodeKeyUnknown, "no key "+shortID(s.KeyID)+" in the registry")
	}
	if err := key.check(s.KeyID); err != nil {
		return err
	}
	if len(s.Value) != ed25519.SignatureSize || !ed25519.Verify(key.PublicKey, message, s.Value) {
		return fail(CodeSealInvalid, "the seal does not verify")
	}
	if at.Before(key.NotBefore) || !key.NotAfter.IsZero() && at.After(key.NotAfter) {
		return fail(CodeKeyNotValid, "key "+shortID(key.ID)+" was not valid at "+formatTime(at))
	}
	if !key.RevokedAt.IsZero() && !at.Before(key.RevokedAt) {
		return fail(CodeKeyRevoked, "key "+shortID(key.ID)+" was revoked at "+formatTime(key.RevokedAt))
	}
	return nil
}

// check sprawdza, że wpis rejestru ma klucz Ed25519 należący do identyfikatora, pod którym go znaleziono.
func (k Key) check(id KeyID) error {
	if len(k.PublicKey) != ed25519.PublicKeySize {
		return fail(CodeUnsupportedKey, "registry entry "+shortID(id)+" does not hold an Ed25519 key")
	}
	derived := KeyIDOf(k.PublicKey)
	if subtle.ConstantTimeCompare([]byte(derived), []byte(id)) != 1 || k.ID != id {
		return fail(CodeKeyMismatch, "registry entry "+shortID(id)+" holds a public key of another identifier")
	}
	return nil
}

// shortID skraca identyfikator klucza w komunikatach.
func shortID(id KeyID) string {
	if len(id) > 12 {
		return string(id[:12]) + "…"
	}
	return string(id)
}

// timeLayout to zapis czasu w formatach danych: RFC 3339, UTC, zawsze trzy cyfry ułamka sekundy.
const timeLayout = "2006-01-02T15:04:05.000Z"

func formatTime(t time.Time) string {
	return t.UTC().Truncate(time.Millisecond).Format(timeLayout)
}

// parseTime przyjmuje tylko zapis, który formatTime by wydał.
func parseTime(s string) (time.Time, bool) {
	t, err := time.Parse(timeLayout, s)
	if err != nil || formatTime(t) != s {
		return time.Time{}, false
	}
	return t, true
}

// MarshalSeal returns a seal as canonical JSON: {"alg":"ed25519","key":"…","value":"…"}, the value in base64.
func MarshalSeal(s Seal) ([]byte, error) {
	var b cjson.Builder
	b.String("alg", s.Algorithm)
	b.String("key", string(s.KeyID))
	b.String("value", base64.StdEncoding.EncodeToString(s.Value))
	out, err := b.Bytes()
	if err != nil {
		return nil, &Error{Code: CodeInvalidFormat, Message: "the seal cannot be written as JSON", Err: err}
	}
	return out, nil
}

// ParseSeal reads a seal written by [MarshalSeal]. Unknown or missing members give [CodeInvalidFormat].
func ParseSeal(data []byte) (Seal, error) {
	v, _, err := cjson.Parse(data)
	if err != nil {
		return Seal{}, &Error{Code: CodeInvalidFormat, Message: "the seal is not valid JSON", Err: err}
	}
	f, ok := stringFields(v, []string{"alg", "key", "value"}, nil)
	if !ok {
		return Seal{}, fail(CodeInvalidFormat, "a seal has exactly the string members alg, key and value")
	}
	value, err := base64.StdEncoding.Strict().DecodeString(f["value"])
	if err != nil {
		return Seal{}, fail(CodeInvalidFormat, "the seal value is not base64")
	}
	return Seal{Algorithm: f["alg"], KeyID: KeyID(f["key"]), Value: value}, nil
}

// stringFields czyta obiekt, którego wszystkie składowe są napisami: wymagane muszą być, opcjonalne mogą,
// innych być nie może.
func stringFields(v cjson.Value, required, optional []string) (map[string]string, bool) {
	if v.Kind != cjson.Object {
		return nil, false
	}
	out := map[string]string{}
	for _, m := range v.Members {
		if m.Value.Kind != cjson.String {
			return nil, false
		}
		known := false
		for _, n := range required {
			known = known || n == m.Name
		}
		for _, n := range optional {
			known = known || n == m.Name
		}
		if !known {
			return nil, false
		}
		out[m.Name] = m.Value.Text
	}
	for _, n := range required {
		if _, ok := out[n]; !ok {
			return nil, false
		}
	}
	return out, true
}

package signature

import (
	"crypto"
	"encoding/hex"
	"time"

	"github.com/polestorm/gosigngo/internal/cjson"
	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
)

// Purpose is the purpose of the seal of a signature.
const Purpose seal.Purpose = "gosigngo.signature.v1"

// Format is the format version written into every signature.
const Format = "gosigngo-signature/v1"

// maxFieldLength ogranicza długość każdego pola tekstowego w bajtach.
const maxFieldLength = 4096

// timeLayout: RFC 3339, UTC, zawsze trzy cyfry ułamka sekundy (jak w rejestrze kluczy, ADR 0004).
const timeLayout = "2006-01-02T15:04:05.000Z"

// Signer is the person who signs.
type Signer struct {
	// AccountID is the immutable identifier of the account, never an e-mail address or a login that can change.
	AccountID string
	// Name is the printed name of the person as it was at the time of signing.
	Name string
}

// Meaning is the meaning of a signature, taken from the closed list of the calling application.
type Meaning struct {
	// Code identifies the meaning in the caller's list, for example "approval".
	Code string
	// Text is the text shown to the signer and printed, for example "I approve this document". It is sealed, so
	// a later change of the caller's list does not change what was signed.
	Text string
}

// Record names one version of a record.
type Record struct {
	// Type is the kind of record in the caller's terms, for example "document".
	Type string
	// ID identifies the record.
	ID string
	// Version identifies the frozen version that is signed.
	Version string
}

// Fields are the fields of a signature that the caller supplies; [New] adds the identifier and the seal.
type Fields struct {
	// Signer is the person who signs.
	Signer Signer
	// Meaning is the meaning of the signature.
	Meaning Meaning
	// Time is the time of signing. It is stored in UTC with millisecond precision.
	Time time.Time
	// TimeSource names the clock the time came from, for example "server-clock/ntp".
	TimeSource string
	// Record is the version of the record that is signed.
	Record Record
	// ContentRule names the version of the rule by which the caller built the content JSON of the record.
	ContentRule string
	// Content is the digest of the canonical content of the record version (package jcs).
	Content jcs.Digest
	// Authentication is the code of the way the signer was authenticated for this signature, for example
	// "password" or "password+totp": 1 to 64 characters of a-z, 0-9, '+', '.', '-', '_'.
	Authentication string
	// SessionID identifies the session in which the signature was executed.
	SessionID string
	// Previous is the ID of the signature of the same record version that precedes this one; empty for the first.
	Previous string
}

// Signature is a sealed signature of a record version.
type Signature struct {
	Fields
	// ID is the SHA-256, in lowercase hexadecimal, of the canonical JSON of the fields the seal covers.
	ID string
	// Seal is the seal of the installation over the same bytes.
	Seal seal.Seal
}

func missing(field string) *Error {
	return &Error{Code: CodeMissingField, Field: field, Message: "required field is empty"}
}

func invalid(field, message string) *Error {
	return &Error{Code: CodeInvalidField, Field: field, Message: message}
}

// validate sprawdza pola podane przez wywołującego.
func (f *Fields) validate() *Error {
	for _, s := range []struct{ name, value string }{
		{"signer.id", f.Signer.AccountID}, {"signer.name", f.Signer.Name},
		{"meaning.code", f.Meaning.Code}, {"meaning.text", f.Meaning.Text},
		{"time_source", f.TimeSource},
		{"record.type", f.Record.Type}, {"record.id", f.Record.ID}, {"record.version", f.Record.Version},
		{"content.rule", f.ContentRule}, {"authentication", f.Authentication}, {"session", f.SessionID},
	} {
		if s.value == "" {
			return missing(s.name)
		}
		if len(s.value) > maxFieldLength {
			return invalid(s.name, "field longer than 4096 bytes")
		}
	}
	if f.Time.IsZero() {
		return missing("time")
	}
	if y := f.Time.UTC().Year(); y < 1 || y > 9999 {
		return invalid("time", "year outside 0001 to 9999")
	}
	for i := 0; i < len(f.Authentication); i++ {
		c := f.Authentication[i]
		if len(f.Authentication) > 64 || !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '.' || c == '-' || c == '_') {
			return invalid("authentication", "must be 1 to 64 characters of a-z, 0-9, '+', '.', '-', '_'")
		}
	}
	expected, err := jcs.Sum(f.Content.Algorithm, nil)
	if err != nil {
		return invalid("content.alg", "unknown digest algorithm")
	}
	if len(f.Content.Sum) != len(expected.Sum) {
		return invalid("content.digest", "digest length does not fit the algorithm")
	}
	if f.Previous != "" && !isID(f.Previous) {
		return invalid("previous", "not a signature identifier")
	}
	return nil
}

// isID mówi, czy napis ma postać identyfikatora podpisu: 64 małe cyfry szesnastkowe.
func isID(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func object(pairs ...string) []byte {
	var b cjson.Builder
	for i := 0; i < len(pairs); i += 2 {
		b.String(pairs[i], pairs[i+1])
	}
	out, _ := b.Bytes() // błąd (napis, którego JSON nie odda) wyjdzie przy kanonikalizacji całości
	if out == nil {
		return []byte("null\x00") // celowo niepoprawny JSON: całość zostanie odrzucona
	}
	return out
}

// body zwraca postać kanoniczną pól objętych pieczęcią.
func (f *Fields) body() ([]byte, *Error) {
	var b cjson.Builder
	b.String("format", Format)
	b.Raw("signer", object("id", f.Signer.AccountID, "name", f.Signer.Name))
	b.Raw("meaning", object("code", f.Meaning.Code, "text", f.Meaning.Text))
	b.String("time", f.Time.UTC().Truncate(time.Millisecond).Format(timeLayout))
	b.String("time_source", f.TimeSource)
	b.Raw("record", object("type", f.Record.Type, "id", f.Record.ID, "version", f.Record.Version))
	b.Raw("content", object("rule", f.ContentRule, "alg", string(f.Content.Algorithm), "digest", hex.EncodeToString(f.Content.Sum)))
	b.String("authentication", f.Authentication)
	b.String("session", f.SessionID)
	b.String("previous", f.Previous)
	out, err := b.Bytes()
	if err != nil {
		return nil, &Error{Code: CodeInvalidField, Message: "a field holds text that JSON cannot carry (invalid UTF-8 or a noncharacter)", Err: err}
	}
	return out, nil
}

// New builds the signature of a record version from the caller's fields and seals it with the installation key
// behind signer. The time is truncated to milliseconds and converted to UTC. An empty required field gives
// [CodeMissingField], a value outside the format [CodeInvalidField]; errors of the signer are *seal.Error.
func New(signer crypto.Signer, fields Fields) (Signature, error) {
	if err := fields.validate(); err != nil {
		return Signature{}, err
	}
	fields.Time = fields.Time.UTC().Truncate(time.Millisecond)
	body, ferr := fields.body()
	if ferr != nil {
		return Signature{}, ferr
	}
	s, err := seal.Sign(signer, Purpose, body)
	if err != nil {
		return Signature{}, err
	}
	return Signature{Fields: fields, ID: idOf(body), Seal: s}, nil
}

func idOf(body []byte) string {
	d, _ := jcs.Sum(jcs.SHA256, body)
	return hex.EncodeToString(d.Sum)
}

// Verify checks the signature itself: the fields are well formed, the identifier is the digest of the sealed
// fields, and the seal verifies against the registry for the time of the signature. It does not look at the
// record: use [Signature.CheckContent] and [CheckChain] for that. It returns nil, an [*Error] or a *seal.Error
// (for example with seal.CodeSealInvalid when any field was changed after signing).
func (s Signature) Verify(registry seal.Registry) error {
	if err := s.Fields.validate(); err != nil {
		return err
	}
	body, ferr := s.Fields.body()
	if ferr != nil {
		return ferr
	}
	if err := seal.Verify(registry, Purpose, body, s.Seal, s.Time); err != nil {
		return err
	}
	if idOf(body) != s.ID {
		return &Error{Code: CodeIDMismatch, Field: "id", Message: "the identifier is not the digest of the sealed fields"}
	}
	return nil
}

// CheckContent checks that the signature is a signature of this version of this record with this content: the
// record reference is equal and the digest of the content equals the one in the signature. A difference gives
// [CodeRecordMismatch] or [CodeContentMismatch].
func (s Signature) CheckContent(record Record, content jcs.Digest) error {
	if s.Record != record {
		return &Error{Code: CodeRecordMismatch, Field: "record", Message: "the signature belongs to another record or version"}
	}
	if !s.Content.Equal(content) {
		return &Error{Code: CodeContentMismatch, Field: "content", Message: "the content differs from the signed content"}
	}
	return nil
}

// CheckChain checks that signatures, in the order given, are the complete chain of signatures of one record
// version: the first has no predecessor, each other names the identifier of the one before it, and all name
// the same record and version. It does not verify the seals: call [Signature.Verify] on each. If head is not
// empty, the last signature must have this identifier; an application that stores the identifier of the latest
// signature with the record detects a signature removed from the end of the chain this way. An empty list is a
// chain only when head is empty.
func CheckChain(signatures []Signature, head string) error {
	broken := func(message string) error { return &Error{Code: CodeChainBroken, Message: message} }
	previous := ""
	for i, s := range signatures {
		if i > 0 && s.Record != signatures[0].Record {
			return &Error{Code: CodeRecordMismatch, Field: "record", Message: "signature " + short(s.ID) + " belongs to another record or version"}
		}
		if s.Previous != previous {
			if i == 0 {
				return broken("the first signature names a predecessor: the start of the chain is missing")
			}
			return broken("signature " + short(s.ID) + " does not follow " + short(previous))
		}
		if !isID(s.ID) {
			return broken("a signature has no valid identifier")
		}
		previous = s.ID
	}
	if head != "" && previous != head {
		return broken("the chain does not end with signature " + short(head))
	}
	return nil
}

func short(id string) string {
	if len(id) > 12 {
		return id[:12] + "…"
	}
	return id
}

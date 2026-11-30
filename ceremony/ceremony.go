package ceremony

import (
	"context"
	"crypto"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/signature"
)

// Session describes the session in which the signature is executed, as the application knows it.
type Session struct {
	// ID identifies the session.
	ID string
	// AccountID is the immutable identifier of the account that owns the session.
	AccountID string
}

// Credentials are what the signer typed to sign. Which of them are required is the business of the
// Reauthenticator.
type Credentials struct {
	// Password is the password of the signer.
	Password Secret
	// Code is a one-time code (TOTP, backup code), if the account uses one.
	Code Secret
}

// Components says how much authentication a signing requires.
type Components int

const (
	// AllComponents: every component of the electronic signature of the person (21 CFR 11.200(a)(1)(ii), and
	// the first signing of a series).
	AllComponents Components = iota
	// OneComponent: at least one component that only the person can use (later signings of a series,
	// 21 CFR 11.200(a)(1)(i)).
	OneComponent
)

// String returns "all" or "one".
func (c Components) String() string {
	if c == OneComponent {
		return "one"
	}
	return "all"
}

// Authentication is the result of a successful re-authentication.
type Authentication struct {
	// AccountID is the account the credentials belong to.
	AccountID string
	// Name is the printed name of the person, as it is now; it goes into the signature.
	Name string
	// Method is the code of what was checked, for example "password" or "password+totp"; it goes into the
	// signature.
	Method string
}

// Reauthenticator checks the credentials of the owner of a session again. An implementation (for example
// goauthgo) must check every component when required is AllComponents, must count and limit failed attempts,
// and must not put secrets into its errors.
type Reauthenticator interface {
	// Reauthenticate returns who was authenticated and how, or an error when the credentials are not good.
	Reauthenticate(ctx context.Context, session Session, credentials Credentials, required Components) (Authentication, error)
}

// Attempt describes what is about to be signed, for the Policy.
type Attempt struct {
	// Session is the session of the request.
	Session Session
	// Signer is the authenticated person.
	Signer signature.Signer
	// Meaning is the meaning of the signature.
	Meaning signature.Meaning
	// Record is the version of the record.
	Record signature.Record
}

// Policy decides whether this person may put this meaning on this version of this record (authority check,
// 21 CFR 11.10(g)).
type Policy interface {
	// MaySign returns nil to allow the signature, an error to deny it.
	MaySign(ctx context.Context, attempt Attempt) error
}

// OutcomeSigned is the outcome of a successful attempt in an [Event]; a failed attempt has the [Code] of its
// error as outcome.
const OutcomeSigned Code = "signed"

// Event reports one signing attempt, successful or not, for the audit trail. It holds no secrets.
type Event struct {
	// Outcome is OutcomeSigned or the code of the failure.
	Outcome Code
	// Time is the time of the attempt from the clock of the Signer, in UTC.
	Time time.Time
	// AccountID is the account named in the request.
	AccountID string
	// SessionID is the session of the request.
	SessionID string
	// Record is the version of the record.
	Record signature.Record
	// MeaningCode is the meaning named in the request.
	MeaningCode string
	// Required says which components the attempt required.
	Required Components
	// Method is the authentication method, when the re-authentication succeeded.
	Method string
	// SignatureID is the identifier of the signature, when the attempt succeeded.
	SignatureID string
}

// EventSink receives every signing attempt. The application writes them to its audit trail and acts on failures
// (21 CFR 11.10(e), 11.300(d)).
type EventSink interface {
	// SignatureAttempt records the event. An error on a successful attempt discards the signature.
	SignatureAttempt(ctx context.Context, event Event) error
}

// Signer executes signings. All fields except Series and DigestAlgorithm are required. A Signer is not modified
// by Sign and may be used from several goroutines if its parts may.
type Signer struct {
	// Key is the installation key.
	Key crypto.Signer
	// Reauthenticator checks the credentials.
	Reauthenticator Reauthenticator
	// Policy decides who may sign what.
	Policy Policy
	// Events receives every attempt.
	Events EventSink
	// Clock returns the current time. The library never reads the system clock itself.
	Clock func() time.Time
	// TimeSource names the clock, for example "server-clock/ntp"; it goes into the signature.
	TimeSource string
	// Meanings is the closed list of meanings a signature may have; the request selects one by its code.
	Meanings []signature.Meaning
	// Series, if set, switches on the series mode of 21 CFR 11.200(a)(1)(i): when it returns true for a session,
	// the session is inside a continuous period of controlled access in which a signing with all components
	// has already been executed, and one component is enough. The application decides this from its own record
	// of events. When Series is nil, every signing requires all components.
	Series func(ctx context.Context, session Session) bool
	// DigestAlgorithm is the algorithm of the content digest; empty means jcs.SHA256.
	DigestAlgorithm jcs.Algorithm
}

// Request is one request to sign.
type Request struct {
	// Session is the current session.
	Session Session
	// AccountID is the person who is signing; it must be the owner of the session.
	AccountID string
	// Credentials are what the person typed to sign.
	Credentials Credentials
	// MeaningCode selects the meaning from the list of the Signer.
	MeaningCode string
	// Record is the frozen version of the record.
	Record signature.Record
	// ContentRule names the version of the rule by which Content was built.
	ContentRule string
	// Content is the content of the record version as JSON; its canonical form is hashed.
	Content []byte
	// Previous is the identifier of the preceding signature of this record version, empty for the first.
	Previous string
}

// Sign executes one signing. On success it returns the sealed signature, which the application stores in the
// same transaction as the change of the record. On failure it returns an [*Error] and no signature. Every
// attempt is reported to the event sink before Sign returns.
func (s *Signer) Sign(ctx context.Context, req Request) (signature.Signature, error) {
	if s.Key == nil || s.Reauthenticator == nil || s.Policy == nil || s.Events == nil || s.Clock == nil || s.TimeSource == "" || len(s.Meanings) == 0 {
		// bez zegara i haka zdarzeń nie ma jak zgłosić próby: to błąd wdrożenia, nie próba podpisu
		return signature.Signature{}, &Error{Code: CodeNotConfigured, Message: "the signer lacks a key, reauthenticator, policy, event sink, clock, time source or meanings"}
	}
	event := Event{
		Time:        s.Clock().UTC().Truncate(time.Millisecond),
		AccountID:   req.AccountID,
		SessionID:   req.Session.ID,
		Record:      req.Record,
		MeaningCode: req.MeaningCode,
		Required:    AllComponents,
	}
	fail := func(code Code, message string, err error) (signature.Signature, error) {
		event.Outcome = code
		event.SignatureID = ""
		// błąd haka przy próbie nieudanej nie zmienia wyniku: próba i tak się nie powiodła
		_ = s.Events.SignatureAttempt(ctx, event)
		return signature.Signature{}, &Error{Code: code, Message: message, Err: err}
	}

	// 1. żądanie i sesja
	if req.Session.ID == "" || req.Session.AccountID == "" || req.AccountID == "" || req.ContentRule == "" ||
		req.Record.Type == "" || req.Record.ID == "" || req.Record.Version == "" {
		return fail(CodeInvalidRequest, "the request lacks the session, the account, the record or the content rule", nil)
	}
	if req.AccountID != req.Session.AccountID {
		return fail(CodeSessionMismatch, "the signer is not the owner of the session", nil)
	}
	var meaning signature.Meaning
	for _, m := range s.Meanings {
		if m.Code == req.MeaningCode && m.Code != "" {
			meaning = m
		}
	}
	if meaning.Code == "" {
		return fail(CodeUnknownMeaning, "the meaning is not in the list of the signer", nil)
	}

	// 2. ponowne uwierzytelnienie; sekrety nie wychodzą poza ten krok
	if s.Series != nil && s.Series(ctx, req.Session) {
		event.Required = OneComponent
	}
	auth, err := s.Reauthenticator.Reauthenticate(ctx, req.Session, req.Credentials, event.Required)
	if err != nil {
		return fail(CodeAuthenticationFailed, "re-authentication failed", err)
	}
	if auth.AccountID != req.Session.AccountID {
		return fail(CodeSessionMismatch, "the authenticated person is not the owner of the session", nil)
	}
	event.Method = auth.Method
	person := signature.Signer{AccountID: auth.AccountID, Name: auth.Name}

	// 3. polityka wywołującego
	if err := s.Policy.MaySign(ctx, Attempt{Session: req.Session, Signer: person, Meaning: meaning, Record: req.Record}); err != nil {
		return fail(CodePolicyDenied, "the policy does not allow this signature", err)
	}

	// 4. skrót treści
	algorithm := s.DigestAlgorithm
	if algorithm == "" {
		algorithm = jcs.SHA256
	}
	content, err := jcs.Options{}.Digest(algorithm, req.Content)
	if err != nil {
		return fail(CodeInvalidContent, "the content cannot be canonicalized", err)
	}

	// 5. struktura i pieczęć
	sig, err := signature.New(s.Key, signature.Fields{
		Signer:         person,
		Meaning:        meaning,
		Time:           event.Time,
		TimeSource:     s.TimeSource,
		Record:         req.Record,
		ContentRule:    req.ContentRule,
		Content:        content,
		Authentication: auth.Method,
		SessionID:      req.Session.ID,
		Previous:       req.Previous,
	})
	if err != nil {
		return fail(CodeSigningFailed, "the signature could not be built or sealed", err)
	}

	// 6. zdarzenie: bez wpisu w ścieżce audytu nie ma podpisu
	event.Outcome, event.SignatureID = OutcomeSigned, sig.ID
	if err := s.Events.SignatureAttempt(ctx, event); err != nil {
		return signature.Signature{}, &Error{Code: CodeEventFailed, Message: "the event sink did not accept the event; the signature was discarded", Err: err}
	}
	return sig, nil
}

package ceremony

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
)

const (
	testPassword = "correct horse battery staple"
	testTOTP     = "tq492817qt"
)

var (
	now      = time.Date(2026, 2, 3, 9, 15, 30, 250_999_000, time.FixedZone("CET", 3600))
	record   = signature.Record{Type: "document", ID: "SOP-12", Version: "3"}
	content  = []byte(`{"number": "SOP-12", "version": 3, "title": "Cleaning of line 2"}`)
	meanings = []signature.Meaning{{Code: "author", Text: "I am the author of this document"}, {Code: "approval", Text: "I approve this document"}}
)

func testKey() ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("gosigngo test key 1"))
	return ed25519.NewKeyFromSeed(seed[:])
}

// fakeAuth to realizacja ponownego uwierzytelnienia w testach: jedno konto z hasłem i kodem; zapisuje wywołania.
type fakeAuth struct {
	calls    []Components
	leakInto bool // błąd zawiera hasło: nieostrożna realizacja
}

func (a *fakeAuth) Reauthenticate(_ context.Context, session Session, c Credentials, required Components) (Authentication, error) {
	a.calls = append(a.calls, required)
	okPassword, okCode := c.Password.Reveal() == testPassword, c.Code.Reveal() == testTOTP
	switch {
	case session.AccountID == "acc-impostor": // konto istnieje, ale poświadczenia należą do kogoś innego
		return Authentication{AccountID: "acc-0042", Name: "Anna Żółkiewska", Method: "password+totp"}, nil
	case required == AllComponents && okPassword && okCode:
		return Authentication{AccountID: session.AccountID, Name: "Anna Żółkiewska", Method: "password+totp"}, nil
	case required == OneComponent && okPassword:
		return Authentication{AccountID: session.AccountID, Name: "Anna Żółkiewska", Method: "password"}, nil
	}
	if a.leakInto {
		return Authentication{}, fmt.Errorf("wrong password %q or code %q", c.Password.Reveal(), c.Code.Reveal())
	}
	return Authentication{}, errors.New("bad credentials")
}

type policyFunc func(Attempt) error

func (f policyFunc) MaySign(_ context.Context, a Attempt) error { return f(a) }

// sink zbiera zdarzenia; fail każe odrzucić zdarzenie o danym wyniku.
type sink struct {
	events []Event
	fail   Code
}

func (s *sink) SignatureAttempt(_ context.Context, e Event) error {
	s.events = append(s.events, e)
	if e.Outcome == s.fail {
		return errors.New("audit trail unavailable")
	}
	return nil
}

func setup() (*Signer, *fakeAuth, *sink) {
	auth, events := &fakeAuth{}, &sink{}
	return &Signer{
		Key:             testKey(),
		Reauthenticator: auth,
		Policy:          policyFunc(func(Attempt) error { return nil }),
		Events:          events,
		Clock:           func() time.Time { return now },
		TimeSource:      "server-clock/ntp",
		Meanings:        meanings,
	}, auth, events
}

func request() Request {
	return Request{
		Session:     Session{ID: "sess-7f3a", AccountID: "acc-0042"},
		AccountID:   "acc-0042",
		Credentials: Credentials{Password: NewSecret(testPassword), Code: NewSecret(testTOTP)},
		MeaningCode: "approval",
		Record:      record,
		ContentRule: "document-content/1",
		Content:     content,
	}
}

func code(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// REQ: CER-001 CER-005 CER-007 CER-009 CER-010
func TestSign(t *testing.T) {
	s, auth, events := setup()
	sig, err := s.Sign(context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}
	registry := seal.Keys{seal.NewKey(testKey().Public().(ed25519.PublicKey), now.AddDate(0, -1, 0))}
	if err := sig.Verify(registry); err != nil {
		t.Fatal(err)
	}
	want, _ := jcs.Options{}.Digest(jcs.SHA256, content)
	if err := sig.CheckContent(record, want); err != nil {
		t.Fatal(err)
	}
	utc := time.Date(2026, 2, 3, 8, 15, 30, 250_000_000, time.UTC)
	if sig.Signer != (signature.Signer{AccountID: "acc-0042", Name: "Anna Żółkiewska"}) || sig.Meaning != meanings[1] ||
		!sig.Time.Equal(utc) || sig.TimeSource != "server-clock/ntp" || sig.Authentication != "password+totp" ||
		sig.SessionID != "sess-7f3a" || sig.ContentRule != "document-content/1" || sig.Previous != "" {
		t.Errorf("signature fields: %+v", sig.Fields)
	}
	if len(auth.calls) != 1 || auth.calls[0] != AllComponents {
		t.Errorf("re-authentication calls: %v", auth.calls)
	}
	wantEvent := Event{Outcome: OutcomeSigned, Time: utc, AccountID: "acc-0042", SessionID: "sess-7f3a", Record: record,
		MeaningCode: "approval", Required: AllComponents, Method: "password+totp", SignatureID: sig.ID}
	if len(events.events) != 1 || events.events[0] != wantEvent {
		t.Errorf("events: %+v", events.events)
	}
	// drugi podpis tej wersji wskazuje pierwszy; skrót SHA-512 na życzenie
	s.DigestAlgorithm = jcs.SHA512
	req := request()
	req.Previous, req.MeaningCode = sig.ID, "author"
	second, err := s.Sign(context.Background(), req)
	if err != nil || second.Previous != sig.ID || second.Content.Algorithm != jcs.SHA512 || second.Verify(registry) != nil {
		t.Errorf("second signature: %+v, %v", second.Fields, err)
	}
	if err := signature.CheckChain([]signature.Signature{sig, second}, second.ID); err != nil {
		t.Errorf("chain: %v", err)
	}
}

// Każda ścieżka odmowy: stały kod, brak podpisu, jedno zdarzenie z tym kodem; kroki po odmowie się nie wykonują.
// REQ: CER-003 CER-004 CER-005 CER-006 CER-008 CER-010 SAFE-005
func TestRefusals(t *testing.T) {
	denied := errors.New("not a qualified person")
	for name, c := range map[string]struct {
		mutate     func(*Signer, *Request)
		want       Code
		authCalled bool
		method     string
	}{
		"no session":             {func(_ *Signer, r *Request) { r.Session.ID = "" }, CodeInvalidRequest, false, ""},
		"no session owner":       {func(_ *Signer, r *Request) { r.Session.AccountID = "" }, CodeInvalidRequest, false, ""},
		"no account":             {func(_ *Signer, r *Request) { r.AccountID = "" }, CodeInvalidRequest, false, ""},
		"no record version":      {func(_ *Signer, r *Request) { r.Record.Version = "" }, CodeInvalidRequest, false, ""},
		"no content rule":        {func(_ *Signer, r *Request) { r.ContentRule = "" }, CodeInvalidRequest, false, ""},
		"other person's session": {func(_ *Signer, r *Request) { r.AccountID = "acc-0007" }, CodeSessionMismatch, false, ""},
		"unknown meaning":        {func(_ *Signer, r *Request) { r.MeaningCode = "release" }, CodeUnknownMeaning, false, ""},
		"empty meaning":          {func(_ *Signer, r *Request) { r.MeaningCode = "" }, CodeUnknownMeaning, false, ""},
		"wrong password":         {func(_ *Signer, r *Request) { r.Credentials.Password = NewSecret("guess") }, CodeAuthenticationFailed, true, ""},
		"missing code":           {func(_ *Signer, r *Request) { r.Credentials.Code = Secret{} }, CodeAuthenticationFailed, true, ""},
		"no credentials":         {func(_ *Signer, r *Request) { r.Credentials = Credentials{} }, CodeAuthenticationFailed, true, ""},
		"credentials of another account": {func(_ *Signer, r *Request) {
			r.Session.AccountID, r.AccountID = "acc-impostor", "acc-impostor"
		}, CodeSessionMismatch, true, ""},
		"policy denies": {func(s *Signer, _ *Request) {
			s.Policy = policyFunc(func(Attempt) error { return denied })
		}, CodePolicyDenied, true, "password+totp"},
		"content not JSON":            {func(_ *Signer, r *Request) { r.Content = []byte(`{"a":`) }, CodeInvalidContent, true, "password+totp"},
		"content with duplicate":      {func(_ *Signer, r *Request) { r.Content = []byte(`{"a":1,"a":2}`) }, CodeInvalidContent, true, "password+totp"},
		"content with inexact number": {func(_ *Signer, r *Request) { r.Content = []byte(`{"n":12345678901234567890}`) }, CodeInvalidContent, true, "password+totp"},
		"previous not an id":          {func(_ *Signer, r *Request) { r.Previous = "first" }, CodeSigningFailed, true, "password+totp"},
		"key of another kind":         {func(s *Signer, _ *Request) { s.Key = otherSigner{} }, CodeSigningFailed, true, "password+totp"},
		"unknown digest":              {func(s *Signer, _ *Request) { s.DigestAlgorithm = "md5" }, CodeInvalidContent, true, "password+totp"},
	} {
		s, auth, events := setup()
		policyCalls := 0
		s.Policy = policyFunc(func(Attempt) error { policyCalls++; return nil })
		req := request()
		c.mutate(s, &req)
		sig, err := s.Sign(context.Background(), req)
		if code(err) != c.want || sig.ID != "" || len(sig.Seal.Value) != 0 {
			t.Errorf("%s: %v, signature %q; want %s", name, err, sig.ID, c.want)
			continue
		}
		if len(events.events) != 1 || events.events[0].Outcome != c.want || events.events[0].SignatureID != "" ||
			events.events[0].Method != c.method || events.events[0].SessionID != req.Session.ID || events.events[0].AccountID != req.AccountID {
			t.Errorf("%s: events %+v", name, events.events)
		}
		if (len(auth.calls) > 0) != c.authCalled {
			t.Errorf("%s: re-authentication called %d times", name, len(auth.calls))
		}
		if c.want == CodeAuthenticationFailed && policyCalls != 0 {
			t.Errorf("%s: policy asked after a failed authentication", name)
		}
	}
	// polityka dostaje osobę potwierdzoną, znaczenie z listy (z tekstem) i zapis
	s, _, _ := setup()
	var got Attempt
	s.Policy = policyFunc(func(a Attempt) error { got = a; return denied })
	_, err := s.Sign(context.Background(), request())
	if !errors.Is(err, denied) || got.Signer.Name != "Anna Żółkiewska" || got.Meaning != meanings[1] || got.Record != record || got.Session.ID != "sess-7f3a" {
		t.Errorf("policy attempt: %+v, %v", got, err)
	}
}

type otherSigner struct{}

func (otherSigner) Public() crypto.PublicKey { return 1 }
func (otherSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	return nil, nil
}

// Hak zdarzeń, który odrzuca zdarzenie udanego podpisu, unieważnia podpis; odrzucenie zdarzenia odmowy nie
// zmienia kodu odmowy.
// REQ: SAFE-005 CER-005
func TestEventSinkFailure(t *testing.T) {
	s, _, events := setup()
	events.fail = OutcomeSigned
	sig, err := s.Sign(context.Background(), request())
	if code(err) != CodeEventFailed || sig.ID != "" || len(events.events) != 1 {
		t.Errorf("sink refuses a success: %v, %q", err, sig.ID)
	}
	s, _, events = setup()
	events.fail = CodeAuthenticationFailed
	req := request()
	req.Credentials.Password = NewSecret("guess")
	if _, err := s.Sign(context.Background(), req); code(err) != CodeAuthenticationFailed {
		t.Errorf("sink refuses a failure: %v", err)
	}
}

// REQ: CER-001
func TestNotConfigured(t *testing.T) {
	for name, strip := range map[string]func(*Signer){
		"key": func(s *Signer) { s.Key = nil }, "reauthenticator": func(s *Signer) { s.Reauthenticator = nil },
		"policy": func(s *Signer) { s.Policy = nil }, "events": func(s *Signer) { s.Events = nil },
		"clock": func(s *Signer) { s.Clock = nil }, "time source": func(s *Signer) { s.TimeSource = "" },
		"meanings": func(s *Signer) { s.Meanings = nil },
	} {
		s, auth, _ := setup()
		strip(s)
		if sig, err := s.Sign(context.Background(), request()); code(err) != CodeNotConfigured || sig.ID != "" || len(auth.calls) != 0 {
			t.Errorf("without %s: %v", name, err)
		}
	}
}

// Tryb serii (§11.200(a)(1)(i)) jest jawną opcją: bez niej każdy podpis wymaga wszystkich składników; z nią
// pierwszy podpis okresu wszystkimi, kolejne jednym, a przerwanie okresu znów wymaga wszystkich.
// REQ: CER-001 CER-002 CER-007
func TestSeries(t *testing.T) {
	ctx := context.Background()
	s, auth, events := setup()
	passwordOnly := request()
	passwordOnly.Credentials.Code = Secret{}
	if _, err := s.Sign(ctx, passwordOnly); code(err) != CodeAuthenticationFailed {
		t.Fatalf("default mode, password only: %v", err)
	}
	continuing := false
	s.Series = func(_ context.Context, session Session) bool { return continuing && session.ID == "sess-7f3a" }
	if _, err := s.Sign(ctx, passwordOnly); code(err) != CodeAuthenticationFailed {
		t.Errorf("first signing of a series with one component: %v", err)
	}
	first, err := s.Sign(ctx, request())
	if err != nil || first.Authentication != "password+totp" {
		t.Fatalf("first signing of a series: %v", err)
	}
	continuing = true
	passwordOnly.Previous = first.ID
	second, err := s.Sign(ctx, passwordOnly)
	if err != nil || second.Authentication != "password" {
		t.Fatalf("later signing with one component: %v, %q", err, second.Authentication)
	}
	noSecret := request()
	noSecret.Credentials = Credentials{}
	if _, err := s.Sign(ctx, noSecret); code(err) != CodeAuthenticationFailed {
		t.Errorf("later signing with no component: %v", err)
	}
	continuing = false // okres przerwany
	if _, err := s.Sign(ctx, passwordOnly); code(err) != CodeAuthenticationFailed {
		t.Errorf("after the period ended, one component: %v", err)
	}
	wantCalls := []Components{AllComponents, AllComponents, AllComponents, OneComponent, OneComponent, AllComponents}
	if fmt.Sprint(auth.calls) != fmt.Sprint(wantCalls) {
		t.Errorf("required components: %v, want %v", auth.calls, wantCalls)
	}
	last := events.events[len(events.events)-3]
	if last.Outcome != OutcomeSigned || last.Required != OneComponent || last.Method != "password" {
		t.Errorf("event of the one-component signing: %+v", last)
	}
	if AllComponents.String() != "all" || OneComponent.String() != "one" {
		t.Error("Components.String")
	}
}

// TestSecretsNeverLeak mierzy część kryterium K6: hasło i kod nie występują w podpisie, zdarzeniach, błędach ani
// w żadnym sposobie wypisania żądania; także wtedy, gdy realizacja uwierzytelnienia nieostrożnie wkłada je do
// swojego błędu.
// REQ: SAFE-002 CER-005 SIG-010
func TestSecretsNeverLeak(t *testing.T) {
	var captured []string
	capture := func(values ...any) {
		for _, v := range values {
			for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x", "%X", "%T", "%p"} {
				captured = append(captured, fmt.Sprintf(verb, v))
			}
			if b, err := json.Marshal(v); err == nil {
				captured = append(captured, string(b))
			}
		}
	}
	run := func(mutate func(*Signer, *fakeAuth, *Request)) {
		s, auth, events := setup()
		req := request()
		mutate(s, auth, &req)
		sig, err := s.Sign(context.Background(), req)
		capture(req, &req, req.Credentials, req.Credentials.Password, &req.Credentials.Code, sig, err)
		if err != nil {
			captured = append(captured, err.Error())
		} else {
			stored, _ := signature.Marshal(sig)
			captured = append(captured, string(stored))
		}
		for _, e := range events.events {
			capture(e)
		}
	}
	run(func(*Signer, *fakeAuth, *Request) {})
	run(func(_ *Signer, a *fakeAuth, r *Request) {
		a.leakInto = true
		r.Credentials.Code = NewSecret("qz731946zq")
	})
	run(func(s *Signer, _ *fakeAuth, _ *Request) {
		s.Policy = policyFunc(func(Attempt) error { return errors.New("no") })
	})
	run(func(_ *Signer, _ *fakeAuth, r *Request) { r.Content = []byte("{") })
	run(func(_ *Signer, _ *fakeAuth, r *Request) { r.MeaningCode = "x" })
	if len(captured) < 100 {
		t.Fatalf("only %d captured texts", len(captured))
	}
	hexOf := func(s string) string { return fmt.Sprintf("%x", s) }
	for _, text := range captured {
		for _, secret := range []string{testPassword, testTOTP, "qz731946zq", hexOf(testPassword), hexOf(testTOTP), strings.ToUpper(hexOf(testPassword))} {
			if strings.Contains(text, secret) {
				t.Fatalf("secret %q found in %q", secret, text)
			}
		}
	}
	// nieostrożny błąd realizacji jest dostępny tylko przez Unwrap, nie w komunikacie pakietu
	s, auth, _ := setup()
	auth.leakInto = true
	req := request()
	req.Credentials.Password = NewSecret("guess")
	_, err := s.Sign(context.Background(), req)
	if inner := errors.Unwrap(err); inner == nil || !strings.Contains(inner.Error(), "guess") || strings.Contains(err.Error(), "guess") {
		t.Errorf("underlying error: %v / %v", err, errors.Unwrap(err))
	}
	// Secret: wartość dostępna tylko przez Reveal
	secret := NewSecret(testPassword)
	if secret.Reveal() != testPassword || secret.IsEmpty() || !(Secret{}).IsEmpty() || (Secret{}).Reveal() != "" || secret.String() != "[secret]" {
		t.Error("Secret accessors")
	}
	if b, _ := json.Marshal(map[string]any{"p": secret}); string(b) != `{"p":"[secret]"}` {
		t.Errorf("JSON of a secret: %s", b)
	}
}

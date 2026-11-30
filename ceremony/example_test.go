package ceremony_test

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/polestorm/gosigngo/ceremony"
	"github.com/polestorm/gosigngo/signature"
)

// passwords stands in for the application's authentication (for example goauthgo).
type passwords map[string]string

func (p passwords) Reauthenticate(_ context.Context, s ceremony.Session, c ceremony.Credentials, _ ceremony.Components) (ceremony.Authentication, error) {
	if want, ok := p[s.AccountID]; !ok || c.Password.Reveal() != want {
		return ceremony.Authentication{}, errors.New("bad credentials")
	}
	return ceremony.Authentication{AccountID: s.AccountID, Name: "Anna Example", Method: "password"}, nil
}

type allowAll struct{}

func (allowAll) MaySign(context.Context, ceremony.Attempt) error { return nil }

type printEvents struct{}

func (printEvents) SignatureAttempt(_ context.Context, e ceremony.Event) error {
	fmt.Println("event:", e.Outcome, e.AccountID, e.MeaningCode, e.Record.ID)
	return nil
}

func ExampleSigner_Sign() {
	seed := sha256.Sum256([]byte("example only"))
	signer := &ceremony.Signer{
		Key:             ed25519.NewKeyFromSeed(seed[:]), // in production: an HSM or KMS behind crypto.Signer
		Reauthenticator: passwords{"acc-0042": "s3cret"},
		Policy:          allowAll{},
		Events:          printEvents{},
		Clock:           func() time.Time { return time.Date(2026, 2, 3, 9, 15, 30, 0, time.UTC) },
		TimeSource:      "server-clock/ntp",
		Meanings:        []signature.Meaning{{Code: "approval", Text: "I approve this document"}},
	}
	request := ceremony.Request{
		Session:     ceremony.Session{ID: "sess-7f3a", AccountID: "acc-0042"},
		AccountID:   "acc-0042",
		Credentials: ceremony.Credentials{Password: ceremony.NewSecret("wrong")},
		MeaningCode: "approval",
		Record:      signature.Record{Type: "document", ID: "SOP-12", Version: "3"},
		ContentRule: "document-content/1",
		Content:     []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 2"}`),
	}
	_, err := signer.Sign(context.Background(), request)
	fmt.Println(err)

	request.Credentials.Password = ceremony.NewSecret("s3cret")
	s, err := signer.Sign(context.Background(), request)
	fmt.Println(s.Signer.Name, "/", s.Meaning.Text, "/", s.Time.Format(time.RFC3339), err)
	// Output:
	// event: authentication-failed acc-0042 approval SOP-12
	// ceremony: re-authentication failed [authentication-failed]
	// event: signed acc-0042 approval SOP-12
	// Anna Example / I approve this document / 2026-02-03T09:15:30Z <nil>
}

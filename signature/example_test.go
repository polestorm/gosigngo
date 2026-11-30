package signature_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
)

func Example() {
	// The installation key; in production it stays behind a crypto.Signer.
	seed := sha256.Sum256([]byte("example only"))
	key := ed25519.NewKeyFromSeed(seed[:])
	first, _ := seal.Introduce(key, seal.NewKey(key.Public().(ed25519.PublicKey), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))) // the first key introduces itself
	registry := seal.Keys{first}

	// The application freezes version 3 of the record and builds its content by its own, versioned rule.
	record := signature.Record{Type: "document", ID: "SOP-12", Version: "3"}
	content, _ := jcs.Options{}.Digest(jcs.SHA256, []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 2"}`))

	s, err := signature.New(key, signature.Fields{
		Signer:         signature.Signer{AccountID: "acc-0042", Name: "Anna Example"},
		Meaning:        signature.Meaning{Code: "approval", Text: "I approve this document"},
		Time:           time.Date(2026, 2, 3, 9, 15, 30, 0, time.UTC),
		TimeSource:     "server-clock/ntp",
		Record:         record,
		ContentRule:    "document-content/1",
		Content:        content,
		Authentication: "password+totp",
		SessionID:      "sess-7f3a",
	})
	fmt.Println(err, s.Verify(registry), s.CheckContent(record, content))

	// Years later somebody edits the record in the database.
	edited, _ := jcs.Options{}.Digest(jcs.SHA256, []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 3"}`))
	fmt.Println(s.CheckContent(record, edited))

	// Or edits the signature itself.
	s.Meaning.Text = "I have read this document"
	fmt.Println(s.Verify(registry))
	// Output:
	// <nil> <nil> <nil>
	// signature: the content differs from the signed content (content) [content-mismatch]
	// seal: the seal does not verify [seal-invalid]
}

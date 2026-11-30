package verify_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
	"github.com/polestorm/gosigngo/verify"
)

func ExampleRecord() {
	seed := sha256.Sum256([]byte("example only"))
	key := ed25519.NewKeyFromSeed(seed[:])
	first, _ := seal.Introduce(key, seal.NewKey(key.Public().(ed25519.PublicKey), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))) // the first key introduces itself
	registry := seal.Keys{first}

	record := signature.Record{Type: "document", ID: "SOP-12", Version: "3"}
	content := []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 2"}`)
	digest, _ := jcs.Options{}.Digest(jcs.SHA256, content)
	s, _ := signature.New(key, signature.Fields{
		Signer:         signature.Signer{AccountID: "acc-0042", Name: "Anna Example"},
		Meaning:        signature.Meaning{Code: "approval", Text: "I approve this document"},
		Time:           time.Date(2026, 2, 3, 9, 15, 30, 0, time.UTC),
		TimeSource:     "server-clock/ntp",
		Record:         record,
		ContentRule:    "document-content/1",
		Content:        digest,
		Authentication: "password+totp",
		SessionID:      "sess-7f3a",
	})

	// What the application has in its tables today: the content, the signatures, the stored head of the chain.
	input := verify.Input{Record: record, Content: content, Signatures: []signature.Signature{s}, Head: s.ID}
	result := verify.Record(registry, input)
	fmt.Println(result.Valid, result.Signatures[0].Verdict, result.Chain)

	// Somebody changed the title in the database.
	input.Content = []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 3"}`)
	result = verify.Record(registry, input)
	fmt.Println(result.Valid, result.Signatures[0].Verdict, result.Chain)

	// Somebody deleted the signature; the record still names it as its latest.
	input.Content, input.Signatures = content, nil
	result = verify.Record(registry, input)
	fmt.Println(result.Valid, result.Chain)
	// Output:
	// true valid chain-valid
	// false content-changed chain-valid
	// false chain-broken
}

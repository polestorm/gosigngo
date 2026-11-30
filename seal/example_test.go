package seal_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/polestorm/gosigngo/seal"
)

func ExampleSign() {
	// In production the private key stays behind a crypto.Signer (a file, an HSM, a KMS).
	seed := sha256.Sum256([]byte("example only"))
	key := ed25519.NewKeyFromSeed(seed[:])
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	first, _ := seal.Introduce(key, seal.NewKey(key.Public().(ed25519.PublicKey), created)) // the first key introduces itself
	registry := seal.Keys{first}

	payload := []byte(`{"record":"SOP-12","version":3}`)
	s, err := seal.Sign(key, "example.record.v1", payload)
	fmt.Println(err)

	signedAt := created.Add(24 * time.Hour)
	fmt.Println(seal.Verify(registry, "example.record.v1", payload, s, signedAt))
	fmt.Println(seal.Verify(registry, "example.record.v1", []byte(`{"record":"SOP-12","version":4}`), s, signedAt))
	fmt.Println(seal.Verify(registry, "example.other.v1", payload, s, signedAt))
	// Output:
	// <nil>
	// <nil>
	// seal: the seal does not verify [seal-invalid]
	// seal: the seal does not verify [seal-invalid]
}

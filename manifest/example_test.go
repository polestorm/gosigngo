package manifest_test

import (
	"fmt"
	"time"

	"github.com/polestorm/gosigngo/manifest"
	"github.com/polestorm/gosigngo/signature"
)

func ExampleNew() {
	// A signature read from the application's table and verified (see packages signature and verify).
	s := signature.Signature{ID: "91a0…", Fields: signature.Fields{
		Signer:  signature.Signer{AccountID: "acc-0042", Name: "Anna Example"},
		Meaning: signature.Meaning{Code: "approval", Text: "I approve this document"},
		Time:    time.Date(2026, 2, 3, 9, 15, 30, 0, time.UTC),
	}}
	m := manifest.New(s, time.FixedZone("CET", 3600))
	fmt.Println(m.Text(manifest.Labels{}))
	fmt.Println(m.Text(manifest.Labels{SignedBy: "Podpisał(a)", Time: "Data i czas", Meaning: "Znaczenie"}))
	// Output:
	// Signed by: Anna Example; Date and time: 2026-02-03 10:15:30 +01:00; Meaning: I approve this document
	// Podpisał(a): Anna Example; Data i czas: 2026-02-03 10:15:30 +01:00; Znaczenie: I approve this document
}

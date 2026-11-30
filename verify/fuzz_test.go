package verify

import (
	"bytes"
	"testing"
)

// FuzzVerify: dowolne bajty jako eksport nie powodują paniki; błąd odczytu ma kod invalid-export; eksport
// odczytany daje raport, którego JSON jest kanoniczny i powtarzalny, każdy werdykt jest jednym ze znanych kodów,
// a raport „ważny” oznacza, że wszystkie podpisy mają werdykt „valid” (docs/fuzzing.md).
// REQ: SAFE-006 VER-005
func FuzzVerify(f *testing.F) {
	e, root := baseline(f)
	stored, err := MarshalExport(e)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(stored)
	for _, sc := range catalog()[:8] {
		m, _ := baseline(f)
		sc.mutate(nil, &m)
		if b, err := MarshalExport(m); err == nil {
			f.Add(b)
		}
	}
	f.Add([]byte(`{"format":"gosigngo-export/v1","keys":{"format":"gosigngo-keys/v1","keys":[]},"records":[]}`))
	known := map[Verdict]bool{Valid: true, ContentChanged: true, ContentUnreadable: true, WrongRecord: true, SealInvalid: true,
		KeyUnknown: true, KeyReplaced: true, KeyNotValid: true, KeyRevoked: true, Malformed: true}
	f.Fuzz(func(t *testing.T, data []byte) {
		e, err := ParseExport(data)
		if err != nil {
			if ve, ok := err.(*Error); !ok || ve.Code != CodeInvalidExport {
				t.Fatalf("error %#v", err)
			}
			return
		}
		rep := VerifyExport(e, root)
		out, err := rep.JSON()
		if err != nil {
			t.Fatalf("report: %v", err)
		}
		if again, _ := VerifyExport(e, root).JSON(); !bytes.Equal(again, out) {
			t.Fatal("two reports of the same export differ")
		}
		allValid := rep.Keys == KeysValid
		for _, r := range rep.Records {
			if r.Chain != ChainValid && r.Chain != ChainBroken {
				t.Fatalf("chain verdict %q", r.Chain)
			}
			allValid = allValid && r.Chain == ChainValid
			for _, s := range r.Signatures {
				if !known[s.Verdict] {
					t.Fatalf("verdict %q", s.Verdict)
				}
				allValid = allValid && s.Verdict == Valid
			}
		}
		if rep.Valid != allValid {
			t.Fatalf("report valid=%v, verdicts say %v", rep.Valid, allValid)
		}
	})
}

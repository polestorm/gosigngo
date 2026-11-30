package jcs

import (
	"encoding/json"
	"testing"
)

// FuzzCanonicalize: dowolne bajty nie powodują paniki; błąd ma znany kod i pozycję w wejściu; wejście przyjęte
// daje poprawny JSON o tych samych wartościach, który jest punktem stałym; tryb ścisły przyjmuje podzbiór wejść
// z tym samym wynikiem; wejście, które odrzuca encoding/json, odrzucamy i my (docs/fuzzing.md).
// REQ: SAFE-006 JCS-011
func FuzzCanonicalize(f *testing.F) {
	for _, c := range accepted {
		f.Add([]byte(c.in))
	}
	in, _, _ := rfcSample(f)
	f.Add(in)
	for _, s := range []string{`{"a":1,"a":2}`, `"\uD800"`, "1e400", "12345678901234567890", "[[[[", "\xEF\xBB\xBF{}", `{"\ufb33":1,"\ud83d\ude00":2}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		checkInvariants(t, in)
		if !json.Valid(in) {
			if _, err := rfcMode.Canonicalize(in); err == nil {
				t.Fatalf("%q: encoding/json rejects it, we accept it", in)
			}
		}
	})
}

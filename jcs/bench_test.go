package jcs

import "testing"

// BenchmarkCanonicalize1MB to szybki podgląd K7 (kanonikalizacja 1 MB JSON < 20 ms); pomiar publikowany robi
// tools/bench (etap 6).
func BenchmarkCanonicalize1MB(b *testing.B) {
	n := 1000
	doc := syntheticDocument(n)
	for len(doc) < 1<<20 {
		n += 500
		doc = syntheticDocument(n)
	}
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Canonicalize(doc); err != nil {
			b.Fatal(err)
		}
	}
}

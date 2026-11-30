package main

import (
	"bytes"
	"math"
	"os/exec"
	"strings"
	"testing"
)

// Tabela z dodatku B RFC 8785 (bez NaN i nieskończoności): wzorzec bitowy IEEE 754 i zapis JSON.
var rfc8785Samples = []struct {
	bits uint64
	want string
}{
	{0x0000000000000000, "0"},
	{0x8000000000000000, "0"},
	{0x0000000000000001, "5e-324"},
	{0x8000000000000001, "-5e-324"},
	{0x7fefffffffffffff, "1.7976931348623157e+308"},
	{0xffefffffffffffff, "-1.7976931348623157e+308"},
	{0x4340000000000000, "9007199254740992"},
	{0xc340000000000000, "-9007199254740992"},
	{0x4430000000000000, "295147905179352830000"},
	{0x44b52d02c7e14af5, "9.999999999999997e+22"},
	{0x44b52d02c7e14af6, "1e+23"},
	{0x44b52d02c7e14af7, "1.0000000000000001e+23"},
	{0x444b1ae4d6e2ef4e, "999999999999999700000"},
	{0x444b1ae4d6e2ef4f, "999999999999999900000"},
	{0x444b1ae4d6e2ef50, "1e+21"},
	{0x3eb0c6f7a0b5ed8c, "9.999999999999997e-7"},
	{0x3eb0c6f7a0b5ed8d, "0.000001"},
	{0x41b3de4355555553, "333333333.3333332"},
	{0x41b3de4355555554, "333333333.33333325"},
	{0x41b3de4355555555, "333333333.3333333"},
	{0x41b3de4355555556, "333333333.3333334"},
	{0x41b3de4355555557, "333333333.33333343"},
	{0xbecbf647612f3696, "-0.0000033333333333333333"},
	{0x43143ff3c1cb0959, "1424953923781206.2"},
}

// Wyrocznia pośrednia zgadza się z tabelą RFC 8785: bez tego porównanie z Node.js sprawdzałoby zły kandydat.
func TestOracleRFC8785Samples(t *testing.T) {
	for _, s := range rfc8785Samples {
		if got := formatECMAScript(math.Float64frombits(s.bits)); got != s.want {
			t.Errorf("%016x: got %s, want %s", s.bits, got, s.want)
		}
	}
}

// Wsad jest wyznaczony ziarnem: pierwsze wartości generatora są stałe (wektor SplitMix64 dla ziarna 0 jest
// powszechnie publikowany), a dwa przebiegi classes dają ten sam ciąg i same wartości skończone.
func TestInputDeterministic(t *testing.T) {
	rng := splitMix64(0)
	for i, want := range []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f} {
		if got := rng.next(); got != want {
			t.Errorf("splitMix64(0) value %d: %#x, want %#x", i, got, want)
		}
	}
	a, b := classes(defaultSeed, 5000), classes(defaultSeed, 5000)
	total := 0
	for i := range a {
		if a[i].name != b[i].name || a[i].count != b[i].count {
			t.Fatalf("class %d differs", i)
		}
		for j := 0; j < a[i].count; j++ {
			x, y := a[i].next(), b[i].next()
			if math.Float64bits(x) != math.Float64bits(y) {
				t.Fatalf("%s value %d differs", a[i].name, j)
			}
			if math.IsNaN(x) || math.IsInf(x, 0) {
				t.Fatalf("%s value %d is not finite", a[i].name, j)
			}
			total++
		}
	}
	if len(edgeCases()) < 5000 {
		t.Errorf("only %d edge cases", len(edgeCases()))
	}
	t.Logf("%d values in %d classes", total, len(a))
}

// Krótki przebieg z prawdziwym odniesieniem: pełna zgodność, a kandydat z błędem jest wykrywany. Bez Node.js
// test jest pomijany (pełny pomiar to uruchomienie narzędzia, nie test).
// REQ: JCS-008
func TestCompareAgainstNode(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found")
	}
	rep, err := compare("node", defaultSeed, 20000, candidate)
	if err != nil {
		t.Fatal(err)
	}
	count, bad := rep.total()
	if bad != 0 || count < 20000 {
		t.Errorf("%d values, %d mismatches: %+v", count, bad, rep.mismatches)
	}
	again, err := compare("node", defaultSeed, 20000, formatECMAScript)
	if err != nil {
		t.Fatal(err)
	}
	if again.digest != rep.digest {
		t.Errorf("reference output differs between two runs: %s, %s", rep.digest, again.digest)
	}

	// Kandydat, który zapisuje 1e+21 jako liczbę całkowitą, musi dać różnice w klasie przypadków brzegowych.
	wrong := func(f float64) string {
		if s := formatECMAScript(f); s != "1e+21" {
			return s
		}
		return "1000000000000000000000"
	}
	rep, err = compare("node", defaultSeed, 100, wrong)
	if err != nil {
		t.Fatal(err)
	}
	if _, bad := rep.total(); bad == 0 || rep.classes[0].name != "edge" || rep.classes[0].mismatches == 0 {
		t.Errorf("a wrong candidate was not detected: %+v", rep.classes)
	}
	var out bytes.Buffer
	writeRaw(&out, rep, "ref", "cand", "none")
	if !strings.Contains(out.String(), "edge\t444b1ae4d6e2ef50\t1e+21\t1000000000000000000000\n") {
		t.Errorf("raw result does not list the mismatch:\n%s", out.String())
	}
}

// Kandydat (pakiet jcs) i wyrocznia pośrednia dają ten sam zapis na całym wsadzie krótkiego przebiegu.
// REQ: JCS-008
func TestCandidateMatchesOracle(t *testing.T) {
	for _, c := range classes(defaultSeed, 200000) {
		for i := 0; i < c.count; i++ {
			f := c.next()
			if got, want := candidate(f), formatECMAScript(f); got != want {
				t.Fatalf("%s %016x: jcs %s, oracle %s", c.name, math.Float64bits(f), got, want)
			}
		}
	}
}

func TestBadArguments(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-n", "-1"}, &out, &errOut); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	if code := run([]string{"-node", "no-such-node-binary"}, &out, &errOut); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}

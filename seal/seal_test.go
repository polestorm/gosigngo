package seal

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

// testKey zwraca klucz testowy wyprowadzony z ustalonego ziarna: żadnych kluczy w plikach (SAFE-007).
func testKey(n int) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("gosigngo test key " + strconv.Itoa(n)))
	return ed25519.NewKeyFromSeed(seed[:])
}

func public(k ed25519.PrivateKey) ed25519.PublicKey { return k.Public().(ed25519.PublicKey) }

func day(d int) time.Time { return time.Date(2026, 1, d, 12, 0, 0, 0, time.UTC) }

func code(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// TestEd25519Vectors: wektory Ed25519 z RFC 8032 pkt 7.1, wycięte z pobranego tekstu RFC, dają klucze publiczne
// i podpisy z RFC; pieczęć złożona przez Sign jest zwykłym podpisem Ed25519 wiadomości Message.
// REQ: SEAL-008 SEAL-001
func TestEd25519Vectors(t *testing.T) {
	b, err := os.ReadFile("../testdata/fetched/rfc/rfc8032.txt")
	if err != nil {
		t.Fatalf("%v\nfetch the test data first: go -C tools/fetch run . -root ../..", err)
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	from, to := strings.Index(text, "\n7.1.  Test Vectors for Ed25519\n"), strings.Index(text, "\n7.2.  Test Vectors for Ed25519ctx\n")
	if from < 0 || to < from {
		t.Fatal("section 7.1 not found in the RFC text")
	}
	hexLine := regexp.MustCompile(`^[0-9a-f]+$`)
	length := regexp.MustCompile(`^MESSAGE \(length (\d+) bytes?\):$`)
	tests := strings.Split(text[from:to], "-----TEST ")[1:]
	if len(tests) != 5 {
		t.Fatalf("%d vectors found, want 5", len(tests))
	}
	for _, block := range tests {
		name, _, _ := strings.Cut(block, "\n")
		fields := map[string][]byte{}
		field, wantLen := "", -1
		for _, line := range strings.Split(block, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case line == "SECRET KEY:" || line == "PUBLIC KEY:" || line == "SIGNATURE:":
				field = line
			case length.MatchString(line):
				field = "MESSAGE"
				wantLen, _ = strconv.Atoi(length.FindStringSubmatch(line)[1])
			case field != "" && hexLine.MatchString(line): // nagłówki i stopki stron nie są wierszami szesnastkowymi
				raw, err := hex.DecodeString(line)
				if err != nil {
					t.Fatal(err)
				}
				fields[field] = append(fields[field], raw...)
			}
		}
		secret, pub, msg, sig := fields["SECRET KEY:"], fields["PUBLIC KEY:"], fields["MESSAGE"], fields["SIGNATURE:"]
		if len(secret) != 32 || len(pub) != 32 || len(sig) != 64 || len(msg) != wantLen {
			t.Fatalf("TEST %s: extraction gave %d, %d, %d, %d bytes (message length %d)", name, len(secret), len(pub), len(msg), len(sig), wantLen)
		}
		key := ed25519.NewKeyFromSeed(secret)
		if !bytes.Equal(public(key), pub) {
			t.Errorf("TEST %s: public key differs", name)
		}
		if got := ed25519.Sign(key, msg); !bytes.Equal(got, sig) {
			t.Errorf("TEST %s: signature differs", name)
		}
		if !ed25519.Verify(pub, msg, sig) {
			t.Errorf("TEST %s: the RFC signature does not verify", name)
		}
		// pieczęć tym samym kluczem: podpis Ed25519 wiadomości z prefiksem, sprawdzalny bez naszego kodu
		s, err := Sign(key, "test.vector", msg)
		if err != nil {
			t.Fatal(err)
		}
		message := append([]byte("gosigngo-seal-v1\x00test.vector\x00"), msg...)
		if !bytes.Equal(s.Value, ed25519.Sign(key, message)) || !ed25519.Verify(pub, message, s.Value) || s.KeyID != KeyIDOf(pub) || s.Algorithm != "ed25519" {
			t.Errorf("TEST %s: the seal is not the Ed25519 signature of the documented message", name)
		}
	}
}

// REQ: SEAL-001 SEAL-002 SEAL-003 SEAL-005 SEAL-009
func TestSignAndVerify(t *testing.T) {
	key := testKey(1)
	reg := Keys{NewKey(public(key), day(1))}
	payload := []byte(`{"record":"SOP-12","version":3}`)
	s, err := Sign(key, "gosigngo.signature.v1", payload)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Sign(key, "gosigngo.signature.v1", payload)
	if !bytes.Equal(s.Value, again.Value) {
		t.Error("two seals of the same bytes differ")
	}
	sum := sha256.Sum256(public(key))
	if string(s.KeyID) != hex.EncodeToString(sum[:]) || len(s.KeyID) != 64 {
		t.Errorf("key id %s", s.KeyID)
	}
	if err := Verify(reg, "gosigngo.signature.v1", payload, s, day(2)); err != nil {
		t.Fatal(err)
	}
	flip := func(b []byte, i int) []byte { c := append([]byte(nil), b...); c[i] ^= 1; return c }
	other := testKey(2)
	swapped := Keys{{ID: s.KeyID, PublicKey: public(other), NotBefore: day(1)}}
	for name, c := range map[string]struct {
		reg     Registry
		purpose Purpose
		payload []byte
		seal    Seal
		want    Code
	}{
		"payload changed":     {reg, "gosigngo.signature.v1", flip(payload, 3), s, CodeSealInvalid},
		"payload extended":    {reg, "gosigngo.signature.v1", append(append([]byte(nil), payload...), ' '), s, CodeSealInvalid},
		"other purpose":       {reg, "gosigngo.checkpoint.v1", payload, s, CodeSealInvalid},
		"purpose moved":       {reg, "gosigngo.signature", append([]byte(".v1"), payload...), s, CodeSealInvalid},
		"value changed":       {reg, "gosigngo.signature.v1", payload, Seal{Ed25519, s.KeyID, flip(s.Value, 0)}, CodeSealInvalid},
		"value truncated":     {reg, "gosigngo.signature.v1", payload, Seal{Ed25519, s.KeyID, s.Value[:63]}, CodeSealInvalid},
		"value empty":         {reg, "gosigngo.signature.v1", payload, Seal{Ed25519, s.KeyID, nil}, CodeSealInvalid},
		"unknown key":         {Keys{}, "gosigngo.signature.v1", payload, s, CodeKeyUnknown},
		"key id of other key": {reg, "gosigngo.signature.v1", payload, Seal{Ed25519, KeyIDOf(public(other)), s.Value}, CodeKeyUnknown},
		"public key swapped":  {swapped, "gosigngo.signature.v1", payload, s, CodeKeyMismatch},
		"algorithm":           {reg, "gosigngo.signature.v1", payload, Seal{"ed448", s.KeyID, s.Value}, CodeUnsupportedAlgorithm},
		"bad purpose":         {reg, "Signature", payload, s, CodeInvalidPurpose},
		"short public key":    {Keys{{ID: s.KeyID, PublicKey: public(key)[:31], NotBefore: day(1)}}, "gosigngo.signature.v1", payload, s, CodeUnsupportedKey},
		"entry id differs":    {registryFunc(func(KeyID) (Key, bool) { return NewKey(public(other), day(1)), true }), "gosigngo.signature.v1", payload, s, CodeKeyMismatch},
	} {
		if err := Verify(c.reg, c.purpose, c.payload, c.seal, day(2)); code(err) != c.want {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
	// pieczęć złożona innym kluczem pod identyfikatorem pierwszego
	forged, _ := Sign(other, "gosigngo.signature.v1", payload)
	forged.KeyID = s.KeyID
	if err := Verify(reg, "gosigngo.signature.v1", payload, forged, day(2)); code(err) != CodeSealInvalid {
		t.Errorf("forged: %v", err)
	}
}

type registryFunc func(KeyID) (Key, bool)

func (f registryFunc) Key(id KeyID) (Key, bool) { return f(id) }

// REQ: SEAL-002
func TestPurpose(t *testing.T) {
	for _, p := range []Purpose{"", "A", "a b", "a\x00b", "a_b", "ż", Purpose(strings.Repeat("a", 65)), "a\n"} {
		if _, err := Message(p, nil); code(err) != CodeInvalidPurpose {
			t.Errorf("%q: %v", p, err)
		}
		if _, err := Sign(testKey(1), p, nil); code(err) != CodeInvalidPurpose {
			t.Errorf("Sign %q: %v", p, err)
		}
	}
	for _, p := range []Purpose{"a", "gosigngo.signature.v1", "x/y-z.0", Purpose(strings.Repeat("a", 64))} {
		m, err := Message(p, []byte("payload"))
		if err != nil || string(m) != "gosigngo-seal-v1\x00"+string(p)+"\x00payload" {
			t.Errorf("%q: %q, %v", p, m, err)
		}
	}
}

// Ważność i wycofanie klucza są oceniane na czas pieczęci: pieczęć złożona w okresie ważności pozostaje poprawna
// po jego końcu, po dodaniu nowego klucza i po późniejszym wycofaniu.
// REQ: SEAL-005 SEAL-006
func TestKeyValidityAndRevocation(t *testing.T) {
	key := testKey(1)
	payload := []byte("x")
	s, _ := Sign(key, "p", payload)
	k := NewKey(public(key), day(10))
	k.NotAfter = day(20)
	revoked := k
	revoked.RevokedAt, revoked.RevocationReason = day(15), "key compromised"
	for _, c := range []struct {
		name string
		key  Key
		at   time.Time
		want Code
	}{
		{"before validity", k, day(9), CodeKeyNotValid},
		{"first instant", k, day(10), ""},
		{"inside", k, day(15), ""},
		{"last instant", k, day(20), ""},
		{"after validity", k, day(20).Add(time.Millisecond), CodeKeyNotValid},
		{"before revocation", revoked, day(14), ""},
		{"just before revocation", revoked, day(15).Add(-time.Millisecond), ""},
		{"at revocation", revoked, day(15), CodeKeyRevoked},
		{"after revocation", revoked, day(16), CodeKeyRevoked},
		{"after revocation and validity", revoked, day(25), CodeKeyNotValid},
	} {
		if err := Verify(Keys{c.key, NewKey(public(testKey(2)), day(18))}, "p", payload, s, c.at); code(err) != c.want {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
	open := NewKey(public(key), day(10))
	if err := Verify(Keys{open}, "p", payload, s, day(10).AddDate(30, 0, 0)); err != nil {
		t.Errorf("open-ended key, 30 years later: %v", err)
	}
}

// failingSigner to crypto.Signer, który zwraca błąd albo zły podpis.
type failingSigner struct {
	key ed25519.PrivateKey
	err error
}

func (f failingSigner) Public() crypto.PublicKey { return f.key.Public() }
func (f failingSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	return make([]byte, 64), nil
}

type rsaLikeSigner struct{}

func (rsaLikeSigner) Public() crypto.PublicKey { return "not a key" }
func (rsaLikeSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	return nil, nil
}

// REQ: SEAL-001 SAFE-004
func TestSignerFailures(t *testing.T) {
	boom := errors.New("hsm offline")
	_, err := Sign(failingSigner{testKey(1), boom}, "p", nil)
	if code(err) != CodeSignerFailed || !errors.Is(err, boom) {
		t.Errorf("signer error: %v", err)
	}
	if _, err := Sign(failingSigner{testKey(1), nil}, "p", nil); code(err) != CodeSignerFailed {
		t.Errorf("wrong signature: %v", err)
	}
	if _, err := Sign(rsaLikeSigner{}, "p", nil); code(err) != CodeUnsupportedKey {
		t.Errorf("other key type: %v", err)
	}
	if _, err := Introduce(rsaLikeSigner{}, NewKey(public(testKey(2)), day(1))); code(err) != CodeUnsupportedKey {
		t.Errorf("Introduce with other key type: %v", err)
	}
	if e := (&Error{Code: CodeSealInvalid, Message: "m"}); e.Error() != "seal: m [seal-invalid]" || e.Unwrap() != nil {
		t.Errorf("Error() = %q", e.Error())
	}
}

// chain buduje rejestr trzech kluczy: pierwszy jest korzeniem i wprowadza sam siebie, każdy następny jest
// wprowadzony przez poprzedni.
func chain(t testing.TB) (Keys, KeyID) {
	t.Helper()
	k1, k2, k3 := testKey(1), testKey(2), testKey(3)
	first, err := Introduce(k1, NewKey(public(k1), day(1)))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Introduce(k1, NewKey(public(k2), day(10)))
	if err != nil {
		t.Fatal(err)
	}
	third, err := Introduce(k2, NewKey(public(k3), day(20)))
	if err != nil {
		t.Fatal(err)
	}
	first.NotAfter = day(12)
	return Keys{first, second, third}, first.ID
}

// REQ: SEAL-007 SEAL-010 SEAL-006 SEAL-004
func TestKeyChain(t *testing.T) {
	keys, root := chain(t)
	if err := keys.VerifyChain(root); err != nil {
		t.Fatal(err)
	}
	if err := (Keys{keys[2], keys[0], keys[1]}).VerifyChain(root); err != nil {
		t.Errorf("order must not matter: %v", err)
	}
	if keys[1].Previous != keys[0].ID || len(keys[1].Introduction) != 64 {
		t.Errorf("second key: %+v", keys[1])
	}
	if keys[0].Previous != root || len(keys[0].Introduction) != 64 {
		t.Errorf("the root key is not introduced by itself: %+v", keys[0])
	}
	clone := func() Keys {
		c := append(Keys(nil), keys...)
		for i := range c {
			c[i].Introduction = append([]byte(nil), c[i].Introduction...)
			c[i].PublicKey = append(ed25519.PublicKey(nil), c[i].PublicKey...)
		}
		return c
	}
	intruder := testKey(9)
	for name, c := range map[string]struct {
		mutate func(Keys) Keys
		want   Code
	}{
		"key inserted without introduction": {func(k Keys) Keys { return append(k, NewKey(public(intruder), day(5))) }, CodeKeyChainBroken},
		"key inserted, introduced by itself": {func(k Keys) Keys {
			n, _ := Introduce(intruder, NewKey(public(intruder), day(5)))
			return append(k, n)
		}, CodeKeyChainBroken},
		"key introduced by an unknown key": {func(k Keys) Keys {
			n, _ := Introduce(intruder, NewKey(public(testKey(8)), day(5)))
			return append(k, n)
		}, CodeKeyChainBroken},
		"middle key removed":      {func(k Keys) Keys { return Keys{k[0], k[2]} }, CodeKeyChainBroken},
		"root removed":            {func(k Keys) Keys { return k[1:] }, CodeKeyChainBroken},
		"wrong root":              {func(k Keys) Keys { k[0], k[1] = k[1], k[0]; return k[:1] }, CodeKeyChainBroken},
		"introduction changed":    {func(k Keys) Keys { k[1].Introduction[5] ^= 1; return k }, CodeKeyChainBroken},
		"start of validity moved": {func(k Keys) Keys { k[1].NotBefore = day(11); return k }, CodeKeyChainBroken},
		"public key replaced":     {func(k Keys) Keys { k[1].PublicKey = public(intruder); return k }, CodeKeyMismatch},
		"key replaced with its id": {func(k Keys) Keys {
			k[1].PublicKey, k[1].ID = public(intruder), KeyIDOf(public(intruder))
			return k
		}, CodeKeyChainBroken},
		"previous changed":                        {func(k Keys) Keys { k[2].Previous = k[0].ID; return k }, CodeKeyChainBroken},
		"duplicate":                               {func(k Keys) Keys { return append(k, k[1]) }, CodeKeyChainBroken},
		"root has previous":                       {func(k Keys) Keys { k[0].Previous = k[1].ID; return k }, CodeKeyChainBroken},
		"root without introduction":               {func(k Keys) Keys { k[0].Previous, k[0].Introduction = "", nil; return k }, CodeKeyChainBroken},
		"root names itself, no seal":              {func(k Keys) Keys { k[0].Introduction = nil; return k }, CodeKeyChainBroken},
		"root introduction changed":               {func(k Keys) Keys { k[0].Introduction[5] ^= 1; return k }, CodeKeyChainBroken},
		"root start of validity moved earlier":    {func(k Keys) Keys { k[0].NotBefore = day(0); return k }, CodeKeyChainBroken},
		"root start of validity moved later":      {func(k Keys) Keys { k[0].NotBefore = day(2); return k }, CodeKeyChainBroken},
		"root introduction is another key's seal": {func(k Keys) Keys { k[0].Introduction = k[1].Introduction; return k }, CodeKeyChainBroken},
		"later key re-introduced by itself": {func(k Keys) Keys {
			n, _ := Introduce(testKey(2), NewKey(public(testKey(2)), day(10)))
			k[1] = n
			return k
		}, CodeKeyChainBroken},
		"introduced after predecessor expired": {func(k Keys) Keys { k[0].NotAfter = day(9); return k }, CodeKeyChainBroken},
		"introduced after predecessor revoked": {func(k Keys) Keys {
			k[0].RevokedAt, k[0].RevocationReason = day(8), "compromised"
			return k
		}, CodeKeyChainBroken},
		"short public key": {func(k Keys) Keys { k[2].PublicKey = k[2].PublicKey[:8]; return k }, CodeUnsupportedKey},
	} {
		if err := c.mutate(clone()).VerifyChain(root); code(err) != c.want {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
	// cykl: dwa klucze wskazujące na siebie nawzajem, poza korzeniem
	a, b := NewKey(public(testKey(5)), day(3)), NewKey(public(testKey(6)), day(3))
	a.Previous, b.Previous = b.ID, a.ID
	a.Introduction, b.Introduction = make([]byte, 64), make([]byte, 64)
	if err := append(clone(), a, b).VerifyChain(root); code(err) != CodeKeyChainBroken {
		t.Errorf("cycle: %v", err)
	}
	// późniejsze wycofanie poprzednika nie psuje łańcucha ani starych pieczęci
	later := clone()
	later[0].RevokedAt, later[0].RevocationReason = day(11), "rotated out"
	if err := later.VerifyChain(root); err != nil {
		t.Errorf("predecessor revoked later: %v", err)
	}
	if _, err := Introduce(testKey(1), Key{ID: "x", PublicKey: public(testKey(2))}); code(err) != CodeKeyMismatch {
		t.Errorf("Introduce with a wrong id: %v", err)
	}
}

// Wzorce bajtów: rejestr kluczy i pieczęć w formacie v1 (format danych jest kontraktem).
// REQ: SEAL-004 SEAL-009 DET-001
func TestGolden(t *testing.T) {
	keys, root := chain(t)
	keys[0].RevokedAt, keys[0].RevocationReason = day(25), "rotated out; \"old\" key"
	registry, err := MarshalKeys(keys)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := Sign(testKey(3), "gosigngo.signature.v1", []byte(`{"record":"SOP-12","version":3}`))
	sealJSON, err := MarshalSeal(s)
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]byte{"keys-v1.json": registry, "seal-v1.json": sealJSON} {
		path := "../testdata/golden/" + name
		if *update {
			if err := os.MkdirAll("../testdata/golden", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file:\n%s", name, got)
		}
	}
	// wzorce czytają się z powrotem do tych samych wartości i przechodzą weryfikację
	stored, err := os.ReadFile("../testdata/golden/keys-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseKeys(stored)
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.VerifyChain(root); err != nil {
		t.Errorf("golden registry: %v", err)
	}
	if back, _ := MarshalKeys(parsed); !bytes.Equal(back, stored) {
		t.Error("the golden registry does not survive a round trip")
	}
	storedSeal, _ := os.ReadFile("../testdata/golden/seal-v1.json")
	ps, err := ParseSeal(storedSeal)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(parsed, "gosigngo.signature.v1", []byte(`{"record":"SOP-12","version":3}`), ps, day(21)); err != nil {
		t.Errorf("golden seal: %v", err)
	}
	if !strings.HasPrefix(string(stored), `{"format":"gosigngo-keys/v1","keys":[{"id":"`) {
		t.Errorf("registry starts with %.60s", stored)
	}
}

// REQ: SEAL-004
func TestParseRejectsOtherFormats(t *testing.T) {
	keys, _ := chain(t)
	good, _ := MarshalKeys(keys)
	id, pub := string(keys[0].ID), `AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`
	var entry func(extra string) string
	intro := `,"previous":"` + id + `","introduction":"` + strings.Repeat("A", 86) + `=="`
	bare := func(extra string) string { return strings.Replace(entry(extra), intro, "", 1) }
	entry = func(extra string) string {
		return `{"format":"gosigngo-keys/v1","keys":[{"id":"` + id + `","public_key":"` + pub + `","not_before":"2026-01-01T12:00:00.000Z"` + intro + extra + `}]}`
	}
	if _, err := ParseKeys([]byte(entry(""))); err != nil {
		t.Fatalf("minimal entry: %v", err)
	}
	for name, in := range map[string]string{
		"not JSON":             `{"format"`,
		"array":                `[]`,
		"other format":         strings.Replace(string(good), "gosigngo-keys/v1", "gosigngo-keys/v2", 1),
		"extra top member":     strings.Replace(string(good), `{"format"`, `{"extra":1,"format"`, 1),
		"keys not array":       `{"format":"gosigngo-keys/v1","keys":{}}`,
		"missing keys":         `{"format":"gosigngo-keys/v1"}`,
		"unknown key member":   entry(`,"note":"x"`),
		"number member":        entry(`,"not_after":5`),
		"time without millis":  entry(`,"not_after":"2026-01-01T12:00:00Z"`),
		"time with offset":     entry(`,"not_after":"2026-01-01T12:00:00.000+01:00"`),
		"time lowercase":       entry(`,"not_after":"2026-01-01t12:00:00.000z"`),
		"revoked, no reason":   entry(`,"revoked_at":"2026-01-01T12:00:00.000Z"`),
		"reason, not revoked":  entry(`,"revocation_reason":"x"`),
		"not introduced":       bare(""),
		"previous alone":       bare(`,"previous":"` + id + `"`),
		"introduction alone":   bare(`,"introduction":"` + strings.Repeat("A", 86) + `=="`),
		"short introduction":   bare(`,"previous":"` + id + `","introduction":"AAAA"`),
		"empty previous":       bare(`,"previous":"","introduction":"` + strings.Repeat("A", 86) + `=="`),
		"public key not b64":   strings.Replace(entry(""), pub, "!!!", 1),
		"public key too short": strings.Replace(entry(""), pub, "AAAA", 1),
		"missing not_before":   `{"format":"gosigngo-keys/v1","keys":[{"id":"x","public_key":"` + pub + `"}]}`,
		"key not object":       `{"format":"gosigngo-keys/v1","keys":["x"]}`,
	} {
		if _, err := ParseKeys([]byte(in)); code(err) != CodeInvalidFormat {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, in := range map[string]string{
		"not JSON": `{`, "missing value": `{"alg":"ed25519","key":"x"}`, "extra": `{"alg":"ed25519","key":"x","value":"","x":""}`,
		"value not b64": `{"alg":"ed25519","key":"x","value":"***"}`, "number": `{"alg":"ed25519","key":"x","value":1}`, "array": `[]`,
	} {
		if _, err := ParseSeal([]byte(in)); code(err) != CodeInvalidFormat {
			t.Errorf("seal, %s: %v", name, err)
		}
	}
	// wartości, których JSON nie odda (niepoprawny UTF-8), są odrzucane przy zapisie
	if _, err := MarshalSeal(Seal{Algorithm: "\xff"}); code(err) != CodeInvalidFormat {
		t.Errorf("MarshalSeal: %v", err)
	}
	bad, _ := Introduce(testKey(1), NewKey(public(testKey(1)), day(1)))
	bad.RevokedAt, bad.RevocationReason = day(2), "\xff"
	if _, err := MarshalKeys(Keys{bad}); code(err) != CodeInvalidFormat {
		t.Errorf("MarshalKeys: %v", err)
	}
	// wpis bez wprowadzenia nie trafia do zapisanego rejestru
	if _, err := MarshalKeys(Keys{NewKey(public(testKey(1)), day(1))}); code(err) != CodeInvalidFormat {
		t.Errorf("MarshalKeys of an entry that is not introduced: %v", err)
	}
	if out, err := MarshalKeys(nil); err != nil || string(out) != `{"format":"gosigngo-keys/v1","keys":[]}` {
		t.Errorf("empty registry: %s, %v", out, err)
	}
}

// Czasy w rejestrze mają precyzję milisekund i są w UTC niezależnie od strefy podanej przez wywołującego.
// REQ: DET-002
func TestTimesAreUTCMilliseconds(t *testing.T) {
	warsaw := time.FixedZone("CET", 3600)
	k, err := Introduce(testKey(1), NewKey(public(testKey(1)), time.Date(2026, 3, 1, 13, 0, 0, 123456789, warsaw)))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := MarshalKeys(Keys{k})
	if !strings.Contains(string(out), `"not_before":"2026-03-01T12:00:00.123Z"`) {
		t.Errorf("%s", out)
	}
	back, err := ParseKeys(out)
	if err != nil || !back[0].NotBefore.Equal(k.NotBefore) {
		t.Errorf("round trip: %v, %v", back, err)
	}
}

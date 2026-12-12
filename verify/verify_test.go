package verify

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"flag"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

func testKey(n int) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("gosigngo test key " + strconv.Itoa(n)))
	return ed25519.NewKeyFromSeed(seed[:])
}

func pub(k ed25519.PrivateKey) ed25519.PublicKey { return k.Public().(ed25519.PublicKey) }

func day(d int) time.Time { return time.Date(2026, 1, d, 12, 0, 0, 0, time.UTC) }

var (
	sop      = signature.Record{Type: "document", ID: "SOP-12", Version: "3"}
	form     = signature.Record{Type: "form", ID: "F-7", Version: "1"}
	sopBody  = []byte(`{"number":"SOP-12","version":3,"title":"Cleaning of line 2","steps":["rinse","dry"]}`)
	formBody = []byte(`{"number":"F-7","fields":{"lot":"A1","qty":10}}`)
)

func sign(t testing.TB, key ed25519.PrivateKey, rec signature.Record, body []byte, account, meaning, previous string, at time.Time) signature.Signature {
	t.Helper()
	content, err := jcs.Options{MaxSize: -1}.Digest(jcs.SHA256, body)
	if err != nil {
		t.Fatal(err)
	}
	s, err := signature.New(key, signature.Fields{
		Signer:         signature.Signer{AccountID: account, Name: "Person " + account},
		Meaning:        signature.Meaning{Code: meaning, Text: "Meaning: " + meaning},
		Time:           at,
		TimeSource:     "server-clock/ntp",
		Record:         rec,
		ContentRule:    "content/1",
		Content:        content,
		Authentication: "password+totp",
		SessionID:      "sess-" + account,
		Previous:       previous,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// baseline buduje eksport wzorcowy: dwa klucze (drugi wprowadzony przez pierwszy dnia 10, pierwszy ważny do
// dnia 12), SOP-12 w wersji 3 z trzema podpisami (dwa pierwszym kluczem, trzeci drugim) i formularz z jednym.
func baseline(t testing.TB) (Export, seal.KeyID) {
	t.Helper()
	k1, k2 := testKey(1), testKey(2)
	first, err := seal.Introduce(k1, seal.NewKey(pub(k1), day(1)))
	if err != nil {
		t.Fatal(err)
	}
	second, err := seal.Introduce(k1, seal.NewKey(pub(k2), day(10)))
	if err != nil {
		t.Fatal(err)
	}
	first.NotAfter = day(12)
	a := sign(t, k1, sop, sopBody, "acc-1", "author", "", day(5))
	b := sign(t, k1, sop, sopBody, "acc-2", "review", a.ID, day(6))
	c := sign(t, k2, sop, sopBody, "acc-3", "approval", b.ID, day(15))
	f := sign(t, k2, form, formBody, "acc-1", "entry", "", day(16))
	return Export{
		Keys: seal.Keys{first, second},
		Records: []Input{
			{Record: sop, Content: sopBody, Signatures: []signature.Signature{a, b, c}, Head: c.ID},
			{Record: form, Content: formBody, Signatures: []signature.Signature{f}, Head: f.ID},
		},
	}, first.ID
}

func verdicts(res Result) string {
	var v []string
	for _, s := range res.Signatures {
		v = append(v, string(s.Verdict))
	}
	return strings.Join(v, " ") + " / " + string(res.Chain)
}

// REQ: VER-001 VER-002 VER-003
func TestBaselineIsValid(t *testing.T) {
	e, root := baseline(t)
	rep := VerifyExport(e, root)
	if !rep.Valid || rep.Keys != KeysValid || len(rep.Records) != 2 {
		t.Fatalf("%+v", rep)
	}
	if got := verdicts(rep.Records[0]); got != "valid valid valid / chain-valid" {
		t.Errorf("SOP-12: %s", got)
	}
	s := rep.Records[0].Signatures[2]
	if s.Signer.AccountID != "acc-3" || s.Meaning.Code != "approval" || s.Time != "2026-01-15T12:00:00.000Z" || s.Detail != "" {
		t.Errorf("signature result: %+v", s)
	}
	if rep := VerifyExport(e, ""); !rep.Valid || rep.Keys != KeysNotChecked {
		t.Errorf("without a root key: %+v", rep.Keys)
	}
	if res := Record(e.Keys, Input{Record: sop, Content: sopBody}); !res.Valid || res.Chain != ChainValid || len(res.Signatures) != 0 {
		t.Errorf("no signatures: %+v", res)
	}
	// treść zapisana inaczej (białe znaki, kolejność, zapis liczby) to ta sama treść
	e.Records[0].Content = []byte(" { \"version\": 3.0, \"title\": \"Cleaning of line 2\",\n \"steps\": [\"rinse\", \"dry\"], \"number\": \"SOP-12\" } ")
	if rep := VerifyExport(e, root); !rep.Valid {
		t.Errorf("content spelled differently: %s", verdicts(rep.Records[0]))
	}
}

// scenario to pozycja katalogu ingerencji: co zrobił napastnik i jaki werdykt musi dostać zapis SOP-12 w wersji 3.
type scenario struct {
	name   string
	what   string
	mutate func(t *testing.T, e *Export)
	want   string // werdykty podpisów SOP-12 i łańcucha
	keys   Verdict
}

func catalog() []scenario {
	edit := func(i int, f func(s *signature.Signature)) func(*testing.T, *Export) {
		return func(_ *testing.T, e *Export) { f(&e.Records[0].Signatures[i]) }
	}
	attacker := testKey(9)
	return []scenario{
		{"content", "the content of the record version was edited in the database",
			func(_ *testing.T, e *Export) {
				e.Records[0].Content = bytes.Replace(sopBody, []byte("line 2"), []byte("line 3"), 1)
			},
			"content-changed content-changed content-changed / chain-valid", KeysValid},
		{"content-number", "one digit of a number in the content was changed",
			func(_ *testing.T, e *Export) {
				e.Records[0].Content = bytes.Replace(sopBody, []byte(`"version":3`), []byte(`"version":4`), 1)
			},
			"content-changed content-changed content-changed / chain-valid", KeysValid},
		{"content-broken", "the content was replaced by something that is not JSON",
			func(_ *testing.T, e *Export) { e.Records[0].Content = []byte(`{"number":`) },
			"content-unreadable content-unreadable content-unreadable / chain-valid", KeysValid},
		{"meaning", "the meaning of the approval was changed to a weaker one",
			edit(2, func(s *signature.Signature) { s.Meaning = signature.Meaning{Code: "review", Text: "Meaning: review"} }),
			"valid valid seal-invalid / chain-valid", KeysValid},
		{"meaning-text", "only the text of the meaning was changed",
			edit(2, func(s *signature.Signature) { s.Meaning.Text = "I have seen this document" }),
			"valid valid seal-invalid / chain-valid", KeysValid},
		{"time", "the time of a signature was moved by one second",
			edit(1, func(s *signature.Signature) { s.Time = s.Time.Add(time.Second) }),
			"valid seal-invalid valid / chain-valid", KeysValid},
		{"person", "the account of the signer was replaced by another account",
			edit(2, func(s *signature.Signature) { s.Signer.AccountID = "acc-1" }),
			"valid valid seal-invalid / chain-valid", KeysValid},
		{"person-name", "the printed name of the signer was changed",
			edit(0, func(s *signature.Signature) { s.Signer.Name = "Somebody Else" }),
			"seal-invalid valid valid / chain-valid", KeysValid},
		{"authentication", "the authentication method was upgraded on paper",
			edit(0, func(s *signature.Signature) { s.Authentication = "password+totp+card" }),
			"seal-invalid valid valid / chain-valid", KeysValid},
		{"session", "the session of a signature was changed",
			edit(0, func(s *signature.Signature) { s.SessionID = "sess-other" }),
			"seal-invalid valid valid / chain-valid", KeysValid},
		{"moved-to-other-record", "the signature of the form was copied onto the SOP as its approval",
			func(_ *testing.T, e *Export) { e.Records[0].Signatures[2] = e.Records[1].Signatures[0] },
			"valid valid wrong-record / chain-broken", KeysValid},
		{"moved-to-other-version", "the signatures of version 3 were attached to version 4 with the same content",
			func(_ *testing.T, e *Export) { e.Records[0].Record.Version = "4" },
			"wrong-record wrong-record wrong-record / chain-valid", KeysValid},
		{"record-reference-edited", "the record reference inside a signature was edited to fit another version",
			edit(2, func(s *signature.Signature) { s.Record.Version = "4" }),
			"valid valid seal-invalid / chain-broken", KeysValid},
		{"content-digest-edited", "the content and the digest in the signature were changed together",
			func(t *testing.T, e *Export) {
				e.Records[0].Content = bytes.Replace(sopBody, []byte("line 2"), []byte("line 3"), 1)
				d, _ := jcs.Options{}.Digest(jcs.SHA256, e.Records[0].Content)
				for i := range e.Records[0].Signatures {
					e.Records[0].Signatures[i].Content = d
				}
			},
			"seal-invalid seal-invalid seal-invalid / chain-valid", KeysValid},
		{"seal-edited", "one byte of a seal was changed",
			edit(1, func(s *signature.Signature) {
				s.Seal.Value = append([]byte{s.Seal.Value[0] ^ 0x80}, s.Seal.Value[1:]...)
			}),
			"valid seal-invalid valid / chain-valid", KeysValid},
		{"key-replaced", "the public key of the second key was replaced in the registry, the identifier kept",
			func(_ *testing.T, e *Export) { e.Keys[1].PublicKey = pub(attacker) },
			"valid valid key-replaced / chain-valid", KeysBroken},
		{"forged-with-own-key", "the approval was replaced by one sealed with the attacker's key, which is not in the registry",
			func(t *testing.T, e *Export) {
				e.Records[0].Signatures[2] = sign(t, attacker, sop, sopBody, "acc-3", "approval", e.Records[0].Signatures[1].ID, day(15))
				e.Records[0].Head = e.Records[0].Signatures[2].ID
			},
			"valid valid key-unknown / chain-valid", KeysValid},
		{"forged-key-added", "the attacker's key was added to the registry and everything re-signed with it",
			func(t *testing.T, e *Export) {
				own, _ := seal.Introduce(attacker, seal.NewKey(pub(attacker), day(1)))
				e.Keys = append(e.Keys, own)
				a := sign(t, attacker, sop, sopBody, "acc-1", "author", "", day(5))
				b := sign(t, attacker, sop, sopBody, "acc-2", "review", a.ID, day(6))
				c := sign(t, attacker, sop, sopBody, "acc-3", "approval", b.ID, day(15))
				e.Records[0].Signatures, e.Records[0].Head = []signature.Signature{a, b, c}, c.ID
			},
			"valid valid valid / chain-valid", KeysBroken},
		{"root-validity-moved", "the start of validity of the first key was moved in the registry",
			func(_ *testing.T, e *Export) { e.Keys[0].NotBefore = day(2) },
			"valid valid valid / chain-valid", KeysBroken},
		{"key-revoked-before", "the second key was revoked (compromised) before the time of the approval",
			func(_ *testing.T, e *Export) {
				e.Keys[1].RevokedAt, e.Keys[1].RevocationReason = day(14), "compromised"
			},
			"valid valid key-revoked / chain-valid", KeysValid},
		{"signed-after-expiry", "a signature was made with the first key after its validity had ended",
			func(t *testing.T, e *Export) {
				s := sign(t, testKey(1), sop, sopBody, "acc-3", "approval", e.Records[0].Signatures[1].ID, day(13))
				e.Records[0].Signatures[2], e.Records[0].Head = s, s.ID
			},
			"valid valid key-not-valid / chain-valid", KeysValid},
		{"backdated-before-key", "a signature claims a time before its key existed",
			func(t *testing.T, e *Export) {
				s := sign(t, testKey(2), sop, sopBody, "acc-3", "approval", e.Records[0].Signatures[1].ID, day(7))
				e.Records[0].Signatures[2], e.Records[0].Head = s, s.ID
			},
			"valid valid key-not-valid / chain-valid", KeysValid},
		{"key-removed", "the second key was removed from the registry",
			func(_ *testing.T, e *Export) { e.Keys = e.Keys[:1] },
			"valid valid key-unknown / chain-valid", KeysValid},
		{"chain-middle-removed", "the review was removed from the chain",
			func(_ *testing.T, e *Export) {
				s := e.Records[0].Signatures
				e.Records[0].Signatures = []signature.Signature{s[0], s[2]}
			},
			"valid valid / chain-broken", KeysValid},
		{"chain-first-removed", "the author's signature was removed",
			func(_ *testing.T, e *Export) { e.Records[0].Signatures = e.Records[0].Signatures[1:] },
			"valid valid / chain-broken", KeysValid},
		{"chain-last-removed", "the approval was removed from the end; the record still names it as the latest",
			func(_ *testing.T, e *Export) { e.Records[0].Signatures = e.Records[0].Signatures[:2] },
			"valid valid / chain-broken", KeysValid},
		{"chain-all-removed", "all signatures were removed; the record still names the latest",
			func(_ *testing.T, e *Export) { e.Records[0].Signatures = nil },
			" / chain-broken", KeysValid},
		{"chain-reordered", "the review and the approval were swapped",
			func(_ *testing.T, e *Export) { s := e.Records[0].Signatures; s[1], s[2] = s[2], s[1] },
			"valid valid valid / chain-broken", KeysValid},
		{"chain-duplicated", "the approval appears twice",
			func(_ *testing.T, e *Export) {
				e.Records[0].Signatures = append(e.Records[0].Signatures, e.Records[0].Signatures[2])
			},
			"valid valid valid valid / chain-broken", KeysValid},
		{"chain-inserted", "a genuine signature of the same person from a second chain was inserted",
			func(t *testing.T, e *Export) {
				extra := sign(t, testKey(2), sop, sopBody, "acc-3", "approval", "", day(15))
				e.Records[0].Signatures = append(e.Records[0].Signatures[:2:2], extra)
				e.Records[0].Head = extra.ID
			},
			"valid valid valid / chain-broken", KeysValid},
		{"previous-edited", "the link of the approval was pointed at the author's signature",
			edit(2, func(s *signature.Signature) { s.Previous = "" }),
			"valid valid seal-invalid / chain-broken", KeysValid},
		{"id-edited", "the identifier of a signature was replaced",
			func(_ *testing.T, e *Export) {
				e.Records[0].Signatures[2].ID = strings.Repeat("ab", 32)
				e.Records[0].Head = e.Records[0].Signatures[2].ID
			},
			"valid valid malformed / chain-valid", KeysValid},
	}
}

// TestTamperCatalog mierzy kryterium K3: każdy scenariusz katalogu ingerencji jest wykryty, z oczekiwanym stałym
// werdyktem, tak samo na strukturach i po przejściu przez zapisany eksport; zapis nietknięty (formularz)
// pozostaje ważny.
// REQ: VER-004 VER-002 VER-003
func TestTamperCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, sc := range catalog() {
		if seen[sc.name] || sc.what == "" {
			t.Fatalf("scenario %q is repeated or has no description", sc.name)
		}
		seen[sc.name] = true
		e, root := baseline(t)
		sc.mutate(t, &e)
		check := func(how string, rep Report) {
			if rep.Valid {
				t.Errorf("%s (%s): NOT DETECTED: %s", sc.name, how, sc.what)
			}
			if got := verdicts(rep.Records[0]); got != sc.want || rep.Keys != sc.keys {
				t.Errorf("%s (%s): %s, keys %s; want %s, keys %s", sc.name, how, got, rep.Keys, sc.want, sc.keys)
			}
			for _, s := range rep.Records[0].Signatures {
				if (s.Verdict == Valid) != (s.Detail == "") {
					t.Errorf("%s (%s): verdict %s with detail %q", sc.name, how, s.Verdict, s.Detail)
				}
			}
			if sc.name != "key-replaced" && sc.name != "key-revoked-before" && sc.name != "key-removed" && !rep.Records[1].Valid {
				t.Errorf("%s (%s): the untouched record is no longer valid: %s", sc.name, how, verdicts(rep.Records[1]))
			}
		}
		check("structures", VerifyExport(e, root))
		stored, err := MarshalExport(e)
		if err != nil {
			if sc.name == "content-broken" {
				continue // treści, która nie jest JSON, nie da się zapisać w eksporcie
			}
			t.Errorf("%s: MarshalExport: %v", sc.name, err)
			continue
		}
		back, err := ParseExport(stored)
		if err != nil {
			t.Errorf("%s: ParseExport: %v", sc.name, err)
			continue
		}
		check("stored export", VerifyExport(back, root))
	}
	if len(seen) < 30 {
		t.Errorf("only %d scenarios", len(seen))
	}
	t.Logf("%d scenarios, all detected", len(seen))
}

// Bez identyfikatora ostatniego podpisu przy zapisie usunięcie podpisu z końca łańcucha nie jest wykrywalne
// z samych podpisów, bez klucza korzenia nie jest wykrywalna podmiana całego rejestru, a koniec ważności klucza
// nie jest objęty żadną pieczęcią: test zapisuje te trzy ograniczenia (ADR 0004, ADR 0005), żeby nie zniknęły
// po cichu.
// REQ: VER-003
func TestKnownLimits(t *testing.T) {
	e, root := baseline(t)
	e.Records[0].Signatures, e.Records[0].Head = e.Records[0].Signatures[:2], ""
	if rep := VerifyExport(e, root); !rep.Valid {
		t.Errorf("tail removal without a stored head is reported: %s", verdicts(rep.Records[0]))
	}
	e, _ = baseline(t)
	attacker := testKey(9)
	own, _ := seal.Introduce(attacker, seal.NewKey(pub(attacker), day(1)))
	e.Keys = seal.Keys{own}
	s := sign(t, attacker, sop, sopBody, "acc-1", "author", "", day(5))
	e.Records = []Input{{Record: sop, Content: sopBody, Signatures: []signature.Signature{s}, Head: s.ID}}
	if rep := VerifyExport(e, ""); !rep.Valid || rep.Keys != KeysNotChecked {
		t.Errorf("replaced registry without a root key: %+v", rep.Keys)
	}
	if rep := VerifyExport(e, seal.KeyIDOf(pub(testKey(1)))); rep.Valid || rep.Keys != KeysBroken {
		t.Errorf("replaced registry with the root key known: %+v", rep.Keys)
	}
	// koniec ważności (tak samo wycofanie) zmienia się po wprowadzeniu klucza, więc nie obejmuje go pieczęć
	// wprowadzająca: usunięcie go z rejestru przechodzi; chroni przed tym kopia rejestru poza bazą (CR-018)
	e, root = baseline(t)
	e.Keys[0].NotAfter = time.Time{}
	if rep := VerifyExport(e, root); !rep.Valid || rep.Keys != KeysValid {
		t.Errorf("end of validity removed from the root key entry: %+v", rep.Keys)
	}
}

// TestEveryByteOfTheExport: zmiana jednego bitu w dowolnym bajcie zapisanego eksportu wzorcowego daje eksport,
// którego nie da się odczytać, albo raport „nieważny”. Wyjątkiem jest tylko koniec ważności wpisu klucza (we
// wzorcu ma go korzeń), którego żadna pieczęć nie obejmuje, bo zmienia się po wprowadzeniu klucza: chroni go
// kopia rejestru poza bazą (ADR 0004). Początek ważności korzenia obejmuje jego własna pieczęć (SEAL-010).
// REQ: VER-004 SIG-003 SEAL-007 SEAL-010
func TestEveryByteOfTheExport(t *testing.T) {
	e, root := baseline(t)
	stored, err := MarshalExport(e)
	if err != nil {
		t.Fatal(err)
	}
	// zakres niechroniony: wartość not_after pierwszego klucza (korzenia)
	rootEntry := bytes.Index(stored, []byte(`{"id":"`+string(root)+`"`))
	rootEnd := rootEntry + bytes.IndexByte(stored[rootEntry:], '}')
	unprotected := func(i int) bool {
		if i < rootEntry || i > rootEnd {
			return false
		}
		for _, name := range []string{`"not_after":"`} {
			from := rootEntry + bytes.Index(stored[rootEntry:rootEnd], []byte(name)) + len(name)
			if i >= from && i < from+len("2026-01-01T12:00:00.000Z") {
				return true
			}
		}
		return false
	}
	bits := []byte{0x01, 0x04, 0x20}
	if testing.Short() {
		bits = bits[:1]
	}
	undetected, skipped, tried := 0, 0, 0
	for i := range stored {
		for _, bit := range bits {
			changed := append([]byte(nil), stored...)
			changed[i] ^= bit
			tried++
			back, err := ParseExport(changed)
			if err != nil {
				continue
			}
			if rep := VerifyExport(back, root); !rep.Valid {
				continue
			}
			if unprotected(i) {
				skipped++
				continue
			}
			undetected++
			if undetected <= 5 {
				lo, hi := max(0, i-30), min(len(stored), i+30)
				t.Errorf("byte %d, bit %#x not detected: …%s… became …%s…", i, bit, stored[lo:hi], changed[lo:hi])
			}
		}
	}
	if undetected > 0 {
		t.Errorf("%d of %d changes not detected", undetected, tried)
	}
	t.Logf("%d bytes, %d single-bit changes; %d accepted changes inside the end of validity of the root key entry", len(stored), tried, skipped)
}

// REQ: VER-005 VER-007 DET-001
func TestGoldenExportAndReport(t *testing.T) {
	e, root := baseline(t)
	stored, err := MarshalExport(e)
	if err != nil {
		t.Fatal(err)
	}
	e.Records[0].Content = bytes.Replace(sopBody, []byte("line 2"), []byte("line 3"), 1)
	e.Records[1].Signatures[0].Meaning.Code = "release"
	bad := VerifyExport(e, root)
	good, _ := VerifyExport(mustParse(t, stored), root).JSON()
	badJSON, err := bad.JSON()
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]byte{"export-v1.json": stored, "report-valid-v1.json": good, "report-invalid-v1.json": badJSON} {
		path := "../testdata/golden/" + name
		if *update {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file:\n%s", name, got)
		}
	}
	if again, _ := MarshalExport(mustParse(t, stored)); !bytes.Equal(again, stored) {
		t.Error("the export does not survive a round trip")
	}
	if !bytes.HasPrefix(good, []byte(`{"format":"gosigngo-report/v1","keys":"keys-valid","keys_detail":"","records":[`)) || !bytes.HasSuffix(good, []byte(`"valid":true}`)) {
		t.Errorf("report: %.120s", good)
	}
	if !bytes.Contains(badJSON, []byte(`"verdict":"content-changed"`)) || !bytes.Contains(badJSON, []byte(`"verdict":"seal-invalid"`)) || !bytes.HasSuffix(badJSON, []byte(`"valid":false}`)) {
		t.Errorf("report of the changed export: %s", badJSON)
	}
	if canonical, err := jcs.Canonicalize(good); err != nil || !bytes.Equal(canonical, good) {
		t.Error("the report is not canonical JSON")
	}
}

func mustParse(t testing.TB, data []byte) Export {
	t.Helper()
	e, err := ParseExport(data)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// REQ: VER-007
func TestParseExportStrict(t *testing.T) {
	e, _ := baseline(t)
	stored, _ := MarshalExport(e)
	good := string(stored)
	replace := func(old, new string) string {
		out := strings.Replace(good, old, new, 1)
		if out == good {
			t.Fatalf("%s not in the export", old)
		}
		return out
	}
	for name, in := range map[string]string{
		"not JSON":             `{"format"`,
		"array":                `[]`,
		"other format":         replace(`gosigngo-export/v1`, `gosigngo-export/v2`),
		"extra member":         replace(`{"format"`, `{"extra":1,"format"`),
		"missing records":      `{"format":"gosigngo-export/v1","keys":{"format":"gosigngo-keys/v1","keys":[]}}`,
		"records not array":    `{"format":"gosigngo-export/v1","keys":{"format":"gosigngo-keys/v1","keys":[]},"records":{}}`,
		"bad registry":         replace(`gosigngo-keys/v1`, `gosigngo-keys/v0`),
		"record without head":  replace(`,"head":"`+e.Records[0].Head+`"`, ``),
		"record extra member":  replace(`,"head":"`, `,"note":"x","head":"`),
		"head not string":      replace(`"head":"`+e.Records[0].Head+`"`, `"head":null`),
		"reference extra":      replace(`"record":{"id":"SOP-12"`, `"record":{"extra":"x","id":"SOP-12"`),
		"reference number":     replace(`"record":{"id":"SOP-12","type":"document","version":"3"},"signatures"`, `"record":{"id":"SOP-12","type":"document","version":3},"signatures"`),
		"signature bad":        replace(`"format":"gosigngo-signature/v1"`, `"format":"gosigngo-signature/v9"`),
		"signature not object": `{"format":"gosigngo-export/v1","keys":{"format":"gosigngo-keys/v1","keys":[]},"records":[{"record":{"id":"a","type":"b","version":"c"},"content":1,"head":"","signatures":[1]}]}`,
	} {
		_, err := ParseExport([]byte(in))
		var ve *Error
		if !errors.As(err, &ve) || ve.Code != CodeInvalidExport || !strings.HasPrefix(err.Error(), "verify: ") {
			t.Errorf("%s: %v", name, err)
		}
	}
	empty, err := ParseExport([]byte(`{"format":"gosigngo-export/v1","keys":{"format":"gosigngo-keys/v1","keys":[]},"records":[{"record":{"id":"a","type":"b","version":"c"},"content":[1,"x"],"head":"","signatures":[]}]}`))
	if err != nil || len(empty.Records) != 1 || string(empty.Records[0].Content) != `[1,"x"]` {
		t.Errorf("record without signatures: %+v, %v", empty, err)
	}
	if rep := VerifyExport(empty, ""); !rep.Valid {
		t.Error("a record without signatures and without a head is not valid")
	}
	for name, bad := range map[string]Export{
		"content":   {Records: []Input{{Record: sop, Content: []byte("{")}}},
		"reference": {Records: []Input{{Record: signature.Record{Type: "\xff"}, Content: []byte("1")}}},
		"signature": {Records: []Input{{Record: sop, Content: []byte("1"), Signatures: []signature.Signature{{}}}}},
		"keys":      {Keys: seal.Keys{{ID: "\xff"}}},
		"head":      {Records: []Input{{Record: sop, Content: []byte("1"), Head: "\xff"}}},
	} {
		if _, err := MarshalExport(bad); err == nil {
			t.Errorf("MarshalExport accepts a bad %s", name)
		}
	}
}

// Eksport większy niż domyślny limit kanonikalizatora (16 MiB) daje się zapisać, odczytać i zweryfikować:
// limit rozmiaru chroni przed cudzym wejściem, a nie ogranicza tego, co biblioteka sama składa. Znalezione
// 2026-12-12 pomiarem dużych eksportów (tools/bench -export): zapis kończył się błędem limit-size.
// REQ: VER-008
func TestLargeExport(t *testing.T) {
	body := []byte(`{"blob":"` + strings.Repeat("a", 17<<20) + `"}`)
	k := testKey(1)
	first, err := seal.Introduce(k, seal.NewKey(pub(k), day(1)))
	if err != nil {
		t.Fatal(err)
	}
	s := sign(t, k, sop, body, "acc-1", "author", "", day(5))
	e := Export{Keys: seal.Keys{first}, Records: []Input{{Record: sop, Content: body, Signatures: []signature.Signature{s}, Head: s.ID}}}
	data, err := MarshalExport(e)
	if err != nil {
		t.Fatalf("MarshalExport: %v", err)
	}
	if len(data) <= jcs.DefaultMaxSize {
		t.Fatalf("the export has %d bytes, not more than the default limit", len(data))
	}
	parsed, err := ParseExport(data)
	if err != nil {
		t.Fatalf("ParseExport: %v", err)
	}
	if rep := VerifyExport(parsed, first.ID); !rep.Valid || rep.Keys != KeysValid {
		t.Errorf("%+v", rep)
	}
}

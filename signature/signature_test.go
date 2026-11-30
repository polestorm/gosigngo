package signature

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"flag"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

func testKey(n int) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("gosigngo test key " + strconv.Itoa(n)))
	return ed25519.NewKeyFromSeed(seed[:])
}

var (
	installKey = testKey(1)
	signedAt   = time.Date(2026, 2, 3, 9, 15, 30, 250_000_000, time.UTC)
	registry   = seal.Keys{seal.NewKey(installKey.Public().(ed25519.PublicKey), signedAt.AddDate(0, -1, 0))}
	recordV3   = Record{Type: "document", ID: "SOP-12", Version: "3"}
	contentV3  = []byte(`{"title":"Cleaning of line 2","body":"…","number":"SOP-12","version":3}`)
)

func digest(t testing.TB, content []byte) jcs.Digest {
	t.Helper()
	d, err := jcs.Options{}.Digest(jcs.SHA256, content)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func fields(t testing.TB) Fields {
	return Fields{
		Signer:         Signer{AccountID: "acc-0042", Name: "Anna Żółkiewska"},
		Meaning:        Meaning{Code: "author", Text: "I am the author of this document"},
		Time:           signedAt,
		TimeSource:     "server-clock/ntp",
		Record:         recordV3,
		ContentRule:    "document-content/1",
		Content:        digest(t, contentV3),
		Authentication: "password+totp",
		SessionID:      "sess-7f3a",
	}
}

func code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return string(e.Code)
	}
	var se *seal.Error
	if errors.As(err, &se) {
		return "seal:" + string(se.Code)
	}
	return ""
}

// REQ: SIG-001 SIG-003 SIG-004 SIG-005 SIG-006 SIG-007 SIG-009 SIG-010
func TestNewAndVerify(t *testing.T) {
	s, err := New(installKey, fields(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(registry); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckContent(recordV3, digest(t, contentV3)); err != nil {
		t.Fatal(err)
	}
	// identyfikator jest skrótem opieczętowanej treści: ta sama treść daje ten sam identyfikator i pieczęć
	again, _ := New(installKey, fields(t))
	if again.ID != s.ID || !bytes.Equal(again.Seal.Value, s.Seal.Value) || len(s.ID) != 64 {
		t.Errorf("not deterministic: %s, %s", s.ID, again.ID)
	}
	out, err := Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	// pieczęć obejmuje postać kanoniczną wszystkich składowych poza id i seal; sprawdzalne bez naszego kodu
	body, _ := jcs.Canonicalize(out)
	i, j := bytes.Index(body, []byte(`,"id":"`)), bytes.Index(body, []byte(`,"seal":{`))
	if i < 0 || j < 0 {
		t.Fatalf("stored form: %s", out)
	}
	stripped := append(append(append([]byte(nil), body[:i]...), body[i+len(`,"id":"`)+64+1:j]...), body[bytes.Index(body, []byte(`},"session"`))+1:]...)
	message := append([]byte("gosigngo-seal-v1\x00gosigngo.signature.v1\x00"), stripped...)
	if !ed25519.Verify(installKey.Public().(ed25519.PublicKey), message, s.Seal.Value) {
		t.Errorf("the seal is not an Ed25519 signature of the documented message over\n%s", stripped)
	}
	if sum := sha256.Sum256(stripped); s.ID != strings.ToLower(hexString(sum[:])) {
		t.Errorf("the id is not the SHA-256 of the sealed members")
	}
	// czas: UTC, milisekundy; strefa wywołującego nie zmienia wyniku
	f := fields(t)
	f.Time = signedAt.In(time.FixedZone("CET", 3600)).Add(123 * time.Microsecond)
	zoned, _ := New(installKey, f)
	if zoned.ID != s.ID || !zoned.Time.Equal(signedAt) || !strings.Contains(string(out), `"time":"2026-02-03T09:15:30.250Z"`) {
		t.Errorf("time handling: %v, %s", zoned.Time, out)
	}
	// sekrety: struktura nie ma pola, w którym mogłyby się znaleźć (SIG-010); nazwy składowych zapisu są stałe
	for _, name := range []string{"password", "secret", "totp_code", "otp"} {
		if strings.Contains(string(out), `"`+name+`"`) {
			t.Errorf("stored form has a member %s", name)
		}
	}
}

func hexString(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, 2*len(b))
	for _, c := range b {
		out = append(out, digits[c>>4], digits[c&15])
	}
	return string(out)
}

// TestTamperFields to część katalogu ingerencji (K3) na poziomie jednego podpisu: zmiana dowolnego pola po
// podpisie, w strukturze albo w zapisanym JSON, jest wykryta ze stałym kodem; podpis przeniesiony na inny zapis
// albo inną wersję nie pasuje. Pełny katalog z rejestrem kluczy i łańcuchem: TestTamperCatalog w pakiecie verify.
// REQ: SIG-003 SIG-007 VER-004
func TestTamperFields(t *testing.T) {
	s, _ := New(installKey, fields(t))
	other := digest(t, []byte(`{"title":"Cleaning of line 2","body":"… and line 3","number":"SOP-12","version":3}`))
	otherKey := testKey(2)
	for name, c := range map[string]struct {
		mutate func(*Signature)
		want   string
	}{
		"person id":      {func(s *Signature) { s.Signer.AccountID = "acc-0043" }, "seal:seal-invalid"},
		"person name":    {func(s *Signature) { s.Signer.Name = "Jan Kowalski" }, "seal:seal-invalid"},
		"meaning code":   {func(s *Signature) { s.Meaning.Code = "approval" }, "seal:seal-invalid"},
		"meaning text":   {func(s *Signature) { s.Meaning.Text = "I approve this document" }, "seal:seal-invalid"},
		"time":           {func(s *Signature) { s.Time = s.Time.Add(time.Millisecond) }, "seal:seal-invalid"},
		"time source":    {func(s *Signature) { s.TimeSource = "tsa" }, "seal:seal-invalid"},
		"record type":    {func(s *Signature) { s.Record.Type = "form" }, "seal:seal-invalid"},
		"record id":      {func(s *Signature) { s.Record.ID = "SOP-13" }, "seal:seal-invalid"},
		"record version": {func(s *Signature) { s.Record.Version = "4" }, "seal:seal-invalid"},
		"content rule":   {func(s *Signature) { s.ContentRule = "document-content/2" }, "seal:seal-invalid"},
		"content digest": {func(s *Signature) { s.Content = other }, "seal:seal-invalid"},
		"content alg":    {func(s *Signature) { s.Content.Algorithm = jcs.SHA512 }, "invalid-field"},
		"authentication": {func(s *Signature) { s.Authentication = "password" }, "seal:seal-invalid"},
		"session":        {func(s *Signature) { s.SessionID = "sess-0000" }, "seal:seal-invalid"},
		"previous":       {func(s *Signature) { s.Previous = s.ID }, "seal:seal-invalid"},
		"seal value":     {func(s *Signature) { s.Seal.Value = append([]byte{s.Seal.Value[0] ^ 1}, s.Seal.Value[1:]...) }, "seal:seal-invalid"},
		"seal key":       {func(s *Signature) { s.Seal.KeyID = seal.KeyIDOf(otherKey.Public().(ed25519.PublicKey)) }, "seal:key-unknown"},
		"id":             {func(s *Signature) { s.ID = strings.Repeat("0", 64) }, "id-mismatch"},
		"field emptied":  {func(s *Signature) { s.Meaning.Text = "" }, "missing-field"},
		"resealed by another key": {func(s *Signature) {
			f := s.Fields
			f.Meaning = Meaning{"approval", "I approve this document"}
			*s, _ = New(otherKey, f)
		}, "seal:key-unknown"},
	} {
		m := s
		m.Seal.Value = append([]byte(nil), s.Seal.Value...)
		c.mutate(&m)
		if err := m.Verify(registry); code(err) != c.want {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
	// ten sam atak na zapisanym JSON: zmiana jednego znaku w każdej wartości
	stored, _ := Marshal(s)
	for _, pair := range [][2]string{
		{`"acc-0042"`, `"acc-0043"`}, {`Anna`, `Anka`}, {`"author"`, `"owner"`}, {`I am the author`, `I am an author`},
		{`09:15:30.250Z`, `09:15:30.251Z`}, {`"SOP-12"`, `"SOP-13"`}, {`"version":"3"`, `"version":"4"`},
		{`password+totp`, `password`}, {`sess-7f3a`, `sess-7f3b`}, {`document-content/1`, `document-content/2`},
		{`"previous":""`, `"previous":"` + s.ID + `"`},
	} {
		changed := bytes.Replace(stored, []byte(pair[0]), []byte(pair[1]), 1)
		if bytes.Equal(changed, stored) {
			t.Fatalf("%s not found in %s", pair[0], stored)
		}
		p, err := Parse(changed)
		if err != nil {
			t.Errorf("%s: Parse: %v", pair[0], err)
			continue
		}
		if err := p.Verify(registry); code(err) != "seal:seal-invalid" {
			t.Errorf("%s changed in the stored form: %v", pair[0], err)
		}
	}
	// podpis przeniesiony: inny zapis, inna wersja, inna treść
	for name, c := range map[string]struct {
		record  Record
		content jcs.Digest
		want    string
	}{
		"same":            {recordV3, s.Content, ""},
		"other record":    {Record{"document", "SOP-13", "3"}, s.Content, "record-mismatch"},
		"other version":   {Record{"document", "SOP-12", "4"}, s.Content, "record-mismatch"},
		"other type":      {Record{"form", "SOP-12", "3"}, s.Content, "record-mismatch"},
		"content changed": {recordV3, other, "content-mismatch"},
		"other algorithm": {recordV3, jcs.Digest{Algorithm: jcs.SHA512, Sum: s.Content.Sum}, "content-mismatch"},
	} {
		if err := s.CheckContent(c.record, c.content); code(err) != c.want {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// REQ: SIG-001 SIG-010
func TestValidation(t *testing.T) {
	for name, c := range map[string]struct {
		mutate func(*Fields)
		want   string
		field  string
	}{
		"no account":      {func(f *Fields) { f.Signer.AccountID = "" }, "missing-field", "signer.id"},
		"no name":         {func(f *Fields) { f.Signer.Name = "" }, "missing-field", "signer.name"},
		"no meaning code": {func(f *Fields) { f.Meaning.Code = "" }, "missing-field", "meaning.code"},
		"no meaning text": {func(f *Fields) { f.Meaning.Text = "" }, "missing-field", "meaning.text"},
		"no time":         {func(f *Fields) { f.Time = time.Time{} }, "missing-field", "time"},
		"no time source":  {func(f *Fields) { f.TimeSource = "" }, "missing-field", "time_source"},
		"no record type":  {func(f *Fields) { f.Record.Type = "" }, "missing-field", "record.type"},
		"no record id":    {func(f *Fields) { f.Record.ID = "" }, "missing-field", "record.id"},
		"no version":      {func(f *Fields) { f.Record.Version = "" }, "missing-field", "record.version"},
		"no rule":         {func(f *Fields) { f.ContentRule = "" }, "missing-field", "content.rule"},
		"no auth":         {func(f *Fields) { f.Authentication = "" }, "missing-field", "authentication"},
		"no session":      {func(f *Fields) { f.SessionID = "" }, "missing-field", "session"},
		"auth with space": {func(f *Fields) { f.Authentication = "password totp" }, "invalid-field", "authentication"},
		"auth upper":      {func(f *Fields) { f.Authentication = "Password" }, "invalid-field", "authentication"},
		"auth long":       {func(f *Fields) { f.Authentication = strings.Repeat("a", 65) }, "invalid-field", "authentication"},
		"long name":       {func(f *Fields) { f.Signer.Name = strings.Repeat("a", 4097) }, "invalid-field", "signer.name"},
		"no digest":       {func(f *Fields) { f.Content = jcs.Digest{} }, "invalid-field", "content.alg"},
		"unknown alg":     {func(f *Fields) { f.Content.Algorithm = "md5" }, "invalid-field", "content.alg"},
		"short digest":    {func(f *Fields) { f.Content.Sum = f.Content.Sum[:16] }, "invalid-field", "content.digest"},
		"previous not id": {func(f *Fields) { f.Previous = "first" }, "invalid-field", "previous"},
		"year 10000":      {func(f *Fields) { f.Time = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) }, "invalid-field", "time"},
		"invalid UTF-8":   {func(f *Fields) { f.Signer.Name = "A\xffB" }, "invalid-field", ""},
		"noncharacter":    {func(f *Fields) { f.Meaning.Text = "x" + string(rune(0xFFFF)) }, "invalid-field", ""},
	} {
		f := fields(t)
		c.mutate(&f)
		s, err := New(installKey, f)
		var e *Error
		if !errors.As(err, &e) || string(e.Code) != c.want || e.Field != c.field || s.ID != "" {
			t.Errorf("%s: %v, want %s (%s)", name, err, c.want, c.field)
		}
	}
	// znaki, które JSON musi zapisać sekwencją ucieczki, przechodzą bez zmian przez zapis i odczyt
	f := fields(t)
	f.Signer.Name = "O'Brien \"Bob\" \\ <b>\n\tŻółć 😀"
	s, err := New(installKey, f)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := Marshal(s)
	back, err := Parse(out)
	if err != nil || back.Signer.Name != f.Signer.Name || back.Verify(registry) != nil {
		t.Errorf("round trip of special characters: %q, %v", back.Signer.Name, err)
	}
	if _, err := New(testSigner{}, fields(t)); code(err) != "seal:unsupported-key" {
		t.Errorf("signer of another kind: %v", err)
	}
	if e := (&Error{Code: CodeInvalidField, Field: "time", Message: "m", Err: errors.New("x")}); e.Error() != "signature: m (time): x [invalid-field]" || e.Unwrap() == nil {
		t.Errorf("Error() = %q", e.Error())
	}
}

// REQ: SIG-008
func TestChain(t *testing.T) {
	sign := func(previous, account, meaning string, rec Record, minute int) Signature {
		f := fields(t)
		f.Signer.AccountID, f.Meaning.Code, f.Previous, f.Record = account, meaning, previous, rec
		f.Time = signedAt.Add(time.Duration(minute) * time.Minute)
		s, err := New(installKey, f)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a := sign("", "acc-1", "author", recordV3, 0)
	b := sign(a.ID, "acc-2", "review", recordV3, 1)
	c := sign(b.ID, "acc-3", "approval", recordV3, 2)
	foreign := sign(b.ID, "acc-3", "approval", Record{"document", "SOP-12", "4"}, 2)
	orphan := sign("", "acc-9", "approval", recordV3, 3)
	for name, tc := range map[string]struct {
		chain []Signature
		head  string
		want  string
	}{
		"complete":                 {[]Signature{a, b, c}, "", ""},
		"complete with head":       {[]Signature{a, b, c}, c.ID, ""},
		"single":                   {[]Signature{a}, a.ID, ""},
		"empty":                    {nil, "", ""},
		"empty, head expected":     {nil, a.ID, "chain-broken"},
		"middle removed":           {[]Signature{a, c}, "", "chain-broken"},
		"first removed":            {[]Signature{b, c}, "", "chain-broken"},
		"last removed, head known": {[]Signature{a, b}, c.ID, "chain-broken"},
		"reordered":                {[]Signature{a, c, b}, "", "chain-broken"},
		"repeated":                 {[]Signature{a, b, b}, "", "chain-broken"},
		"second start inserted":    {[]Signature{a, orphan}, "", "chain-broken"},
		"entry of another version": {[]Signature{a, b, foreign}, "", "record-mismatch"},
		"entry replaced by orphan": {[]Signature{orphan, b, c}, "", "chain-broken"},
	} {
		if err := CheckChain(tc.chain, tc.head); code(err) != tc.want {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
	// podpis z łańcucha jednej wersji nie daje się wstawić do łańcucha innej, nawet z poprawną pieczęcią
	if err := foreign.Verify(registry); err != nil {
		t.Fatal(err)
	}
	noID := a
	noID.ID = ""
	if err := CheckChain([]Signature{noID}, ""); code(err) != "chain-broken" {
		t.Errorf("signature without id: %v", err)
	}
}

// Wzorzec bajtów zapisanego podpisu w formacie v1 (format danych jest kontraktem).
// REQ: SIG-012 SIG-002 DET-001
func TestGolden(t *testing.T) {
	first, _ := New(installKey, fields(t))
	f := fields(t)
	f.Signer, f.Meaning, f.Previous = Signer{"acc-0007", "Piotr Nowak"}, Meaning{"approval", "I approve this document"}, first.ID
	f.Time, f.Authentication = signedAt.Add(26*time.Hour), "password"
	second, _ := New(installKey, f)
	a, _ := Marshal(first)
	b, _ := Marshal(second)
	got := append(append(append([]byte(nil), a...), '\n'), append(b, '\n')...)
	path := "../testdata/golden/signatures-v1.jsonl"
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
		t.Errorf("signatures differ from the golden file:\n%s", got)
	}
	// wzorzec czyta się z powrotem, przechodzi weryfikację i tworzy łańcuch
	var chain []Signature
	for _, line := range bytes.Split(bytes.TrimSpace(want), []byte("\n")) {
		s, err := Parse(line)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Verify(registry); err != nil {
			t.Errorf("golden signature %s: %v", s.ID, err)
		}
		if again, _ := Marshal(s); !bytes.Equal(again, line) {
			t.Errorf("golden signature does not survive a round trip")
		}
		chain = append(chain, s)
	}
	if err := CheckChain(chain, second.ID); err != nil || len(chain) != 2 {
		t.Errorf("golden chain: %v", err)
	}
	if !bytes.HasPrefix(want, []byte(`{"authentication":"password+totp","content":{"alg":"sha-256","digest":"`)) || !bytes.Contains(want, []byte(`"format":"gosigngo-signature/v1"`)) {
		t.Errorf("stored form starts with %.80s", want)
	}
}

// REQ: SIG-011 SIG-002
func TestParseStrict(t *testing.T) {
	s, _ := New(installKey, fields(t))
	good, _ := Marshal(s)
	replace := func(old, new string) string {
		out := strings.Replace(string(good), old, new, 1)
		if out == string(good) {
			t.Fatalf("%s not in %s", old, good)
		}
		return out
	}
	for name, c := range map[string]struct{ in, want string }{
		"not JSON":             {`{"format"`, "invalid-format"},
		"array":                {`[]`, "invalid-format"},
		"empty object":         {`{}`, "invalid-format"},
		"future format":        {replace(`gosigngo-signature/v1`, `gosigngo-signature/v2`), "unsupported-format"},
		"format not string":    {replace(`"format":"gosigngo-signature/v1"`, `"format":1`), "invalid-format"},
		"unknown member":       {replace(`{"authentication"`, `{"a":"x","authentication"`), "invalid-format"},
		"secret smuggled in":   {replace(`"session":`, `"password":"hunter2","session":`), "invalid-format"},
		"missing member":       {replace(`"session":"sess-7f3a",`, ``), "invalid-format"},
		"member of wrong kind": {replace(`"session":"sess-7f3a"`, `"session":7`), "invalid-format"},
		"extra in signer":      {replace(`"signer":{`, `"signer":{"email":"a@b.c",`), "invalid-format"},
		"extra in seal":        {replace(`"seal":{`, `"seal":{"x":"y",`), "invalid-format"},
		"version as number":    {replace(`"version":"3"`, `"version":3`), "invalid-format"},
		"time without millis":  {replace(`09:15:30.250Z`, `09:15:30Z`), "invalid-format"},
		"time with offset":     {replace(`09:15:30.250Z`, `09:15:30.250+00:00`), "invalid-format"},
		"digest uppercase":     {replace(`"digest":"`+hexString(s.Content.Sum)[:4], `"digest":"`+strings.ToUpper(hexString(s.Content.Sum)[:4])), "invalid-format"},
		"digest truncated":     {replace(hexString(s.Content.Sum), hexString(s.Content.Sum)[:62]), "invalid-format"},
		"id not hex":           {replace(`"id":"`+s.ID, `"id":"`+strings.Repeat("z", 64)), "invalid-format"},
		"seal value not b64":   {replace(`"value":"`, `"value":"*`), "invalid-format"},
		"authentication upper": {replace(`password+totp`, `Password+totp`), "invalid-format"},
		"empty name":           {replace(`Anna Żółkiewska`, ``), "invalid-format"},
		"duplicate member":     {replace(`"session":"sess-7f3a"`, `"session":"sess-7f3a","session":"x"`), "invalid-format"},
	} {
		if _, err := Parse([]byte(c.in)); code(err) != c.want {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
	// zapis z białymi znakami i inną kolejnością składowych to ten sam podpis
	loose := strings.Replace(string(good), `{"authentication"`, "{\n \"authentication\"", 1)
	p, err := Parse([]byte(loose))
	if err != nil || p.ID != s.ID || p.Verify(registry) != nil {
		t.Errorf("loose spelling: %v", err)
	}
	if _, err := Marshal(Signature{}); code(err) != "missing-field" {
		t.Errorf("Marshal of an empty signature: %v", err)
	}
}

// testSigner to crypto.Signer bez klucza Ed25519.
type testSigner struct{}

func (testSigner) Public() crypto.PublicKey { return 42 }
func (testSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	return nil, nil
}

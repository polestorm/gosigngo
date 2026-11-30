package manifest

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/signature"
)

func sign(t testing.TB, name, meaning string) signature.Signature {
	t.Helper()
	seed := sha256.Sum256([]byte("gosigngo test key 1"))
	content, _ := jcs.Options{}.Digest(jcs.SHA256, []byte(`{"a":1}`))
	s, err := signature.New(ed25519.NewKeyFromSeed(seed[:]), signature.Fields{
		Signer:         signature.Signer{AccountID: "acc-0042", Name: name},
		Meaning:        signature.Meaning{Code: "approval", Text: meaning},
		Time:           time.Date(2026, 2, 3, 23, 15, 30, 250_000_000, time.UTC),
		TimeSource:     "server-clock/ntp",
		Record:         signature.Record{Type: "document", ID: "SOP-12", Version: "3"},
		ContentRule:    "content/1",
		Content:        content,
		Authentication: "password+totp",
		SessionID:      "sess-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// REQ: MAN-001 MAN-002 MAN-004 MAN-005
func TestManifestation(t *testing.T) {
	s := sign(t, "Anna Żółkiewska", "I approve this document")
	warsaw := time.FixedZone("CET", 3600)
	m := New(s, warsaw)
	want := Manifestation{Name: "Anna Żółkiewska", Time: "2026-02-04 00:15:30 +01:00", TimeUTC: "2026-02-03T23:15:30Z",
		Meaning: "I approve this document", MeaningCode: "approval", SignatureID: s.ID}
	if m != want {
		t.Errorf("got %+v", m)
	}
	if utc := New(s, nil); utc.Time != "2026-02-03 23:15:30 +00:00" || utc.TimeUTC != m.TimeUTC {
		t.Errorf("UTC: %+v", utc)
	}
	if ny := New(s, time.FixedZone("EST", -5*3600)); ny.Time != "2026-02-03 18:15:30 -05:00" {
		t.Errorf("negative offset: %s", ny.Time)
	}
	if got := m.Text(Labels{}); got != "Signed by: Anna Żółkiewska; Date and time: 2026-02-04 00:15:30 +01:00; Meaning: I approve this document" {
		t.Errorf("Text: %s", got)
	}
	polish := Labels{SignedBy: "Podpisał(a)", Time: "Data i czas", Meaning: "Znaczenie"}
	if got := m.Text(polish); got != "Podpisał(a): Anna Żółkiewska; Data i czas: 2026-02-04 00:15:30 +01:00; Znaczenie: I approve this document" {
		t.Errorf("Text with labels: %s", got)
	}
	wantHTML := `<dl class="gosigngo-signature" data-signature="` + s.ID + `">` +
		`<dt>Signed by</dt><dd>Anna Żółkiewska</dd>` +
		`<dt>Date and time</dt><dd><time datetime="2026-02-03T23:15:30Z">2026-02-04 00:15:30 +01:00</time></dd>` +
		`<dt>Meaning</dt><dd data-meaning="approval">I approve this document</dd></dl>`
	if got := m.HTML(Labels{}); got != wantHTML {
		t.Errorf("HTML:\n%s\nwant\n%s", got, wantHTML)
	}
	if m.HTML(Labels{}) != New(s, warsaw).HTML(Labels{}) {
		t.Error("two renderings differ")
	}
	// zmiana pola spoza manifestacji (sesja) nie zmienia manifestacji; zmiana pola z manifestacji zmienia
	other := s
	other.SessionID = "x"
	if New(other, warsaw) != m {
		t.Error("the manifestation depends on a field it does not show")
	}
}

// Wartości i etykiety są kodowane: znaki HTML w nazwisku, znaczeniu i etykietach nie tworzą znaczników ani
// atrybutów, a fragment pozostaje poprawnym XML o stałym układzie elementów.
// REQ: MAN-003
func TestHTMLIsEscaped(t *testing.T) {
	s := sign(t, `<script>alert("x")</script> O'Brien & "Sons"`, "I approve <b>this</b>\n\"document\" & more")
	s.Meaning.Code = `x" onmouseover="alert(1)`
	m := New(s, nil)
	out := m.HTML(Labels{SignedBy: `<i>Signed</i> "by"`, Time: "T&D", Meaning: "<Meaning>"})
	for _, bad := range []string{"<script", "<b>", "<i>", `onmouseover="alert`, "style=", "<link", "javascript:"} {
		if strings.Contains(out, bad) {
			t.Errorf("%q in %s", bad, out)
		}
	}
	var elements []string
	var text strings.Builder
	dec := xml.NewDecoder(strings.NewReader(out))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, out)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			elements = append(elements, tok.Name.Local)
			for _, a := range tok.Attr {
				if tok.Name.Local == "dd" && a.Name.Local == "data-meaning" && a.Value != s.Meaning.Code {
					t.Errorf("data-meaning = %q", a.Value)
				}
			}
		case xml.CharData:
			text.Write(tok)
		}
	}
	if got := strings.Join(elements, " "); got != "dl dt dd dt dd time dt dd" {
		t.Errorf("elements: %s", got)
	}
	if !strings.Contains(text.String(), s.Signer.Name) || !strings.Contains(text.String(), s.Meaning.Text) || !strings.Contains(text.String(), `<i>Signed</i> "by"`) {
		t.Errorf("text content: %q", text.String())
	}
	if line := m.Text(Labels{}); strings.ContainsAny(line, "\n\r") {
		t.Errorf("Text has a line break: %q", line)
	}
}

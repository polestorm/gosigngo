// Package manifest produces what a signed record must show wherever it is displayed or printed: the printed
// name of the signer, the date and time of the signature and its meaning (21 CFR 11.50).
//
// A [Manifestation] is built by [New] from a signature and holds only values that the seal of the signature
// covers, so what is shown is under the same protection as the signature itself. Verify the signature first
// (packages signature and verify): this package formats, it does not check.
//
// The time is shown in the zone the caller passes, with its offset from UTC. The fixed words come from [Labels],
// which the caller translates; the defaults are English. [Manifestation.HTML] returns a fragment without styles
// or scripts, with every value escaped; [Manifestation.Text] returns one line of plain text.
package manifest

import (
	"html"
	"time"

	"github.com/polestorm/gosigngo/signature"
)

// Labels are the fixed words of a manifestation. An empty label is replaced by its English default.
type Labels struct {
	// SignedBy introduces the printed name; default "Signed by".
	SignedBy string
	// Time introduces the date and time; default "Date and time".
	Time string
	// Meaning introduces the meaning; default "Meaning".
	Meaning string
}

func (l Labels) withDefaults() Labels {
	if l.SignedBy == "" {
		l.SignedBy = "Signed by"
	}
	if l.Time == "" {
		l.Time = "Date and time"
	}
	if l.Meaning == "" {
		l.Meaning = "Meaning"
	}
	return l
}

// Manifestation is the information of one signature that is shown with the signed record.
type Manifestation struct {
	// Name is the printed name of the signer as it was when the signature was made.
	Name string
	// Time is the date and time of the signature in the caller's zone with the offset from UTC, for example
	// "2026-02-03 10:15:30 +01:00".
	Time string
	// TimeUTC is the same instant in UTC in RFC 3339, for machine reading.
	TimeUTC string
	// Meaning is the text of the meaning of the signature, as it was sealed.
	Meaning string
	// MeaningCode is the code of the meaning in the caller's list.
	MeaningCode string
	// SignatureID identifies the signature the manifestation was built from.
	SignatureID string
}

// New builds the manifestation of a signature for display in a time zone. A nil zone means UTC. The caller
// loads the zone (the library reads no files).
func New(s signature.Signature, zone *time.Location) Manifestation {
	if zone == nil {
		zone = time.UTC
	}
	return Manifestation{
		Name:        s.Signer.Name,
		Time:        s.Time.In(zone).Format("2006-01-02 15:04:05 -07:00"),
		TimeUTC:     s.Time.UTC().Format("2006-01-02T15:04:05Z"),
		Meaning:     s.Meaning.Text,
		MeaningCode: s.Meaning.Code,
		SignatureID: s.ID,
	}
}

// Text returns the manifestation as one line of plain text:
// "Signed by: Anna Example; Date and time: 2026-02-03 10:15:30 +01:00; Meaning: I approve this document".
// Line breaks inside values are replaced by spaces.
func (m Manifestation) Text(labels Labels) string {
	l := labels.withDefaults()
	return l.SignedBy + ": " + oneLine(m.Name) + "; " + l.Time + ": " + m.Time + "; " + l.Meaning + ": " + oneLine(m.Meaning)
}

func oneLine(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c == '\n' || c == '\r' || c == '\t' {
			b[i] = ' '
		}
	}
	return string(b)
}

// HTML returns the manifestation as an HTML fragment: a description list with the class
// "gosigngo-signature", no styles, no scripts, every value and label escaped. The same manifestation and labels
// give the same bytes; the fragment serves the display and the printout alike.
func (m Manifestation) HTML(labels Labels) string {
	l := labels.withDefaults()
	e := html.EscapeString
	return `<dl class="gosigngo-signature" data-signature="` + e(m.SignatureID) + `">` +
		`<dt>` + e(l.SignedBy) + `</dt><dd>` + e(m.Name) + `</dd>` +
		`<dt>` + e(l.Time) + `</dt><dd><time datetime="` + e(m.TimeUTC) + `">` + e(m.Time) + `</time></dd>` +
		`<dt>` + e(l.Meaning) + `</dt><dd data-meaning="` + e(m.MeaningCode) + `">` + e(m.Meaning) + `</dd>` +
		`</dl>`
}

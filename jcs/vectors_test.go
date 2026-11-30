package jcs

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// rfcLines zwraca wiersze pobranego tekstu RFC 8785. Brak pliku to błąd, nie pominięcie: brak danych nie może
// wyglądać jak zgodność (testdata/README.md).
func rfcLines(t testing.TB) []string {
	t.Helper()
	b, err := os.ReadFile("../testdata/fetched/rfc/rfc8785.txt")
	if err != nil {
		t.Fatalf("%v\nfetch the test data first: go -C tools/fetch run . -root ../..", err)
	}
	return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
}

// blockAfter zwraca niepuste wiersze pierwszego akapitu, który stoi po wierszu zawierającym marker (po pustych
// wierszach), bez wcięcia.
func blockAfter(t testing.TB, lines []string, marker string) []string {
	t.Helper()
	for i, l := range lines {
		if !strings.Contains(l, marker) {
			continue
		}
		i++
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		var out []string
		for ; i < len(lines) && strings.TrimSpace(lines[i]) != ""; i++ {
			out = append(out, strings.TrimSpace(lines[i]))
		}
		if len(out) == 0 {
			break
		}
		return out
	}
	t.Fatalf("RFC 8785 text has no block after %q", marker)
	return nil
}

// rfcSample zwraca przykład z pkt 3.2.2 (wejście), 3.2.3 (postać kanoniczna jako tekst) i 3.2.4 (jej bajty).
func rfcSample(t testing.TB) (input, canonicalText, canonicalBytes []byte) {
	lines := rfcLines(t)
	input = []byte(strings.Join(blockAfter(t, lines, "Assume the following JSON object is parsed:"), "\n"))
	// „with a line wrap added for display purposes only”: wiersze sklejamy bez odstępu
	canonicalText = []byte(strings.Join(blockAfter(t, lines, "read as:"), ""))
	var err error
	canonicalBytes, err = hex.DecodeString(strings.ReplaceAll(strings.Join(blockAfter(t, lines, "here shown in hexadecimal notation:"), ""), " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return
}

// TestJCSVectors mierzy część kryterium K2: wszystkie przykłady RFC 8785, wycięte z pobranego tekstu RFC.
// REQ: JCS-007 JCS-003 JCS-004 JCS-005 JCS-006
func TestJCSVectors(t *testing.T) {
	rfc := Options{AllowInexactNumbers: true}

	t.Run("sample 3.2.2-3.2.4", func(t *testing.T) {
		input, text, want := rfcSample(t)
		if !bytes.Equal(text, want) {
			t.Fatalf("the RFC text and the RFC bytes differ: the extraction is wrong\n%s\n%s", text, want)
		}
		got, err := rfc.Canonicalize(input)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	})

	t.Run("sorting 3.2.3", func(t *testing.T) {
		lines := rfcLines(t)
		input := strings.Join(blockAfter(t, lines, "correctness of the sorting scheme in a JCS implementation:"), "\n")
		var want []string
		for _, l := range blockAfter(t, lines, "Expected argument order after sorting property strings:") {
			s, err := strconv.Unquote(l)
			if err != nil {
				t.Fatal(err)
			}
			want = append(want, s)
		}
		if len(want) != 7 {
			t.Fatalf("%d expected values", len(want))
		}
		got, err := Canonicalize([]byte(input))
		if err != nil {
			t.Fatal(err)
		}
		// kolejność wartości w wyniku: encoding/json czyta żetony po kolei
		var order []string
		dec := json.NewDecoder(bytes.NewReader(got))
		for i := 0; ; i++ {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if s, ok := tok.(string); ok && i%2 == 0 { // żetony: {, nazwa, wartość, nazwa, wartość, ...
				order = append(order, s)
			}
		}
		if strings.Join(order, "|") != strings.Join(want, "|") {
			t.Errorf("order %q, want %q", order, want)
		}
	})

	t.Run("numbers appendix B", func(t *testing.T) {
		row := regexp.MustCompile(`^\s+\| ([0-9a-f]{16}) \| (\S*)\s+\|`)
		n := 0
		for _, l := range rfcLines(t) {
			m := row.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			n++
			bits, _ := strconv.ParseUint(m[1], 16, 64)
			got, err := AppendNumber(nil, math.Float64frombits(bits))
			if m[2] == "" { // NaN i nieskończoność: błąd
				if code(err) != CodeNumberRange {
					t.Errorf("%s: got %q, %v; want %s", m[1], got, err, CodeNumberRange)
				}
				continue
			}
			if err != nil || string(got) != m[2] {
				t.Errorf("%s: got %q, %v; want %s", m[1], got, err, m[2])
			}
			// ten sam zapis jako wejście daje ten sam zapis jako wyjście, także w trybie ścisłym
			if out, err := Canonicalize([]byte(m[2])); err != nil || string(out) != m[2] {
				t.Errorf("Canonicalize(%s) = %q, %v", m[2], out, err)
			}
		}
		if n != 26 {
			t.Errorf("%d rows of appendix B found, want 26", n)
		}
	})
}

// code zwraca kod błędu albo "" dla błędu innego rodzaju i dla nil.
func code(err error) Code {
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return ""
}

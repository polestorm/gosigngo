package jcs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

var rfcMode = Options{AllowInexactNumbers: true}

// accepted to wejścia poprawne z oczekiwaną postacią kanoniczną (tryb domyślny, czyli ścisły).
var accepted = []struct{ in, want string }{
	// JCS-006: literały i białe znaki
	{"null", "null"}, {" true ", "true"}, {"\t\r\nfalse\n", "false"},
	{"[]", "[]"}, {"{}", "{}"}, {" [ ] ", "[]"}, {" { } ", "{}"},
	{"[ 1 , 2 ,3 ]", "[1,2,3]"}, {`{ "a" : 1 , "b" : [ ] }`, `{"a":1,"b":[]}`},
	// JCS-003: kolejność, rekurencja, tablice bez zmian
	{`{"b":1,"a":2}`, `{"a":2,"b":1}`},
	{`{"b":{"z":1,"y":2},"a":[{"d":1,"c":2},3]}`, `{"a":[{"c":2,"d":1},3],"b":{"y":2,"z":1}}`},
	{`[3,1,2]`, `[3,1,2]`},
	{`{"":1,"a":2,"aa":3,"ab":4}`, `{"":1,"a":2,"aa":3,"ab":4}`},
	{`{"ab":4,"aa":3,"a":2,"":1}`, `{"":1,"a":2,"aa":3,"ab":4}`},
	{`{"a":1,"A":2,"1":3}`, `{"1":3,"A":2,"a":1}`},
	// nazwy porównywane po rozwinięciu sekwencji ucieczki
	{`{"\u0062":1,"a":2}`, `{"a":2,"b":1}`},
	{`{"\n":1,"\t":2}`, `{"\t":2,"\n":1}`},
	// UTF-16: znak spoza BMP (D83D DE00) stoi przed U+FB33, choć w UTF-8 i w punktach kodowych jest po nim
	{`{"` + "\uFB33" + `":1,"` + "\U0001F600" + `":2}`, `{"` + "\U0001F600" + `":2,"` + "\uFB33" + `":1}`},
	{`{"a` + "\uE000" + `":1,"a` + "\U00010000" + `":2,"a` + "\uD7FF" + `":3}`, `{"a` + "\uD7FF" + `":3,"a` + "\U00010000" + `":2,"a` + "\uE000" + `":1}`},
	{`{"` + "\U0001F600" + `":1,"` + "\U0001F5FF" + `":2}`, `{"` + "\U0001F5FF" + `":2,"` + "\U0001F600" + `":1}`},
	{`{"é":1,"e":2,"ż":3,"z":4}`, `{"e":2,"z":4,"é":1,"ż":3}`},
	// JCS-004: napisy
	{`""`, `""`}, {`"a"`, `"a"`}, {`"\u0041\u00e9\u20AC"`, `"Aé€"`}, {`"\/"`, `"/"`},
	{`"\"\\\b\f\n\r\t"`, `"\"\\\b\f\n\r\t"`},
	{`"\u0000\u0001\u001f\u007f"`, `"\u0000\u0001\u001f` + "\x7f" + `"`},
	{`"\u000A\u000a\u0008\u000C\u000D\u0009\u000B"`, `"\n\n\b\f\r\t\u000b"`},
	{`"\u0022\u005C\u005c"`, `"\"\\\\"`},
	{`"\ud83d\ude00"`, `"` + "\U0001F600" + `"`}, {`"\uD83D\uDE00"`, `"` + "\U0001F600" + `"`},
	{`"` + "\U0001F600" + `ö€"`, `"` + "\U0001F600" + `ö€"`},
	{`"<>&'` + "\u2028\u2029" + `"`, `"<>&'` + "\u2028\u2029" + `"`}, // bez ucieczek HTML i separatorów wiersza
	{`"e` + "\u0301" + `"`, `"e` + "\u0301" + `"`},                   // bez normalizacji Unicode: e + akcent zostaje dwoma znakami
	{`"` + "é" + `"`, `"` + "é" + `"`},
	// JCS-005: liczby
	{"0", "0"}, {"-0", "0"}, {"0.0", "0"}, {"-0.0e5", "0"}, {"0e0", "0"}, {"0E-999999999999999999999", "0"},
	{"1", "1"}, {"-1", "-1"}, {"10", "10"}, {"1.0", "1"}, {"1.50", "1.5"}, {"4.50", "4.5"}, {"1e0", "1"}, {"1E0", "1"},
	{"1e3", "1000"}, {"1e+3", "1000"}, {"1E+03", "1000"}, {"100e-2", "1"}, {"0.1", "0.1"}, {"0.10", "0.1"},
	{"2e-3", "0.002"}, {"0.000001", "0.000001"}, {"0.0000001", "1e-7"}, {"1e-7", "1e-7"}, {"123e-9", "1.23e-7"},
	{"1e20", "100000000000000000000"}, {"1e21", "1e+21"}, {"1E30", "1e+30"}, {"123456789e13", "1.23456789e+21"},
	{"0.000000000000000000000000001", "1e-27"}, {"4.35", "4.35"}, {"0.3", "0.3"}, {"-12.5e-1", "-1.25"},
	{"123456789012345", "123456789012345"}, {"-123456789012345", "-123456789012345"},
	{"9007199254740991", "9007199254740991"}, {"9007199254740992", "9007199254740992"},
	{"295147905179352830000", "295147905179352830000"}, {"1.7976931348623157e308", "1.7976931348623157e+308"},
	{"5e-324", "5e-324"}, {"0.000000000000000000000000000000000000001e39", "1"},
	{"12345678901234567000", "12345678901234567000"},
	{"[0.1,0.2,0.30000000000000004]", "[0.1,0.2,0.30000000000000004]"},
}

// REQ: JCS-003 JCS-004 JCS-005 JCS-006
func TestCanonicalize(t *testing.T) {
	for _, c := range accepted {
		got, err := Canonicalize([]byte(c.in))
		if err != nil || string(got) != c.want {
			t.Errorf("%q: got %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}

// REQ: JCS-001 JCS-002 JCS-013
func TestRejected(t *testing.T) {
	deep := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	for _, c := range []struct {
		in     string
		code   Code
		offset int
	}{
		// JCS-001: składnia RFC 8259
		{"", CodeUnexpectedEnd, 0}, {"  ", CodeUnexpectedEnd, 2}, {"[", CodeUnexpectedEnd, 1}, {"[1", CodeUnexpectedEnd, 2},
		{"[1,", CodeUnexpectedEnd, 3}, {"{", CodeUnexpectedEnd, 1}, {`{"a"`, CodeUnexpectedEnd, 4}, {`{"a":`, CodeUnexpectedEnd, 5},
		{`{"a":1`, CodeUnexpectedEnd, 6}, {`{"a":1,`, CodeUnexpectedEnd, 7}, {`"abc`, CodeUnexpectedEnd, 4}, {`"\`, CodeUnexpectedEnd, 2},
		{`"\u12`, CodeUnexpectedEnd, 5}, {"tru", CodeUnexpectedEnd, 3}, {"nul", CodeUnexpectedEnd, 3}, {"-", CodeUnexpectedEnd, 1},
		{"1.", CodeUnexpectedEnd, 2}, {"1e", CodeUnexpectedEnd, 2}, {"1e+", CodeUnexpectedEnd, 3},
		{"1 2", CodeTrailingData, 2}, {"[] x", CodeTrailingData, 3}, {"{}{}", CodeTrailingData, 2}, {"null,", CodeTrailingData, 4},
		{"\xEF\xBB\xBF{}", CodeByteOrderMark, 0},
		{"x", CodeSyntax, 0}, {"[1,]", CodeSyntax, 3}, {"[,1]", CodeSyntax, 1}, {"[1 2]", CodeSyntax, 3}, {"{,}", CodeSyntax, 1},
		{`{"a":1,}`, CodeSyntax, 7}, {`{"a" 1}`, CodeSyntax, 5}, {`{a:1}`, CodeSyntax, 1}, {`{1:1}`, CodeSyntax, 1},
		{`{"a":}`, CodeSyntax, 5}, {"'a'", CodeSyntax, 0}, {"True", CodeSyntax, 0}, {"trux", CodeSyntax, 0}, {"nulL", CodeSyntax, 0},
		{"NaN", CodeSyntax, 0}, {"Infinity", CodeSyntax, 0}, {"-Infinity", CodeSyntax, 1}, {"undefined", CodeSyntax, 0},
		{"+1", CodeSyntax, 0}, {".5", CodeSyntax, 0}, {"01", CodeSyntax, 0}, {"-01", CodeSyntax, 1}, {"00", CodeSyntax, 0},
		{"1.e3", CodeSyntax, 2}, {"1.x", CodeSyntax, 2}, {"1ex", CodeSyntax, 2}, {"1e+x", CodeSyntax, 3}, {"-x", CodeSyntax, 1},
		{"0x10", CodeTrailingData, 1}, {"1.5.5", CodeTrailingData, 3}, {"[1] // x", CodeTrailingData, 4}, {"/**/1", CodeSyntax, 0},
		{"\v1", CodeSyntax, 0}, {" 1", CodeSyntax, 0}, {"\f[]", CodeSyntax, 0},
		// napisy
		{"\"a\nb\"", CodeControlCharacter, 2}, {"\"\x00\"", CodeControlCharacter, 1}, {"\"\t\"", CodeControlCharacter, 1},
		{"\"\x1f\"", CodeControlCharacter, 1},
		{`"\x41"`, CodeInvalidEscape, 1}, {`"\a"`, CodeInvalidEscape, 1}, {`"\'"`, CodeInvalidEscape, 1}, {`"\U0041"`, CodeInvalidEscape, 1},
		{`"\u12G4"`, CodeInvalidEscape, 1}, {`"\u+123"`, CodeInvalidEscape, 1}, {`"\u 123"`, CodeInvalidEscape, 1}, {`"\uZ"`, CodeInvalidEscape, 1},
		// JCS-002: I-JSON
		{"\"\xff\"", CodeInvalidUTF8, 1}, {"\"a\x80\"", CodeInvalidUTF8, 2}, {"\"\xc3\"", CodeInvalidUTF8, 1},
		{"\"\xc0\xaf\"", CodeInvalidUTF8, 1},         // zapis nadmiarowy „/”
		{"\"\xe0\x80\x80\"", CodeInvalidUTF8, 1},     // zapis nadmiarowy U+0000
		{"\"\xed\xa0\x80\"", CodeInvalidUTF8, 1},     // surogat zapisany w UTF-8
		{"\"\xf4\x90\x80\x80\"", CodeInvalidUTF8, 1}, // ponad U+10FFFF
		{"\"\xe2\x82", CodeInvalidUTF8, 1},
		{`{"` + "\xff" + `":1}`, CodeInvalidUTF8, 2},
		{`"\uD800"`, CodeLoneSurrogate, 1}, {`"\uDEAD"`, CodeLoneSurrogate, 1}, {`"\uD800a"`, CodeLoneSurrogate, 1},
		{`"\uD800\n"`, CodeLoneSurrogate, 1}, {`"\uD800A"`, CodeLoneSurrogate, 1}, {`"\uD800\uD800"`, CodeLoneSurrogate, 1},
		{`"\uDC00\uD800"`, CodeLoneSurrogate, 1}, {`"a\ud83d"`, CodeLoneSurrogate, 2}, {`{"\udead":1}`, CodeLoneSurrogate, 2},
		{`"\uFFFE"`, CodeNoncharacter, 1}, {`"\uFFFF"`, CodeNoncharacter, 1}, {`"\uFDD0"`, CodeNoncharacter, 1}, {`"\ufdef"`, CodeNoncharacter, 1},
		{`"\uD83F\uDFFF"`, CodeNoncharacter, 1}, {"\"\uFFFF\"", CodeNoncharacter, 1}, {"\"a\U0010FFFE\"", CodeNoncharacter, 2},
		{`{"a":1,"a":2}`, CodeDuplicateName, 7}, {`{"a":1,"b":2,"a":3}`, CodeDuplicateName, 13}, {`{"a":1,"\u0061":2}`, CodeDuplicateName, 7},
		{`{"":1,"":2}`, CodeDuplicateName, 6}, {`[{"x":{"k":1,"j":2,"k":3}}]`, CodeDuplicateName, 19},
		{`{"é":1,"\u00e9":2}`, CodeDuplicateName, 8}, {`{"\ud83d\ude00":1,"` + "\U0001F600" + `":2}`, CodeDuplicateName, 18},
		{"1e400", CodeNumberRange, 0}, {"-1e400", CodeNumberRange, 0}, {"[1,1.8e308]", CodeNumberRange, 3},
		{"1e99999999999999999999", CodeNumberRange, 0}, {strings.Repeat("9", 400), CodeNumberRange, 0},
		// JCS-013: tryb ścisły liczb (ADR 0003)
		{"12345678901234567890", CodeNumberInexact, 0}, {"12345678901234567891", CodeNumberInexact, 0},
		{"9007199254740993", CodeNumberInexact, 0}, {"-9007199254740993", CodeNumberInexact, 0},
		{"0.1000000000000000000001", CodeNumberInexact, 0}, {"0.30000000000000001", CodeNumberInexact, 0},
		{"333333333.33333329", CodeNumberInexact, 0}, {"3.141592653589793238462643383279", CodeNumberInexact, 0},
		{"295147905179352825856", CodeNumberInexact, 0}, {"1e-400", CodeNumberInexact, 0}, {"4e-324", CodeNumberInexact, 0},
		{"1e-99999999999999999999", CodeNumberInexact, 0}, {"0.1e-99999999999999999999", CodeNumberInexact, 0},
		{"1.7976931348623158e308", CodeNumberInexact, 0}, {`{"amount":123456789012345678.90}`, CodeNumberInexact, 10},
		{"1234567890123456789012", CodeNumberInexact, 0},
		// JCS-009: głębokość
		{deep(DefaultMaxDepth + 1), CodeLimitDepth, DefaultMaxDepth},
		{strings.Repeat(`{"a":`, DefaultMaxDepth+1), CodeLimitDepth, 5 * DefaultMaxDepth},
	} {
		got, err := Canonicalize([]byte(c.in))
		e, ok := err.(*Error)
		if !ok || got != nil {
			t.Errorf("%q: got %q, %v; want %s", c.in, got, err, c.code)
			continue
		}
		if e.Code != c.code || e.Offset != c.offset {
			t.Errorf("%q: got %s at %d; want %s at %d (%v)", c.in, e.Code, e.Offset, c.code, c.offset, err)
		}
		if !strings.HasPrefix(e.Error(), "jcs: ") || !strings.HasSuffix(e.Error(), "["+string(c.code)+"]") {
			t.Errorf("%q: message %q", c.in, e.Error())
		}
	}
}

// Tryb zgodny z samym RFC 8785 przyjmuje liczby, które gubią cyfry, i zapisuje ich wartość float64; liczby poza
// zakresem odrzuca nadal.
// REQ: JCS-013 JCS-002
func TestInexactNumbersAllowed(t *testing.T) {
	for in, want := range map[string]string{
		"12345678901234567890": "12345678901234567000", "12345678901234567891": "12345678901234567000",
		"9007199254740993": "9007199254740992", "0.1000000000000000000001": "0.1", "333333333.33333329": "333333333.3333333",
		"1e-400": "0", "-1e-400": "0", "4e-324": "5e-324", "295147905179352825856": "295147905179352830000",
		"1.7976931348623158e308": "1.7976931348623157e+308", "1e-99999999999999999999": "0",
	} {
		got, err := rfcMode.Canonicalize([]byte(in))
		if err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v; want %s", in, got, err, want)
		}
	}
	for _, in := range []string{"1e400", "-1e309", "1.7976931348623159e308"} {
		if _, err := rfcMode.Canonicalize([]byte(in)); code(err) != CodeNumberRange {
			t.Errorf("%s: %v, want %s", in, err, CodeNumberRange)
		}
	}
}

// W trybie ścisłym dwa różne literały przyjęte nigdy nie dają tego samego zapisu, chyba że oznaczają tę samą
// liczbę dziesiętną: sąsiednie liczby całkowite wokół 2^53 i dalej albo są odrzucone, albo różnią się wynikiem.
// REQ: JCS-013
func TestStrictNumbersAreInjective(t *testing.T) {
	seen := map[string]string{}
	acceptedCount := 0
	for base := uint64(1) << 52; base < 1<<63; base <<= 1 {
		for d := uint64(0); d < 40; d++ {
			for _, v := range []uint64{base + d, base - d} {
				lit := strconv.FormatUint(v, 10)
				out, err := Canonicalize([]byte(lit))
				if err != nil {
					if code(err) != CodeNumberInexact {
						t.Fatalf("%s: %v", lit, err)
					}
					continue
				}
				acceptedCount++
				if prev, dup := seen[string(out)]; dup && prev != lit {
					t.Errorf("%s and %s both give %s", prev, lit, out)
				}
				seen[string(out)] = lit
				// przyjęty literał całkowity to dokładnie zapis jego float64
				if f := float64(v); strconv.FormatFloat(f, 'f', -1, 64) != lit {
					t.Errorf("%s accepted, its double is written %s", lit, strconv.FormatFloat(f, 'f', -1, 64))
				}
			}
		}
	}
	if acceptedCount < 100 {
		t.Errorf("only %d literals accepted", acceptedCount)
	}
}

// REQ: JCS-012 JCS-011
func TestEquivalentInputs(t *testing.T) {
	for _, group := range [][]string{
		{`{"a":1,"b":[true,null]}`, " {\n\t\"b\" : [ true , null ] ,\r\n \"a\" : 1 }\n", `{"\u0062":[true,null],"\u0061":1.0}`, `{"b":[true,null],"a":1e0}`, `{"a":10e-1,"b":[true,null]}`},
		{`"A/é"`, `"\u0041\/\u00e9"`, `"\u0041\u002f\u00E9"`},
		{`[100,0.5,1000000]`, `[1e2,5e-1,1E6]`, `[100.0,0.50,1000000.000]`, `[10000e-2,500e-3,0.1e7]`},
		{`{"x":{"k":"v","j":[]}}`, `{"x":{"j":[],"k":"v"}}`},
	} {
		want, err := Canonicalize([]byte(group[0]))
		if err != nil {
			t.Fatal(err)
		}
		for _, in := range group {
			got, err := Canonicalize([]byte(in))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
			}
		}
		if again, err := Canonicalize(want); err != nil || !bytes.Equal(again, want) {
			t.Errorf("%q is not a fixed point: %q, %v", want, again, err)
		}
	}
}

// Postać kanoniczna każdego przyjętego wejścia jest punktem stałym i poprawnym JSON o tych samych wartościach
// (sprawdza encoding/json jako wyrocznia).
// REQ: JCS-011
func TestFixedPointAndSameValues(t *testing.T) {
	inputs := []string{}
	for _, c := range accepted {
		inputs = append(inputs, c.in)
	}
	in, _, _ := rfcSample(t)
	inputs = append(inputs, string(in))
	for _, in := range inputs {
		checkInvariants(t, []byte(in))
	}
}

// checkInvariants sprawdza niezmienniki kanonikalizacji dla dowolnych bajtów; używa go też fuzzer.
func checkInvariants(t *testing.T, in []byte) {
	t.Helper()
	strictOut, strictErr := Canonicalize(in)
	out, err := rfcMode.Canonicalize(in)
	if err != nil {
		e, ok := err.(*Error)
		if !ok || e.Code == "" || e.Offset < 0 || e.Offset > len(in) || out != nil {
			t.Fatalf("%q: bad error %#v, output %q", in, err, out)
		}
		if strictErr == nil {
			t.Fatalf("%q: accepted in strict mode, rejected otherwise: %v", in, err)
		}
		return
	}
	if !json.Valid(out) {
		t.Fatalf("%q: output %q is not valid JSON", in, out)
	}
	if again, err := rfcMode.Canonicalize(out); err != nil || !bytes.Equal(again, out) {
		t.Fatalf("%q: output %q is not a fixed point: %q, %v", in, out, again, err)
	}
	var a, b any
	if err := json.Unmarshal(in, &a); err != nil {
		t.Fatalf("%q: accepted, encoding/json says %v", in, err)
	}
	if err := json.Unmarshal(out, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("%q: output %q has other values", in, out)
	}
	if bytes.ContainsAny(bytes.Trim(stripStrings(out), ""), " \t\r\n") {
		t.Fatalf("%q: whitespace in output %q", in, out)
	}
	switch {
	case strictErr == nil:
		// tryb ścisły przyjmuje podzbiór wejść i daje dla nich ten sam wynik, a wynik sam jest przyjmowany ściśle
		if !bytes.Equal(strictOut, out) {
			t.Fatalf("%q: strict %q, RFC mode %q", in, strictOut, out)
		}
		if again, err := Canonicalize(out); err != nil || !bytes.Equal(again, out) {
			t.Fatalf("%q: output %q is not a strict fixed point: %q, %v", in, out, again, err)
		}
	case code(strictErr) != CodeNumberInexact:
		t.Fatalf("%q: accepted in RFC mode, strict mode says %v", in, strictErr)
	}
}

// stripStrings usuwa z poprawnego JSON treść napisów, żeby szukać białych znaków poza nimi.
func stripStrings(b []byte) []byte {
	var out []byte
	in := false
	for i := 0; i < len(b); i++ {
		switch {
		case in && b[i] == '\\':
			i++
		case b[i] == '"':
			in = !in
		case !in:
			out = append(out, b[i])
		}
	}
	return out
}

// Kolejność nazw zgadza się z porównaniem ich postaci UTF-16 (unicode/utf16 jako wyrocznia) dla wszystkich par
// z zestawu obejmującego granice: ASCII, U+07FF, U+D7FF, U+E000, U+FFFD, U+10000, U+10FFFD.
// REQ: JCS-003
func TestUTF16Order(t *testing.T) {
	runes := []rune{0, 1, 'A', 'a', 0x7F, 0x80, 0x7FF, 0x800, 0xD7FF, 0xE000, 0xFB33, 0xFFFD, 0x10000, 0x1F600, 0x10FFFD}
	var names []string
	for _, a := range runes {
		names = append(names, string(a))
		for _, b := range runes {
			names = append(names, string([]rune{a, b}), string([]rune{'x', a, b}))
		}
	}
	less := func(a, b string) bool {
		ua, ub := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
		for i := 0; i < len(ua) && i < len(ub); i++ {
			if ua[i] != ub[i] {
				return ua[i] < ub[i]
			}
		}
		return len(ua) < len(ub)
	}
	for _, a := range names {
		for _, b := range names {
			got := compareUTF16(a, b)
			if (got < 0) != less(a, b) || (got == 0) != (a == b) {
				t.Fatalf("compareUTF16(%+q, %+q) = %d", a, b, got)
			}
		}
	}
	// cały obiekt: nazwy w wyniku stoją w kolejności UTF-16
	seen := map[string]bool{}
	var obj strings.Builder
	obj.WriteByte('{')
	var unique []string
	for _, n := range names {
		if seen[n] {
			continue
		}
		seen[n] = true
		unique = append(unique, n)
		if obj.Len() > 1 {
			obj.WriteByte(',')
		}
		q, _ := json.Marshal(n)
		obj.Write(q)
		obj.WriteString(":0")
	}
	obj.WriteByte('}')
	out, err := Canonicalize([]byte(obj.String()))
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if s, ok := tok.(string); ok {
			order = append(order, s)
		}
	}
	sort.SliceStable(unique, func(i, j int) bool { return less(unique[i], unique[j]) })
	if !reflect.DeepEqual(order, unique) {
		t.Errorf("member order differs from the UTF-16 order")
	}
}

// REQ: JCS-009
func TestLimits(t *testing.T) {
	deep := func(n int) []byte { return []byte(strings.Repeat("[", n) + strings.Repeat("]", n)) }
	if _, err := Canonicalize(deep(DefaultMaxDepth)); err != nil {
		t.Errorf("depth %d: %v", DefaultMaxDepth, err)
	}
	if _, err := (Options{MaxDepth: 3}).Canonicalize([]byte(`[[{"a":[]}]]`)); code(err) != CodeLimitDepth {
		t.Errorf("MaxDepth 3: %v", err)
	}
	if _, err := (Options{MaxDepth: 4}).Canonicalize([]byte(`[[{"a":[]}]]`)); err != nil {
		t.Errorf("MaxDepth 4: %v", err)
	}
	// rodzeństwo nie pogłębia zagnieżdżenia
	if _, err := (Options{MaxDepth: 2}).Canonicalize([]byte(`[[],[],{"a":1},[]]`)); err != nil {
		t.Errorf("siblings: %v", err)
	}
	for _, o := range []Options{{MaxDepth: -1}, {MaxDepth: HardMaxDepth + 5}} {
		if _, err := o.Canonicalize(deep(HardMaxDepth)); err != nil {
			t.Errorf("%+v, depth %d: %v", o, HardMaxDepth, err)
		}
		if _, err := o.Canonicalize(deep(HardMaxDepth + 1)); code(err) != CodeLimitDepth {
			t.Errorf("%+v, depth %d: %v", o, HardMaxDepth+1, err)
		}
	}
	in := []byte(`"` + strings.Repeat("a", 98) + `"`)
	if _, err := (Options{MaxSize: 100}).Canonicalize(in); err != nil {
		t.Errorf("100 bytes, MaxSize 100: %v", err)
	}
	_, err := (Options{MaxSize: 99}).Canonicalize(in)
	if e, ok := err.(*Error); !ok || e.Code != CodeLimitSize || e.Offset != 99 {
		t.Errorf("100 bytes, MaxSize 99: %v", err)
	}
	big := bytes.Repeat([]byte(" "), DefaultMaxSize)
	big[0] = '1'
	if _, err := Canonicalize(big); err != nil {
		t.Errorf("DefaultMaxSize bytes: %v", err)
	}
	if _, err := Canonicalize(append(big, ' ')); code(err) != CodeLimitSize {
		t.Errorf("DefaultMaxSize+1 bytes: %v", err)
	}
	if _, err := (Options{MaxSize: -1}).Canonicalize(append(big, ' ')); err != nil {
		t.Errorf("no size limit: %v", err)
	}
}

// Wejście nie jest zmieniane, a wynik nie dzieli z nim pamięci.
// REQ: JCS-011
func TestInputUntouched(t *testing.T) {
	in := []byte(`{"b":"x","a":[1.50,"\u0041"]}`)
	keep := append([]byte(nil), in...)
	out, err := Canonicalize(in)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(in, keep) {
		t.Error("input modified")
	}
	for i := range in {
		in[i] = 'X'
	}
	if string(out) != `{"a":[1.5,"A"],"b":"x"}` {
		t.Errorf("output %q changed with the input", out)
	}
}

// REQ: JCS-005
func TestAppendNumber(t *testing.T) {
	for f, want := range map[float64]string{
		0: "0", math.Copysign(0, -1): "0", 1: "1", -1: "-1", 0.5: "0.5", 1e21: "1e+21", 1e-7: "1e-7", 123456789: "123456789",
		1e20: "100000000000000000000", 0.000001: "0.000001", 1.5e-10: "1.5e-10", -2.5e25: "-2.5e+25",
		math.MaxFloat64: "1.7976931348623157e+308", math.SmallestNonzeroFloat64: "5e-324", 100: "100", 0.30000000000000004: "0.30000000000000004",
	} {
		got, err := AppendNumber([]byte("x"), f)
		if err != nil || string(got) != "x"+want {
			t.Errorf("%v: got %q, %v; want x%s", f, got, err, want)
		}
	}
	for _, f := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		got, err := AppendNumber([]byte("x"), f)
		if e, ok := err.(*Error); !ok || e.Code != CodeNumberRange || e.Offset != -1 || string(got) != "x" {
			t.Errorf("%v: got %q, %v", f, got, err)
		}
	}
}

// REQ: JCS-010 SAFE-003
func TestDigest(t *testing.T) {
	_, _, canonical := rfcSample(t)
	input, _, _ := rfcSample(t)
	want := sha256.Sum256(canonical)
	d, err := rfcMode.Digest(SHA256, input)
	if err != nil || !bytes.Equal(d.Sum, want[:]) || d.Algorithm != SHA256 {
		t.Fatalf("digest %v, %v", d, err)
	}
	if d.String() != "sha-256:"+hex.EncodeToString(want[:]) {
		t.Errorf("String() = %s", d.String())
	}
	// skróty znanych bajtów: postać kanoniczna „{}”; stałe policzone niezależnie (`printf '{}' | shasum -a 256` itd.)
	for alg, wantHex := range map[Algorithm]string{
		SHA256: "44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a",
		SHA384: "d2a23bc783e3aa38f401e13c7488505137c4954a7fd88331f1597c5ff71111dc807c7370a5b282c6da541c56ede69f30",
		SHA512: "27c74670adb75075fad058d5ceaf7b20c4e7786c83bae8a32f626f9782af34c9a33c2046ef60fd2a7878d378e29fec851806bbd9a67878f3a9f1cda4830763fd",
	} {
		d, err := Options{}.Digest(alg, []byte(" { } "))
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(d.Sum) != wantHex || d.Algorithm != alg {
			t.Errorf("%s: %x", alg, d.Sum)
		}
		direct, _ := Sum(alg, []byte("{}"))
		if !d.Equal(direct) || !direct.Equal(d) {
			t.Errorf("%s: Digest and Sum differ", alg)
		}
		other, _ := Sum(alg, []byte("[]"))
		if d.Equal(other) {
			t.Errorf("%s: digests of {} and [] are equal", alg)
		}
	}
	a, _ := Sum(SHA256, nil)
	b, _ := Sum(SHA512, nil)
	if a.Equal(b) || (Digest{}).Equal(Digest{}) || a.Equal(Digest{Algorithm: SHA256, Sum: a.Sum[:16]}) {
		t.Error("Equal accepts digests that differ in algorithm or length, or empty digests")
	}
	if _, err := Sum("md5", nil); code(err) != CodeUnknownAlgorithm {
		t.Errorf("md5: %v", err)
	}
	if _, err := (Options{}).Digest("sha-1", []byte("{}")); code(err) != CodeUnknownAlgorithm {
		t.Errorf("sha-1: %v", err)
	}
	if _, err := (Options{}).Digest(SHA256, []byte("{")); code(err) != CodeUnexpectedEnd {
		t.Errorf("bad input: %v", err)
	}
	// zmiana treści zmienia skrót, zmiana zapisu nie
	d1, _ := Options{}.Digest(SHA256, []byte(`{"qty":10,"lot":"A1"}`))
	d2, _ := Options{}.Digest(SHA256, []byte(`{ "lot": "A1", "qty": 1e1 }`))
	d3, _ := Options{}.Digest(SHA256, []byte(`{"qty":11,"lot":"A1"}`))
	if !d1.Equal(d2) || d1.Equal(d3) {
		t.Error("digest does not follow content")
	}
}

// Wynik zależy tylko od wejścia: powtórzenie, także równoległe, daje te same bajty, a skrót dużego dokumentu
// zbudowanego deterministycznie jest stały (wzorzec; zmienia się tylko razem z formatem).
// REQ: DET-001 DET-002
func TestDeterministic(t *testing.T) {
	doc := syntheticDocument(2000)
	first, err := Canonicalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan []byte, 8)
	for i := 0; i < cap(done); i++ {
		go func() {
			out, _ := Canonicalize(doc)
			done <- out
		}()
	}
	for i := 0; i < cap(done); i++ {
		if !bytes.Equal(<-done, first) {
			t.Fatal("two runs differ")
		}
	}
	const want = "9cf593258caea6124a8a0b1bf9d1878dcf640964cd74f055cefd6f2ca8491ef1"
	if d, _ := Sum(SHA256, first); hex.EncodeToString(d.Sum) != want {
		t.Errorf("digest of the synthetic document: %x, want %s", d.Sum, want)
	}
}

// syntheticDocument buduje deterministycznie dokument przypominający zapis: tablica n obiektów z nazwami
// w kolejności odwrotnej do kanonicznej, napisami z polskimi znakami i sekwencjami ucieczki oraz liczbami.
func syntheticDocument(n int) []byte {
	var b bytes.Buffer
	b.WriteString(`{"records":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",\n ")
		}
		b.WriteString(`{"version": ` + strconv.Itoa(i%7+1))
		b.WriteString(`, "title": "Procedura P-` + strconv.Itoa(i) + ` — zażółć gęślą jaźń\n"`)
		b.WriteString(`, "status": "approved", "ratio": ` + strconv.FormatFloat(float64(i)/8, 'f', -1, 64))
		b.WriteString(`, "limits": [1e-` + strconv.Itoa(i%9+1) + `, ` + strconv.Itoa(i*1000) + `.50, true, null]`)
		b.WriteString(`, "id": "` + strconv.Itoa(1000000+i) + `", "attrs": {"z": [], "a": {}, "` + "\U0001F600" + `": "x", "` + "\uFB33" + `": "y"}}`)
	}
	b.WriteString(`], "format": 1}`)
	return b.Bytes()
}

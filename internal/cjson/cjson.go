// Package cjson czyta i składa JSON dla formatów danych biblioteki (rejestr kluczy, pieczęć, podpis). Odczyt
// zawsze przechodzi przez jcs.Canonicalize w trybie ścisłym, więc drzewo powstaje z postaci kanonicznej: bez
// powtórzonych nazw, z jednym zapisem każdej wartości. Pakiet nie używa encoding/json (wciąga fmt i os).
package cjson

import (
	"strconv"

	"github.com/polestorm/gosigngo/jcs"
)

// Kind to rodzaj wartości JSON.
type Kind int

// Rodzaje wartości.
const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

// Value to wartość JSON odczytana z postaci kanonicznej.
type Value struct {
	Kind    Kind
	Bool    bool
	Text    string // treść napisu (rozwinięta) albo literał liczby w zapisie kanonicznym
	Items   []Value
	Members []Member // w kolejności kanonicznej
	Raw     []byte   // postać kanoniczna tej wartości (wycinek postaci kanonicznej całości)
}

// Member to składowa obiektu.
type Member struct {
	Name  string
	Value Value
}

// Get zwraca składową obiektu o podanej nazwie.
func (v Value) Get(name string) (Value, bool) {
	for _, m := range v.Members {
		if m.Name == name {
			return m.Value, true
		}
	}
	return Value{}, false
}

// Parse kanonikalizuje tekst JSON (tryb ścisły, limity domyślne) i zwraca drzewo wartości oraz postać kanoniczną.
// Błąd pochodzi z pakietu jcs.
func Parse(src []byte) (Value, []byte, error) {
	return ParseOptions(src, jcs.Options{})
}

// ParseOptions działa jak Parse z podanymi opcjami kanonikalizacji (np. innym limitem rozmiaru).
func ParseOptions(src []byte, options jcs.Options) (Value, []byte, error) {
	canonical, err := options.Canonicalize(src)
	if err != nil {
		return Value{}, nil, err
	}
	r := reader{src: canonical}
	return r.value(), canonical, nil
}

// reader czyta postać kanoniczną: wejście jest poprawne i bez białych znaków, bo wyszło z jcs.Canonicalize.
type reader struct {
	src []byte
	pos int
}

func (r *reader) value() Value {
	start := r.pos
	v := r.parse()
	v.Raw = r.src[start:r.pos:r.pos]
	return v
}

func (r *reader) parse() Value {
	switch c := r.src[r.pos]; c {
	case '{':
		r.pos++
		v := Value{Kind: Object}
		if r.src[r.pos] == '}' {
			r.pos++
			return v
		}
		for {
			r.pos++ // cudzysłów
			name := r.str()
			r.pos++ // dwukropek
			v.Members = append(v.Members, Member{name, r.value()})
			r.pos++ // przecinek albo }
			if r.src[r.pos-1] == '}' {
				return v
			}
		}
	case '[':
		r.pos++
		v := Value{Kind: Array}
		if r.src[r.pos] == ']' {
			r.pos++
			return v
		}
		for {
			v.Items = append(v.Items, r.value())
			r.pos++
			if r.src[r.pos-1] == ']' {
				return v
			}
		}
	case '"':
		r.pos++
		return Value{Kind: String, Text: r.str()}
	case 't':
		r.pos += 4
		return Value{Kind: Bool, Bool: true}
	case 'f':
		r.pos += 5
		return Value{Kind: Bool}
	case 'n':
		r.pos += 4
		return Value{Kind: Null}
	}
	start := r.pos
	for r.pos < len(r.src) && r.src[r.pos] != ',' && r.src[r.pos] != ']' && r.src[r.pos] != '}' {
		r.pos++
	}
	return Value{Kind: Number, Text: string(r.src[start:r.pos])}
}

// str czyta napis od znaku po otwierającym cudzysłowie; w postaci kanonicznej sekwencje ucieczki to tylko
// \" \\ \b \f \n \r \t i \u00xx.
func (r *reader) str() string {
	var out []byte
	for {
		c := r.src[r.pos]
		r.pos++
		switch c {
		case '"':
			return string(out)
		case '\\':
			e := r.src[r.pos]
			r.pos++
			switch e {
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'u':
				v, _ := strconv.ParseUint(string(r.src[r.pos:r.pos+4]), 16, 8)
				out = append(out, byte(v))
				r.pos += 4
			default:
				out = append(out, e)
			}
		default:
			out = append(out, c)
		}
	}
}

// Builder składa obiekt JSON ze składowych; kolejność i zapis poprawia potem jcs.Canonicalize w Bytes.
type Builder struct {
	buf []byte
}

func (b *Builder) name(name string) {
	if len(b.buf) == 0 {
		b.buf = append(b.buf, '{')
	} else {
		b.buf = append(b.buf, ',')
	}
	b.buf = strconv.AppendQuoteToASCII(b.buf, name) // nazwy pól formatu to ASCII bez znaków specjalnych
	b.buf = append(b.buf, ':')
}

// String dodaje składową napisową. Zapis strconv.AppendQuote nie jest zapisem JSON dla znaków sterujących
// i niepoprawnego UTF-8, więc napis jest zapisywany własną funkcją.
func (b *Builder) String(name, value string) {
	b.name(name)
	b.buf = appendString(b.buf, value)
}

// Int dodaje składową liczbową całkowitą.
func (b *Builder) Int(name string, value int64) {
	b.name(name)
	b.buf = strconv.AppendInt(b.buf, value, 10)
}

// Raw dodaje składową, której wartość jest już tekstem JSON.
func (b *Builder) Raw(name string, value []byte) {
	b.name(name)
	b.buf = append(b.buf, value...)
}

// Bytes zwraca postać kanoniczną obiektu. Błąd oznacza wartość, której JSON nie odda (np. napis z niepoprawnym
// UTF-8 albo liczba spoza zakresu dokładnego) i pochodzi z pakietu jcs.
func (b *Builder) Bytes() ([]byte, error) {
	if len(b.buf) == 0 {
		return []byte("{}"), nil
	}
	// Bez limitu rozmiaru: limit chroni przed cudzym wejściem, a tu wejściem jest to, co biblioteka sama złożyła
	// (eksport z wieloma zapisami przekracza domyślne 16 MiB).
	return jcs.Options{MaxSize: -1}.Canonicalize(append(b.buf[:len(b.buf):len(b.buf)], '}'))
}

const hexDigits = "0123456789abcdef"

// appendString zapisuje napis jako napis JSON: ucieczki dla cudzysłowu, odwrotnego ukośnika i znaków sterujących;
// pozostałe bajty bez zmian (poprawność UTF-8 sprawdza potem jcs).
func appendString(dst []byte, s string) []byte {
	dst = append(dst, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			dst = append(dst, '\\', c)
		case c < 0x20:
			dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xF])
		default:
			dst = append(dst, c)
		}
	}
	return append(dst, '"')
}

// List zapisuje tablicę wartości, z których każda jest już tekstem JSON.
func List(items [][]byte) []byte {
	out := []byte{'['}
	for i, it := range items {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, it...)
	}
	return append(out, ']')
}

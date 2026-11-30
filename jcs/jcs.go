package jcs

import (
	"math"
	"slices"
	"strconv"
	"unicode/utf8"
)

// Default limits of [Options].
const (
	// DefaultMaxSize is the largest input accepted when Options.MaxSize is zero: 16 MiB.
	DefaultMaxSize = 16 << 20
	// DefaultMaxDepth is the deepest nesting of arrays and objects accepted when Options.MaxDepth is zero.
	DefaultMaxDepth = 128
	// HardMaxDepth is the deepest nesting accepted under any options; a negative Options.MaxDepth means this.
	HardMaxDepth = 10000
)

// Options control canonicalization. The zero value is the safe default: strict numbers and the default limits.
type Options struct {
	// AllowInexactNumbers accepts number literals that lose digits in an IEEE 754 double and serializes the
	// double, as RFC 8785 does. Leave it false when the canonical form is hashed to detect changes of content.
	AllowInexactNumbers bool
	// MaxSize is the largest input in bytes. Zero means DefaultMaxSize, a negative value means no limit.
	MaxSize int
	// MaxDepth is the deepest nesting of arrays and objects. Zero means DefaultMaxDepth, a negative value means
	// HardMaxDepth; values above HardMaxDepth are lowered to it.
	MaxDepth int
}

// Canonicalize returns the RFC 8785 canonical form of the JSON text src with the default [Options].
func Canonicalize(src []byte) ([]byte, error) {
	return Options{}.Canonicalize(src)
}

// Canonicalize returns the RFC 8785 canonical form of the JSON text src. The result is a new slice; src is not
// modified. The error, if any, is an [*Error].
func (o Options) Canonicalize(src []byte) ([]byte, error) {
	maxSize := o.MaxSize
	if maxSize == 0 {
		maxSize = DefaultMaxSize
	}
	if maxSize > 0 && len(src) > maxSize {
		return nil, errorAt(CodeLimitSize, maxSize, "input longer than "+strconv.Itoa(maxSize)+" bytes")
	}
	p := parser{src: src, strict: !o.AllowInexactNumbers, maxDepth: o.MaxDepth}
	switch {
	case p.maxDepth == 0:
		p.maxDepth = DefaultMaxDepth
	case p.maxDepth < 0 || p.maxDepth > HardMaxDepth:
		p.maxDepth = HardMaxDepth
	}
	if len(src) >= 3 && src[0] == 0xEF && src[1] == 0xBB && src[2] == 0xBF {
		return nil, errorAt(CodeByteOrderMark, 0, "input starts with a byte order mark")
	}
	p.out = make([]byte, 0, len(src))
	p.skipSpace()
	if err := p.value(); err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.src) {
		return nil, errorAt(CodeTrailingData, p.pos, "data after the JSON value")
	}
	return p.out, nil
}

// parser czyta tekst JSON i od razu pisze postać kanoniczną do out. Obiekt jest najpierw pisany w kolejności
// wejścia, a po zamknięciu przepisywany w kolejności nazw (przez scratch); obiekty zagnieżdżone kończą się przed
// obiektem nadrzędnym, więc jeden bufor scratch i jeden stos members wystarczają.
type parser struct {
	src      []byte
	pos      int
	out      []byte
	scratch  []byte
	str      []byte // rozwinięta treść ostatnio czytanego napisu
	members  []member
	depth    int
	maxDepth int
	strict   bool
}

// member to składowa obiektu: nazwa po rozwinięciu sekwencji ucieczki i położenie zapisanej wartości w out,
// liczone od początku obiektu.
type member struct {
	name       string
	offset     int // położenie nazwy w wejściu, dla komunikatu o powtórzeniu
	start, end int
}

func (p *parser) skipSpace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *parser) value() error {
	if p.pos >= len(p.src) {
		return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input")
	}
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.object()
	case c == '[':
		return p.array()
	case c == '"':
		p.pos++
		if err := p.string(); err != nil {
			return err
		}
		p.out = appendQuoted(p.out, p.str)
		return nil
	case c == '-' || c >= '0' && c <= '9':
		return p.number()
	case c == 't':
		return p.literal("true")
	case c == 'f':
		return p.literal("false")
	case c == 'n':
		return p.literal("null")
	}
	return errorAt(CodeSyntax, p.pos, "unexpected character")
}

func (p *parser) literal(word string) error {
	if len(p.src)-p.pos < len(word) {
		if string(p.src[p.pos:]) == word[:len(p.src)-p.pos] {
			return errorAt(CodeUnexpectedEnd, len(p.src), "unexpected end of input")
		}
		return errorAt(CodeSyntax, p.pos, "unexpected character")
	}
	if string(p.src[p.pos:p.pos+len(word)]) != word {
		return errorAt(CodeSyntax, p.pos, "unexpected character")
	}
	p.pos += len(word)
	p.out = append(p.out, word...)
	return nil
}

func (p *parser) enter() error {
	p.depth++
	if p.depth > p.maxDepth {
		return errorAt(CodeLimitDepth, p.pos, "nesting deeper than "+strconv.Itoa(p.maxDepth))
	}
	return nil
}

func (p *parser) array() error {
	if err := p.enter(); err != nil {
		return err
	}
	p.pos++ // [
	p.out = append(p.out, '[')
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == ']' {
		p.pos++
		p.out = append(p.out, ']')
		p.depth--
		return nil
	}
	for {
		p.skipSpace()
		if err := p.value(); err != nil {
			return err
		}
		p.skipSpace()
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in an array")
		}
		switch p.src[p.pos] {
		case ',':
			p.pos++
			p.out = append(p.out, ',')
		case ']':
			p.pos++
			p.out = append(p.out, ']')
			p.depth--
			return nil
		default:
			return errorAt(CodeSyntax, p.pos, "expected , or ] in an array")
		}
	}
}

func (p *parser) object() error {
	if err := p.enter(); err != nil {
		return err
	}
	p.pos++ // {
	base, first := len(p.out), len(p.members)
	p.skipSpace()
	if p.pos < len(p.src) && p.src[p.pos] == '}' {
		p.pos++
		p.out = append(p.out, '{', '}')
		p.depth--
		return nil
	}
	sorted := true
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in an object")
		}
		if p.src[p.pos] != '"' {
			return errorAt(CodeSyntax, p.pos, "expected a member name")
		}
		m := member{offset: p.pos}
		p.pos++
		if err := p.string(); err != nil {
			return err
		}
		m.name = string(p.str)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in an object")
		}
		if p.src[p.pos] != ':' {
			return errorAt(CodeSyntax, p.pos, "expected : after a member name")
		}
		p.pos++
		p.skipSpace()
		m.start = len(p.out) - base
		if err := p.value(); err != nil {
			return err
		}
		m.end = len(p.out) - base
		if n := len(p.members); n > first && compareUTF16(p.members[n-1].name, m.name) >= 0 {
			sorted = false
		}
		p.members = append(p.members, m)
		p.skipSpace()
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in an object")
		}
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] != '}' {
			return errorAt(CodeSyntax, p.pos, "expected , or } in an object")
		}
		p.pos++
		break
	}
	ms := p.members[first:]
	if !sorted {
		// kolejność nazw jako ciągów jednostek kodu UTF-16 (RFC 8785 pkt 3.2.3)
		slices.SortFunc(ms, func(a, b member) int { return compareUTF16(a.name, b.name) })
		for i := 1; i < len(ms); i++ {
			if ms[i-1].name == ms[i].name {
				return errorAt(CodeDuplicateName, max(ms[i-1].offset, ms[i].offset), "duplicate member name "+strconv.Quote(ms[i].name))
			}
		}
	}
	p.scratch = append(p.scratch[:0], p.out[base:]...)
	p.out = append(p.out[:base], '{')
	for i, m := range ms {
		if i > 0 {
			p.out = append(p.out, ',')
		}
		p.out = appendQuoted(p.out, []byte(m.name))
		p.out = append(p.out, ':')
		p.out = append(p.out, p.scratch[m.start:m.end]...)
	}
	p.out = append(p.out, '}')
	p.members = p.members[:first]
	p.depth--
	return nil
}

// compareUTF16 porównuje dwa poprawne napisy UTF-8 tak, jak porównałyby się ich postaci UTF-16 jednostka po
// jednostce. Kolejność różni się od kolejności bajtów UTF-8 tylko wtedy, gdy znak spoza BMP (w UTF-16 para
// surogatów, pierwsza jednostka D800–DBFF) spotyka znak z zakresu U+E000–U+FFFF.
func compareUTF16(a, b string) int {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	if i == n {
		return len(a) - len(b)
	}
	if a[i] < utf8.RuneSelf && b[i] < utf8.RuneSelf {
		return int(a[i]) - int(b[i])
	}
	// początek znaku, w którym leży pierwszy różny bajt: wspólny dla obu napisów, bo wcześniejsze bajty są równe
	for i > 0 && !utf8.RuneStart(a[i]) {
		i--
	}
	ra, _ := utf8.DecodeRuneInString(a[i:])
	rb, _ := utf8.DecodeRuneInString(b[i:])
	if ua, ub := firstUnit(ra), firstUnit(rb); ua != ub {
		return int(ua) - int(ub)
	}
	return int(ra) - int(rb)
}

// firstUnit zwraca pierwszą jednostkę kodu UTF-16 znaku.
func firstUnit(r rune) rune {
	if r < 0x10000 {
		return r
	}
	return 0xD800 + (r-0x10000)>>10
}

// string czyta napis JSON od znaku po otwierającym cudzysłowie i zostawia jego rozwiniętą treść (UTF-8) w p.str.
func (p *parser) string() error {
	p.str = p.str[:0]
	for {
		// szybka ścieżka: zwykłe znaki ASCII
		start := p.pos
		for p.pos < len(p.src) {
			c := p.src[p.pos]
			if c < 0x20 || c == '"' || c == '\\' || c >= utf8.RuneSelf {
				break
			}
			p.pos++
		}
		p.str = append(p.str, p.src[start:p.pos]...)
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in a string")
		}
		switch c := p.src[p.pos]; {
		case c == '"':
			p.pos++
			return nil
		case c < 0x20:
			return errorAt(CodeControlCharacter, p.pos, "unescaped control character in a string")
		case c == '\\':
			if err := p.escape(); err != nil {
				return err
			}
		default:
			r, size := utf8.DecodeRune(p.src[p.pos:])
			if r == utf8.RuneError && size <= 1 {
				return errorAt(CodeInvalidUTF8, p.pos, "invalid UTF-8 in a string")
			}
			if noncharacter(r) {
				return errorAt(CodeNoncharacter, p.pos, "Unicode noncharacter in a string")
			}
			p.str = append(p.str, p.src[p.pos:p.pos+size]...)
			p.pos += size
		}
	}
}

// escape czyta sekwencję ucieczki od odwrotnego ukośnika.
func (p *parser) escape() error {
	at := p.pos
	p.pos++
	if p.pos >= len(p.src) {
		return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in a string")
	}
	c := p.src[p.pos]
	p.pos++
	switch c {
	case '"', '\\', '/':
		p.str = append(p.str, c)
	case 'b':
		p.str = append(p.str, '\b')
	case 'f':
		p.str = append(p.str, '\f')
	case 'n':
		p.str = append(p.str, '\n')
	case 'r':
		p.str = append(p.str, '\r')
	case 't':
		p.str = append(p.str, '\t')
	case 'u':
		r, err := p.hex4(at)
		if err != nil {
			return err
		}
		switch {
		case r >= 0xDC00 && r <= 0xDFFF:
			return errorAt(CodeLoneSurrogate, at, "low surrogate without a high surrogate")
		case r >= 0xD800 && r <= 0xDBFF:
			if len(p.src)-p.pos < 2 || p.src[p.pos] != '\\' || p.src[p.pos+1] != 'u' {
				return errorAt(CodeLoneSurrogate, at, "high surrogate without a low surrogate")
			}
			p.pos += 2
			low, err := p.hex4(at)
			if err != nil {
				return err
			}
			if low < 0xDC00 || low > 0xDFFF {
				return errorAt(CodeLoneSurrogate, at, "high surrogate without a low surrogate")
			}
			r = 0x10000 + (r-0xD800)<<10 + (low - 0xDC00)
		}
		if noncharacter(r) {
			return errorAt(CodeNoncharacter, at, "Unicode noncharacter in a string")
		}
		p.str = utf8.AppendRune(p.str, r)
	default:
		return errorAt(CodeInvalidEscape, at, "invalid escape sequence")
	}
	return nil
}

// hex4 czyta cztery cyfry szesnastkowe sekwencji \u, która zaczęła się w at.
func (p *parser) hex4(at int) (rune, error) {
	if len(p.src)-p.pos < 4 {
		// koniec wejścia w środku sekwencji, o ile to, co jest, to cyfry szesnastkowe
		for _, c := range p.src[p.pos:] {
			if hexValue(c) < 0 {
				return 0, errorAt(CodeInvalidEscape, at, "invalid \\u escape")
			}
		}
		return 0, errorAt(CodeUnexpectedEnd, len(p.src), "unexpected end of input in a string")
	}
	var r rune
	for _, c := range p.src[p.pos : p.pos+4] {
		v := hexValue(c)
		if v < 0 {
			return 0, errorAt(CodeInvalidEscape, at, "invalid \\u escape")
		}
		r = r<<4 | rune(v)
	}
	p.pos += 4
	return r, nil
}

func hexValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// noncharacter mówi, czy punkt kodowy jest „noncharacter” Unicode: U+FDD0–U+FDEF oraz dwa ostatnie punkty każdej
// płaszczyzny (RFC 7493 pkt 2.1 zabrania ich w napisach).
func noncharacter(r rune) bool {
	return r >= 0xFDD0 && r <= 0xFDEF || r&0xFFFE == 0xFFFE
}

const lowerHex = "0123456789abcdef"

// appendQuoted zapisuje napis według RFC 8785 pkt 3.2.2.2: w cudzysłowach, z sekwencjami ucieczki tylko dla ",
// \ i znaków U+0000–U+001F; pozostałe znaki dosłownie.
func appendQuoted(dst, s []byte) []byte {
	dst = append(dst, '"')
	start := 0
	for i, c := range s {
		if c >= 0x20 && c != '"' && c != '\\' {
			continue
		}
		dst = append(dst, s[start:i]...)
		start = i + 1
		switch c {
		case '"', '\\':
			dst = append(dst, '\\', c)
		case '\b':
			dst = append(dst, '\\', 'b')
		case '\t':
			dst = append(dst, '\\', 't')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\f':
			dst = append(dst, '\\', 'f')
		case '\r':
			dst = append(dst, '\\', 'r')
		default:
			dst = append(dst, '\\', 'u', '0', '0', lowerHex[c>>4], lowerHex[c&0xF])
		}
	}
	dst = append(dst, s[start:]...)
	return append(dst, '"')
}

// number czyta literał liczbowy według gramatyki RFC 8259 i zapisuje jego wartość float64 według ECMA-262.
func (p *parser) number() error {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
	}
	digits := func() int {
		from := p.pos
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
		return p.pos - from
	}
	bad := func(message string) error {
		if p.pos >= len(p.src) {
			return errorAt(CodeUnexpectedEnd, p.pos, "unexpected end of input in a number")
		}
		return errorAt(CodeSyntax, p.pos, message)
	}
	intStart := p.pos
	if digits() == 0 {
		return bad("expected a digit")
	}
	if p.src[intStart] == '0' && p.pos-intStart > 1 {
		return errorAt(CodeSyntax, intStart, "leading zero in a number")
	}
	integer := true
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		integer = false
		p.pos++
		if digits() == 0 {
			return bad("expected a digit after the decimal point")
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		integer = false
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if digits() == 0 {
			return bad("expected a digit in the exponent")
		}
	}
	lit := p.src[start:p.pos]
	// Liczba całkowita do 15 cyfr jest dokładna w float64 i jej zapis kanoniczny to ten sam ciąg cyfr; „-0” to 0.
	if integer && p.pos-intStart <= 15 {
		if p.src[intStart] == '0' {
			p.out = append(p.out, '0')
		} else {
			p.out = append(p.out, lit...)
		}
		return nil
	}
	f, err := strconv.ParseFloat(string(lit), 64)
	if err != nil && math.IsInf(f, 0) {
		return errorAt(CodeNumberRange, start, "number outside the range of an IEEE 754 double")
	}
	if p.strict && !exactLiteral(lit, f) {
		return errorAt(CodeNumberInexact, start, "number loses digits in an IEEE 754 double; use a string")
	}
	p.out = appendNumber(p.out, f)
	return nil
}

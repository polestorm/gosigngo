package jcs

import (
	"math"
	"strconv"
)

// AppendNumber appends the RFC 8785 form of f to dst: the result of ECMAScript Number::toString with radix 10.
// Negative zero gives "0". NaN and the infinities have no JSON form and give an error with [CodeNumberRange].
func AppendNumber(dst []byte, f float64) ([]byte, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return dst, errorAt(CodeNumberRange, -1, "NaN and infinity have no JSON form")
	}
	return appendNumber(dst, f), nil
}

// appendNumber zapisuje liczbę skończoną według ECMA-262 Number::toString(x, 10). Specyfikacja definiuje liczby
// całkowite n, k, s: k ≥ 1, 10^(k−1) ≤ s < 10^k, s × 10^(n−k) to x, k najmniejsze możliwe (a gdy kandydatów na s
// jest kilka, najbliższy x: „Note 2”), i pięć postaci zależnie od n. Cyfry s i wykładnik daje strconv (najkrótszy
// zapis, który odczytany daje tę samą liczbę, najbliższy wartości); zgodność z odniesieniem ECMAScript mierzy
// tools/compare (K2).
func appendNumber(dst []byte, f float64) []byte {
	if f == 0 {
		return append(dst, '0') // +0 i −0
	}
	if f < 0 {
		dst = append(dst, '-')
		f = -f
	}
	var buf [32]byte
	e := strconv.AppendFloat(buf[:0], f, 'e', -1, 64) // d[.ddd]e±XX
	digits, n := shortestDigits(e)
	k := len(digits)
	switch {
	case k <= n && n <= 21: // liczba całkowita: cyfry i zera
		dst = append(dst, digits...)
		for i := k; i < n; i++ {
			dst = append(dst, '0')
		}
		return dst
	case 0 < n && n <= 21: // kropka w środku cyfr
		dst = append(dst, digits[:n]...)
		dst = append(dst, '.')
		return append(dst, digits[n:]...)
	case -6 < n && n <= 0: // 0.000ddd
		dst = append(dst, '0', '.')
		for i := n; i < 0; i++ {
			dst = append(dst, '0')
		}
		return append(dst, digits...)
	}
	// postać wykładnicza: d[.ddd]e±(n−1)
	dst = append(dst, digits[0])
	if k > 1 {
		dst = append(dst, '.')
		dst = append(dst, digits[1:]...)
	}
	dst = append(dst, 'e')
	if n-1 < 0 {
		dst = append(dst, '-')
		return strconv.AppendInt(dst, int64(1-n), 10)
	}
	dst = append(dst, '+')
	return strconv.AppendInt(dst, int64(n-1), 10)
}

// shortestDigits rozkłada zapis strconv „d[.ddd]e±XX” na cyfry s (w miejscu, bez kropki) i n z ECMA-262, czyli
// wykładnik + 1.
func shortestDigits(e []byte) (digits []byte, n int) {
	i := 1
	if len(e) > 1 && e[1] == '.' {
		copy(e[1:], e[2:]) // usuwa kropkę; ostatni bajt się powtarza, ale jest już poza cyframi i wykładnikiem
		for i < len(e) && e[i] != 'e' {
			i++
		}
		digits = e[:i]
		exp := e[i+1 : len(e)-1]
		return digits, atoi(exp) + 1
	}
	return e[:1], atoi(e[2:]) + 1
}

// atoi czyta wykładnik ze znakiem z zapisu strconv (zawsze poprawny i krótki).
func atoi(b []byte) int {
	neg := b[0] == '-'
	v := 0
	for _, c := range b[1:] {
		v = v*10 + int(c-'0')
	}
	if neg {
		return -v
	}
	return v
}

// exactLiteral mówi, czy literał liczbowy JSON (już sprawdzony składniowo) oznacza tę samą liczbę dziesiętną co
// najkrótszy zapis wartości f, którą z niego odczytano (ADR 0003). Obie liczby sprowadza do postaci „cyfry bez
// zer na początku i końcu × 10^wykładnik” i porównuje.
func exactLiteral(lit []byte, f float64) bool {
	i := 0
	if lit[0] == '-' {
		i = 1
	}
	// cyfry części całkowitej i ułamkowej, bez zer wiodących
	start := i
	intEnd, fracStart, fracEnd := -1, -1, -1
	for ; i < len(lit) && lit[i] >= '0' && lit[i] <= '9'; i++ {
	}
	intEnd = i
	if i < len(lit) && lit[i] == '.' {
		i++
		fracStart = i
		for ; i < len(lit) && lit[i] >= '0' && lit[i] <= '9'; i++ {
		}
		fracEnd = i
	}
	exp, expHuge := int64(0), false // int64: na platformach 32-bitowych int nie mieści granicy 10^15
	if i < len(lit) {               // e albo E
		i++
		neg := false
		if lit[i] == '+' || lit[i] == '-' {
			neg = lit[i] == '-'
			i++
		}
		for ; i < len(lit); i++ {
			if exp > 1e15 {
				expHuge = true // taki wykładnik daje zero albo nieskończoność, chyba że mantysa jest zerem
				continue
			}
			exp = exp*10 + int64(lit[i]-'0')
		}
		if neg {
			exp = -exp
		}
	}
	// literał jako ciąg cyfr: całkowite + ułamkowe; wartość = cyfry × 10^(exp − liczba cyfr ułamkowych)
	digitAt := func(j int) byte { // j-ta cyfra znacząca ciągu całkowite+ułamkowe
		if j < intEnd-start {
			return lit[start+j]
		}
		return lit[fracStart+j-(intEnd-start)]
	}
	total := intEnd - start
	if fracStart >= 0 {
		total += fracEnd - fracStart
		exp -= int64(fracEnd - fracStart)
	}
	first, last := 0, total // [first, last): cyfry bez zer wiodących i końcowych
	for first < last && digitAt(first) == '0' {
		first++
	}
	for last > first && digitAt(last-1) == '0' {
		last--
		exp++
	}
	if first == last { // literał jest zerem
		return f == 0
	}
	if f == 0 || expHuge {
		return false // niezerowy literał odczytany jako zero (niedomiar)
	}
	if f < 0 {
		f = -f
	}
	var buf [32]byte
	digits, n := shortestDigits(strconv.AppendFloat(buf[:0], f, 'e', -1, 64))
	if len(digits) != last-first || int64(n-len(digits)) != exp {
		return false
	}
	for j := range digits {
		if digits[j] != digitAt(first+j) {
			return false
		}
	}
	return true
}

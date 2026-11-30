package main

import (
	"math"
	"strconv"
	"strings"
)

// defaultSeed to ziarno generatora dla pomiaru K2; zmiana ziarna to inny wsad, więc inny pomiar.
const defaultSeed = 0x8785_2026_1130_0001

// splitMix64 to generator SplitMix64 (Steele, Lea, Flood 2014; stałe z opisu algorytmu): cały stan to jedna liczba,
// więc ciąg jest wyznaczony ziarnem i nie zależy od wersji Go ani od biblioteki.
type splitMix64 uint64

func (s *splitMix64) next() uint64 {
	*s += 0x9e3779b97f4a7c15
	z := uint64(*s)
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// class to jedna klasa wsadu: nazwa i generator kolejnych wartości. Każda wartość jest skończona.
type class struct {
	name  string
	count int
	next  func() float64
}

// classes zwraca klasy wsadu w stałej kolejności. Klasa „bits” to n losowych wzorców bitowych float64 (wszystkie
// wykładniki jednakowo prawdopodobne, bez NaN i nieskończoności) i to ona liczy się do progu 10⁷ z K2. Klasy
// „decimal” i „integer” (po n/10) to liczby, jakie stoją w zapisach: ułamki dziesiętne o kilku cyfrach
// i liczby całkowite do 2⁶³. Klasa „edge” to przypadki brzegowe z edgeCases.
func classes(seed uint64, n int) []class {
	rng := splitMix64(seed)
	bits := func() float64 {
		for {
			f := math.Float64frombits(rng.next())
			if !math.IsNaN(f) && !math.IsInf(f, 0) {
				return f
			}
		}
	}
	decimal := func() float64 {
		r := rng.next()
		digits := int(r % 10)          // 0–9 cyfr po przecinku
		mantissa := int64(r>>8) % 1e12 // do 12 cyfr znaczących
		f := float64(mantissa) / math.Pow10(digits)
		if r&0x80 != 0 {
			f = -f
		}
		return f
	}
	integer := func() float64 {
		r := rng.next()
		return float64(int64(r) >> (r % 64)) // szerokość od 1 do 64 bitów, ze znakiem
	}
	edges := edgeCases()
	i := 0
	edge := func() float64 { i++; return edges[i-1] }
	return []class{
		{"edge", len(edges), edge},
		{"bits", n, bits},
		{"decimal", n / 10, decimal},
		{"integer", n / 10, integer},
	}
}

// edgeCases zwraca przypadki brzegowe zapisu liczb: tabelę z dodatku B RFC 8785, granice zmiany postaci
// w Number::toString (1e21, 1e-6), potęgi dziesięciu i dwóch w całym zakresie z sąsiadami, granice liczb
// zdenormalizowanych i całkowitych oraz małe liczby całkowite. Każda wartość występuje też ze znakiem minus.
func edgeCases() []float64 {
	var out []float64
	add := func(f float64) {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return
		}
		out = append(out, f, -f)
	}
	around := func(f float64) {
		add(f)
		add(math.Nextafter(f, math.Inf(1)))
		add(math.Nextafter(f, math.Inf(-1)))
	}
	// RFC 8785, dodatek B (bez NaN i nieskończoności, których JSON nie dopuszcza)
	for _, b := range []uint64{
		0x0000000000000000, 0x8000000000000000, 0x0000000000000001, 0x8000000000000001, 0x7fefffffffffffff,
		0xffefffffffffffff, 0x4340000000000000, 0xc340000000000000, 0x4430000000000000, 0x44b52d02c7e14af5,
		0x44b52d02c7e14af6, 0x44b52d02c7e14af7, 0x444b1ae4d6e2ef4e, 0x444b1ae4d6e2ef4f, 0x444b1ae4d6e2ef50,
		0x3eb0c6f7a0b5ed8c, 0x3eb0c6f7a0b5ed8d, 0x41b3de4355555553, 0x41b3de4355555554, 0x41b3de4355555555,
		0x41b3de4355555556, 0x41b3de4355555557, 0xbecbf647612f3696, 0x43143ff3c1cb0959,
	} {
		out = append(out, math.Float64frombits(b))
	}
	for e := -324; e <= 308; e++ {
		f, _ := strconv.ParseFloat("1e"+strconv.Itoa(e), 64)
		around(f)
		for _, m := range []string{"1.5", "2.5", "5", "9.5", "9.999999999999999", "1.2345678901234567"} {
			g, _ := strconv.ParseFloat(m+"e"+strconv.Itoa(e), 64)
			add(g)
		}
	}
	for e := -1074; e <= 1023; e++ {
		around(math.Ldexp(1, e))
	}
	around(math.SmallestNonzeroFloat64)
	around(math.MaxFloat64)
	around(0x1p-1022) // najmniejsza liczba znormalizowana
	for _, f := range []float64{0.1, 0.2, 0.3, 0.1 + 0.2, 1.0 / 3, 2.0 / 3, 4.35, 0.000001, 0.0000001, 1e21, 1e-7,
		123456789012345680000, 1.7976931348623157e308, 9007199254740991, 9007199254740993, 0.5, 1.5, 2.5, 100, 1e5} {
		around(f)
	}
	for i := 0; i <= 1000; i++ {
		add(float64(i))
		add(float64(i) / 100)
	}
	return out
}

// formatECMAScript zapisuje liczbę skończoną według ECMA-262 Number::toString (podstawa 10): najkrótszy ciąg cyfr
// s i wykładnik n takie, że s × 10^(n−k) jest liczbą (k to liczba cyfr), ułożone w jedną z pięciu postaci zależnie
// od n. Cyfry i wykładnik daje strconv (najkrótszy zapis odczytywany z powrotem jako ta sama liczba). To wyrocznia
// pośrednia z docs/provenance.md: w etapie 0 jest kandydatem porównania, od etapu 1 kandydatem jest pakiet jcs.
func formatECMAScript(f float64) string {
	if f == 0 {
		return "0" // także −0
	}
	if f < 0 {
		return "-" + formatECMAScript(-f)
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // d[.ddd]e±XX
	mantissa, exponent, _ := strings.Cut(e, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp10, _ := strconv.Atoi(exponent)
	k, n := len(digits), exp10+1
	switch {
	case k <= n && n <= 21:
		return digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return "0." + strings.Repeat("0", -n) + digits
	}
	sign := "+"
	if n-1 < 0 {
		sign = "-"
		exp10 = -exp10
	}
	if k == 1 {
		return digits + "e" + sign + strconv.Itoa(exp10)
	}
	return digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(exp10)
}

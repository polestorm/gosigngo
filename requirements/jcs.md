# Wymagania: postać kanoniczna (`jcs`)

Status: przyjęte

Przyjęte w etapie 1 (2026-11-30) po przeglądzie z tekstem RFC 8785 (pkt 3.1–3.2.4, dodatek B), RFC 7493 (pkt 2.1–2.3)
i RFC 8259. Zmiany względem szkicu: JCS-002 obejmuje też „noncharacters” (RFC 7493 pkt 2.1), JCS-009 nie ma limitu
liczby elementów (pamięć jest ograniczona rozmiarem wejścia), JCS-013 wynika z ADR 0003.

| Id | Wymaganie |
|---|---|
| JCS-001 | Wejście to jeden tekst JSON według RFC 8259 w UTF-8, bez BOM; po wartości mogą stać tylko białe znaki JSON. Każde odstępstwo jest błędem ze stałym kodem i pozycją bajtu. |
| JCS-002 | Wejście spoza I-JSON (RFC 7493) jest odrzucane: powtórzona nazwa właściwości w jednym obiekcie (porównanie po rozwinięciu sekwencji `\u`), niepoprawny UTF-8 (także zapis nadmiarowy i surogat zapisany w UTF-8), samotny surogat zapisany jako `\uXXXX`, „noncharacter” Unicode (U+FDD0–U+FDEF i dwa ostatnie punkty każdej płaszczyzny), liczba, której wartość jako `float64` jest nieskończona. |
| JCS-003 | Właściwości obiektu są zapisywane w kolejności nazw porównywanych jako ciągi jednostek kodu UTF-16 (RFC 8785 pkt 3.2.3), rekurencyjnie; tablice zachowują kolejność elementów. |
| JCS-004 | Napisy są zapisywane według RFC 8785 pkt 3.2.2.2: sekwencje ucieczki tylko dla `"`, `\` i znaków U+0000–U+001F (krótkie `\b \t \n \f \r`, pozostałe `\u00xx` małymi cyframi szesnastkowymi); każdy inny znak dosłownie w UTF-8; bez normalizacji Unicode. |
| JCS-005 | Liczby są zapisywane według ECMA-262 `Number::toString` (podstawa 10) dla wartości `float64` odczytanej z wejścia; `-0` daje `0`. |
| JCS-006 | Literały `null`, `true`, `false` bez zmian; wynik nie zawiera białych znaków poza napisami. |
| JCS-007 | Wszystkie przykłady RFC 8785 (pkt 3.2.2–3.2.4 i tabela dodatku B) dają wynik z RFC; test wycina je z pobranego tekstu RFC (`testdata/fetched/rfc/rfc8785.txt`), nie z kopii przepisanej ręcznie. |
| JCS-008 | Zapis liczb jest identyczny z odniesieniem ECMAScript (Node.js jako czarna skrzynka) dla co najmniej 10⁷ losowych `float64` z ustalonego ziarna i dla listy przypadków brzegowych (`tools/compare`, K2); pomiar publikowany leży w `docs/results/`, a test narzędzia powtarza go w skrócie. |
| JCS-009 | Limity z bezpiecznymi wartościami domyślnymi: rozmiar wejścia (16 MiB) i głębokość zagnieżdżenia (128, nigdy ponad 10 000); przekroczenie to błąd ze stałym kodem, nie panika ani wyczerpanie stosu. Pamięć jest liniowa względem rozmiaru wejścia, więc osobnego limitu liczby elementów nie ma. |
| JCS-010 | Skrót treści: SHA-256 postaci kanonicznej, opcjonalnie SHA-384 i SHA-512; wynik niesie nazwę algorytmu. |
| JCS-011 | Postać kanoniczna jest punktem stałym: kanonikalizacja wyniku daje te same bajty; wynik jest poprawnym JSON o tych samych wartościach co wejście. |
| JCS-012 | Dwa wejścia różniące się tylko białymi znakami, kolejnością właściwości, zapisem tej samej liczby (`1.0`, `1e0`, `1`) albo zapisem tego samego znaku (`\u0041`, `A`) dają te same bajty. |
| JCS-013 | Tryb ścisły liczb (ADR 0003), domyślny: literał liczbowy jest przyjęty tylko wtedy, gdy zapis jego wartości `float64` według ECMA-262 oznacza tę samą liczbę dziesiętną co literał (`0.1`, `4.35`, `1.0`, `0.10` tak; `12345678901234567890`, `0.10000000000000000001` nie); inne są odrzucane ze stałym kodem, bo dwie różne treści dałyby ten sam skrót. Jawna opcja wyłącza tryb ścisły i daje zachowanie samego RFC 8785. |

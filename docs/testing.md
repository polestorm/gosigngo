# Testy i pomiary

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| przepisy | `requirements/regulations.md`, `docs/caller-responsibilities.md`, `TestRegulationCoverage` | każdy punkt Part 11 i Aneksu 11 dotyczący podpisu: wymaganie z testem albo obowiązek wywołującego (K1) |
| wektory | `testdata/fetched/` (RFC 8785, RFC 8032), `TestJCSVectors`, `TestEd25519Vectors` (etap 2) | K2 |
| pieczęć i podpis | `seal/seal_test.go`, `signature/signature_test.go` | wektory RFC 8032, ingerencja w każde pole, przeniesienie podpisu, łańcuch kluczy i podpisów, odrzucanie zapisów spoza formatu (część K3; pełny katalog w etapie 4) |
| tabele `jcs` | `jcs/jcs_test.go` | wejścia przyjęte z wynikiem, odrzucone z kodem i pozycją, kolejność UTF-16, niezmienniki przeciw `encoding/json` |
| zapis liczb | `tools/compare` (Node.js, czarna skrzynka) | 10⁷ losowych `float64` z ustalonego ziarna + przypadki brzegowe (K2) |
| ingerencje | `TestTamperCatalog`, `TestEveryByteOfTheExport`, `TestKnownLimits` (`verify`) | K3: 32 scenariusze z opisem i werdyktem; każdy bit eksportu wzorcowego; ograniczenia zapisane testem |
| wymagania | `TestRequirementsCovered`, `TestAPISnapshot` | K4 |
| odporność | `FuzzCanonicalize`, `FuzzVerify` | K5 (na stacjach M5 Pro i M6, według reguł rodziny) |
| sekrety | `TestSecretsNeverLeak` (`ceremony`), `TestNoIOImports` | K6 |
| ceremonia | `ceremony/ceremony_test.go` | każda odmowa: stały kod, jedno zdarzenie, brak podpisu; tryb domyślny i tryb serii §11.200 |
| wzorce bajtów | `testdata/golden/` | format danych jest kontraktem (K8) |
| wydajność | `tools/bench` | K7 |
| dowody | `tools/evidence` | K9: przepisy i wymagania → testy → wynik przebiegu |
| weryfikacja niezależna | `tools/compare/verify.js`, `TestIndependentVerification` | K8: wzorzec eksportu sprawdzony w Node.js bez kodu gosigngo, według kroków z `docs/formats.md` |

## Pomiary

Jak powtórzyć każdy pomiar: `docs/methodology.md`.

| Data | Commit | K1 | K2 | K3 | Uwagi |
|---|---|---|---|---|---|
| 2026-11-30 | `a066241` | — | zapis liczb: 12 028 136 wartości (28 136 brzegowych, 10⁷ losowych wzorców bitowych, 10⁶ ułamków dziesiętnych, 10⁶ całkowitych), 0 różnic z Node.js v26.11.1 (V8 14.6.202.34); wektory RFC 8785 zgodne (`TestJCSVectors`) | — | K2 spełnione w zakresie `jcs`; surowy wynik: `docs/results/numbers-2026-11-30.tsv`, metoda: `docs/methodology.md`; darwin/arm64, Go 1.26.6 |

### Wydajność (K7) i ingerencje (K3)

| Data | Commit | Wynik | Warunki |
|---|---|---|---|
| 2026-12-12 | `9010fd9` | rozmiar eksportu (`tools/bench -export`, jeden przebieg): 2500 wersji zapisów (10 000 podpisów) 12,8 MB, weryfikacja 0,38 s, pamięć 232 MiB; 25 000 wersji 128 MB, 3,8 s, 2263 MiB; 100 000 wersji 512 MB, 15,5 s, 8749 MiB; wszystkie ważne | Apple M4, 10 rdzeni, 32 GB, darwin/arm64, Go 1.26.6; `docs/results/export-2026-12-12.tsv` |
| 2026-11-30 | `fc8a2d3` | K7: podpis z pieczęcią 0,061 ms (próg 1 ms); weryfikacja 10 000 podpisów 385,213 ms (próg 1000 ms); kanonikalizacja 1 MiB JSON 5,253 ms (próg 20 ms); mediany z 15 przebiegów | Apple M4, 10 rdzeni, macOS 27, zasilanie sieciowe, Go 1.26.6; surowy wynik: `docs/results/bench-2026-11-30.tsv`; metoda: `docs/methodology.md` |
| 2026-11-30 | `3f22d4d` | K3: `TestTamperCatalog` 31 scenariuszy, wszystkie wykryte z oczekiwanym werdyktem; `TestEveryByteOfTheExport` 12 315 zmian pojedynczego bitu eksportu wzorcowego (4105 bajtów), wszystkie wykryte poza 47 zmianami w datach ważności wpisu klucza korzenia (zakres nieobjęty pieczęcią, ADR 0004) | `go test ./verify -v` |
| 2026-11-30 | `a117de9` (korzeń opieczętowany nim samym, pytanie 9) | K3: `TestTamperCatalog` 32 scenariusze, wszystkie wykryte z oczekiwanym werdyktem; `TestEveryByteOfTheExport` 12 867 zmian pojedynczego bitu eksportu wzorcowego (4289 bajtów), 12 839 wykrytych; 28 przechodzi, wszystkie w końcu ważności (`not_after`) wpisu klucza korzenia (zakres nieobjęty pieczęcią, ADR 0004). Zastępuje wynik z `3f22d4d` | `go test ./verify -v` |
| 2026-12-12 | `291939c` | K1, K4, K9: pakiet dowodów kompletny: 27 punktów przepisów, 77 wymagań przyjętych (nowe VER-008), 88 testów, 0 nieudanych | `go -C tools/evidence run . -root ../.. -out ../../docs/results/evidence-2026-12-12.md` z czystego drzewa; darwin/arm64, Go 1.26.6 |
| 2026-11-30 | `35314b2` | K1, K4, K9: pakiet dowodów kompletny: 27 punktów przepisów (19 z wymaganiami biblioteki, 8 w całości po stronie wywołującego), 75 wymagań przyjętych, każde z testem; 86 testów przebiegu, 0 nieudanych, 0 pominiętych | `go -C tools/evidence run . -root ../..`; raport: `docs/results/evidence-2026-11-30.md`; darwin/arm64, Go 1.26.6, Node.js v26.11.1 |
| 2026-11-30 | `a117de9` (korzeń opieczętowany nim samym) | K1, K4, K9: pakiet dowodów kompletny: 27 punktów przepisów, 76 wymagań przyjętych (nowe SEAL-010), każde z testem; 87 testów przebiegu, 0 nieudanych, 0 pominiętych. Zastępuje raport z `35314b2` | `go -C tools/evidence run . -root ../..`; raport: `docs/results/evidence-2026-11-30.md`; darwin/arm64, Go 1.26.6, Node.js v26.11.1 |
| 2026-11-30 | drzewo robocze po `020212f` (poprawka budowania 32-bitowego) | K8, DET-001: testy `jcs`, `seal`, `signature`, `verify` jako binarki linux/386 (z `-test.short`): wszystkie przeszły, w tym wzorce bajtów z `testdata/golden` i wektory RFC, czyli te same bajty na platformie 32-bitowej | binarki z `GOOS=linux GOARCH=386 go test -c`, uruchomione na Synology DS224+ (x86_64, jądro Linux); `go vet` skrośnie dla linux/386, linux/arm, windows/386, js/wasm |

## Sprawdzenie narzędzi (to nie są pomiary kryteriów)

| Data | Commit | Co | Wynik |
|---|---|---|---|
| 2026-11-30 | brak (drzewo robocze przed pierwszym commitem) | `go -C tools/compare run .`: wyrocznia pośrednia (`strconv` + układ z ECMA-262) przeciw Node.js v26.11.1 (V8 14.6.202.34), ziarno `0x8785202611300001`, darwin/arm64, Go 1.26.6 | 12 028 136 wartości (28 136 brzegowych, 10⁷ losowych wzorców bitowych, 10⁶ ułamków dziesiętnych, 10⁶ całkowitych), 0 różnic; SHA-256 wyjścia odniesienia `0ef6e0c59a91650692f36d891399162b7f3316dfd0d34008d804336d807e8f25`; 2,1 s |
| 2026-11-30 | brak | `TestRegulationCoverage` | 27 punktów przepisów (wszystkie wymagane przez K1 po dopisaniu §11.10(j) i Aneksu 11 pkt 15): 19 z wymaganiem biblioteki, 8 tylko po stronie wywołującego; 19 obowiązków wywołującego; plik przepisów jest szkicem |

| 2026-11-30 | `7617f95` + zmiany etapu 1 (drzewo robocze) | `go -C tools/compare run .`: `jcs.AppendNumber` przeciw Node.js v26.11.1 (V8 14.6.202.34), to samo ziarno i sprzęt | 12 028 136 wartości, 0 różnic; ten sam SHA-256 wyjścia odniesienia; 2,1 s. Przebieg z drzewa z niezatwierdzonymi zmianami: do K2 liczy się dopiero przebieg z czystego commitu zapisany w `docs/results/` |
| 2026-11-30 | drzewo robocze | `TestJCSVectors` | przykład RFC 8785 pkt 3.2.2–3.2.4 (tekst i bajty), sortowanie z pkt 3.2.3, 26 wierszy dodatku B: zgodne |
| 2026-11-30 | drzewo robocze | `go test -bench Canonicalize1MB ./jcs` (Apple M4, darwin/arm64, Go 1.26.6) | 6,1 ms na dokument 1,15 MB (188 MB/s); podgląd K7, pomiar publikowany zrobi `tools/bench` |
| 2026-11-30 | drzewo robocze | `FuzzCanonicalize`, 90 s lokalnie, `-parallel 2` | 9 007 083 wykonań, bez znalezisk; sprawdzenie krótkie, nie liczy się do K5 |

Pierwszy wiersz o zapisie liczb nie jest pomiarem K2: kandydatem nie jest jeszcze pakiet `jcs`. Pokazuje, że narzędzie
działa od końca do końca i że wyrocznia pośrednia zgadza się z odniesieniem na całym wsadzie K2.

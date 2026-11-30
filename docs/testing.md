# Testy i pomiary

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| przepisy | `requirements/regulations.md`, `docs/caller-responsibilities.md`, `TestRegulationCoverage` | każdy punkt Part 11 i Aneksu 11 dotyczący podpisu: wymaganie z testem albo obowiązek wywołującego (K1) |
| wektory | `testdata/fetched/` (RFC 8785, RFC 8032), `TestJCSVectors`, `TestEd25519Vectors` | K2 |
| zapis liczb | `tools/compare` (Node.js, czarna skrzynka) | 10⁷ losowych `float64` z ustalonego ziarna + przypadki brzegowe (K2) |
| ingerencje | `TestTamperCatalog` | K3 |
| wymagania | `TestRequirementsCovered`, `TestAPISnapshot` | K4 |
| odporność | `FuzzCanonicalize`, `FuzzVerify` | K5 (na Synology, według reguł rodziny) |
| sekrety | `TestSecretsNeverLeak`, `TestNoIOImports` | K6 |
| wzorce bajtów | `testdata/golden/` | format danych jest kontraktem (K8) |
| wydajność | `tools/bench` | K7 |

## Pomiary

| Data | Commit | K1 | K2 | K3 | Uwagi |
|---|---|---|---|---|---|
| — | — | — | — | — | jeszcze bez kodu biblioteki |

## Sprawdzenie narzędzi (to nie są pomiary kryteriów)

| Data | Commit | Co | Wynik |
|---|---|---|---|
| 2026-11-30 | brak (drzewo robocze przed pierwszym commitem) | `go -C tools/compare run .`: wyrocznia pośrednia (`strconv` + układ z ECMA-262) przeciw Node.js v26.11.1 (V8 14.6.202.34), ziarno `0x8785202611300001`, darwin/arm64, Go 1.26.6 | 12 028 136 wartości (28 136 brzegowych, 10⁷ losowych wzorców bitowych, 10⁶ ułamków dziesiętnych, 10⁶ całkowitych), 0 różnic; SHA-256 wyjścia odniesienia `0ef6e0c59a91650692f36d891399162b7f3316dfd0d34008d804336d807e8f25`; 2,1 s |
| 2026-11-30 | brak | `TestRegulationCoverage` | 27 punktów przepisów (wszystkie wymagane przez K1 po dopisaniu §11.10(j) i Aneksu 11 pkt 15): 19 z wymaganiem biblioteki, 8 tylko po stronie wywołującego; 19 obowiązków wywołującego; plik przepisów jest szkicem |

Wiersz o zapisie liczb nie jest pomiarem K2: kandydatem nie jest jeszcze pakiet `jcs`. Pokazuje, że narzędzie
działa od końca do końca i że wyrocznia pośrednia zgadza się z odniesieniem na całym wsadzie K2.

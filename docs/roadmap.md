# Plan

Szacunki z 2026-11-30, w godzinach pracy z asystentem; przyjęte razem z ADR 0001.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura: `tools/fetch` (wektory RFC 8785, RFC 8032), test pokrycia wymagań i przepisów (`requirements/`, `docs/caller-responsibilities.md`), szkielet fuzzingu, `tools/compare` (Node.js jako odniesienie zapisu liczb), wzorzec API | 3–5 h | zrobiony 2026-11-30 |
| 1 | `jcs`: parser I-JSON z limitami, sortowanie po UTF-16, zapis liczb według ECMA-262, skrót | 6–10 h | zrobiony 2026-11-30; kampania fuzzingu na Synology i publikowany pomiar K2 po commicie |
| 2 | `seal` i `signature`: format, pieczęć, rejestr kluczy, obrót i wycofanie, łańcuch podpisów wersji, wzorce bajtów | 6–9 h | — |
| 3 | `ceremony`: interfejsy `Reauthenticator` i polityki, sesja, zdarzenia, tryby §11.200 | 4–6 h | — |
| 4 | `verify`, raport, `cmd/gosign-verify`, katalog ingerencji (K3) | 5–8 h | — |
| 5 | `manifest`: dane i HTML do wydruku | 2–3 h | — |
| 6 | utwardzanie i odbiór: fuzzing, wydajność, pakiet dowodów, próba u odbiorcy | 4–6 h | — |
| | **razem** | **30–47 h** | |

## Etap 0: co powstało (2026-11-30)

- `tools/fetch` i `testdata/sources.json`: teksty RFC 8785, 8032, 7493 i 8259 z sumami SHA-256; wektory testy wytną
  z tekstu RFC (etap 1 i 2);
- `internal/project`: `TestRequirementsCovered` (K4), `TestRegulationCoverage` (K1), `TestAPISnapshot` (K4, lista
  pakietów jeszcze pusta), `TestNoIOImports` (K6, lista pakietów jeszcze pusta), `TestNoDependencies`,
  `TestNoPrivatePaths`;
- `requirements/`: szkice wszystkich plików (73 wymagania, 4 przyjęte), tabela przepisów z 27 punktami
  i `docs/caller-responsibilities.md` z 19 obowiązkami wywołującego;
- `tools/compare`: wsad z ustalonego ziarna, Node.js jako odniesienie, kandydatem na razie wyrocznia pośrednia
  (`strconv` + układ z ECMA-262); sprawdzenie narzędzia w `docs/testing.md`;
- `tools/fuzz` i `docs/fuzzing.md`: szkielet kampanii i paczki dla Synology, bez fuzzerów;
- CI: pobranie danych, testy modułu i narzędzi na trzech systemach.

Nie powstały jeszcze `tools/bench` i `tools/evidence` (etap 6) ani `docs/methodology.md` (razem z pierwszym
pomiarem publikowanym, etap 1).

## Etap 1: co powstało (2026-11-30)

- pakiet `jcs`: `Canonicalize`, `Options` (tryb ścisły liczb domyślny, limity rozmiaru i głębokości), `AppendNumber`,
  `Sum` i `Options.Digest` (SHA-256, SHA-384, SHA-512), błędy `*Error` z 15 stałymi kodami (`docs/errors.md`);
- testy: wektory wycinane z tekstu RFC 8785 (przykład z pkt 3.2.2–3.2.4, sortowanie z 3.2.3, 26 wierszy dodatku B),
  tabele wejść przyjętych i odrzuconych z kodem i pozycją, kolejność UTF-16 przeciw `unicode/utf16`, niezmienniki
  przeciw `encoding/json`, `FuzzCanonicalize`;
- `tools/compare` ma `jcs.AppendNumber` jako kandydata; wynik na drzewie roboczym w `docs/testing.md`;
- przyjęte wymagania: JCS-001–013, API-004–007, SAFE-001; wzorzec API `api/jcs.txt`;
- `docs/methodology.md` (jak powtórzyć pomiary).

Do zrobienia po commicie etapu 1: publikowany przebieg `tools/compare` z czystego drzewa do `docs/results/` oraz
kampania `FuzzCanonicalize` na Synology (K5 liczy się dopiero na kandydacie do wydania, ale wczesna kampania
znajduje błędy taniej).

## Następny krok: etap 2 (`seal` i `signature`)

Przegląd szkiców `requirements/seal.md` i `requirements/signature.md` z tekstem RFC 8032, ADR o formacie danych
(nazwy pól JSON, wersja formatu, etykiety zastosowań pieczęci, identyfikator klucza, łańcuch kluczy: SEAL-002,
SEAL-007 i SIG-009 to propozycje do decyzji właściciela), potem `TestEd25519Vectors` z wektorami wycinanymi
z `testdata/fetched/rfc/rfc8032.txt` i wzorce bajtów w `testdata/golden/`, dopiero potem kod.

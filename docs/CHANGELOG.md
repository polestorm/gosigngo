# Zmiany

Każdy wpis: wersja, data, klasa wpływu (format danych / zachowanie / dokumentacja), dotknięte wymagania.

## Niewydane

- 2026-12-25, zachowanie: `gosign-verify` kończy się kodem 3, gdy weryfikacja jest niepełna (bez `-root`, eksport bez
  zapisów, zapis bez podpisów); wcześniej był to kod 0. Teksty z eksportu są w raporcie tekstowym w cudzysłowie
  z ucieczkami. Pakiet `verify` i raport JSON bez zmian (ADR 0014). Wymagania: VER-006 (zmienione), VER-009 (nowe).
- 2026-12-25, narzędzia: `tools/fuzz -pack` przyjmuje tylko katalog wewnątrz `out/`; wcześniej kasował dowolny wskazany.
- 2026-12-13, dokumentacja: prywatne zgłaszanie podatności włączone na GitHubie; README podaje, jak zgłosić.

## v0.1.0 (2026-12-13)

Pierwsze wydanie. Klasa wpływu: format danych. Od tej wersji ustalone są postać kanoniczna ze skrótem (`jcs`)
i koperta pieczęci `gosigngo-seal-v1`; rejestr kluczy, podpis, eksport i raport są tymczasowe do v1.0.0 (ADR 0013).
**Tagi wydań są podpisane od tej wersji.** Testy wydania: `docs/test-log.md`. Wpisy poniżej to historia powstawania.


- 2026-11-30: plan projektu, bez kodu; ADR 0001 przyjęty tego samego dnia.
- 2026-11-30, dokumentacja: etap 0, infrastruktura bez kodu biblioteki: `tools/fetch`, `tools/compare`, `tools/fuzz`,
  testy projektu (`internal/project`), szkice wymagań, tabela przepisów i obowiązki wywołującego. Przyjęte wymagania:
  API-001, API-002, API-003, SAFE-007.
- 2026-11-30, zachowanie (plan): `jcs` domyślnie odrzuca liczby, których `float64` nie odda dokładnie (ADR 0003,
  JCS-013); lista K1 rozszerzona o Part 11 §11.10(j) i Aneks 11 pkt 15.
- 2026-11-30, zachowanie: etap 1, pakiet `jcs` (postać kanoniczna RFC 8785, skrót, tryb ścisły liczb, 15 kodów
  błędów). Nowe publiczne API: `api/jcs.txt`. Przyjęte wymagania: JCS-001–013, API-004–007, SAFE-001. Nowy obowiązek
  wywołującego CR-020 (reguła budowy treści zapisu, długie liczby jako napisy).
- 2026-11-30, format danych: etap 2, pakiety `seal` i `signature`. Nowe formaty: wiadomość pieczętowana
  `gosigngo-seal-v1`, rejestr kluczy `gosigngo-keys/v1` (ADR 0004), podpis `gosigngo-signature/v1` (ADR 0005); oba
  ADR przyjęte roboczo, formaty niewydane. Nowe publiczne API: `api/seal.txt`, `api/signature.txt`. Przyjęte
  wymagania: SEAL-001–009, SIG-001–012. CR-017 rozszerzony o przechowywanie identyfikatora ostatniego podpisu.
- 2026-11-30, zachowanie: etap 3, pakiet `ceremony` (ADR 0006, przyjęty roboczo). Nowe publiczne API:
  `api/ceremony.txt`. Przyjęte wymagania: CER-001–010, SAFE-002–005.
- 2026-11-30, format danych: etap 4, pakiet `verify` i polecenie `cmd/gosign-verify`. Nowe formaty: eksport
  `gosigngo-export/v1` i raport `gosigngo-report/v1` (ADR 0007, przyjęty roboczo). Nowe publiczne API:
  `api/verify.txt`. Przyjęte wymagania: VER-001–007, SAFE-006.
- 2026-11-30, zachowanie: etap 5, pakiet `manifest` (manifestacja podpisu §11.50). Nowe publiczne API:
  `api/manifest.txt`. Przyjęte wymagania: MAN-001–005.
- 2026-11-30, zachowanie: `jcs` nie budował się na platformach 32-bitowych (stała 10^15 w `int`); wykryte
  kompilacją skrośną, poprawione, CI uruchamia testy z `GOARCH=386`.
- 2026-11-30, dokumentacja: z etapu 6: `tools/bench` (K7), `tools/evidence` (K9), tabela przepisów przyjęta (K1).
  Przyjęte wymagania: DET-001–003, EVD-001–002; wszystkie 75 wymagań jest przyjętych i ma testy.
- 2026-11-30, format danych: wpis pierwszego klucza w rejestrze `gosigngo-keys/v1` jest opieczętowany nim samym
  (`previous` równe własnemu `id`, `introduction` wymagane w każdym wpisie); decyzja właściciela, pytanie 9,
  ADR 0004 pkt 5. Format był niewydany, więc bez nowej wersji; wzorce `keys-v1.json` i `export-v1.json`
  odtworzone. Zachowanie: `VerifyChain` odrzuca korzeń bez samopieczęci i każdy inny klucz, który wprowadza sam
  siebie; `MarshalKeys` i `ParseKeys` odrzucają wpis bez wprowadzenia. API bez zmian. Nowe wymaganie: SEAL-010
  (razem 76). Katalog ingerencji: 32 scenariusze.
- 2026-11-30, dokumentacja: ADR 0008–0011 rozstrzygają pytania 2–5 (źródło czasu ze znacznikiem RFC 3161 jako
  opcją, sposoby uwierzytelnienia, bez podpisów grupowych w v1, wycofanie podpisu zwykłym podpisem). Bez zmian w kodzie.
- 2026-12-05, dokumentacja: kampania fuzzingu na stacji M6, 24 h rdzenia na fuzzer, bez znalezisk; `docs/test-log.md`.
- 2026-12-12, dokumentacja: ADR 0012: bez tabeli porównania z konkurencją, próba u odbiorcy odłożona, repozytorium
  publiczne. CI: Go 1.26 i stable, macOS z powrotem w macierzy. Zadania fuzzingu składa `fuzzboard/mkjob.sh`.
- 2026-12-12, zachowanie: eksport większy niż 16 MiB daje się zapisać (`verify.MarshalExport` kończył się błędem
  `limit-size`; znalezione pomiarem `tools/bench -export`). Nowe wymaganie VER-008 (razem 77). Niezależny
  weryfikator `tools/compare/verify.js` przechodzi łańcuch kluczy do korzenia. ADR 0013: stabilność formatów
  warstwami, pierwsze wydanie v0.1.0.
- 2026-12-13, dokumentacja: kampania fuzzingu kodu wydania (commit `1bc34e8`) na stacji M6, 24 h rdzenia na fuzzer,
  bez znalezisk; sekcja v0.1.0 w `docs/test-log.md`.

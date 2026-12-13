# Plan

Szacunki z 2026-11-30, w godzinach pracy z asystentem; przyjęte razem z ADR 0001.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura: `tools/fetch` (wektory RFC 8785, RFC 8032), test pokrycia wymagań i przepisów (`requirements/`, `docs/caller-responsibilities.md`), szkielet fuzzingu, `tools/compare` (Node.js jako odniesienie zapisu liczb), wzorzec API | 3–5 h | zrobiony 2026-11-30 |
| 1 | `jcs`: parser I-JSON z limitami, sortowanie po UTF-16, zapis liczb według ECMA-262, skrót | 6–10 h | zrobiony 2026-11-30 (commit `a066241`, pomiar K2 w `docs/results/`) |
| 2 | `seal` i `signature`: format, pieczęć, rejestr kluczy, obrót i wycofanie, łańcuch podpisów wersji, wzorce bajtów | 6–9 h | zrobiony 2026-11-30; format (ADR 0004, 0005) czeka na potwierdzenie właściciela |
| 3 | `ceremony`: interfejsy `Reauthenticator` i polityki, sesja, zdarzenia, tryby §11.200 | 4–6 h | zrobiony 2026-11-30; ADR 0006 czeka na potwierdzenie właściciela |
| 4 | `verify`, raport, `cmd/gosign-verify`, katalog ingerencji (K3) | 5–8 h | zrobiony 2026-11-30; ADR 0007 czeka na potwierdzenie właściciela |
| 5 | `manifest`: dane i HTML do wydruku | 2–3 h | zrobiony 2026-11-30 |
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

Publikowany przebieg `tools/compare` z czystego drzewa: `docs/results/numbers-2026-11-30.tsv`. Przebiegi fuzzingu:
`docs/fuzzing.md`.

## Etap 2: co powstało (2026-11-30)

- pakiet `seal`: `Sign`, `Verify`, `Message` (wiadomość z etykietą zastosowania), `KeyIDOf`, rejestr `Keys`
  z ważnością i wycofaniem, łańcuch kluczy (`Introduce`, `VerifyChain`), zapis i odczyt JSON pieczęci i rejestru;
- pakiet `signature`: `New` (budowa i pieczęć), `Signature.Verify`, `CheckContent`, `CheckChain`, `Marshal`
  i ścisły `Parse`;
- `internal/cjson`: czytnik i składacz JSON formatów danych na `jcs`, bez `encoding/json`;
- testy: wektory Ed25519 wycinane z tekstu RFC 8032, ingerencja w każde pole podpisu (w strukturze i w zapisanym
  JSON), podpis przeniesiony na inny zapis i wersję, ataki na łańcuch kluczy i łańcuch podpisów, odrzucanie
  zapisów spoza formatu, sprawdzenie pieczęci i identyfikatora bez funkcji biblioteki;
- wzorce bajtów: `testdata/golden/keys-v1.json`, `seal-v1.json`, `signatures-v1.jsonl`;
- ADR 0004 (pieczęć i rejestr) i ADR 0005 (podpis), oba przyjęte roboczo; przyjęte wymagania SEAL-001–009
  i SIG-001–012; 19 nowych kodów błędów w `docs/errors.md`.

Ograniczenia zapisane w ADR: wycofanie i koniec ważności klucza nie są objęte pieczęcią (chroni kopia rejestru
poza bazą); podpis usunięty z końca łańcucha wykrywa tylko wywołujący, który przechowuje identyfikator ostatniego
podpisu; czas pieczęci pochodzi z opieczętowanej treści.

## Etap 3: co powstało (2026-11-30)

- pakiet `ceremony`: `Signer.Sign` (żądanie i sesja, ponowne uwierzytelnienie, polityka, skrót treści, podpis
  i pieczęć, zdarzenie), interfejsy `Reauthenticator`, `Policy`, `EventSink`, typ `Secret`, tryb serii przez
  `Signer.Series`;
- testy: każda ścieżka odmowy ze stałym kodem, jednym zdarzeniem i bez podpisu; tryb domyślny i tryb serii;
  hak zdarzeń odrzucający zdarzenie; `TestSecretsNeverLeak` (żądanie, podpis, zdarzenia i błędy wypisane dziesięcioma
  czasownikami formatowania i jako JSON nie zawierają hasła ani kodu, także gdy realizacja uwierzytelnienia wkłada
  je do swojego błędu);
- ADR 0006 (przyjęty roboczo); przyjęte wymagania CER-001–010 i SAFE-002–005; 9 nowych kodów błędów.

## Etap 4: co powstało (2026-11-30)

- pakiet `verify`: `Record` (werdykt każdego podpisu i łańcucha), `Export` z `MarshalExport` i ścisłym
  `ParseExport`, `VerifyExport` (także łańcuch kluczy od korzenia), `Report.JSON` (kanoniczny, powtarzalny);
- polecenie `cmd/gosign-verify`: sprawdza eksport bez aplikacji i bez sieci, kody wyjścia 0, 1, 2;
- K3: `TestTamperCatalog` (32 scenariusze z opisem i oczekiwanym werdyktem, na strukturach i po przejściu przez
  zapisany eksport: wszystkie wykryte) oraz `TestEveryByteOfTheExport` (12 867 zmian pojedynczego bitu w eksporcie
  wzorcowym: wszystkie wykryte poza końcem ważności wpisu klucza korzenia, którego nie obejmuje żadna pieczęć);
- `TestKnownLimits`: trzy ograniczenia zapisane testem (koniec łańcucha bez `head`, rejestr bez klucza korzenia, koniec
  ważności klucza poza pieczęcią);
- `FuzzVerify`; wzorce `testdata/golden/export-v1.json`, `report-valid-v1.json`, `report-invalid-v1.json`;
- ADR 0007 (przyjęty roboczo); przyjęte wymagania VER-001–007 i SAFE-006.

## Etap 5: co powstało (2026-11-30)

Pakiet `manifest`: `New` (imię i nazwisko, czas w strefie wywołującego z przesunięciem, znaczenie; tylko pola objęte
pieczęcią), `Text` i `HTML` (fragment bez stylów i skryptów, wszystko zakodowane), etykiety przez `Labels`.
Przyjęte wymagania MAN-001–005.

## Następny krok: etap 6 (odbiór)

Zrobione z etapu 6 (2026-11-30): `tools/bench` i pomiar K7 (`docs/results/bench-2026-11-30.tsv`), `tools/evidence`
i pakiet dowodów (K9, `docs/results/evidence-2026-11-30.md`), przyjęcie pliku przepisów (K1: 27 punktów, wszystkie
wskazane wymagania mają testy). Kampania fuzzingu (K5): 24 h rdzenia na fuzzer na stacji M6, 2026-12-03 (`docs/test-log.md`). ADR 0012
(2026-12-12): bez tabeli porównania z konkurencją, repozytorium publiczne, próba u odbiorcy (część K8) odłożona,
aż QMS zacznie powstawać. ADR 0013 (2026-12-12): pierwsze wydanie to v0.1.0 z postacią kanoniczną i pieczęcią ustalonymi, a rejestrem
kluczy, podpisem, eksportem i raportem tymczasowymi do v1.0.0. Wydanie v0.1.0: 2026-12-13, po kampanii fuzzingu kodu wydania (24 h rdzenia na fuzzer, `1bc34e8`). Zostaje: ta próba i warunki v1.0.0 z ADR 0013. Przed etapem 6 właściciel potwierdza ADR 0004–0007: po pierwszym tagu
formaty są zamrożone.

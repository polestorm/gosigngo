# Dziennik fuzzingu

Kryterium K5 (ADR 0001): fuzzery bez paniki i bez naruszenia niezmienników przez co najmniej 24 h łącznie na
kandydacie do wydania. Kampanię prowadzi `tools/fuzz` (przeniesione z `gozipgo` w etapie 0); każdy przebieg dopisuje
tu jeden wiersz. Stan z 2026-11-30: dwa fuzzery (`FuzzCanonicalize`, `FuzzVerify`), pierwsza kampania zlecona 2026-12-02 na stacji M6; przebiegi lokalne z 2026-11-30 za zgodą właściciela.

## Gdzie wolno uruchamiać

Kolejność maszyn, kolejki i sposób liczenia czasu podaje reguła wspólna rodziny (`~/.claude/CLAUDE.md`, sekcja
„Fuzzing i inne długie obciążenia procesora”); tu jej nie powtarzamy. W skrócie, stan z 2026-12-02:

1. **Stacje Mac mini „M5 Pro” i „M6”** (darwin/arm64, Go na miejscu): wybór domyślny, ta, na której kampania
   skończy się wcześniej (`fuzzboard`). Zadanie składa `fuzzboard/mkjob.sh` (źródła przez `git archive`, binarki
   budowane na stacji z `-fuzz`, czyli z instrumentacją pokrycia; po pauzie dokańcza tylko brakujący czas),
   zlecenie idzie przez `~/fuzz/queue.sh`. Czas liczymy w godzinach rdzenia na fuzzer.
2. **Synology „StormSyn”** (linux/amd64): gdy stacje są niedostępne albo gdy przebieg ma biec na linux/amd64;
   paczkę buduje `tools/fuzz -pack`. Czas liczymy zegarowo.
3. **Mac właściciela** tylko w nocy (00:00–07:00) na zasilaniu sieciowym.

Lokalnie zawsze wolno: `go test` z wejściami regresji (bez `-fuzz`) oraz krótki przebieg sprawdzający poprawkę
(≤ 2 min, `-parallel 2`, `-fuzzminimizetime 1s`).

Zlecenie na stacji (czyste drzewo; `testdata/fetched` nie jest w repozytorium, więc dokładamy je do katalogu
zadania przed wysyłką):

```sh
sh ~/Documents/Projects/fuzzboard/mkjob.sh <katalog> m6 gosigngo 3 480 jcs:FuzzCanonicalize verify:FuzzVerify
cp -R testdata/fetched <katalog>/gosigngo-<commit>/src/testdata/
# wysyłka katalogu na stację i ~/fuzz/queue.sh: według reguły wspólnej
```

Kampania z 2026-12-03 biegła jeszcze z własnym skryptem `run.sh` (usuniętym 2026-12-12), sprzed `mkjob.sh`.

## Kampanie zlecone

| Zlecono | Commit | Stacja | Plan | Stan |
|---|---|---|---|---|
| 2026-12-02 08:22 | `66d3b24` | M6 (Apple M6, 12 rdzeni) | `FuzzCanonicalize` i `FuzzVerify` jednocześnie, każdy 3 procesy × 8 h = 24 h rdzenia | zakończona 2026-12-03 13:11, oba fuzzery „ok”; wiersze w tabeli „Przebiegi”, podsumowanie w `docs/test-log.md` |
| 2026-12-12 11:46 | `1bc34e8` | M6 (Apple M6, 12 rdzeni) | po poprawce `internal/cjson` (zapis eksportu powyżej 16 MiB): `FuzzCanonicalize` i `FuzzVerify` jednocześnie, każdy 3 procesy × 8 h = 24 h rdzenia; zadanie z `fuzzboard/mkjob.sh` | 2026-12-12 14:19 – 22:19, oba fuzzery „ok”; wiersze w tabeli „Przebiegi”, podsumowanie w `docs/test-log.md` (v0.1.0) |

## Narzędzie

```sh
go -C tools/fuzz run . -root ../.. -list                       # fuzzery znalezione w module
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack    # binarki linux/amd64, run.sh, out/fuzzpack.tar.gz
tar czf - -C out/fuzzpack . | ssh <serwer> 'mkdir -p ~/fuzz/gosigngo/<commit> && tar xzf - -C ~/fuzz/gosigngo/<commit>'
ssh <serwer> 'nohup setsid ~/fuzz/queue.sh ~/fuzz/gosigngo/<commit> >/dev/null 2>&1 &'
go -C tools/fuzz run . -root ../.. -import journal.tsv         # wiersze z serwera do tabeli „Przebiegi”
go -C tools/fuzz run . -root ../.. -only Canonicalize -duration 2m -parallel 2   # tylko krótkie sprawdzenie lokalne
```

Do K5 liczą się wiersze tabeli „Przebiegi” z wynikiem „ok”, z czystego drzewa, na commicie kandydata albo na
commicie o tym samym kodzie biblioteki; wiersz z awarią na kodzie kandydata zeruje licznik.

## Fuzzery i niezmienniki

| Fuzzer | Pakiet | Niezmiennik | Od etapu |
|---|---|---|---|
| `FuzzCanonicalize` | `jcs` | bez paniki; błąd ma znany kod i pozycję w wejściu; wejście przyjęte daje wynik, który jest poprawnym JSON (czyta go `encoding/json`), ma te same wartości co wejście i jest punktem stałym kanonikalizacji; tryb ścisły przyjmuje podzbiór wejść z tym samym wynikiem, a odrzuca wyłącznie kodem `number-inexact`; wejście, które odrzuca `encoding/json`, odrzucamy i my | 1 (jest) |
| `FuzzVerify` | `verify` | bez paniki dla dowolnych bajtów eksportu (podpisy, treści, rejestr kluczy); błąd odczytu ma kod `invalid-export`; każdy werdykt jest znanym kodem; raport jest kanonicznym JSON i powtarza się bajt w bajt; raport „ważny” tylko wtedy, gdy wszystkie werdykty są „valid”. Zmianę każdego bajtu eksportu sprawdza wyczerpująco `TestEveryByteOfTheExport` | 4 (jest) |

Wejścia startowe: przykłady z RFC 8785 (`testdata/fetched/rfc`), wzorce bajtów (`testdata/golden`) i wejścia regresji
(`<pakiet>/testdata/fuzz`).

## Znaleziska

| Data | Fuzzer | Wejście | Co pokazało | Poprawka |
|---|---|---|---|---|

## Przebiegi

Ta tabela musi być ostatnia w pliku: `tools/fuzz` dopisuje wiersze na jego końcu.

| Data | Commit | Host i sprzęt | Fuzzer | Czas zegarowy | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-11-30 13:47 | `42b3b0e` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzCanonicalize` (./jcs) | 20m1s | 181610276 | ok |
| 2026-11-30 14:09 | `935291e` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzCanonicalize` (./jcs) | 10m1s | 85070722 | ok |
| 2026-11-30 14:19 | `935291e` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzVerify` (./verify) | 10m2s | 30305788 | ok |
| 2026-12-03 05:11 | `66d3b24` | Mac mini M6 (Apple M6, darwin/arm64), 3 procesy, 24 h rdzenia | `FuzzCanonicalize` (./jcs) | 8h0m1s | 4148985692 | ok |
| 2026-12-03 05:11 | `66d3b24` | Mac mini M6 (Apple M6, darwin/arm64), 3 procesy, 24 h rdzenia | `FuzzVerify` (./verify) | 8h0m2s | 5015726256 | ok |
| 2026-12-12 14:19 | `1bc34e8` | Mac mini M6 (Apple M6, darwin/arm64), 3 procesy, 24 h rdzenia | `FuzzCanonicalize` (./jcs) | 8h0m1s | 4090157888 | ok |
| 2026-12-12 14:19 | `1bc34e8` | Mac mini M6 (Apple M6, darwin/arm64), 3 procesy, 24 h rdzenia | `FuzzVerify` (./verify) | 8h0m1s | 4993304573 | ok |

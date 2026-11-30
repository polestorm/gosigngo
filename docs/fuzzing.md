# Dziennik fuzzingu

Kryterium K5 (ADR 0001): fuzzery bez paniki i bez naruszenia niezmienników przez co najmniej 24 h łącznie na
kandydacie do wydania. Kampanię prowadzi `tools/fuzz` (przeniesione z `gozipgo` w etapie 0); każdy przebieg dopisuje
tu jeden wiersz. Stan z 2026-11-30: dwa fuzzery (`FuzzCanonicalize`, `FuzzVerify`), kampanii na serwerze jeszcze nie było; przebiegi lokalne z 2026-11-30 za zgodą właściciela.

## Gdzie wolno uruchamiać

1. **Synology „StormSyn”** (DS224+, x86_64, 4 rdzenie Celeron J4125): wybór domyślny. Na serwerze nie ma Go:
   binarki testów buduje się na Macu (`GOOS=linux GOARCH=amd64 go test -c`), kopiuje z `testdata/fuzz` i danymi
   startowymi do `~/fuzz/gosigngo/<commit>/` i zleca przez wspólną kolejkę `~/fuzz/queue.sh` (jedna kampania naraz
   dla wszystkich projektów, `-test.parallel` najwyżej 4).
2. **Mac tylko w nocy (00:00–07:00) i na zasilaniu sieciowym**, z `-fuzztime` dobranym tak, żeby skończyć przed 07:00.
3. W pozostałych przypadkach kampania czeka w kolejce.

Lokalnie zawsze wolno: `go test` z wejściami regresji (bez `-fuzz`) oraz krótki przebieg sprawdzający poprawkę
(≤ 2 min, `-parallel 2`, `-fuzzminimizetime 1s`).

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

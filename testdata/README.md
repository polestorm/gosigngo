# Dane testowe

| Katalog | Zawartość | Źródło | W repozytorium |
|---|---|---|---|
| `sources.json` | manifest danych pobieranych: adres, suma SHA-256 | pisany ręcznie, sumy dopisuje `tools/fetch -record` | tak |
| `fetched/rfc/` | teksty RFC 8785, RFC 8032, RFC 7493, RFC 8259 z rfc-editor.org | `tools/fetch` | nie |
| `golden/` | wzorce bajtów formatu danych (podpis, łańcuch, rejestr kluczy), od etapu 2 | testy z `-update`, z kluczy generowanych z ustalonego ziarna | tak |
| `<pakiet>/testdata/fuzz/` | wejścia regresji fuzzingu | znaleziska kampanii | tak |

```sh
go -C tools/fetch run . -root ../..            # pobiera wszystko, czego brakuje, i sprawdza sumy
go -C tools/fetch run . -root ../.. -verify    # tylko sprawdza to, co już pobrane
```

## Wektory testowe

Wektory bierzemy z tekstu specyfikacji, nie z cudzych repozytoriów: testy wycinają przykłady z pobranych plików RFC
(RFC 8785 pkt 3.2.2–3.2.4 i tabela dodatku B; RFC 8032 pkt 7.1), więc wektor nie jest przepisany ręcznie i nie pochodzi
z cudzej implementacji (`docs/provenance.md`). Teksty RFC podlegają warunkom IETF Trust i nie są częścią repozytorium
(`NOTICE`). Test, który potrzebuje pobranego pliku, a go nie znajduje, kończy się błędem z poleceniem pobrania, a nie
pominięciem: brak danych nie może wyglądać jak zgodność.

Zapis liczb sprawdza dodatkowo `tools/compare` na wsadzie generowanym z ustalonego ziarna (bez plików).

## Teksty przepisów

21 CFR Part 11 i EU GMP Aneks 11 są publiczne, ale nie są danymi testowymi i nie są pobierane: `requirements/regulations.md`
podaje punkt, nasz skrót treści, datę i adres, pod którym brzmienie sprawdzono.

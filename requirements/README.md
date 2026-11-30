# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich przez `REQ: PREFIKS-nnn`; test
`TestRequirementsCovered` sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `REG` | `regulations.md` | punkty Part 11 i Aneksu 11: odwołanie do wymagań albo do obowiązku wywołującego (`CR-nnn` w `docs/caller-responsibilities.md`) | 0 | szkic |
| `API` | `api.md` | pokrycie wymagań i przepisów, brak zależności, wzorzec API, kody błędów, dokumentacja | 0, 1 | przyjęte |
| `JCS` | `jcs.md` | RFC 8785, I-JSON, limity, skrót | 1 | przyjęte |
| `SEAL` | `seal.md` | pieczęć, rejestr kluczy, obrót, wycofanie | 2 | przyjęte |
| `SIG` | `signature.md` | struktura, łańcuch, format danych | 2 | przyjęte |
| `CER` | `ceremony.md` | ponowne uwierzytelnienie, polityka, zdarzenia | 3 | przyjęte |
| `VER` | `verify.md` | weryfikacja, raport, polecenie | 4 | szkic |
| `MAN` | `manifest.md` | manifestacja §11.50 | 5 | szkic |
| `SAFE` | `safety.md` | sekrety, czas stały, brak wejścia-wyjścia, dane prywatne | 0–4 | przyjęte poza SAFE-006 |
| `DET` | `determinism.md` | powtarzalność, wzorce bajtów, wydajność | 1–6 | szkic |

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic` albo `Status: przyjęte` (dokładnie te słowa, nic więcej w wierszu); wiersz dotyczy
tabel pod nim, do następnego takiego wiersza, więc jeden plik może mieć tabelę przyjętą i tabelę szkiców. Szkice
zapisano w etapie 0 (2026-11-30), żeby sesja produkcyjna znała zamiar; etap zaczyna się od przeglądu swoich szkiców
**z tekstem specyfikacji w ręku** (numery rozdziałów RFC i ECMA-262 przy każdym wymaganiu uzupełnia ten przegląd),
poprawienia ich i zmiany statusu. `TestRequirementsCovered` wymaga testu tylko dla wymagań przyjętych, ale odwołanie
`REQ:` do nieistniejącego identyfikatora jest błędem zawsze. Identyfikator raz przyjęty nie zmienia znaczenia;
wymaganie wycofane zostaje w pliku z dopiskiem.

## Przepisy

`regulations.md` nie jest sprawdzany przez `TestRequirementsCovered`, tylko przez `TestRegulationCoverage` (K1):
punkt przepisu nie ma własnego testu, ma wiersz wskazujący wymagania, które go realizują, albo obowiązek
wywołującego. Gdy plik dostanie `Status: przyjęte`, każde wskazane wymaganie musi być przyjęte, czyli mieć test.

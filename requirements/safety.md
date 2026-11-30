# Wymagania: bezpieczeństwo

Status: przyjęte

Reguła procesu, przyjęta w etapie 0 (2026-11-30).

| Id | Wymaganie |
|---|---|
| SAFE-007 | Dane prywatne nie trafiają do repozytorium: żaden plik nie zawiera ścieżki katalogu domowego (śladu maszyny, na której powstał); klucze testowe powstają w testach z ustalonego ziarna, a nie leżą w plikach. |

Status: przyjęte

Przyjęte w etapie 1 (2026-11-30).

| Id | Wymaganie |
|---|---|
| SAFE-001 | Pakiety biblioteki (wszystko poza `cmd/`, `tools/` i plikami testów) importują tylko pakiety z listy dozwolonych w `internal/project/api_test.go` i własne pakiety modułu; w szczególności nie importują `os`, `net`, `net/http`, `os/exec`, `syscall`, `unsafe`, `plugin`, `log` ani `fmt` (wciąga `os`). Biblioteka nie dotyka sieci ani systemu plików; przechowywanie podpisów i kluczy należy do wywołującego. |

Status: przyjęte

Przyjęte w etapie 3 (2026-11-30).

| Id | Wymaganie |
|---|---|
| SAFE-002 | Sekrety (hasło, kod TOTP, kod zapasowy) nie trafiają do struktury podpisu, zdarzeń, błędów ani logów: typ przenoszący sekret nie ma metody, która go wypisuje, a test przechwytuje wszystko, co biblioteka przekazuje hakom i zwraca w błędach, i szuka w tym sekretów użytych w ceremonii. |
| SAFE-003 | Porównania skrótów, pieczęci i identyfikatorów kluczy są w czasie stałym (`crypto/subtle`). |
| SAFE-004 | Klucz prywatny pieczęci jest dostępny tylko przez `crypto.Signer`; biblioteka nigdy nie widzi jego bajtów i nie ma funkcji, która je przyjmuje (poza testami). |
| SAFE-005 | Każda próba podpisu, udana i nieudana, trafia do haka zdarzeń ze stałym kodem, zanim `Sign` zwróci wynik; błąd haka przy próbie udanej unieważnia podpis (nie ma podpisu bez zdarzenia). |

Status: szkic

Do przyjęcia w etapie 4 (fuzzer weryfikacji); w zakresie `jcs` wymaganie ma już fuzzer `FuzzCanonicalize`.

| Id | Wymaganie |
|---|---|
| SAFE-006 | Żadna funkcja publiczna nie panikuje dla żadnego wejścia; parser JSON i odczyt podpisu mają limity (rozmiar, głębokość) o bezpiecznych wartościach domyślnych; czas jest liniowy względem rozmiaru wejścia z dokładnością do sortowania kluczy. |

# Wymagania: struktura podpisu (`signature`)

Status: przyjęte

Przyjęte w etapie 2 (2026-11-30); format ustala ADR 0005 (przyjęty roboczo, do potwierdzenia przez właściciela).

| Id | Wymaganie |
|---|---|
| SIG-001 | Podpis ma pola z ADR 0001 pkt 1: identyfikator podpisu, osoba, znaczenie, czas i źródło czasu, odwołanie do zapisu, algorytm i skrót treści, sposób uwierzytelnienia, identyfikator sesji, poprzedni podpis tej wersji zapisu, identyfikator klucza pieczęci, pieczęć. |
| SIG-002 | Podpis niesie wersję formatu struktury i wersję reguły, według której wywołujący zbudował JSON treści; odczyt przyjmuje wszystkie wcześniejsze wersje formatu. |
| SIG-003 | Pieczęć obejmuje postać kanoniczną (RFC 8785) całej struktury poza samą pieczęcią: zmiana dowolnego pola po podpisie unieważnia pieczęć. |
| SIG-004 | Osoba to niezmienny identyfikator konta (nie e-mail ani login) oraz imię i nazwisko w brzmieniu z chwili podpisu, jako kopia tekstu w podpisie. |
| SIG-005 | Znaczenie to kod i tekst z zamkniętej listy wywołującego; tekst wchodzi do pieczęci, więc późniejsza zmiana tekstu na liście nie zmienia znaczenia podpisanego. |
| SIG-006 | Czas podpisu jest w UTC, w zapisie RFC 3339 o stałej precyzji, razem z nazwą źródła czasu podaną przez wywołującego. |
| SIG-007 | Odwołanie do zapisu to typ, identyfikator i wersja; razem ze skrótem treści tej wersji wiąże podpis z jedną wersją jednego zapisu. |
| SIG-008 | Podpisy jednej wersji zapisu tworzą łańcuch: każdy poza pierwszym wskazuje poprzedni przez identyfikator, który zależy od jego treści, więc usunięcie ze środka, zamiana, wstawienie albo przestawienie wpisu jest wykrywalne; usunięcie z końca jest wykrywalne, gdy wywołujący poda identyfikator ostatniego podpisu przechowywany przy zapisie. |
| SIG-009 | Identyfikator podpisu jest skrótem postaci kanonicznej opieczętowanej treści, nie liczbą losową: biblioteka nie potrzebuje źródła losowości, a ta sama treść daje ten sam identyfikator. |
| SIG-010 | Sposób uwierzytelnienia to kod z otwartej listy (np. `password`, `password+totp`) podany przez realizację ponownego uwierzytelnienia; struktura nie ma pola, które mogłoby przenieść sekret. |
| SIG-011 | Odczyt podpisu jest ścisły: nieznane pole, brak pola wymaganego, zła wersja formatu albo zła postać wartości to błąd ze stałym kodem. |
| SIG-012 | Wzorce bajtów w `testdata/golden/` (podpis, łańcuch, rejestr kluczy) dla każdej wersji formatu; test porównuje bajt po bajcie. |

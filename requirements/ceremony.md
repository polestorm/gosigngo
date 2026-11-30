# Wymagania: ceremonia podpisu (`ceremony`)

Status: przyjęte

Przyjęte w etapie 3 (2026-11-30) po przeglądzie z tekstem §11.200 i §11.300 (eCFR); decyzje: ADR 0006 (przyjęty
roboczo, do potwierdzenia przez właściciela). Realizacją ponownego uwierzytelnienia jest np. `goauthgo`; `gosigngo`
jej nie importuje.

| Id | Wymaganie |
|---|---|
| CER-001 | Domyślnie każdy podpis wymaga ponownego uwierzytelnienia wszystkimi składnikami przez interfejs `Reauthenticator`, w bieżącej sesji. |
| CER-002 | Tryb serii podpisów jest jawną opcją: pierwszy podpis w ciągłym okresie kontrolowanego dostępu wszystkimi składnikami, kolejne co najmniej jednym składnikiem, którego może użyć tylko ta osoba; o ciągłości okresu rozstrzyga wywołujący, a przerwanie wymusza wszystkie składniki. |
| CER-003 | Podpisać może tylko właściciel sesji: osoba wskazana w żądaniu, osoba sesji i osoba potwierdzona przez ponowne uwierzytelnienie są tą samą osobą; rozbieżność to odmowa ze stałym kodem. |
| CER-004 | Przed podpisem wołany jest hak polityki wywołującego („czy ta osoba może złożyć to znaczenie na tej wersji zapisu”); odmowa to brak podpisu i zdarzenie. |
| CER-005 | Każda próba, udana i nieudana, daje zdarzenie dla haka wywołującego: stały kod wyniku, osoba, sesja, zapis i wersja, znaczenie, czas; bez sekretów. |
| CER-006 | Porażka na dowolnym kroku zwraca błąd ze stałym kodem i nie tworzy podpisu ani jego części. |
| CER-007 | Sposób uwierzytelnienia zapisany w podpisie pochodzi z wyniku ponownego uwierzytelnienia, nie z żądania. |
| CER-008 | Znaczenie musi pochodzić z zamkniętej listy podanej przez wywołującego; kod spoza listy to odmowa. |
| CER-009 | Czas pochodzi z zegara podanego przez wywołującego (interfejs), nie z zegara systemu czytanego w bibliotece. |
| CER-010 | Kolejność kroków jest stała: sesja, ponowne uwierzytelnienie, polityka, skrót treści, struktura, pieczęć, zdarzenie; sekrety żyją tylko do końca kroku uwierzytelnienia. |

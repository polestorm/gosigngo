# Wymagania: pieczęć i rejestr kluczy (`seal`)

Status: przyjęte

Przyjęte w etapie 2 (2026-11-30); format ustala ADR 0004 (przyjęty roboczo, do potwierdzenia przez właściciela).
Pakiet służy też `goauditgo` i `gobackupgo` (ADR 0002), więc nie zna podpisów osób.

| Id | Wymaganie |
|---|---|
| SEAL-001 | Pieczęć to podpis Ed25519 (RFC 8032) bajtów podanych przez wywołującego, złożony przez `crypto.Signer`; biblioteka nie widzi klucza prywatnego. |
| SEAL-002 | Pieczętowane bajty są poprzedzone etykietą zastosowania (podpis zapisu, punkt kontrolny ścieżki audytu, manifest kopii), więc pieczęć jednego rodzaju nie jest poprawną pieczęcią innego, choć klucz jest ten sam. Etykieta jest formatem danych. |
| SEAL-003 | Identyfikator klucza jest wyprowadzony z klucza publicznego (skrót), nie nadawany: ten sam klucz ma ten sam identyfikator w każdej instalacji i w każdym eksporcie. |
| SEAL-004 | Rejestr kluczy publicznych jest daną wywołującego za interfejsem; wpis ma identyfikator, klucz publiczny, początek ważności, opcjonalny koniec oraz wycofanie (czas i powód). Rejestr ma postać kanoniczną do eksportu i kopii poza bazą. |
| SEAL-005 | Sprawdzenie pieczęci dla czasu jej złożenia daje jeden z wyników ze stałym kodem: poprawna; pieczęć niepoprawna; klucz nieznany; klucz jeszcze albo już nieważny w tym czasie; klucz wycofany przed tym czasem. |
| SEAL-006 | Obrót kluczy nie odbiera weryfikowalności: pieczęcie złożone starym kluczem w okresie jego ważności pozostają poprawne po dodaniu nowego klucza i po zakończeniu ważności starego. |
| SEAL-007 | Wpis rejestru o nowym kluczu jest opieczętowany kluczem poprzednim (łańcuch kluczy), więc podmiana klucza w rejestrze jest wykrywalna od pierwszego klucza instalacji. |
| SEAL-008 | Wektory testowe Ed25519 z RFC 8032 pkt 7.1 dają podpisy z RFC; test wycina je z pobranego tekstu RFC. |
| SEAL-009 | Te same bajty i ten sam klucz dają tę samą pieczęć (Ed25519 jest deterministyczny); biblioteka nie dodaje losowości. Wzorce bajtów pieczęci i rejestru: `testdata/golden/seal-v1.json`, `keys-v1.json`. |
| SEAL-010 | Wpis pierwszego klucza instalacji (korzenia) jest opieczętowany nim samym tą samą pieczęcią wprowadzającą co następne klucze, więc zmiana początku jego ważności jest wykrywalna bez klucza prywatnego; żaden inny klucz nie może wprowadzać sam siebie, a zapisany rejestr nie ma wpisu bez wprowadzenia. Decyzja właściciela z 2026-11-30 (pytanie 9). |

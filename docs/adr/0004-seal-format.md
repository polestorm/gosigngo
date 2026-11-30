# ADR 0004: format pieczęci i rejestru kluczy (`seal`)

Stan: **przyjęta 2026-11-30** (decyzja właściciela; treść przyjęta roboczo tego samego dnia w trybie pracy bez pytań i potwierdzona po przedstawieniu). Format nie jest wydany:
do pierwszego tagu można go zmienić bez migracji, podmieniając wzorce w `testdata/golden/`.

## Kontekst

Pieczęć i rejestr kluczy są przechowywane latami i mają być sprawdzalne bez naszego kodu. Ten sam klucz instalacji
pieczętuje trzy rodzaje danych: podpisy zapisów (`gosigngo`), punkty kontrolne ścieżki audytu (`goauditgo`)
i manifesty kopii (`gobackupgo`), ADR 0002.

## Decyzja

1. **Wiadomość pieczętowana** to `"gosigngo-seal-v1"`, bajt zerowy, etykieta zastosowania, bajt zerowy, ładunek.
   Pieczęć to zwykły podpis Ed25519 (RFC 8032, bez wariantu `ctx`, którego urządzenia HSM często nie mają) tej
   wiadomości. Etykieta ma 1–64 znaki z `a-z`, `0-9`, `.`, `-`, `/`, więc nie zawiera bajtu zerowego i podział
   jest jednoznaczny. Pieczęć jednego zastosowania nie jest poprawną pieczęcią innego (SEAL-002).
2. **Identyfikator klucza** to SHA-256 klucza publicznego (32 bajty) zapisany małymi cyframi szesnastkowymi
   (64 znaki). Wpis rejestru, którego klucz nie daje swojego identyfikatora, jest błędem `key-mismatch`, więc
   podmiana klucza pod starym identyfikatorem jest wykrywalna bez żadnych dodatkowych danych (SEAL-003).
3. **Pieczęć w JSON**: `{"alg":"ed25519","key":"<identyfikator>","value":"<base64>"}` w postaci kanonicznej.
4. **Rejestr kluczy w JSON**: `{"format":"gosigngo-keys/v1","keys":[…]}`; wpis ma `id`, `public_key` (base64),
   `not_before`, `previous` i `introduction`, opcjonalnie `not_after` oraz parę `revoked_at`
   i `revocation_reason`. Nieznana składowa jest błędem. Czasy: RFC 3339, UTC, zawsze trzy cyfry ułamka sekundy
   (`2026-01-01T12:00:00.000Z`).
5. **Łańcuch kluczy**: każdy klucz jest wprowadzony pieczęcią poprzednika (zastosowanie
   `gosigngo.key.v1`) nad postacią kanoniczną `{"id","not_before","previous","public_key"}` nowego klucza;
   poprzednik musi być ważny i niewycofany w chwili `not_before` nowego. **Pierwszy klucz (korzeń) wprowadza sam
   siebie**: jego `previous` to jego własny identyfikator, a pieczęć składa on sam (decyzja właściciela
   z 2026-11-30, pytanie 9; SEAL-010); żaden inny klucz nie może wprowadzać sam siebie, a zapisany rejestr nie ma
   wpisu bez wprowadzenia. Identyfikator korzenia wywołujący trzyma poza bazą (CR-018). `VerifyChain` wykrywa
   klucz dopisany, usunięty, podmieniony i przesunięty początek ważności, także korzenia (SEAL-007).
6. **Ocena pieczęci w czasie**: pieczęć jest sprawdzana na czas, który podaje opieczętowana treść: klucz musi być
   wtedy w okresie ważności i nie może być wycofany (`revoked_at` ≤ czas pieczęci to odrzucenie). Pieczęć
   z okresu ważności pozostaje poprawna po jego końcu i po późniejszym wycofaniu (SEAL-005, SEAL-006).
7. **Wspólny czytnik JSON** formatów danych to pakiet wewnętrzny `internal/cjson` (na `jcs`); używają go `seal`
   i `signature`. Biblioteka nie importuje `encoding/json`, bo wciąga `fmt` i `os` (SAFE-001).

## Czego ten format nie chroni

- Korzeń wycofany z datą nie późniejszą niż własny początek ważności nie przechodzi sprawdzenia łańcucha, bo jego
  samopieczęć jest oceniana na `not_before`. To zamierzone: taki rejestr nie ma żadnego okresu zaufania.
- Koniec ważności i wycofanie nie są objęte pieczęcią wprowadzającą (zmieniają się po wprowadzeniu klucza). Kto
  może pisać do rejestru, może usunąć wycofanie; chroni przed tym kopia rejestru poza bazą (CR-018), nie format.
- Samopieczęć korzenia chroni początek jego ważności przed każdym, kto nie ma klucza prywatnego korzenia. Nie
  mówi, że korzeń jest właściwy: to wie tylko ten, kto zna jego identyfikator spoza bazy.
- Czas pieczęci pochodzi z opieczętowanej treści. Kto ukradł klucz prywatny, może złożyć pieczęć z czasem sprzed
  wycofania; dlatego przy kompromitacji `revoked_at` ustawia się na chwilę kompromitacji, nie jej wykrycia, a
  podpisy z okresu wątpliwego ocenia człowiek. Zewnętrzny znacznik czasu (pytanie 2) usunąłby tę lukę.

## Rozważone i odrzucone: JWS

Koperta JWS (RFC 7515, Ed25519 według RFC 8037, identyfikator klucza według RFC 7638) dałaby sprawdzenie pieczęci
gotową biblioteką JOSE i rozpoznawalną nazwę. Nie obejmuje jednak ważności i wycofania kluczy, łańcucha kluczy,
pól podpisu, łańcucha podpisów ani eksportu, więc standardowa stałaby się jedna warstwa z pięciu, a sprawdzający
nadal potrzebowałby RFC 8785. W zamian dochodzi walidacja nagłówka (znane pułapki: `alg: none`, podmiana
algorytmu, klucz w nagłówku) i etykieta zastosowania (`typ`), której gotowe biblioteki same nie sprawdzają.
**Decyzja właściciela z 2026-11-30: zostajemy przy własnej kopercie.** Wróci, gdy podpis kwalifikowany osoby
(JAdES jest zbudowany na JWS) stanie się planem; ADR 0009 odkłada go na po v1.

## Konsekwencje

+ pieczęć sprawdzi dowolna implementacja Ed25519 po złożeniu wiadomości według pkt 1;
+ jeden rejestr i jeden klucz dla trzech zastosowań bez ryzyka przeniesienia pieczęci między nimi;
− zmiana któregokolwiek punktu po wydaniu to nowa wersja formatu (`gosigngo-seal-v2`, `gosigngo-keys/v2`), a
  weryfikator czyta wszystkie wcześniejsze.

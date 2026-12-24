# ADR 0007: eksport do weryfikacji, werdykty i raport (`verify`)

Stan: **przyjęta 2026-11-30** (decyzja właściciela; treść przyjęta roboczo tego samego dnia w trybie pracy bez pytań i potwierdzona po przedstawieniu). Format nie
jest wydany.

## Decyzja

1. **Eksport** (`gosigngo-export/v1`) to jeden plik JSON w postaci kanonicznej:
   `{"format","keys":{rejestr kluczy, ADR 0004},"records":[{"record":{"type","id","version"},"content":…,"head":"…","signatures":[…]}]}`.
   Treść wersji zapisu jest osadzona jako wartość JSON, nie jako napis: jej postać kanoniczna jest wycinkiem
   postaci kanonicznej eksportu, więc skrót liczy się z tych samych bajtów co przy podpisie. `head` to
   identyfikator ostatniego podpisu przechowywany przy zapisie albo napis pusty. Odczyt jest ścisły.
2. **Werdykt podpisu** jest jednym ze stałych kodów: `valid`, `content-changed`, `content-unreadable`,
   `wrong-record`, `seal-invalid`, `key-unknown`, `key-replaced`, `key-not-valid`, `key-revoked`, `malformed`.
   Kolejność sprawdzeń: najpierw podpis sam w sobie (pola, pieczęć, klucz w czasie podpisu, identyfikator), potem
   przynależność do zapisu i wersji, na końcu skrót treści. Podpis ze zmienionym polem dostaje więc `seal-invalid`,
   a nie werdykt o treści.
3. **Werdykt łańcucha** (`chain-valid`, `chain-broken`) jest osobny od werdyktów podpisów: podpisy mogą być
   wszystkie ważne, a łańcuch przerwany (wpis usunięty, wstawiony, przestawiony).
4. **Werdykt rejestru kluczy** (`keys-valid`, `keys-broken`, `keys-not-checked`): łańcuch kluczy jest sprawdzany
   tylko wtedy, gdy weryfikujący poda identyfikator klucza korzenia spoza eksportu. Bez niego raport mówi
   `keys-not-checked`, a polecenie wypisuje ostrzeżenie: eksport z rejestrem podmienionym w całości przeszedłby.
5. **Raport** (`gosigngo-report/v1`) to JSON w postaci kanonicznej bez daty i bez danych maszyny: ten sam eksport
   i ten sam klucz korzenia dają te same bajty. Zapis jest ważny, gdy wszystkie jego podpisy są `valid`, a łańcuch
   `chain-valid`; eksport jest ważny, gdy ważne są wszystkie zapisy, a rejestr nie jest `keys-broken`.
6. **Polecenie** `gosign-verify [-root ID] [-json] plik`: kod wyjścia 0 (ważny), 1 (nieważny), 2 (nie da się
   odczytać albo złe argumenty). Nie używa sieci. Od 2026-12-25 także 3 (weryfikacja niepełna): ADR 0014.

## Co mierzy K3

`TestTamperCatalog` (32 scenariusze jako dane testu, każdy z opisem i oczekiwanym werdyktem, sprawdzany na
strukturach i po przejściu przez zapisany eksport) oraz `TestEveryByteOfTheExport`: zmiana pojedynczego bitu
w dowolnym bajcie eksportu wzorcowego (4289 bajtów, po trzy bity na bajt) daje plik nieczytelny albo raport
„nieważny”. Jedyny wyjątek to koniec ważności wpisu klucza (we wzorcu ma go korzeń), którego nie obejmuje żadna
pieczęć (ADR 0004, „Czego ten format nie chroni”); test wymienia ten zakres jawnie i liczy zmiany, które w nim
przeszły. Początek ważności korzenia chroni jego własna pieczęć (ADR 0004 pkt 5).

## Znane ograniczenia (test `TestKnownLimits`)

- podpis usunięty z końca łańcucha jest niewykrywalny, gdy wywołujący nie przechowuje `head` (CR-017);
- rejestr podmieniony w całości jest niewykrywalny bez klucza korzenia (CR-018).
- koniec ważności i wycofanie klucza usunięte z rejestru są niewykrywalne bez kopii rejestru poza bazą (CR-018).

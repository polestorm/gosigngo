# ADR 0013: stabilność formatów warstwami; pierwsze wydanie to v0.1.0

Stan: **przyjęta 2026-12-12** (decyzja właściciela; doprecyzowuje „formaty zamraża pierwszy tag” z ADR 0004–0007
i z ADR 0012 pkt 2).

## Kontekst

Ustalenie formatu to obietnica dotycząca bajtów: to, co zapisała albo opieczętowała wydana wersja, sprawdzi każda
późniejsza, a zmiana dostaje nowy identyfikator formatu przy czytanym starym. Pewność, że zmiany nie będą
potrzebne, daje użycie. Postać kanoniczna i koperta pieczęci są proste i oparte na RFC; rejestru kluczy nie użył
jeszcze drugi projekt (`goauditgo`, `gobackupgo`), a podpisu, eksportu i raportu nie użył żaden system (próba
u odbiorcy odłożona, ADR 0012).

## Decyzja

1. Pierwsze wydanie to **v0.1.0**, nie v1.0.0. Tagi są podpisane od tej wersji.
2. **Ustalone od v0.1.0:** postać kanoniczna (`jcs`: te same bajty i ten sam skrót dla tej samej treści) oraz
   koperta pieczęci (`seal`: wiadomość `gosigngo-seal-v1`, identyfikator klucza, zapis pieczęci w JSON). Zmiana
   to nowy identyfikator, a stary jest czytany.
3. **Tymczasowe do v1.0.0:** rejestr kluczy (`gosigngo-keys/v1`), podpis (`gosigngo-signature/v1`), eksport
   (`gosigngo-export/v1`) i raport (`gosigngo-report/v1`). W wersjach v0 mogą się zmienić bez nowego
   identyfikatora; README i `docs/formats.md` mówią, żeby nie przechowywać jeszcze podpisów produkcyjnych.
   Publiczne API może się zmieniać w wersjach v0 zgodnie z konwencją Go.
4. **Warunki v1.0.0:** próba u odbiorcy (pełna droga kilku typów zapisów: podpis, wydruk, eksport, weryfikacja),
   użycie pieczęci i rejestru kluczy przez drugi projekt, decyzja o miejscu na rozszerzenia w podpisie
   i w eksporcie (np. opcjonalne, opieczętowane `attributes`; znacznik czasu RFC 3161 z ADR 0008).

## Sprawdzone przed v0.1.0 (2026-12-12)

- Niezależny weryfikator (`tools/compare/verify.js`) przechodzi teraz łańcuch kluczy do korzenia i odrzuca
  powtórzony wpis; wcześniej grupa kluczy wprowadzających się nawzajem przeszłaby w nim.
- Pomiar dużych eksportów (`tools/bench -export`, `docs/results/export-2026-12-12.tsv`): czas i pamięć rosną
  liniowo, pamięć to ok. 17 × rozmiar pliku (100 000 wersji zapisów: 512 MB pliku, 8,7 GiB pamięci). Format
  jednego dokumentu wystarcza do dziesiątek tysięcy wersji; większe zbiory dzieli się na kilka eksportów, co nie
  wymaga zmiany formatu.
- Pomiar znalazł błąd: eksportu większego niż 16 MiB nie dało się zapisać (domyślny limit kanonikalizatora
  działał na wyjście biblioteki). Poprawione, wymaganie VER-008. Zmiana kodu biblioteki zeruje licznik fuzzingu
  (K5), więc tag czeka na nową kampanię.

## Znane ograniczenie, bez zmiany

Ceremonia liczy skrót treści z domyślnym limitem 16 MiB, a weryfikacja czyta treść dowolnej wielkości. Treść
większa niż 16 MiB nie da się dziś podpisać; zniesienie albo ustawianie limitu to zmiana API po v0.1.0.

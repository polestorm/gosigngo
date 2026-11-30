# ADR 0003: `jcs` domyślnie odrzuca liczby, których `float64` nie odda dokładnie

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 6).

## Kontekst

RFC 8785 zapisuje wartość `float64` odczytaną z wejścia. Literały `12345678901234567890` i `12345678901234567891`
(albo `0.1` i `0.1000000000000000000001`) dają więc te same bajty postaci kanonicznej i ten sam skrót. Dla podpisu
zapisu to luka: zmiana takiej liczby w treści nie unieważniłaby podpisu (Part 11 §11.70, kryterium K3).

## Decyzja

1. `jcs` ma tryb ścisły liczb i jest on **domyślny**: literał liczbowy, który po przejściu przez `float64` gubi
   cyfry, jest odrzucany błędem ze stałym kodem (JCS-013). Dokładnie: literał jest przyjęty, gdy zapis jego wartości
   `float64` według ECMA-262 (najkrótszy ciąg cyfr) oznacza tę samą liczbę dziesiętną co literał. `0.1`, `4.35`,
   `1.0`, `1e0` i `0.10` są więc przyjęte (choć `0.1` nie ma dokładnej postaci dwójkowej), a
   `0.1000000000000000000001` i `12345678901234567890` odrzucone.
2. Jawna opcja wyłącza tryb ścisły i daje zachowanie samego RFC 8785, dla odbiorców, którzy kanonikalizują cudzy
   JSON (np. `gobackupgo`). Skrót treści zapisu w `signature` zawsze liczy się w trybie ścisłym.
3. Wywołujący, który potrzebuje długich identyfikatorów albo kwot o wielu cyfrach, zapisuje je w treści jako napisy;
   mówi o tym dokumentacja pakietu i `docs/caller-responsibilities.md` (do dopisania w etapie 1).

## Konsekwencje

+ dwie różne treści nie dają tego samego skrótu z powodu zaokrąglenia liczby;
+ wynik dla wejścia przyjętego jest identyczny z RFC 8785, więc sprawdzi go każde narzędzie zgodne z RFC;
− część wejść poprawnych według RFC 8785 jest odrzucana; wywołujący musi wiedzieć, że liczby ponad 2⁵³ i ułamki
  o więcej niż 15–17 cyfrach znaczących zapisuje się jako napisy;
− porównanie literału z zapisem najkrótszym wymaga arytmetyki na cyfrach dziesiętnych; regułę sprawdzają testy
  etapu 1 (przypadki graniczne po obu stronach).

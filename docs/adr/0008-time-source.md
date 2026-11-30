# ADR 0008: źródło czasu podpisu

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 2).

## Decyzja

1. Czas podpisu podaje zegar wywołującego (`Signer.Clock`); podpis niesie nazwę źródła w polu `time_source`.
   Zgodność zegara z wzorcem (NTP) sprawdza wywołujący (CR-019).
2. Zewnętrzny znacznik czasu RFC 3161 (TSA) jest **opcją włączaną przez wywołującego** (opt-in), nigdy
   ustawieniem domyślnym: biblioteka nie dotyka sieci, więc klienta TSA podaje wywołujący przez interfejs (ten sam
   klient co w `gopadesgo`).
3. Znacznik nie zmienia formatu podpisu: jest osobnym wpisem nad identyfikatorem podpisu (skrótem jego treści
   opieczętowanej), przechowywanym obok podpisu. Podpis bez znacznika pozostaje w pełni ważny.

## Konsekwencje

+ `gosigngo-signature/v1` można zamrozić przed realizacją znacznika;
− do czasu realizacji obowiązuje luka z ADR 0004: kto ukradł klucz instalacji, może złożyć pieczęć z czasem
  wcześniejszym; z włączonym znacznikiem weryfikacja będzie mogła odrzucić podpis, którego znacznik jest późniejszy
  niż wycofanie klucza.

Termin realizacji opcji (w v1 czy po v1) nie jest tu ustalony; rekomendacja Claude'a: po v1.

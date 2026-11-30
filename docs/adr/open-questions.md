# Pytania otwarte

1. ~~**Wspólne pakiety `jcs` i `seal`.**~~ Rozstrzygnięte 2026-11-30: ADR 0002 (wspólne pakiety tutaj). Postaci kanonicznej JSON i pieczęci Ed25519 z rejestrem kluczy potrzebują też
   `goauditgo` (punkty kontrolne ścieżki audytu, ADR 0018 w QMS) i `gobackupgo` (manifest kopii). Rekomendacja: oba
   pakiety publiczne tutaj (`gosigngo/jcs`, `gosigngo/seal`), importowane przez rodzinę; wydzielenie do osobnego modułu,
   gdy pojawi się odbiorca spoza tematu podpisów.
2. **Źródło czasu.** Czas podpisu z zegara serwera (NTP sprawdzany przez wywołującego), czy dodatkowo znacznik czasu
   RFC 3161 z zewnętrznego TSA dla podpisów o dużej wadze? Rekomendacja: v1 zegar serwera z polem „źródło czasu”;
   TSA jako opcja po v1, przez interfejs (ten sam klient TSA co w `gopadesgo`).
3. **Podpis kwalifikowany i biometryczny.** Czy przewidujemy w strukturze sposób uwierzytelnienia „certyfikat
   kwalifikowany” (podpis osoby jej kluczem, np. kartą) obok hasła? Rekomendacja: pole sposobu uwierzytelnienia jest
   otwarte (kod + opis), realizacja po v1.
4. **Podpisy grupowe.** Zatwierdzenie wielu zapisów jednym uwierzytelnieniem (np. przegląd 30 wyników) — każdy zapis
   dostaje osobny podpis z tym samym zdarzeniem uwierzytelnienia. Czy przepisy i odbiorca to dopuszczają? Rekomendacja:
   tak, jawnie oznaczone w podpisie (identyfikator ceremonii), opcja domyślnie wyłączona.
5. **Wycofanie podpisu.** Part 11 nie przewiduje „cofnięcia” podpisu; zapis zmienia się przez nową wersję. Czy
   biblioteka ma osobny rodzaj wpisu „unieważnienie” (z powodem i podpisem unieważniającego), czy to sprawa obiegu
   wywołującego? Rekomendacja: wpis unieważnienia jako podpis o znaczeniu podanym przez wywołującego, w tym samym łańcuchu.
6. ~~**Liczby, których `float64` nie odda dokładnie.**~~ Rozstrzygnięte 2026-11-30: ADR 0003 (tryb ścisły domyślny). RFC 8785 zapisuje wartość `float64` odczytaną z wejścia, więc
   `12345678901234567890` i `12345678901234567891` (albo `0.1` i `0.1000000000000000000001`) dają te same bajty
   postaci kanonicznej i ten sam skrót: zmiana takiej liczby w treści zapisu nie unieważniłaby podpisu. Czy `jcs`
   ma odrzucać literał, który po przejściu przez `float64` gubi cyfry? Rekomendacja: tak,
   tryb ścisły domyślny dla skrótu treści zapisu (JCS-013), z jawną opcją zgodności z samym RFC dla odbiorców,
   którzy kanonikalizują cudzy JSON (`gobackupgo`); wywołujący, który potrzebuje długich identyfikatorów albo kwot
   o wielu cyfrach, zapisuje je w treści jako napisy. Do decyzji przed etapem 1 (zauważone 2026-11-30 przy
   szkicowaniu wymagań).
7. ~~**Lista punktów przepisów w K1.**~~ Rozstrzygnięte 2026-11-30 (decyzja właściciela): oba punkty dopisane do K1. Tabela przepisów ma dwa wiersze spoza listy K1, bo wymieniają podpis:
   Part 11 §11.10(j) (zasady odpowiedzialności za działania pod podpisem) i Aneks 11 pkt 15 (zwolnienie serii
   podpisem elektronicznym). Czy dopisać je do K1? Rekomendacja: tak; oba są w całości albo prawie w całości po
   stronie wywołującego, więc nie zmieniają zakresu biblioteki.

## Stan po etapach 1–5 (2026-11-30)

Pytania 2–5 nie mają decyzji właściciela; kod poszedł za rekomendacjami tam, gdzie musiał coś przyjąć:

- pytanie 2 (źródło czasu): podpis ma pole `time_source`, czas podaje zegar wywołującego; znacznika TSA nie ma;
- pytanie 3 (podpis kwalifikowany): `authentication` jest otwartym kodem, nic więcej;
- pytanie 4 (podpisy grupowe): nie zrobione; każdy podpis to osobna ceremonia;
- pytanie 5 (wycofanie podpisu): bez osobnego rodzaju wpisu; unieważnienie da się wyrazić zwykłym podpisem
  o znaczeniu z listy wywołującego w tym samym łańcuchu.

Nowe pytania:

8. **Potwierdzenie ADR 0004–0007.** Formaty pieczęci, rejestru kluczy, podpisu, eksportu i raportu oraz zasady
   ceremonii przyjąłem roboczo podczas godziny pracy samodzielnej (2026-11-30). Po pierwszym tagu formatów nie da
   się zmienić bez nowej wersji. Do przeczytania przed potwierdzeniem: `docs/formats.md` (całość formatów na
   jednej stronie) i sekcje „Czego ten format nie chroni” oraz „Znane ograniczenia” w ADR 0004 i 0007.
9. **Wpis klucza korzenia opieczętowany nim samym.** Dziś pola pierwszego klucza w rejestrze (początek i koniec
   ważności) nie są objęte żadną pieczęcią: `TestEveryByteOfTheExport` pokazuje 47 zmian pojedynczego bitu, które
   przechodzą, wszystkie w tych datach. Gdyby korzeń wprowadzał sam siebie (ta sama pieczęć co dla następnych
   kluczy), początek jego ważności byłby chroniony przed każdym, kto nie ma klucza prywatnego. Koszt: zmiana
   formatu rejestru (przed wydaniem darmowa). Rekomendacja: tak. Koniec ważności i wycofanie pozostaną
   niechronione z natury (zmieniają się po wprowadzeniu klucza); chroni je kopia rejestru poza bazą.
10. **Porównanie z innymi implementacjami RFC 8785.** README nie ma tabeli porównania z konkurencją. Kandydaci
    (czarna skrzynka, bez czytania kodu): implementacje wymienione w dodatku G RFC 8785 i pakiety Go. Co mierzyć:
    zgodność na wektorach RFC i na wsadzie liczbowym, odrzucanie wejść spoza I-JSON, szybkość. Do decyzji, czy
    i kiedy; wymaga zgody na instalację cudzych pakietów jako narzędzi porównania.

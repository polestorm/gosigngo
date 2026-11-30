# ADR 0001: zakres i kryteria gotowości

Stan: **przyjęta 2026-11-30** (decyzja właściciela; propozycja z tego samego dnia).

## Kontekst

Aplikacje dla branż regulowanych (wyroby medyczne, farmacja, laboratoria) zastępują podpis odręczny podpisem
elektronicznym w samym programie. Przepisy mówią, co taki podpis musi zawierać i jak być powiązany z zapisem:
21 CFR Part 11 (§11.50 manifestacja: imię i nazwisko, data i czas, znaczenie; §11.70 powiązanie podpisu z zapisem tak,
by nie dało się go wyciąć, skopiować ani przenieść; §11.100 jednoznaczność i przypisanie osobie; §11.200 dwa składniki
i ponowne uwierzytelnienie; §11.300 kontrola identyfikatorów i haseł), EU GMP Aneks 11 (pkt 14: podpis ma ten sam skutek
co odręczny, jest trwale związany z zapisem, ma czas i datę). Każdy taki program pisze ten mechanizm od nowa, zwykle
jako wiersz w tabeli z identyfikatorem użytkownika, bez kanonicznej postaci treści i bez ochrony przed zmianą w bazie
z pominięciem programu.

## Decyzja

1. **Podpis zapisu** (`signature`): struktura z polami: identyfikator podpisu, niezmienny identyfikator osoby, imię
   i nazwisko w chwili podpisu, znaczenie (kod i tekst z listy wywołującego), czas UTC i źródło czasu, odwołanie do
   zapisu (typ, identyfikator, wersja), algorytm i skrót treści, sposób uwierzytelnienia (np. `password`,
   `password+totp`), identyfikator sesji, identyfikator poprzedniego podpisu tej wersji zapisu (łańcuch podpisów
   wersji: autor → przegląd → zatwierdzenie), identyfikator klucza pieczęci i pieczęć.
2. **Postać kanoniczna treści** (`jcs`): RFC 8785 (JSON Canonicalization Scheme): kolejność kluczy według jednostek
   UTF-16, zapis liczb według ECMA-262, normalizacja napisów bez zmian Unicode, odrzucenie wartości spoza I-JSON
   (RFC 7493: liczby poza zakresem `float64`, powtórzone klucze, niepoprawny UTF-8) oraz, domyślnie, liczb, których
   `float64` nie odda dokładnie (ADR 0003). Skrót: SHA-256 (opcja SHA-384/512).
   Wywołujący decyduje, co wchodzi w treść (np. pola zapisu, typ, numer, wersja definicji); biblioteka ustala, jak.
3. **Pieczęć** (`seal`): podpis Ed25519 (RFC 8032) postaci kanonicznej całej struktury podpisu kluczem instalacji
   przez `crypto.Signer`; rejestr kluczy publicznych z okresem ważności i wycofaniem (z datą i powodem); obrót kluczy
   bez utraty weryfikowalności starych podpisów. Pieczęć nie jest podpisem osoby: dowodzi, że wpis powstał w programie
   i nie był zmieniany; osobę wiąże uwierzytelnienie z pkt 4.
4. **Ceremonia podpisu** (`ceremony`): interfejs `Reauthenticator` (realizuje go np. `goauthgo`): ponowne
   uwierzytelnienie wszystkimi składnikami w bieżącej sesji (domyślnie przy każdym podpisie; tryb z §11.200(a)(1)(i)
   — pierwszy podpis wszystkimi składnikami, kolejne w tej samej sesji co najmniej jednym — jako jawna opcja);
   sprawdzenie, że osoba jest właścicielem sesji; hak zdarzeń dla każdej próby (udanej i nieudanej) ze stałym kodem;
   hak polityki wywołującego („czy ta osoba może złożyć to znaczenie na tej wersji”).
5. **Weryfikacja** (`verify`): dla zapisu i jego podpisów: przeliczenie skrótu z bieżącej treści wersji, sprawdzenie
   pieczęci i ważności klucza w chwili podpisu, ciągłość łańcucha podpisów wersji; wynik dla każdego podpisu: ważny /
   treść zmieniona / pieczęć niepoprawna / klucz nieznany / klucz wycofany przed podpisem / łańcuch przerwany. Raport
   dla audytora (JSON; HTML przez wywołującego) i polecenie `cmd/gosign-verify` dla eksportu bez aplikacji.
6. **Manifestacja** (`manifest`): dane do wyświetlenia i wydruku (imię i nazwisko, czas w strefie wskazanej przez
   wywołującego, znaczenie) jako struktura i fragment HTML bez stylów zewnętrznych; teksty przez katalog wywołującego.
7. **Poza zakresem:** przechowywanie podpisów (tabele wywołującego), uprawnienia i obiegi, uwierzytelnianie samo
   w sobie, podpisy PKI na plikach, kwalifikowany podpis elektroniczny (eIDAS) — ten może dojść jako osobny sposób
   uwierzytelnienia po v1 (pytanie 3).

## Kryteria gotowości

Tabela K1–K9 z miarami: `.claude/CLAUDE.md` — miary są wiążące w brzmieniu z tego pliku (stan z 2026-11-30, z listą K1
rozszerzoną o Part 11 §11.10(j) i Aneks 11 pkt 15).

## Konsekwencje

+ jeden mechanizm podpisu dla wszystkich aplikacji rodziny, z dowodem zgodności z przepisami (K1, K9);
+ zmiana treści, znaczenia albo osoby w bazie z pominięciem programu jest wykrywalna, także na kopii zapasowej;
+ RFC 8785 i Ed25519 dają postać i pieczęć sprawdzalne dowolnym narzędziem, bez naszego kodu;
− wywołujący musi utrzymać klucz instalacji i rejestr kluczy publicznych (kopia rejestru poza bazą);
− postać kanoniczna zależy od tego, jak wywołujący zbuduje JSON treści; zmiana tej reguły to nowa wersja reguły
  zapisana w podpisie (pole wersji postaci treści), a nie cicha zmiana.

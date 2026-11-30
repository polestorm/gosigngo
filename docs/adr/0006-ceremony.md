# ADR 0006: ceremonia podpisu (`ceremony`)

Stan: **przyjęta 2026-11-30** (decyzja właściciela; treść przyjęta roboczo tego samego dnia w trybie pracy bez pytań i potwierdzona po przedstawieniu). API nie
jest wydane.

## Decyzja

1. **Części podaje wywołujący** w strukturze `Signer`: klucz instalacji (`crypto.Signer`), `Reauthenticator`,
   `Policy`, `EventSink`, zegar (`func() time.Time`) z nazwą źródła czasu i zamknięta lista znaczeń. Brak
   którejkolwiek to błąd `not-configured`, nie ustawienie domyślne: nie ma podpisu bez polityki ani bez ścieżki
   audytu.
2. **Kolejność kroków jest stała**: żądanie i sesja, ponowne uwierzytelnienie, polityka, skrót treści, struktura
   i pieczęć, zdarzenie. Odmowa na dowolnym kroku kończy ceremonię, daje błąd ze stałym kodem i jedno zdarzenie
   z tym kodem.
3. **Trzy osoby muszą być jedną**: osoba z żądania, właściciel sesji i osoba potwierdzona przez
   `Reauthenticator` (Part 11 §11.200(a)(2)). Imię i nazwisko oraz sposób uwierzytelnienia w podpisie pochodzą
   z wyniku uwierzytelnienia, nie z żądania.
4. **Nie ma podpisu bez zdarzenia**: podpis jest zwracany dopiero, gdy hak zdarzeń przyjął zdarzenie „signed”;
   błąd haka to `event-failed` i brak podpisu. Błąd haka przy odmowie nie zmienia kodu odmowy.
5. **Tryb serii** (§11.200(a)(1)(i)) włącza funkcja `Series`: wywołujący odpowiada, czy sesja jest w ciągłym
   okresie kontrolowanego dostępu, w którym był już podpis wszystkimi składnikami. Biblioteka nie przechowuje
   stanu sesji; wywołujący wyprowadza odpowiedź ze swoich zdarzeń (zdarzenie mówi, ilu składników wymagała próba).
   Bez `Series` każdy podpis wymaga wszystkich składników.
6. **Sekrety** przenosi typ `Secret`, który trzyma wartość za funkcją, a nie w polu: wypisanie, formatowanie
   dowolnym czasownikiem i serializacja żądania nie pokazują sekretu. Sekret dostaje tylko `Reauthenticator`.
7. **Komunikat błędu pakietu nie zawiera tekstu błędu podrzędnego** (jest dostępny przez `errors.Unwrap`): błąd
   realizacji uwierzytelnienia jest cudzym kodem i może nieostrożnie zawierać sekret.
8. **Liczbę i rodzaj składników sprawdza `Reauthenticator`**, nie biblioteka: dostaje wymaganie („wszystkie” albo
   „co najmniej jeden”) i odpowiada kodem sposobu. Biblioteka nie zna składników konta (obowiązek wywołującego
   CR-007).

## Konsekwencje

+ każda próba, także nieudana, trafia do ścieżki audytu ze stałym kodem (§11.10(e), §11.300(d));
+ biblioteka nie ma stanu ani zegara, więc ceremonia jest powtarzalna w testach;
− wywołujący, który nie chce polityki, musi podać jawnie politykę „zawsze tak”;
− poprawność trybu serii zależy od odpowiedzi wywołującego (CR-008).

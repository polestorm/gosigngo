# Projekt

Stan: szkic z 2026-11-30, bez kodu.

## Pakiety

```
cmd/gosign-verify   weryfikacja eksportu (JSON podpisów + treści + rejestr kluczy) bez aplikacji
verify              weryfikacja podpisów zapisu, raport
ceremony            ponowne uwierzytelnienie, polityka, zdarzenia → podpis
signature           struktura podpisu, łańcuch podpisów wersji, budowa i odczyt
seal                Ed25519 przez crypto.Signer, rejestr kluczy, obrót, wycofanie
jcs                 RFC 8785, skrót treści
manifest            dane i HTML do wyświetlenia i wydruku
internal/cjson      czytnik i składacz JSON formatów danych (na jcs, bez encoding/json)
```

Zależności tylko w dół. `jcs` i `seal` nie wiedzą nic o podpisach osób (pytanie 1).

## Przepływ podpisu

1. Wywołujący zamraża wersję zapisu i buduje JSON treści (jego reguła, z numerem wersji reguły).
2. `ceremony.Sign(ctx, req)`: sprawdza sesję, woła `Reauthenticator` (hasło, TOTP), woła hak polityki, emituje
   zdarzenia; przy porażce zwraca błąd ze stałym kodem i nie tworzy podpisu.
3. `jcs` liczy postać kanoniczną treści i skrót; `signature` składa strukturę z odwołaniem do poprzedniego podpisu
   wersji; `seal` pieczętuje postać kanoniczną struktury.
4. Wywołujący zapisuje strukturę (wiersz w swojej tabeli) w tej samej transakcji co zmianę stanu zapisu; zdarzenie
   trafia do jego ścieżki audytu.

## Przepływ weryfikacji

Wejście: treść wersji (JSON), lista podpisów wersji, rejestr kluczy. Wyjście: werdykt każdego podpisu i łańcucha.
Ten sam kod działa w aplikacji, w `cmd/gosign-verify` i w teście odtworzenia kopii (`gobackupgo`).

## Format danych jest kontraktem

Postać kanoniczna struktury podpisu (nazwy pól JSON, wersja formatu) jest formatem danych przechowywanym latami.
Zmiana = nowa wersja formatu, a weryfikator czyta wszystkie wcześniejsze. Wzorce bajtów w `testdata/golden/`.
Formaty opisują ADR 0004 (pieczęć, rejestr kluczy), ADR 0005 (podpis) i ADR 0007 (eksport, raport); opis dla
użytkownika, po angielsku: `docs/formats.md`.

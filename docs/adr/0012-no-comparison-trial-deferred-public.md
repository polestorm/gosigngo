# ADR 0012: bez tabeli porównania, próba u odbiorcy odłożona, repozytorium publiczne

Stan: **przyjęta 2026-12-12** (decyzje właściciela; rozstrzyga pytanie 10, zmienia sposób odbioru K8 z ADR 0001).

## Decyzje

1. **Bez mierzonego porównania z konkurencją.** Nie ma biblioteki, która robi to samo (podpis zapisu według
   Part 11 i Aneksu 11 z pieczęcią, łańcuchem i weryfikacją bez aplikacji), a kanonikalizatory RFC 8785 to
   odpowiednik jednego pakietu z sześciu; ranking na jego podstawie mówiłby o `jcs`, nie o projekcie. Stosujemy
   regułę rodziny dla projektów bez konkurentów (decyzja z 2026-12-07): README nie ma tabeli z medalami, tylko
   pomiary względem własnych kryteriów; nie instalujemy cudzych implementacji jako narzędzi porównania.
   `tools/compare` zostaje, bo nie porównuje z konkurencją: sprawdza zapis liczb względem silnika ECMAScript (K2)
   i weryfikuje eksport niezależnym skryptem (K8). Gdy pojawi się realny konkurent, porównanie wraca według reguł
   rodziny.
2. **Próba u odbiorcy (część K8) jest odłożona**, aż system zarządzania jakością zacznie powstawać; tak samo
   czeka `goauthgo`. Pozostałe części K8 (powtarzalność bajtów, weryfikator wiersza poleceń, niezależna
   weryfikacja) są spełnione. Próba nie blokuje upublicznienia. Formaty danych pozostają niezamrożone do
   pierwszego tagu; czy tag ma czekać na próbę, to osobna decyzja.
3. **Repozytorium jest publiczne od 2026-12-12** („jeśli repo nadaje się do upublicznienia, to możemy
   upublicznić”). Sprawdzone przed zmianą widoczności: historia bez danych prywatnych, kluczy i adresów
   wewnętrznych; autor commitów taki sam jak w pozostałych repozytoriach publicznych rodziny; CI zielone.
   Przy upublicznieniu: temat `gogo`, wpis w `Projects/polestorm/README.md`, macOS z powrotem w macierzy CI.

## Konsekwencje

+ README mówi wprost, że to pomiary względem własnych progów, nie ranking;
− projekt jest publiczny przed pierwszym użyciem produkcyjnym; README mówi to w sekcji „Where it is weak”.

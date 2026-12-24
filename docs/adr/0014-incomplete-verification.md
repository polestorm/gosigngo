# ADR 0014: niepełna weryfikacja ma własny kod wyjścia

Stan: **przyjęta 2026-12-25** (decyzja właściciela o kodzie 3 i zakresie poprawek; zmienia pkt 6 ADR 0007).

## Kontekst

W v0.1.0 `gosign-verify` kończył się kodem 0, gdy nic ze sprawdzonych rzeczy nie było nieważne. Kod 0 dostawał więc
także eksport bez zapisów, zapis, z którego wycięto podpisy razem z `head`, i eksport sprawdzony bez klucza korzenia,
czyli z rejestrem, który mógł zostać podmieniony w całości. Skrypt patrzący tylko na kod wyjścia brał to za sukces.
Dodatkowo teksty z eksportu trafiały do raportu bez ucieczek, więc mogły dopisać do niego własne wiersze.

## Decyzja

1. Kod wyjścia **3**: nic ze sprawdzonych rzeczy nie jest nieważne, ale weryfikacja jest niepełna, bo nie podano
   `-root`, eksport nie ma zapisów albo któryś zapis nie ma podpisów. Powody idą na standardowe wyjście błędów, także
   przy `-json`. Kod 1 (coś jest nieważne) ma pierwszeństwo. Kod 0 oznacza, że sprawdzono wszystko.
2. Raport tekstowy pisze wtedy `INCOMPLETE`, a przy zapisie bez podpisów `NO SIGNATURES`.
3. Teksty z eksportu są w raporcie tekstowym w cudzysłowie z ucieczkami; komunikaty ze znakami sterującymi też.
4. **Pakiet `verify` i format raportu się nie zmieniają**: `Report.Valid` dalej znaczy „nic nie jest nieważne”, więc
   `-json` może podać `"valid":true` przy kodzie 3. Zapis bez podpisów bywa poprawny (np. szkic), a czy ma mieć
   podpis, wie wywołujący.

## Skutki

Skrypt, który wołał polecenie bez `-root` i oczekiwał kodu 0, dostanie 3. Eksport z niepodpisanymi zapisami nigdy nie
dostanie kodu 0.

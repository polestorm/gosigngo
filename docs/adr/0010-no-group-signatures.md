# ADR 0010: bez podpisów grupowych w v1

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 4).

## Decyzja

Każdy podpis to osobna ceremonia. Biblioteka w v1 nie ma trybu „jedno uwierzytelnienie, wiele zapisów”.
Podpisywanie wielu zapisów pod rząd obsługuje tryb serii (ADR 0006 pkt 5): pierwszy podpis wszystkimi
składnikami, następne co najmniej jednym, tak jak wymaga Part 11 §11.200(a)(1)(i).

## Dlaczego

§11.200(a)(1)(i) wymaga przy kolejnych podpisach serii co najmniej jednego składnika. Podpisanie wielu zapisów
bez żadnego składnika przy kolejnych to interpretacja przepisu, którą musi ocenić osoba odpowiedzialna za jakość
u odbiorcy, a nie biblioteka. Pierwotna rekomendacja („tak, domyślnie wyłączone”) została zmieniona 2026-11-30.

## Konsekwencje

− przegląd 30 wyników to 30 ceremonii, każda co najmniej z hasłem;
+ gdy odbiorca przedstawi ocenę, że podpis grupowy jest dopuszczalny, wróci jako nowe pytanie.

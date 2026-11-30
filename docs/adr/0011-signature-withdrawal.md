# ADR 0011: wycofanie podpisu bez osobnego rodzaju wpisu

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 5).

## Decyzja

Biblioteka nie ma osobnego rodzaju wpisu „unieważnienie”. Podpisu nie da się cofnąć ani usunąć; wycofanie
wyraża zwykły podpis o znaczeniu z listy wywołującego (np. „wycofanie zatwierdzenia”), złożony w tej samej
ceremonii i w tym samym łańcuchu podpisów wersji zapisu. Jak taki podpis wpływa na stan zapisu, rozstrzyga obieg
wywołującego; zmiana treści to nowa wersja zapisu.

## Konsekwencje

+ jeden format i jedna ceremonia; wycofanie ma osobę, czas, znaczenie i pieczęć jak każdy podpis;
− weryfikacja nie wie, że podpis został wycofany: raport pokazuje oba podpisy jako ważne, a ich znaczenia
  odczytuje człowiek albo aplikacja.

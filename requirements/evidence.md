# Wymagania: pakiet dowodów (K9)

Status: przyjęte

Przyjęte w etapie 6 (2026-11-30).

| Id | Wymaganie |
|---|---|
| EVD-001 | `tools/evidence` składa raport: każdy punkt przepisów z wymaganiami, które go realizują, albo obowiązkiem wywołującego; każde wymaganie z testami, które się do niego odwołują, i wynikiem każdego testu w przebiegu wykonanym przez narzędzie; data, commit, wersja Go. Dowody są kompletne, gdy każde przyjęte wymaganie ma test i wszystkie jego testy przeszły, a żaden test przebiegu nie zawiódł; inaczej kod wyjścia 1 i wskazanie w raporcie. |
| EVD-002 | Narzędzie czyta tylko repozytorium i uruchamia tylko jego testy; raport nie zawiera danych spoza repozytorium ani nazwy maszyny. |

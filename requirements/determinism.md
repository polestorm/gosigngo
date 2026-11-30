# Wymagania: powtarzalność i wydajność

Status: przyjęte

Przyjęte 2026-11-30: DET-001 i DET-002 po etapach 1–5 (wzorce bajtów wszystkich formatów, testy powtarzalności),
DET-003 z narzędziem `tools/bench`.

| Id | Wymaganie |
|---|---|
| DET-001 | Ta sama treść i te same dane podpisu dają te same bajty postaci kanonicznej, ten sam skrót i tę samą pieczęć na każdym systemie, architekturze i wersji Go z `go.mod` i bieżącej (CI). |
| DET-002 | Wynik nie zależy od kolejności iteracji map, ustawień regionalnych, strefy czasowej procesu ani zegara czytanego w bibliotece. |
| DET-003 | Wydajność (K7), mierzona `tools/bench` z datą, commitem i sprzętem: podpis z pieczęcią < 1 ms; weryfikacja 10 000 podpisów < 1 s; kanonikalizacja 1 MB JSON < 20 ms. |

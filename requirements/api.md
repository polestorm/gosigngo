# Wymagania: projekt i publiczne API

Status: przyjęte

Przyjęte w etapie 0 (2026-11-30): testy całego repozytorium w `internal/project`.

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie z `requirements/` ma co najmniej jeden test, który odwołuje się do niego wierszem `REQ:`; każde odwołanie `REQ:` wskazuje istniejące wymaganie (przyjęte albo szkic); identyfikator jest zdefiniowany raz, pod wierszem `Status:`, z prefiksem z tabeli w `requirements/README.md`. |
| API-002 | Moduł biblioteki nie ma zależności: `go.mod` nie zawiera `require` ani `replace`. Narzędzia w `tools/` są osobnymi modułami. |
| API-003 | Każdy punkt przepisów z listy K1 (Part 11 §11.10(e), (g), (j), (k)(2); §11.50; §11.70; §11.100; §11.200; §11.300; Aneks 11 pkt 9, 12.4, 14, 15) ma wiersz w `requirements/regulations.md`, który wskazuje co najmniej jedno istniejące wymaganie albo obowiązek wywołującego `CR-nnn`; każdy wskazany `CR-nnn` jest opisany w `docs/caller-responsibilities.md`, a każdy opisany tam jest wskazany przez jakiś wiersz. Po przyjęciu pliku przepisów każde wskazane wymaganie jest przyjęte. |

Status: przyjęte

Przyjęte w etapie 1 (2026-11-30) razem z pierwszym pakietem publicznym (`jcs`). Kolejne pakiety dopisuje się do
list w `internal/project/api_test.go`.

| Id | Wymaganie |
|---|---|
| API-004 | Publiczne API każdego pakietu publicznego jest równe wzorcowi `api/<pakiet>.txt`; zmiana wzorca wymaga `-update`, przeglądu różnicy i wpisu w ADR albo w `docs/CHANGELOG.md`. Wzorce `jcs` i `seal` powstają najwcześniej (ADR 0002). |
| API-005 | Każdy błąd biblioteki ma stały kod (stała `Code…` o wartości małymi literami z myślnikami), komunikat po angielsku i wpis w `docs/errors.md` (wiersz: kod, `pakiet.Stała`, znaczenie); katalog w dokumencie i w kodzie są równe; każdy kod jest wywołany w co najmniej jednym teście. |
| API-006 | Każdy eksportowany identyfikator pakietu publicznego ma komentarz dokumentacyjny po angielsku, a każdy pakiet publiczny ma przykład `Example*`. |
| API-007 | `jcs` nie importuje żadnego pakietu modułu; `seal` importuje najwyżej `jcs` i wewnętrzny czytnik JSON `internal/cjson` (ADR 0004 pkt 7); żaden z nich nie zna podpisów osób (ADR 0002). Zależności między pakietami idą tylko w dół według `docs/design.md`. |

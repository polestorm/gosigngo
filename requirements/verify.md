# Wymagania: weryfikacja (`verify`, `cmd/gosign-verify`)

Status: przyjęte

Przyjęte w etapie 4 (2026-11-30); format eksportu, werdykty i raport: ADR 0007 (przyjęty 2026-11-30).

| Id | Wymaganie |
|---|---|
| VER-001 | Wejście weryfikacji to treść wersji zapisu (JSON), lista podpisów tej wersji i rejestr kluczy; weryfikacja nie robi wejścia ani wyjścia. |
| VER-002 | Każdy podpis dostaje jeden werdykt ze stałym kodem: ważny; treść zmieniona; treść nieczytelna; pieczęć niepoprawna; klucz nieznany; klucz podmieniony; klucz nieważny w czasie podpisu; klucz wycofany przed podpisem; podpis innego zapisu albo innej wersji; podpis spoza formatu. |
| VER-003 | Łańcuch podpisów wersji dostaje własny werdykt: ciągły albo przerwany, ze wskazaniem miejsca (brakujący, obcy albo przestawiony wpis); rejestr kluczy dostaje werdykt łańcucha kluczy, gdy weryfikujący poda klucz korzenia. Ograniczenia (koniec łańcucha bez `head`, rejestr bez korzenia) są zapisane testem. |
| VER-004 | Katalog ingerencji (K3) jest wykrywany w 100% ze stałym kodem: zmieniona treść, znaczenie, czas, osoba, sposób uwierzytelnienia; podpis przeniesiony na inny zapis albo inną wersję; zamieniony klucz; klucz wycofany przed czasem podpisu; usunięty wpis z łańcucha. Katalog jest daną testu z opisem każdego scenariusza. |
| VER-005 | Raport dla audytora to JSON w postaci kanonicznej: te same dane wejściowe dają te same bajty raportu. |
| VER-006 | `cmd/gosign-verify` sprawdza eksport (podpisy, treści, rejestr kluczy) bez aplikacji i bez sieci; kod wyjścia 0 tylko wtedy, gdy wszystkie podpisy i łańcuchy są ważne, a weryfikacja była pełna (VER-009). |
| VER-007 | Format eksportu jest opisany, ma wersję i wzorzec bajtów; weryfikator czyta wszystkie wcześniejsze wersje. |
| VER-008 | Zapis, odczyt i weryfikacja eksportu nie mają limitu rozmiaru: eksport większy niż domyślny limit kanonikalizatora (16 MiB) daje się zapisać, odczytać i zweryfikować. |
| VER-009 | Niepełna weryfikacja w `cmd/gosign-verify` (brak klucza korzenia, eksport bez zapisów, zapis bez podpisów) daje kod wyjścia 3 z powodem na wyjściu błędów, a nie 0; teksty z eksportu nie mogą dopisać wierszy do raportu tekstowego ani do komunikatu błędu (ADR 0014). |

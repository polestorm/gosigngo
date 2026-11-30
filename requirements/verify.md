# Wymagania: weryfikacja (`verify`, `cmd/gosign-verify`)

Status: szkic

Do przeglądu na początku etapu 4.

| Id | Wymaganie |
|---|---|
| VER-001 | Wejście weryfikacji to treść wersji zapisu (JSON), lista podpisów tej wersji i rejestr kluczy; weryfikacja nie robi wejścia ani wyjścia. |
| VER-002 | Każdy podpis dostaje jeden werdykt ze stałym kodem: ważny; treść zmieniona; pieczęć niepoprawna; klucz nieznany; klucz wycofany przed podpisem albo nieważny w jego czasie; łańcuch przerwany; podpis innego zapisu albo innej wersji. |
| VER-003 | Łańcuch podpisów wersji dostaje własny werdykt: ciągły albo przerwany, ze wskazaniem miejsca (brakujący, obcy albo przestawiony wpis). |
| VER-004 | Katalog ingerencji (K3) jest wykrywany w 100% ze stałym kodem: zmieniona treść, znaczenie, czas, osoba, sposób uwierzytelnienia; podpis przeniesiony na inny zapis albo inną wersję; zamieniony klucz; klucz wycofany przed czasem podpisu; usunięty wpis z łańcucha. Katalog jest daną testu z opisem każdego scenariusza. |
| VER-005 | Raport dla audytora to JSON w postaci kanonicznej: te same dane wejściowe dają te same bajty raportu. |
| VER-006 | `cmd/gosign-verify` sprawdza eksport (podpisy, treści, rejestr kluczy) bez aplikacji i bez sieci; kod wyjścia 0 tylko wtedy, gdy wszystkie podpisy i łańcuchy są ważne. |
| VER-007 | Format eksportu jest opisany, ma wersję i wzorzec bajtów; weryfikator czyta wszystkie wcześniejsze wersje. |

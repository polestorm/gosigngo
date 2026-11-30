# Wymagania: manifestacja podpisu (`manifest`)

Status: szkic

Do przeglądu z tekstem §11.50 na początku etapu 5.

| Id | Wymaganie |
|---|---|
| MAN-001 | Manifestacja podaje imię i nazwisko podpisującego, datę i czas podpisu w strefie wskazanej przez wywołującego (z przesunięciem względem UTC) oraz znaczenie podpisu. |
| MAN-002 | Manifestacja powstaje wyłącznie z pól objętych pieczęcią, więc to, co widać na ekranie i wydruku, podlega tej samej ochronie co podpis. |
| MAN-003 | Ta sama struktura służy wyświetleniu i wydrukowi; fragment HTML nie ma stylów zewnętrznych ani skryptów, a każda wartość jest w nim zakodowana. |
| MAN-004 | Teksty stałe (etykiety) pochodzą z katalogu wywołującego; biblioteka ma katalog domyślny po angielsku. |
| MAN-005 | Te same dane wejściowe dają te same bajty HTML. |

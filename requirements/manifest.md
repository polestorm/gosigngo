# Wymagania: manifestacja podpisu (`manifest`)

Status: przyjęte

Przyjęte w etapie 5 (2026-11-30) po przeglądzie z tekstem §11.50 (eCFR). Pakiet nie ma własnych kodów błędów: nie
ma operacji, która może się nie udać. Pakiet `html` biblioteki standardowej dopisano do listy dozwolonych importów
(koduje znaki, nie robi wejścia ani wyjścia).

| Id | Wymaganie |
|---|---|
| MAN-001 | Manifestacja podaje imię i nazwisko podpisującego, datę i czas podpisu w strefie wskazanej przez wywołującego (z przesunięciem względem UTC) oraz znaczenie podpisu. |
| MAN-002 | Manifestacja powstaje wyłącznie z pól objętych pieczęcią, więc to, co widać na ekranie i wydruku, podlega tej samej ochronie co podpis. |
| MAN-003 | Ta sama struktura służy wyświetleniu i wydrukowi; fragment HTML nie ma stylów ani skryptów, a każda wartość i etykieta jest w nim zakodowana (znaki HTML w nazwisku albo znaczeniu nie tworzą znaczników ani atrybutów). |
| MAN-004 | Teksty stałe (etykiety) pochodzą z katalogu wywołującego; biblioteka ma katalog domyślny po angielsku. |
| MAN-005 | Te same dane wejściowe dają te same bajty HTML. |

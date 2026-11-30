# Przepisy: śledzalność (K1)

Status: przyjęte

Punkty 21 CFR Part 11 i EU GMP Aneksu 11 dotyczące podpisu elektronicznego. Kolumna „Treść” jest naszym skrótem,
nie cytatem; brzmienie sprawdzono 2026-11-30 z tekstem eCFR (Part 11 w brzmieniu z 2026-01-01,
`https://www.ecfr.gov/current/title-21/part-11`) i z Aneksem 11 w wersji z 2011 r. (EudraLex, tom 4). Kolumna
„Realizacja” wskazuje wymagania biblioteki i obowiązki wywołującego (`CR-nnn`, `docs/caller-responsibilities.md`);
wiersz z samymi `CR` oznacza punkt w całości po stronie wywołującego. Listę punktów wymaganych przez K1 trzyma
`TestRegulationCoverage`; §11.10(j) i Aneks 11 pkt 15 dopisano do niej 2026-11-30 (decyzja właściciela), bo wymieniają
podpis.

Przyjęte 2026-11-30, gdy wszystkie wskazane wymagania były przyjęte, czyli miały testy; `TestRegulationCoverage`
pilnuje, żeby tak zostało.

| Id | Punkt | Treść (skrót) | Realizacja |
|---|---|---|---|
| REG-001 | Part 11 §11.10(e) | bezpieczna, tworzona przez system ścieżka audytu z czasem dla działań tworzących, zmieniających i usuwających zapisy; zmiana nie zasłania wcześniejszej informacji; przechowywana tak długo jak zapis | CER-005, SAFE-005, CR-001 |
| REG-002 | Part 11 §11.10(g) | kontrola uprawnień: tylko osoby upoważnione mogą używać systemu, podpisać zapis, zmienić zapis, wykonać operację | CER-004, CR-002 |
| REG-003 | Part 11 §11.10(j) | pisemne zasady odpowiedzialności osób za działania wykonane pod ich podpisem elektronicznym | CR-016 |
| REG-004 | Part 11 §11.10(k)(2) | kontrola zmian dokumentacji systemu ze ścieżką audytu jej powstawania i zmian w czasie | SIG-002, CR-003 |
| REG-005 | Part 11 §11.50(a) | podpisany zapis zawiera: (1) imię i nazwisko podpisującego, (2) datę i czas podpisu, (3) znaczenie podpisu | SIG-004, SIG-005, SIG-006, MAN-001 |
| REG-006 | Part 11 §11.50(b) | te trzy składniki podlegają tym samym kontrolom co zapis i są częścią każdej postaci czytelnej (ekran, wydruk) | SIG-003, MAN-002, MAN-003, CR-017 |
| REG-007 | Part 11 §11.70 | podpis powiązany z zapisem tak, że nie da się go wyciąć, skopiować ani przenieść zwykłymi środkami | SIG-003, SIG-007, SIG-008, JCS-013, VER-002, VER-003, VER-004, CR-017, CR-018, CR-020 |
| REG-008 | Part 11 §11.100(a) | podpis jest przypisany jednej osobie; nie jest używany ponownie ani przydzielany komuś innemu | SIG-004, CR-004 |
| REG-009 | Part 11 §11.100(b) | weryfikacja tożsamości osoby przed nadaniem jej podpisu albo jego składnika | CR-005 |
| REG-010 | Part 11 §11.100(c) | oświadczenie wobec FDA, że podpisy elektroniczne są prawnie wiążącym odpowiednikiem odręcznych | CR-006 |
| REG-011 | Part 11 §11.200(a)(1) | co najmniej dwa odrębne składniki identyfikacji (np. identyfikator i hasło) | CER-001, CER-007, CR-007 |
| REG-012 | Part 11 §11.200(a)(1)(i) | seria podpisów w jednym ciągłym okresie kontrolowanego dostępu: pierwszy wszystkimi składnikami, kolejne co najmniej jednym, którego może użyć tylko ta osoba | CER-002, CR-008 |
| REG-013 | Part 11 §11.200(a)(1)(ii) | podpisy poza jednym ciągłym okresem: każdy wszystkimi składnikami | CER-001 |
| REG-014 | Part 11 §11.200(a)(2) | podpisu używa tylko jego prawdziwy właściciel | CER-003, CR-008 |
| REG-015 | Part 11 §11.200(a)(3) | użycie cudzego podpisu wymaga współdziałania co najmniej dwóch osób | SAFE-002, SAFE-004, CR-009 |
| REG-016 | Part 11 §11.200(b) | podpis biometryczny: nie może go użyć nikt poza właścicielem | SIG-010, CR-010 |
| REG-017 | Part 11 §11.300(a) | niepowtarzalność pary identyfikator i hasło | CR-011 |
| REG-018 | Part 11 §11.300(b) | okresowa kontrola, wycofywanie i zmiana identyfikatorów i haseł (np. starzenie haseł) | CR-012 |
| REG-019 | Part 11 §11.300(c) | postępowanie przy utracie: unieważnienie zgubionych albo skompromitowanych tokenów i kart, wydanie zastępczych | CR-013 |
| REG-020 | Part 11 §11.300(d) | zabezpieczenia transakcji przeciw nieuprawnionemu użyciu haseł i identyfikatorów; wykrycie i pilne zgłoszenie prób do komórki bezpieczeństwa | CER-005, CER-006, SAFE-005, CR-014 |
| REG-021 | Part 11 §11.300(e) | wstępne i okresowe testy urządzeń (tokenów, kart) | CR-015 |
| REG-022 | Aneks 11 pkt 9 | ścieżka audytu zmian i usunięć danych istotnych dla GMP, z powodem; dostępna w postaci zrozumiałej i regularnie przeglądana | CER-005, CR-001 |
| REG-023 | Aneks 11 pkt 12.4 | system zapisuje tożsamość osoby wprowadzającej, zmieniającej, potwierdzającej albo usuwającej dane, z datą i czasem | SIG-004, SIG-006, CER-005, CR-001 |
| REG-024 | Aneks 11 pkt 14(a) | podpis elektroniczny ma w firmie ten sam skutek co odręczny | CR-016 |
| REG-025 | Aneks 11 pkt 14(b) | podpis jest trwale związany ze swoim zapisem | SIG-003, SIG-007, VER-002, CR-017 |
| REG-026 | Aneks 11 pkt 14(c) | podpis zawiera czas i datę złożenia | SIG-006, CER-009, CR-019 |
| REG-027 | Aneks 11 pkt 15 | zwolnienie serii: tylko Osoba Wykwalifikowana, jednoznacznie wskazana i zapisana, podpisem elektronicznym | CER-004, CR-002 |

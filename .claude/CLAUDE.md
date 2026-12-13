# gosigngo — instrukcje dla Claude Code

Projekt: podpis elektroniczny zapisu w aplikacjach regulowanych (21 CFR Part 11, EU GMP Aneks 11, ISO 13485 4.2.4
i 4.2.5), w czystym Go. Podpis wiąże osobę (niezmienny identyfikator konta), czas, znaczenie i skrót treści jednej
wersji zapisu w postaci kanonicznej (RFC 8785), jest pieczętowany kluczem instalacji (Ed25519), więc każda późniejsza
zmiana w bazie jest wykrywalna, i daje się sprawdzić bez aplikacji, po latach. Projekt jest agnostyczny wobec odbiorców.

Reguły wspólne rodziny go*go są w `~/.claude/CLAUDE.md` (sekcja „Układ repozytoriów go*go” i następne) i nie są tu
powtarzane. Ten plik podaje to, co własne dla projektu.

**Stan 2026-12-13: wydanie v0.1.0 (tag podpisany); repozytorium publiczne (ADR 0012); etapy 0–5 zrobione (infrastruktura, `jcs`, `seal`, `signature`, `ceremony`, `verify`,
`cmd/gosign-verify`, `manifest`).** ADR 0001 jest przyjęty
(2026-11-30); tryb ścisły liczb w `jcs`: ADR 0003. **ADR 0004–0007 (formaty pieczęci, rejestru kluczy, podpisu
i eksportu, ceremonia, werdykty) są przyjęte (decyzja właściciela 2026-11-30); stabilność formatów warstwami: ADR 0013 (od v0.1.0 ustalone `jcs` i koperta pieczęci; rejestr kluczy, podpis, eksport i raport tymczasowe do v1.0.0).** Pytanie 9
rozstrzygnięte (2026-11-30): wpis klucza korzenia jest opieczętowany nim samym (ADR 0004 pkt 5, SEAL-010). Co powstało i co dalej: `docs/roadmap.md`. Zacznij od
`README.md`, potem `docs/adr/0001-scope-and-acceptance.md`, `docs/design.md`, `docs/roadmap.md`,
`docs/provenance.md` i `docs/adr/open-questions.md`.

## Po co i w jakim układzie

- Pierwszy odbiorca: nasz system zarządzania jakością (QMS.Studio, prywatne repozytorium `../QMS.Studio`). Jego
  wymagania, które ten projekt realizuje (stan 2026-11-30):
  - `docs/architecture.md` pkt 5: podpis = (użytkownik, czas UTC, znaczenie, wersja rekordu, hash treści w tej
    wersji, sposób uwierzytelnienia); złożenie wymaga ponownego podania hasła (i TOTP, jeśli włączone) w tej samej
    sesji; nieudane próby są logowane; rekord podpisany zablokowany, zmiana = nowa wersja; wydruk pokazuje składniki
    podpisu (Part 11 §11.50);
  - ADR 0017: `record_version` zamrożona przy podpisie; podpis wskazuje ją i powtarza `content_hash` (Part 11 §11.70);
  - ADR 0015: e-mail jest danymi logowania, nie tożsamością; podpis wskazuje niezmienny identyfikator konta;
  - `docs/adr/open-questions.md` pyt. 5 pkt 5: postać kanoniczna treści do skrótu — RFC 8785 albo własna
    serializacja; tu przyjmujemy RFC 8785 (JCS);
  - ADR 0018: punkty kontrolne ścieżki audytu podpisywane kluczem instalacji Ed25519 — ten sam mechanizm klucza
    i rejestru kluczy (pakiet `seal`) ma służyć też `goauditgo` i `gobackupgo` (pytanie 1).
  Z QMS nie przenosimy nic specyficznego: znaczenia podpisów, typy zapisów i polityki podaje wywołujący.
- Sąsiedzi w rodzinie: `../goauthgo` (ponowne uwierzytelnienie: `gosigngo` definiuje interfejs, `goauthgo` go
  realizuje; `gosigngo` nie importuje `goauthgo`), `../gopadesgo` (pieczęć PAdES na PDF kopii, osobna sprawa),
  `../goxadesgo`. Wzór układu repozytorium, narzędzi i testów: `../gozipgo` i `../goxsdgo`.

## Kryteria gotowości (skrót ADR 0001)

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | śledzalność do przepisów: każdy punkt Part 11 (§11.10(e), (g), (j), (k)(2); §11.50; §11.70; §11.100; §11.200; §11.300) i Aneksu 11 (pkt 9, 12.4, 14, 15) dotyczący podpisu ma wymaganie z testem albo jest jawnie przypisany wywołującemu w `docs/caller-responsibilities.md` | `TestRegulationCoverage` | R |
| K2 | postać kanoniczna: wszystkie przykłady i wektory RFC 8785; zapis liczb identyczny z odniesieniem ECMAScript (czarna skrzynka, np. Node.js) dla ≥ 10⁷ losowych `float64` z ustalonego ziarna i dla przypadków brzegowych | `TestJCSVectors`, `tools/compare` | R |
| K3 | wykrywanie ingerencji: katalog scenariuszy (zmieniona treść, znaczenie, czas, osoba, sposób uwierzytelnienia; podpis przeniesiony na inny zapis albo inną wersję; zamieniony klucz; klucz wycofany przed czasem podpisu; usunięty wpis z łańcucha podpisów zapisu) wykryty w 100% ze stałym kodem | `TestTamperCatalog` | I |
| K4 | każde wymaganie z `requirements/` ma test; publiczne API zgodne z zapisanym wzorcem | `TestRequirementsCovered`, `TestAPISnapshot` | R |
| K5 | fuzzing ≥ 24 h łącznie bez paniki (kanonikalizator, odczyt podpisu, weryfikacja) | `FuzzCanonicalize`, `FuzzVerify` | I |
| K6 | bezpieczeństwo: sekrety (hasło, kod TOTP) nigdy w strukturach podpisu, logach ani błędach (test przechwytuje logi); porównania w czasie stałym; brak sieci; klucz tylko przez `crypto.Signer`; każda nieudana próba trafia do haka zdarzeń | `TestSecretsNeverLeak`, `TestNoIOImports` | I |
| K7 | wydajność: podpis z pieczęcią < 1 ms; weryfikacja 10 000 podpisów < 1 s; kanonikalizacja 1 MB JSON < 20 ms | `tools/bench` | E |
| K8 | powtarzalność i odbiorca: ta sama treść i dane → te same bajty postaci kanonicznej i pieczęci; weryfikator wiersza poleceń sprawdza eksport podpisów bez aplikacji; QMS podpisuje i weryfikuje zapisy w swoim etapie 0 | `TestDeterministic`, `cmd/gosign-verify`, u odbiorcy | D |
| K9 | pakiet dowodów: wymagania i przepisy → testy → wynik ostatniego przebiegu | `tools/evidence` | R |

## Jak pracujemy

- etapy z `docs/roadmap.md`; etap 6 zrobiony poza próbą u odbiorcy, **odłożoną, aż QMS zacznie powstawać** (ADR 0012); pytania 2–5 rozstrzygają ADR 0008–0011;
- **bez tabeli porównania z konkurencją** (ADR 0012; reguła rodziny dla projektów bez konkurentów): nie instalujemy cudzych implementacji RFC 8785 jako narzędzi porównania;
- pytanie 1 rozstrzygnięte (ADR 0002: `jcs` i `seal` to publiczne pakiety dla rodziny — ich API stabilizujemy najwcześniej);
- teksty przepisów (21 CFR Part 11, Aneks 11, wytyczne FDA i PIC/S) są publiczne i wolno je czytać; **norm płatnych
  (ISO 13485, GAMP 5) nie wczytujemy do kontekstu ani do repozytorium** — punkty norm podajemy tylko numerem;
- najpierw test (wektor RFC, scenariusz ingerencji, punkt przepisu), potem kod;
- **sekwencji `\uXXXX` nie wpisuj wprost w poleceniach powłoki ani w treści plików tworzonych poleceniem**: narzędzie
  zamienia je na dosłowne znaki, zanim trafią do pliku (zdarzyło się w etapie 1, testy przestały sprawdzać ucieczki).
  Buduj je w skrypcie (`chr(92) + 'u'`) albo pisz plik narzędziem do edycji i sprawdź wynik `grep`-em;
- przed commitem: `gofmt -l .`, `go vet ./...`, `go test ./...` oraz to samo w każdym module `tools/*`
  (`go -C tools/<narzędzie> vet ./... && go -C tools/<narzędzie> test ./...`; narzędzia: `fetch`, `fuzz`, `compare`, `bench`, `evidence`); dane testowe pobiera
  `go -C tools/fetch run . -root ../..`;
- repozytorium `github.com/polestorm/gosigngo` jest publiczne od 2026-12-12; commit i push tylko na prośbę.

Zasady własne projektu:
- **czysty rodowód** (`docs/provenance.md`): nie czytaj, nie kopiuj i nie przenoś kodu implementacji RFC 8785
  (np. cyberphone/json-canonicalization, gowebpki/jcs) ani modułów podpisu z systemów QMS/LIMS/EDMS; algorytm zapisu
  liczb piszemy z ECMA-262 (Number::toString) i `strconv` jako wyroczni pośredniej;
- **biblioteka nie dotyka sieci ani systemu plików** (poza `cmd/`); przechowywanie podpisów i kluczy publicznych
  należy do wywołującego (interfejsy);
- **znaczenie podpisu jest daną, nie kodem**: zamknięta lista znaczeń pochodzi od wywołującego, a jej tekst trafia do
  pieczęci (zmiana tekstu znaczenia po latach nie zmienia znaczenia podpisanego);
- **żadnych danych prywatnych w repozytorium**; klucze testowe generowane w testach z ustalonego ziarna.

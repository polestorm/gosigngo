# ADR 0005: format podpisu zapisu (`signature`)

Stan: **przyjęta 2026-11-30** (decyzja właściciela; treść przyjęta roboczo tego samego dnia w trybie pracy bez pytań i potwierdzona po przedstawieniu). Format nie jest wydany: do pierwszego tagu można go zmienić bez migracji.

## Decyzja

1. **Zapis podpisu** to obiekt JSON w postaci kanonicznej (RFC 8785) o stałym zestawie składowych; nieznana albo
   brakująca składowa jest błędem odczytu (SIG-011):

   | Składowa | Treść |
   |---|---|
   | `format` | `gosigngo-signature/v1` |
   | `signer` | `id` (niezmienny identyfikator konta), `name` (imię i nazwisko w chwili podpisu) |
   | `meaning` | `code`, `text` z listy wywołującego |
   | `time`, `time_source` | czas UTC z milisekundami (`2026-02-03T09:15:30.250Z`), nazwa źródła czasu |
   | `record` | `type`, `id`, `version` (napisy) |
   | `content` | `rule` (wersja reguły budowy treści), `alg`, `digest` (małe cyfry szesnastkowe) |
   | `authentication` | kod sposobu uwierzytelnienia: 1–64 znaki z `a-z`, `0-9`, `+`, `.`, `-`, `_` |
   | `session` | identyfikator sesji |
   | `previous` | identyfikator poprzedniego podpisu tej wersji zapisu albo napis pusty |
   | `id` | identyfikator podpisu |
   | `seal` | `alg`, `key`, `value` (ADR 0004) |

2. **Treść opieczętowana** to postać kanoniczna obiektu ze wszystkimi składowymi poza `id` i `seal`. Pieczęć ma
   zastosowanie `gosigngo.signature.v1` (ADR 0004 pkt 1).
3. **Identyfikator podpisu** to SHA-256 treści opieczętowanej, małymi cyframi szesnastkowymi. Nie jest losowy:
   biblioteka nie potrzebuje źródła losowości, a ta sama treść daje ten sam identyfikator (SIG-009). Dwa podpisy
   tej samej osoby o tym samym znaczeniu na tej samej wersji różnią się czasem albo poprzednikiem.
4. **Łańcuch podpisów wersji**: `previous` wskazuje identyfikator poprzedniego podpisu, czyli skrót jego treści;
   leży w treści opieczętowanej. Wpis usunięty ze środka, podmieniony, wstawiony albo przestawiony jest wykrywalny
   z samych podpisów. Wpis usunięty **z końca** jest wykrywalny tylko wtedy, gdy wywołujący przechowuje przy
   zapisie identyfikator ostatniego podpisu i podaje go weryfikacji (`CheckChain(…, head)`); to obowiązek
   wywołującego CR-017.
5. **Pola tekstowe** mają najwyżej 4096 bajtów, są wymagane (poza `previous`) i muszą być poprawnym UTF-8 bez
   „noncharacters” (ograniczenie `jcs`). Struktura nie ma pola na sekret; odczyt odrzuca każdą nieznaną składową,
   więc sekretu nie da się też dopisać do zapisu (SIG-010).
6. **Wersjonowanie**: zmiana zestawu składowych albo ich znaczenia to `gosigngo-signature/v2` i nowe zastosowanie
   pieczęci; odczyt rozpoznaje wersję po `format` i czyta wszystkie wcześniejsze (SIG-002). Wersję reguły, według
   której wywołujący zbudował treść zapisu, niesie `content.rule`.

## Konsekwencje

+ podpis sprawdzi każdy, kto ma RFC 8785, SHA-256 i Ed25519: usuwa `id` i `seal`, kanonikalizuje resztę, składa
  wiadomość według ADR 0004 i sprawdza podpis kluczem z rejestru (test `TestNewAndVerify` robi to bez funkcji
  pakietu);
+ imię i nazwisko, czas i znaczenie (Part 11 §11.50) są w treści opieczętowanej, więc manifestacja powstaje
  z danych chronionych;
− wersja zapisu jest napisem: wywołujący o wersjach liczbowych zapisuje je jako tekst;
− identyfikator zależny od treści oznacza, że podpisu nie da się „poprawić”: każda zmiana to nowy podpis.

# Rodowód kodu

## Źródła, z których piszemy

- 21 CFR Part 11 (tekst eCFR) i preambuła z 1997 r.; wytyczne FDA „Part 11, Electronic Records; Electronic
  Signatures — Scope and Application” (2003) i „Electronic Systems, Electronic Records, and Electronic Signatures in
  Clinical Investigations” (Q&A); EU GMP Aneks 11 (2011) i jego projekt zmian, jeśli opublikowany; PIC/S PI 011-3;
  wytyczne MHRA „GxP Data Integrity Guidance” (2018). Wszystkie publiczne;
- RFC 8785 (JCS), RFC 7493 (I-JSON), RFC 8259 (JSON), ECMA-262 (Number::toString), RFC 8032 (Ed25519),
  FIPS 180-4 (SHA-2), RFC 3339 (czas). Teksty RFC z wektorami testowymi pobiera `tools/fetch`
  (`testdata/sources.json`); wektory wycinamy z tekstu RFC, nie z cudzych repozytoriów;
- opis generatora SplitMix64 (Steele, Lea, Flood, „Fast Splittable Pseudorandom Number Generators”, 2014) dla
  wsadu `tools/compare`.

Norm płatnych (ISO 13485, GAMP 5) nie wczytujemy do kontekstu ani do repozytorium; odwołujemy się do nich numerem
punktu.

## Czego nie robimy

Nie czytamy, nie kopiujemy i nie przenosimy kodu: implementacji RFC 8785 (cyberphone/json-canonicalization we
wszystkich językach, gowebpki/jcs, pakietów npm `canonicalize` i podobnych), modułów podpisu elektronicznego
z systemów QMS, LIMS, EDMS i ELN (otwartych i zamkniętych).

## Co wolno

- uruchamiać Node.js (`JSON.stringify`, `Number.prototype.toString`) i istniejące implementacje JCS jako czarną
  skrzynkę i porównywać wyniki (`tools/compare`);
- używać `crypto/ed25519`, `crypto/sha256` i `strconv` z biblioteki standardowej (wynik wyznaczony specyfikacją,
  sprawdzany wektorami).

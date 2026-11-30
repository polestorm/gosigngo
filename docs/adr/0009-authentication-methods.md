# ADR 0009: sposoby uwierzytelnienia, podpis kwalifikowany i biometryczny

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 3).

## Decyzja

Pole `authentication` podpisu jest otwartym kodem sposobu uwierzytelnienia (ADR 0005 pkt 1), który podaje
`Reauthenticator`. Biblioteka w v1 nie realizuje podpisu osoby jej własnym kluczem (certyfikat kwalifikowany,
karta) ani biometrii i nie rezerwuje na nie pól w `gosigngo-signature/v1`. Realizacja po v1, jako nowa wersja
formatu albo osobny wpis obok podpisu.

## Konsekwencje

+ wywołujący może już dziś zapisać w podpisie dowolny sposób uwierzytelnienia, który sam realizuje;
− pieczęć instalacji nie jest podpisem osoby w rozumieniu eIDAS; README mówi to wprost.

# ADR 0002: wspólne pakiety `jcs` i `seal` dla rodziny

Stan: **przyjęta 2026-11-30** (decyzja właściciela; rozstrzyga pytanie 1).

## Decyzja

Postać kanoniczna JSON (RFC 8785) i pieczęć Ed25519 z rejestrem kluczy są **publicznymi pakietami tego modułu**:
`github.com/polestorm/gosigngo/jcs` i `github.com/polestorm/gosigngo/seal`. Importują je `gobackupgo` (manifest kopii)
i przyszły `goauditgo` (punkty kontrolne ścieżki audytu), więc instalacja ma jedną postać kanoniczną i jeden rejestr
kluczy.

## Konsekwencje

+ jeden kod kanonikalizacji i pieczęci do walidacji; jeden rejestr kluczy instalacji;
− `jcs` i `seal` nie mogą zależeć od reszty `gosigngo` ani wiedzieć o podpisach osób; ich API jest stabilizowane
  wcześniej niż reszta (wzorzec API od etapu 1), bo mają odbiorców w innych modułach;
− wydzielenie do osobnego modułu, gdy pojawi się odbiorca spoza tematu podpisów i kopii: zmiana ścieżki importu
  opisana w `CHANGELOG.md`.

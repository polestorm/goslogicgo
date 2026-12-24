# Tekst zapytania dla silnika

Źródło: [docs/spec.md](../docs/spec.md) rozdziały 12 i 14, decyzje 74, 88, 90, 91, 95, 112, 113 i 120 w ADR
0001, K7 i K9 w [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SQLT-001 | Zapytanie z `sql( … )` daje stały tekst dla SQLite, MySQL i PostgreSQL: `select` ze złączeniami, grupowaniem, sortowaniem i limitem, `insert`, `update`, `delete`, podzapytania, `exists`, `in`, `between`, `like`, `case`, `cast`, `.isEmpty` i `.isSet`, funkcje wbudowane. Ten sam program daje ten sam tekst w każdym przebiegu (K9). |
| SQLT-002 | Żadna wartość skryptu ani tekst zapisany w zapytaniu nie trafia do tekstu dla bazy: idą parametrami, w kolejności znaków zapytania; data `today()` i czas `current_timestamp` też są parametrami, żeby znaczyły to samo co w kodzie. Nazwa ze znakiem cudzysłowu nie zamyka cudzysłowu (K7). |
| SQLT-003 | Nazwy tabel, kolumn i aliasów są zapisane w cudzysłowie silnika, w pisowni z deklaracji, bez względu na pisownię w zapytaniu (pkt 67). |
| SQLT-004 | Parametr zapisywany wprost w kolumnie przez `insert` albo `update` jest oznaczony (`Param.Stored`), a gdy kolumna to tekst `not null`, także `Param.EmptyText`, żeby maszyna zapisała pustą wartość jak `save` (pkt 135). |
| SQLT-005 | `cast(x as bool)` i `cast(x as date)` znaczą to samo na każdym silniku: liczba różna od zera (także ujemna) to prawda, a data z godziną traci godzinę (pkt 175). |
| SQLT-006 | Dzielenie przez zero w zapytaniu (`/`, `div`, `mod`) daje na każdym silniku pustą wartość, także w zapisie, i nie przerywa zapytania (pkt 175). |

# Połączenie z bazą (`sqldb`)

Źródło: decyzja 139 w ADR 0001, pkt 2 w [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SQLDB-001 | `Like(wzorzec, tekst)` dopasowuje jak `LIKE` (`%` dowolny ciąg, `_` jeden znak) bez względu na wielkość liter w każdym alfabecie (pkt 139). |
| SQLDB-002 | `Create(schemat, silnik)` pisze polecenia `create table` i `create index` dla SQLite, MySQL i PostgreSQL: typy kolumn silnika, klucz nadawany przez bazę, wartości domyślne, `unique`, `check`, klucze obce jako ograniczenia tabeli; na MySQL kolumna `text` w kluczu albo indeksie to `VARCHAR(255)`. Nieznany silnik nie daje nic (pkt 158). |

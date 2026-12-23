# Połączenie z bazą (`sqldb`)

Źródło: decyzja 139 w ADR 0001, pkt 2 w [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SQLDB-001 | `Like(wzorzec, tekst)` dopasowuje jak `LIKE` (`%` dowolny ciąg, `_` jeden znak) bez względu na wielkość liter w każdym alfabecie (pkt 139). |
| SQLDB-002 | `Create(schemat, silnik)` pisze polecenia `create table` i `create index` dla SQLite, MySQL i PostgreSQL: typy kolumn silnika, klucz nadawany przez bazę, wartości domyślne, `unique`, `check`, klucze obce jako ograniczenia tabeli; na MySQL kolumna `text` w kluczu albo indeksie to `VARCHAR(255)`. Nieznany silnik nie daje nic (pkt 158). |
| SQLDB-003 | `Compare(baza, schemat, silnik)` czyta schemat żywej bazy i porównuje go ze schematem programu (przez gosqldiffgo): podaje liczbę tabel programu w bazie, listę zmian z klasą (`safe`, `data`, `destructive`) i skrypt zmian, w którym zmiany gubiące dane są komentarzami; tabel spoza schematu nie rusza. Niczego nie wykonuje. Narzędzie zakłada tabele tylko w bazie, która nie ma żadnej tabeli programu, a co robi przy różnicach, mówi SQLDB-004 (pkt 163). |
| SQLDB-004 | Różnica bazy i schematu (pkt 164): `Difference.Migration` pisze plik zmian (nagłówek z odciskiem stanu bazy i schematu, każda zmiana z identyfikatorem, klasą, powodem i poleceniami; zmiany gubiące dane jako komentarze), a `Migrate` wykonuje plik po poprawkach człowieka, w jednej transakcji tam, gdzie silnik je ma, i porównuje ponownie; plik dla innego stanu odrzuca (`migration.stale`), a nieudane polecenie niczego nie zostawia (`migration.failed`). Narzędzie domyślnie nie rusza i zapisuje `migration.sql` (poprawionego pliku nie nadpisuje), `-schema ignore` rusza z ostrzeżeniem, `-schema apply` wykonuje zmiany niegubiące danych, a `migrate` wykonuje plik. |
| SQLDB-005 | Wykonany plik zmian zostaje w katalogu `migrations/` programu (pkt 165): taki, jaki został wykonany, pod nazwą z datą, godziną i nazwą bazy, z wierszem `-- done:` (kiedy, ile zmian z ilu). Dotyczy `migrate` i `-schema apply`; przebieg, który niczego nie zmienił (plik nieaktualny, nieudane polecenie), nie zostawia pliku. |

# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich przez `REQ: PREFIKS-nnn`; test
`TestRequirementsCovered` (`internal/project`) sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `SYN` | `syntax.md` | czytanie pliku `.slogic`: tokeny, drzewo składni, błędy składni | 1 | przyjęte |
| `SQL` | `sql.md` | zawartość `sql( … )`: zakres, błędy, drzewo zapytania | 2 | przyjęte |
| `SCH` | `schema.md` | plik schematu: zapis, model, błędy | 2 | przyjęte |
| `NAME` | `names.md` | sprawdzenie katalogu programu: nazwy z bazy, okna, funkcje, reguły `app.slogic` | 2a | przyjęte |
| `TYPE` | `types.md` | typy wyrażeń, zmienne, kolumny po kropce, wynik funkcji i okna, reguły, kolejność zmian i okien | 3b | przyjęte |
| `WARN` | `warnings.md` | ostrzeżenia: uwagi, które nie zatrzymują budowania | 3c | przyjęte |
| `RUN` | `run.md` | maszyna: rachunek, polecenia, reguły, błędy i limity, baza, rekord okna, siatki, otwieranie okien | 4a–4c | przyjęte |
| `SQLT` | `sqltext.md` | tekst zapytania dla każdego silnika, wartości jako parametry | 4b | przyjęte |
| `SQLDB` | `sqldb.md` | połączenie maszyny z `database/sql` | 4b2 | przyjęte |
| `IMP` | `sqlimport.md` | czytnik skryptów SQL: tabele ze skryptu SQLite, MySQL i PostgreSQL jako schemat slogic | narzędzia | przyjęte |
| `CONN` | `connection.md` | plik połączenia z serwerem bazy: zapis, szyfrowanie hasła, uruchomienie programu na serwerze | narzędzia | przyjęte |
| `DEP` | `deploy.md` | pakiet programu dla odbiorcy (`slogic build`) i uruchamianie u niego (`slrun`) | narzędzia | przyjęte |
| `LIB` | `library.md` | biblioteki w Go: zestaw funkcji, `library …;`, typ `file`, wersje w paczce, własny `slrun` | narzędzia | przyjęte |
| `BAR` | `barcode.md` | biblioteka `barcode` (moduł `libraries`) | narzędzia | przyjęte |
| `SAFE` | `safety.md` | zależności, importy, wrogie wejście | 0–1 | przyjęte |
| `DET` | `determinism.md` | powtarzalność wyniku | 1 | przyjęte |
| `API` | `api.md` | repozytorium, kody błędów | 0–1 | przyjęte |

Wymagania następnych etapów (zapytania, rekordy i okna w wykonaniu) dopisujemy na początku etapu, z kryteriów
K1–K11 w [ADR 0002](../docs/adr/0002-readiness-criteria.md).

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic`, `Status: przyjęte` albo `Status: wycofane` (dokładnie te słowa, nic więcej
w wierszu); wiersz dotyczy tabel pod nim, do następnego takiego wiersza. `TestRequirementsCovered` wymaga testu
tylko dla wymagań przyjętych, ale odwołanie `REQ:` do nieistniejącego identyfikatora jest błędem zawsze.
Identyfikator raz przyjęty nie zmienia znaczenia; wymaganie wycofane przechodzi do tabeli `Status: wycofane`
z dopiskiem, co je zastąpiło.

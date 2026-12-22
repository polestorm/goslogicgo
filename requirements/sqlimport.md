# Czytnik skryptów SQL (`sqlimport`)

Źródło: decyzja 153 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| IMP-001 | `Convert` czyta skrypt bazy zapisany dla SQLite, MySQL albo PostgreSQL (`create table`, `alter table`, `create index`), także w postaci, jaką dają `sqlite3 .dump`, `mysqldump` i `pg_dump`, i oddaje tabele w pojęciach schematu slogic: kolumny z typem, kluczem głównym, kluczem obcym, `unique`, `default` i `auto`. |
| IMP-002 | Tekst z `Result.Schema` jest poprawnym plikiem schematu: czyta go pakiet `schema` bez błędów. Ten sam schemat zapisany w trzech smakach SQL daje te same tabele, klucze i powiązania. |
| IMP-003 | Nazwa tabeli i kolumny ze skryptu staje się nazwą slogic (wyrazy wielką literą, same litery i cyfry ASCII, nie od cyfry); nazwa ze skryptu zostaje w polu `Source`. |
| IMP-004 | Czego schemat slogic nie mieści (widoki, wyzwalacze, funkcje, procedury, typy, partycje, tabele tymczasowe, kolumny binarne, warunki `check` z funkcją), czytnik pomija albo upraszcza i mówi o tym w `Result.Notes` z numerem wiersza; polecenia `insert` liczy w `Result.Inserts` i nie wykonuje. |

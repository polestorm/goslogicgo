# Plik schematu

Źródło: [docs/spec.md](../docs/spec.md) rozdział 13 i decyzje 85–87 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SCH-001 | Każdy plik `schema.sql` z `examples/` czyta się bez błędu. |
| SCH-002 | Model oddaje silnik, tabele i kolumny w kolejności pliku, typ z precyzją, `not null`, klucz główny (także złożony, w kolejności klucza), `auto`, `unique`, wartość domyślną, klucz obcy i typ rodzimy po `native`. |
| SCH-003 | Pomyłka daje błąd ze stałym kodem z grupy `schema.`; plik bez `schema for …;` na początku, nieznany silnik, nieznany typ, powtórzona nazwa, drugi klucz, klucz obcy donikąd i `auto` poza całym kluczem `int` to osobne kody. |
| SCH-004 | Błąd w jednej kolumnie nie gubi następnych kolumn, a błąd w jednej tabeli następnych tabel. |
| SCH-005 | Limit błędów działa jak w plikach slogic: 20, zmienialny, z wpisem o przekroczeniu. |
| SCH-006 | Klucz obcy przyjmuje `on delete cascade`, `set null` i `restrict` i oddaje je w modelu; `on update` jest odrzucane, a `set null` na kolumnie, która nie może być pusta, daje `schema.on-delete` (pkt 126). |
| SCH-007 | Plik przyjmuje `check ( … )` przy kolumnie i w tabeli, z prostym warunkiem (porównania kolumn i wartości, `and`, `or`, `not`, `in`, `between`, `is null`), nazwę po `constraint` przed kluczem, `unique`, kluczem obcym i `check` oraz `create [unique] index Nazwa on Tabela (kolumny)`; model oddaje warunki i indeksy, a baza SQLite tworzona ze schematu ich pilnuje. Funkcja, działanie arytmetyczne albo nieznana kolumna w warunku to błąd z kodem (pkt 149). |

# Nazwy i katalog programu

Źródło: [docs/spec.md](../docs/spec.md) rozdziały 2, 9 i 12 oraz decyzje 45, 83, 85, 102, 103, 104 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| NAME-001 | Każdy program z `examples/` przechodzi sprawdzenie katalogu bez uwag. |
| NAME-002 | Tabela, której nie ma w schemacie (`@Tabela`, typ `@Tabela`, tabela w zapytaniu), daje `name.unknown-table`; tak samo tabela albo alias, którego zapytanie nie ma. Brak tabeli daje jeden błąd, bez osobnych błędów dla jej kolumn. |
| NAME-003 | Kolumna, której nie ma żadna tabela zapytania, daje `name.unknown-column`; kolumna bez tabeli obecna w kilku tabelach daje `name.ambiguous-column`. Podzapytanie widzi tabele zapytania, w którym stoi; nazwa nadana przez `as` jest widoczna w `group by`, `having` i `order by`. Kolumny i liczba wartości w `insert` oraz kolumny w `update` należą do tabeli polecenia. |
| NAME-004 | `@Tabela(…)` i `open [Okno](…)` dostają tyle wartości, ile kolumn ma klucz główny (pkt 103); okno bez rekordu tabeli nie przyjmuje klucza (pkt 104). |
| NAME-005 | Okno bez pliku `.sform.xml`, funkcja albo plik wspólny, których nie ma, i wywołanie ze złą liczbą wartości dają błąd ze stałym kodem. |
| NAME-006 | Reguły katalogu programu z pkt 102: `start` wymagane przy więcej niż jednym oknie, `database` wymagane przy pierwszym użyciu tabeli albo zapytania; do tego nieczytelny plik schematu i nazwa w `form` inna niż nazwa pliku. `program "…" version "…";` (pkt 145) daje nazwę i wersję programu; tekst pusty, złożony albo drugi taki wiersz to `program.name`. `runmode browser|window|server;` (pkt 147) mówi, jak program chce być pokazany, a bez tego wiersza jest to `browser`; inne słowo albo drugi taki wiersz to `program.runmode`. Błędy składni plików i schematu są zgłaszane razem z resztą. |
| NAME-007 | Błędy jednego pliku są ułożone według miejsca i ograniczone limitem jak w parserze. |
| NAME-008 | Z czytnikiem formularzy (`Options.Forms`) nazwa `[X]` musi być kontrolką formularza okna albo samym oknem; w pliku bez okna jest błędem (`name.unknown-control`). Bez czytnika zawartość formularzy nie jest sprawdzana. |
| NAME-009 | Blok `on` musi nazywać zdarzenie, które zgłasza kontrolka, rodzaj z `[Kontener].rodzaj` albo samo okno (`name.unknown-event`, `name.unknown-kind`); `grid`, `detail`, `rules in` i `before`/`after … in` wymagają kontrolki z wierszami (`name.not-a-grid`). |
| NAME-010 | Słowo po kropce za kontrolką jest słowem języka albo atrybutem jej rodzaju (`name.unknown-property`); przypisanie do atrybutu wymaga `var` w pliku formularza (`name.not-variable`); nazwa w cudzysłowie i kolumna pola wyboru nie są zgłaszane. |
| NAME-011 | Plik formularza odrzucony przez czytnik daje `program.form-file` z jego powodem. |
| NAME-012 | `login [Okno];` w `app.slogic` nazywa okno logowania: okno musi istnieć (`program.unknown-window`), wiersz stoi raz (`program.login`), a `Loaded.Login` podaje nazwę; w pliku okna wiersz jest nie na miejscu. |
| NAME-014 | Baza stoi w jednym miejscu: program z `connection.ini` pisze `database schema "…";` bez nazwy pliku, program na SQLite nazywa plik i pliku połączenia nie ma; nazwa w obu miejscach, plik połączenia przy schemacie SQLite, `engine` inny niż w schemacie i błąd w pliku dają `program.connection`. Brak pliku połączenia w programie na serwerze nie jest błędem sprawdzenia (pkt 159). |
| NAME-013 | `autosave` w deklaracji `form` jest przyjmowane tylko w oknie rekordu tabeli (`form [X] for @Tabela`); inaczej `name.autosave` (pkt 156). |
| NAME-015 | `formfillfile sdata\|sform;` w `app.slogic` (pkt 160) mówi, gdzie leżą wartości wypełniające formularze programu: w pliku `Okno.sdata.xml` obok formularza (`sdata`, także bez tego wiersza) albo w elemencie `<data>` pliku formularza (`sform`). Inne słowo albo drugi taki wiersz to `program.formfill`; ten sam kod wskazuje plik `Okno.sdata.xml` w programie `sform` i formularz z własnym `<data>` w programie `sdata`. `check.Loaded.FormFill` podaje wartość narzędziom. |

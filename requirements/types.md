# Typy, zmienne i reguły

Źródło: [docs/spec.md](../docs/spec.md) rozdziały 5–11 i 14 oraz decyzje 54, 58, 61, 68, 105, 111, 112, 116, 127,
131, 132 i 133 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| TYPE-001 | Sprawdzanie typów zgłasza tylko to, czego jest pewne: poprawne programy (w tym przykłady) nie dają uwag, a wartość o nieznanym typie (pole bez czytnika formularzy, okno bez bazy) nie daje błędu. |
| TYPE-002 | Tekst i liczba się nie mieszają, a liczba dziesiętna nie wchodzi do miejsca typu `int` (`type.mismatch`, `type.narrowing`); `int` obok `decimal` staje się `decimal`, a `/` zawsze daje `decimal`. Dotyczy przypisań, działań, porównań, argumentów i wyników funkcji, gałęzi `if` i komunikatu `fail`. |
| TYPE-003 | Warunek `if` i `while` jest wartością logiczną (`type.condition`); `let $x = null;` wymaga typu (`type.null-needs-type`). |
| TYPE-004 | Zmienna musi być zadeklarowana w zasięgu, w którym jest użyta, także wewnątrz zapytania (`name.unknown-variable`), i nie może być zadeklarowana dwa razy w jednym bloku (`name.duplicate-variable`). |
| TYPE-005 | Kolumna po kropce musi istnieć: w rekordzie okna, wierszu siatki, wierszu zapytania, wierszu z `@Tabela(…)`, rekordzie wskazanym przez pole wyboru i w oknie nazwanym blokiem `as` (`name.unknown-column`, `name.unknown-control`); słowo języka na wierszu daje `name.unknown-property` z podpowiedzią cudzysłowu. Siatka `detail` wymaga jednego klucza obcego do tabeli okna albo `by` (`name.no-link`). |
| TYPE-006 | Funkcja z typem wyniku kończy każdą drogę przez `return wartość;`, a funkcja bez typu nie oddaje wartości (`type.return`); wszystkie `close wartość;` okna mają ten sam typ (`type.close`), a wynik okna ma ten typ u otwierającego. |
| TYPE-007 | Reguły: jedna na właściwość (`rule.duplicate`), bez polecenia dla tej samej właściwości (`rule.assigned`), bez zależności w kółko (`rule.cycle`), bez zapytania i otwierania okna (`rule.query`). Blok, który zmienił dane, nie czeka potem na wynik okna, także przez funkcję i w pętli (`run.write-before-window`). |
| TYPE-008 | Siatka, której formularz pozwala zmieniać wiersze (`editable`, `insertable`, `deletable` równe `true`), a jej zapytanie łączy tabele albo nie zwraca klucza głównego, daje `grid.read-only` (pkt 119). |
| TYPE-009 | Pole wyboru: `source` wskazujące inną tabelę niż klucz obcy daje `name.source-mismatch`, `source` spoza schematu `name.unknown-table`, a kolumna bez klucza obcego i bez `source` daje `name.no-list` (pkt 117). |
| TYPE-010 | Reguła na wartości pola albo kolumny, którą użytkownik może zmienić, daje `rule.not-readonly` (pkt 58); pole w wyłączonym pojemniku i kolumna `readonly` są w porządku. Pole liczbowe z `decimals="0"` jest typu `int`, z innym `decimals` typu `decimal`. |
| TYPE-011 | Wartość wpisywana przez `insert` i `update` pasuje do typu kolumny według tych samych reguł co przypisanie (`type.mismatch`, `type.narrowing`); tekst wpisywany do kolumny daty sprawdza baza. |
| TYPE-012 | `ask` daje wartość logiczną; w regule daje `rule.query`, a po zmianie danych w tym samym bloku `run.write-before-window`, tak jak czekanie na okno (pkt 146). |
| TYPE-020 | `login klucz as nazwa;` przyjmuje klucz `int` albo `text` i nazwę `text`; wszystkie `login` programu dają klucz tego samego typu i ten typ ma `user.id`; `user.name` to `text`, `user.isEmpty` i `user.isSet` to `bool`; `user.id` w programie bez `login` to `type.no-login`, a `login` albo `logout` w funkcji to `type.logout`. |
| TYPE-021 | `fill` przyjmuje jako cel wiersz, grupę albo panel, albo okno, a jako źródło wiersz. Bez `matching` źródłem jest `sql(select …)` z listą kolumn (bez `*`), każda kolumna ma nazwę i pole w celu o zgodnym typie; inaczej `type.fill` albo `type.mismatch` (pkt 71). |
| TYPE-022 | `div` i `mod` przyjmują tylko liczby całkowite: argument dziesiętny jest błędem typu w kodzie i w `sql( … )` (pkt 175). |
| TYPE-023 | A row cannot be taken by its number: `[Lines][0]`, read or set, also on the result of a query, is `type.row-number`, so the check stops it and not the running program (point 179). |
| TYPE-024 | A grid filled from a variable and `detail … of [Grid]`, which the machine does not run yet, are `grid.not-supported` in the check (point 180). |
| TYPE-025 | `.old` and `.changed` work on a field of the record of the window and on a column of that record; on another field, a variable or a row of a grid they are `name.unknown-property`, and they cannot be set (point 181). |
| TYPE-026 | What the machine cannot run does not pass the check: a window over a query or a variable (`name.no-record`), rows of a grid without a source (`name.not-a-grid`), a loop over rows or controls kept in a variable, a value put into `@Table(key).Name` or `[Lookup].Name`, another record put in place of the record of the window (`type.mismatch`), `.count` and `.value` of a plain value (`name.unknown-property`), the name of the window used as a value or with a property, a column in quotes of a control that points to no record (`type.mismatch`), a property that no control of the form has (`name.unknown-property`) (point 181). |

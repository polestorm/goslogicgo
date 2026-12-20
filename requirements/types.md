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

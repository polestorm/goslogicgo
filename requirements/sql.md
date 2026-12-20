# Zapytania

Źródło: [docs/spec.md](../docs/spec.md) rozdział 12 i decyzje 74, 88, 90, 91, 95 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SQL-001 | Każda konstrukcja z zakresu pierwszej wersji (pkt 74), dodatki własne `.isEmpty` i `.isSet` (pkt 88) oraz funkcje z listy (pkt 90, 91, 95) czytają się bez błędu. |
| SQL-002 | Konstrukcja SQL spoza zakresu daje błąd `sql.out-of-scope` z jej nazwą. |
| SQL-003 | Pomyłka w zapytaniu daje jeden błąd z miejscem w pliku; funkcja spoza listy daje `sql.unknown-function`. |
| SQL-004 | Drzewo zapytania oddaje pierwszeństwo działań, tabele z aliasami, wartości wzięte ze skryptu (`$x`, `$row.Kolumna`, `[Pole]`) i dodatki własne. |
| SQL-005 | `update` i `delete` bez `where` dają błąd `sql.where-required`; `where true` jest przyjmowane (pkt 109). |
| SQL-006 | `insert` bez listy kolumn daje błąd `sql.columns-required`; `exists (select …)` jest przyjmowane (pkt 124). |
| SQL-007 | Nazwa w cudzysłowie (`"Order"`) jest w zapytaniu nazwą tabeli, kolumny albo aliasu, także gdy jest słowem SQL; tekst w cudzysłowie, który nie jest jedną nazwą, daje błąd z podpowiedzią o apostrofach (pkt 131). |

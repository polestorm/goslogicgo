# Składnia

Źródło: [docs/spec.md](../docs/spec.md) i decyzje w [ADR 0001](../docs/adr/0001-scope-and-language.md).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SYN-001 | Każdy plik `.slogic` z `examples/` czyta się bez błędu. |
| SYN-002 | Pomyłka w zapisie daje błąd ze stałym kodem, który nazywa jej rodzaj (np. zmienna bez `$`, tekst w apostrofach poza `sql( … )`, `let` bez wartości). |
| SYN-003 | Jedna błędna instrukcja daje jeden błąd; czytanie rusza dalej od następnej instrukcji (ADR 0002 pkt 4). |
| SYN-004 | Plik, który nie zaczyna się jak plik slogic (`form`, `function`, `database`, `start`), jest odrzucany jednym błędem, niezależnie od długości. |
| SYN-005 | Na plik zgłaszamy najwyżej 20 błędów; liczbę da się zmienić przy wywołaniu; po limicie ostatni wpis mówi, że błędów jest więcej. |
| SYN-006 | Drzewo składni oddaje wiązania okna, nazwy nadane przez `as`, pierwszeństwo działań, wstawki w napisach i zawartość `sql( … )` razem z wartościami wziętymi ze skryptu. |
| SYN-007 | Wielkość liter w słowach języka nie ma znaczenia (ADR 0001 pkt 67). |
| SYN-008 | Po kropce nazwa w cudzysłowie (`$row."Count"`) jest przyjmowana i oznaczona w drzewie jako nazwa danych (pkt 131). |
| SYN-009 | Słowo języka użyte jako nazwa funkcji daje komunikat, który mówi to wprost (pkt 140). |
| SYN-010 | Pytanie `ask "…"` jest wyrażeniem z opcjami `answers yesno\|okcancel`, `yes "…"`, `no "…"` i `skip` w dowolnej kolejności; pytanie i teksty odpowiedzi są tekstami w cudzysłowie, a samo `ask "…";` bez użycia wyniku jest błędem (pkt 146). |
| SYN-011 | W `sql( … )` dwa minusy obok siebie dają błąd `syntax.sql-comment` (komentarzy SQL nie ma, pkt 25) i reszta wiersza nie daje następnych błędów; poza zapytaniem są dwoma minusami. |

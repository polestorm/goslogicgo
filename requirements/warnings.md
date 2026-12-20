# Ostrzeżenia

Źródło: decyzje 67 i 121 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| WARN-001 | Przycisk bez `type`, bez `result` i bez obsługi `click` (także zbiorczej) daje ostrzeżenie `warn.idle-button`. Ostrzeżenie ma `Problem.Warning`, nie liczy się do limitu błędów i nie zmienia kodu wyjścia `slogic check`. |
| WARN-002 | Nazwa tabeli, kolumny, kontrolki, funkcji albo zmiennej napisana inną wielkością liter niż w deklaracji daje ostrzeżenie `warn.spelling` z pisownią z deklaracji. |

# Bezpieczeństwo

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Moduł nie ma zależności poza wydanymi tagami modułów rodziny: `gosformgo`, `gosqldiffgo`, `godecimalgo`; sterowniki baz nie są zależnością modułu (ADR 0002 pkt 2 i 3). |
| SAFE-002 | Pakiety biblioteki nie importują `os`, `net`, `os/exec`, `syscall`, `unsafe`, `plugin` ani cgo (ADR 0002 pkt 6). |
| SAFE-003 | Dowolne wejście kończy się drzewem i listą błędów: bez paniki i bez wyczerpania stosu. Limity są liczone w poziomach zagnieżdżenia i długości ciągu działań, nie w czasie (ADR 0002 pkt 5). |
| SAFE-004 | Program przyjęty przez sprawdzenie nie łamie niezmienników maszyny: zdarzenie kończy się bez błędu, komunikatem dla użytkownika albo błędem z kodem i miejscem w skrypcie, nigdy `run.internal`. |

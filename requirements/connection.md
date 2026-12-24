# Plik połączenia (`connection`)

Źródło: decyzja 159 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CONN-001 | `Parse` czyta `connection.ini`: sekcja `[connection]`, pola `engine`, `host`, `port`, `user`, `pass`, `base`, komentarze od `;` albo `#`, wartość w cudzysłowie zachowuje spacje. Nieznane pole, pole dwa razy, inna sekcja, zły port, `engine` spoza `mysql` i `postgresql` oraz brak `base` to błędy z numerem wiersza. |
| CONN-002 | `Seal` zastępuje jawne hasło zapisem zaszyfrowanym kluczem maszyny (AES-256-GCM) i nie zmienia żadnego innego bajtu pliku; hasła pustego i już zaszyfrowanego nie rusza. `Reveal` oddaje hasło z obu zapisów, a z innym kluczem zgłasza, że hasło trzeba wpisać od nowa. |
| CONN-003 | `tools/slrun` uruchamia program z plikiem połączenia na MySQL i PostgreSQL: przy pierwszym uruchomieniu szyfruje hasło w pliku, zmienna `SLOGIC_DATABASE_PASSWORD` wygrywa z plikiem, hasło nie trafia do komunikatów, w bazie bez żadnej tabeli schematu zakłada tabele i czyta `seed.sql`, a bazę z częścią tabel zgłasza jako błąd, a bez zgody narzędzia (`Program.Servers`) uruchamiane są tylko programy na SQLite. |
| CONN-004 | Klucz maszyny powstaje raz: programy startujące w tej samej chwili dostają ten sam klucz, żaden nie czyta klucza zapisanego w połowie, a w katalogu zostaje tylko plik klucza. |

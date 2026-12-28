# Pakiet dla odbiorcy i uruchamianie u niego (`deploy`)

Źródło: decyzje 169–171 w ADR 0001.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DEP-001 | `slogic build KATALOG` sprawdza program i kopiuje do `dist/<nazwa katalogu>/` tylko pliki programu (`*.slogic`, `*.sform.xml`, `*.sql` poza `migration.sql`); baza, plik połączenia autora, plik zmian bazy, podkatalogi i inne pliki zostają i są wymienione w wyniku. Program z błędami nie daje pakietu. Ponowne budowanie usuwa z pakietu pliki programu, których w źródłach już nie ma, a bazy założonej w pakiecie nie rusza. |
| DEP-002 | Z `-os windows\|macos\|linux` pakiet powstaje w `dist/<system>/` i dostaje plik `slrun` (`slrun.exe` dla Windows) skopiowany z `runners/slrun-<system>-<procesor>` obok narzędzia albo z `-runner`; `-o` wskazuje inny katalog pakietu. Brak pliku dla systemu jest błędem, który nazywa szukaną ścieżkę, a nieznany system jest odrzucany. |
| DEP-003 | `-connection PLIK` kładzie plik w pakiecie jako `connection.ini`; plik z błędem i plik z hasłem zaszyfrowanym kluczem maszyny autora są odrzucane. Pakiet jest sprawdzany tak, jak przeczyta go odbiorca: plik połączenia przy programie z bazą w pliku jest błędem i w pakiecie nie zostaje. Program na serwerze bez `-connection` dostaje uwagę, że plik trzeba napisać u odbiorcy. Budowanie bez `-connection` usuwa z pakietu `connection.ini` z poprzedniego budowania i to wypisuje. |
| DEP-004 | `slrun` bez katalogu uruchamia program z własnego katalogu, a gdy go tam nie ma, szuka programów w podkatalogach (po pliku `app.slogic`, bez ukrytych): jedyny uruchamia od razu, kilka pokazuje jako listę z nazwami z wiersza `program "…"` (bez niej nazwa katalogu), w kolejności katalogów. Wybrany program startuje tylko na żądanie POST z własnej strony listy. |
| DEP-005 | Program pokazywany na tej samej maszynie, uruchomiony bez `-addr`, bierze przy zajętym porcie jeden z następnych; adres podany wprost i adres serwera są dokładne. |
| DEP-006 | `go run ./release` w `tools/slrun` buduje pliki `slrun-<system>-<procesor>` (z `.exe` dla Windows) dla podanych celów, domyślnie `windows-amd64`, `macos-arm64`, `linux-amd64`, i zapisuje ich sumy w `SHA256SUMS` w kolejności nazw; nieznany cel zatrzymuje pracę, zanim cokolwiek powstanie. |
| DEP-007 | Ciasteczko sesji ma znacznik `Secure`, gdy przeglądarka rozmawia po HTTPS: wprost albo przez serwer pośredniczący, który ustawił `X-Forwarded-Proto: https`; po zwykłym HTTP go nie ma, żeby program na własnej maszynie działał. `HttpOnly` jest zawsze. |
| DEP-009 | Obok plików uruchamiających leży `LICENSES.txt` z tekstami licencji i not Go oraz wszystkich modułów, które są w tych plikach, każdy tekst raz. Pisze go `release` i `slogic build`, gdy sam kompiluje; pakiet z plikiem uruchamiającym dostaje go także, a gdy obok pliku go nie ma, `slogic build` to mówi. |
| DEP-008 | Ciasteczko sesji ma nazwę własną dla programu (`slogic-session-<klucz katalogu>`), więc programy osiągane pod jedną nazwą hosta, także na różnych portach, nie zastępują sobie sesji; magazyn sesji bez klucza zachowuje nazwę `slogic-session`. |

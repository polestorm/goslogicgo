# Wykonanie

Źródło: [docs/spec.md](../docs/spec.md) rozdziały 4–8 i 14, decyzje 68, 113, 115, 120 i 128 w ADR 0001, K7
w [ADR 0002](../docs/adr/0002-readiness-criteria.md).

Status: przyjęte

| Id | Wymaganie |
|---|---|
| RUN-001 | Rachunek dziesiętny jest dokładny; `/` daje 10 miejsc po przecinku, a zaokrąglenie przenosi połówkę od zera (pkt 113). |
| RUN-002 | Wyrażenia dają wynik ze specyfikacji: działania na liczbach całkowitych i dziesiętnych, teksty z `{…}`, porównania, `and`, `or`, `not`, `??`, `if` jako wyrażenie, funkcje wbudowane i funkcje skryptu, także z pliku wspólnego. Daty: `addMonths` i `addYears` dają ostatni dzień krótszego miesiąca (pkt 120). |
| RUN-003 | Pusta wartość: rachunek z pustym daje puste, `<` i `>` dają fałsz, puste równa się tylko pustemu, w warunku liczy się jak fałsz (pkt 68 i 115); pusty tekst z pola jest wartością pustą. |
| RUN-004 | Polecenia: `let`, przypisanie do zmiennej, pola i właściwości, `if`, `while`, `for` po kontrolkach pojemnika razem z zagnieżdżonymi (pkt 128), `return`, `close` z wartością; zmienna okna żyje między zdarzeniami, a nadawca zdarzenia zbiorczego jest kontrolką. `Listens` podaje zdarzenia, których program słucha. |
| RUN-005 | Reguły okna liczą się po każdym zdarzeniu i przy otwarciu, w kolejności zależności, bez względu na kolejność zapisu; program słucha `change` każdego pola, które reguła czyta. |
| RUN-006 | `fail` daje komunikat dla użytkownika z nazwą pola albo bez niej; błąd wykonania ma stały kod `run.*`, plik i miejsce w źródle. |
| RUN-007 | Limit kroków, głębokości wywołań, długości tekstu i liczby jest liczony, nie mierzony zegarem: ten sam program zatrzymuje się w tym samym miejscu w każdym przebiegu, a okno działa dalej (K7). Maszyna nie czyta zegara: datę dla `today()` dostaje z zewnątrz. |
| RUN-008 | Przykład `calculator` działa jako program sform: okno otwiera się z wartościami policzonymi przez reguły. |
| RUN-009 | Zapytania: `sql( … )` jako wartość (jedna kolumna daje wartość, kilka daje wiersz), `insert`, `update`, `delete`, pętla po wierszach zapytania, `@Tabela(klucz)`. Wartości wracają w typach kolumn ze schematu. Zdarzenie ma jedną transakcję: zatwierdzaną po udanym zdarzeniu, cofaną po `fail` i po błędzie. |
| RUN-010 | Rekord okna (`form [X] for @T as $record`): wczytanie po kluczu, nowy rekord z blokiem `after new`, `$record.Kolumna` czytana z pola albo z rekordu, czynności `save` i `delete` z blokami `before` i `after`, klucz nadany przez bazę dostępny w `after save`. |
| RUN-011 | Siatka związana z tabelą albo zapytaniem oddaje stronę wierszy posortowaną i przefiltrowaną według żądania oraz liczbę wszystkich wierszy; zdarzenie wiersza dostaje wiersz, także kolumny, których siatka nie pokazuje. |
| RUN-012 | Funkcje pliku wspólnego mogą pytać bazę i ją zmieniać; rachunek na datach i liczbach całkowitych daje w przykładzie `holidays` poprawne daty Wielkanocy. |
| RUN-013 | `new [Okno]` i `open [Okno](klucz)`: użyte jako wartość czekają na zamknięcie okna i oddają jego wynik, użyte jako polecenie nie czekają; blok `as $w { … }` ustawia pola otwieranego okna przed pokazaniem. |
| RUN-014 | Pole wyboru: w skrypcie jest kluczem wskazanego rekordu, okno dostaje rekord z wartościami listy; listę daje tabela klucza obcego kolumny o nazwie pola; `[Pole].Kolumna` czyta kolumnę wskazanego rekordu, także w regule; wyszukiwanie po tekście w kolumnach tekstowych listy. |
| RUN-015 | `sha256(tekst)` oddaje skrót SHA-256 tekstu w UTF-8 jako 64 małe cyfry szesnastkowe (wektory z FIPS 180-4), a `md5(tekst)` skrót MD5 jako 32 cyfry (wektory z RFC 1321); `fail` bez pola daje komunikat dla całego okna i cofa zmiany zdarzenia. |
| RUN-016 | Polecenie `open [X](…);` i `new [X];` czeka na zamknięcie okna; kod po nim biegnie po powrocie (pkt 134). |
| RUN-017 | Puste pole tekstowe wpisane w zapytaniu wprost jest pustym tekstem, puste pole zaznaczenia fałszem; wartość zapisywana wprost w kolumnie przez `insert` albo `update` trafia do bazy jak przy `save`: pusta jako `NULL`, a w kolumnie tekstowej `not null` jako pusty tekst (pkt 135). |
| RUN-018 | Reguła z zapytaniem przelicza się po każdym zdarzeniu okna, także po powrocie z okna, na które blok czekał (pkt 136). |
| RUN-019 | `date(rok, miesiąc, dzień)` oddaje datę, a dla dnia, którego nie ma, zatrzymuje się z `run.overflow`; `weekday(d)` oddaje 1 dla poniedziałku i 7 dla niedzieli (pkt 137). |
| RUN-020 | Kolumna wyliczana w zapytaniu wraca w typie, który wyprowadziło sprawdzenie programu (pkt 138). |
| RUN-021 | Reguła liczy się od nowa tylko wtedy, gdy mogło zmienić się to, co czyta: właściwość kontrolki ma inną wartość niż przy ostatnim przeliczeniu, a dla reguły czytającej bazę także po zapisie do bazy i po powrocie z okna, na które blok czekał. Reguły liczą się w porządku zależności, jednym przebiegiem. Reguła, która czyta zmienną, rekord okna albo woła funkcję programu, liczy się po każdym zdarzeniu. |
| RUN-022 | `save` i `delete` czytają rekord ponownie w transakcji zdarzenia i porównują go z wczytanym: różnica zatrzymuje zdarzenie komunikatem `run.conflict` z nazwami zmienionych pól i niczego nie zapisuje; rekord usunięty przez kogoś innego zatrzymuje `save` z `run.record-gone`, a `delete` kończy jak udane (pkt 142). |
| RUN-023 | `passwordHash(hasło)` oddaje zapis `pbkdf2-sha256$iteracje$sól$klucz` (PBKDF2-HMAC-SHA-256, wektor z RFC 7914 §11) z solą od programu uruchamiającego; `passwordVerify(hasło, zapis)` odpowiada tak albo nie, także dla pustych wartości i zapisu w złej postaci; koszt liczenia idzie w limit kroków (pkt 143). |
| RUN-024 | Wiersze siatki `detail` czekają w oknie: nowy, zmieniony i usunięty wiersz trafiają do bazy dopiero przy `save`, po rekordzie okna i z jego kluczem, w jednej transakcji; odmowa w `before save` i „Anuluj” nie zostawiają śladu (pkt 46, 144). |
| RUN-025 | Reguła wiersza (`rules in [Siatka] as $row`) liczy kolumnę przy pokazaniu strony i po zmianie komórki, także przez funkcję programu; zmienioną komórkę maszyna wpisuje w okno (pkt 77, 144). |
| RUN-026 | `on change in [Siatka] as $row` dostaje wiersz w edycji; przypisanie do kolumny i `fill $row from sql( … )` zmieniają komórki; kolumna wyboru jest kluczem, a pusta komórka jest wartością pustą (pkt 144). |
| RUN-027 | Siatka związana wprost z tabelą zapisuje zatwierdzony wiersz od razu: nowy dostaje wartości domyślne ze schematu i klucz z bazy, zmiana idzie jako `update` zmienionych kolumn, a `before delete in [Siatka]` może odmówić usunięcia (pkt 144). |
| RUN-028 | Narzędzie uruchomione z `-watch` czyta program od nowa po zmianie pliku `.slogic`, `.sform.xml` albo `.sql` i podaje go pod tym samym adresem; program z błędami nie zastępuje działającego, a plik spoza programu niczego nie zmienia. W tym trybie narzędzie zbudowane od nowa w tym samym miejscu samo uruchamia swoją nową wersję pod tym samym adresem (sprawdzane ręcznie, wpis w `docs/testing.md`). |
| RUN-029 | Narzędzie uruchomione z `-debug` włącza dziennik debugowania: okno z elementem `<debug>` dostaje jeden wiersz na każde zdarzenie (godzina z milisekundami, `[Element]`, zdarzenie, argumenty, wartość pola po zmianie, wynik odmowy), a okno startowe zaczyna od opisu programu (katalog, pliki z rozmiarem i datą). Bez `-debug` dziennika nie ma. |
| RUN-030 | `ask` przekazuje oknu pytanie z wypełnionymi wstawkami, parę odpowiedzi i własne teksty, a jego wynik jest odpowiedzią okna; ze `skip` daje klucz zgody złożony z nazwy okna i tekstu pytania ze skryptu, bez wstawionych wartości (pkt 146). |
| RUN-031 | `login` podaje gospodarzowi klucz i nazwę osoby (pusty klucz to `run.login`), `user.id`, `user.name`, `user.isEmpty` i `user.isSet` czytają je od gospodarza, `login` i `logout` zapisują zmiany bloku i kończą go bez zamykania okna przez maszynę (program od początku zaczyna gospodarz); gospodarz, który nie zna osób, daje `run.not-supported`. |
| RUN-032 | `fill` z celem `[Grupa]` albo `[Okno]` wpisuje kolumny wiersza źródłowego w pola o tych samych nazwach wewnątrz celu; kolumn bez pola nie rusza, a gdy zapytanie nie znalazło wiersza, nie robi nic. Klucza głównego celu (rekordu okna, wiersza siatki) nie nadpisuje (pkt 71). |

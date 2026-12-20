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

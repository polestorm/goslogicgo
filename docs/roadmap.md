# Plan

Etapy według kolejności prac z ADR 0001. Szacunków godzin jeszcze nie ma: podamy je po etapie 1, gdy będzie
z czym porównać.

| Etap | Zakres | Stan |
|---|---|---|
| 0 | repozytorium według reguł rodziny: `requirements/` z testem pokrycia, szkielet `docs/`, CI | wykonany 2026-12-20 |
| 1 | pakiet `syntax`: lekser i parser plików `.slogic`, kody błędów, polecenie `slogic check`; przykłady z `examples/` czytają się bez błędu | wykonany 2026-12-20 |
| 2 | plik schematu (pakiet `schema`) i parser zawartości `sql( … )` w zakresie ADR 0001 pkt 74 (w pakiecie `syntax`); `slogic check` przyjmuje też pliki `.sql` | wykonany 2026-12-20 |
| 2a | pakiet `check`: nazwy z bazy sprawdzone ze schematem (tabele i kolumny w zapytaniach, `@Tabela`, liczba wartości klucza), okna, funkcje, reguły katalogu programu z pkt 102; `slogic check KATALOG` | wykonany 2026-12-20 |
| 3a | pakiet `form` (model formularza bez biblioteki formularzy), wiązanie `sformbind` za znacznikiem `sform`, sprawdzenie nazw kontrolek, zdarzeń, rodzajów, właściwości i `var` | wykonany 2026-12-20 |
| 3b | typy: wyrażenia, przypisania, warunki, zmienne i ich zasięg, kolumny po kropce (rekord, wiersz siatki i zapytania, pole wyboru, okno w bloku `as`), wynik funkcji i okna, reguły (jedna na właściwość, bez cykli i zapytań), kolejność zmian danych i okien (pkt 133) | wykonany 2026-12-20 |
| 3c | atrybuty formularza i ostrzeżenia: siatka edytowalna nad zapytaniem (pkt 119), lista pola wyboru (pkt 117), reguła na polu do odczytu (pkt 58), typ pola liczbowego z `decimals`; ostrzeżenia o przycisku bez obsługi (pkt 121) i o pisowni nazw (pkt 67) | wykonany 2026-12-20 |
| 3d | typy wartości w `insert` i `update` | wykonany 2026-12-20 |
| 4a | maszyna (pakiet `run`): rachunek dziesiętny, wyrażenia, polecenia, funkcje, reguły okna, `fail`, `close`, limity kroków i pamięci (ADR 0002 pkt 5); wiązanie z sform jako program bez struktury Go (ADR 0047 sform, kroki 1 i 2); polecenie `slogic run KATALOG`; przykład `calculator` działa w przeglądarce | wykonany 2026-12-20 |
| 4b | pakiet `sqltext`: zamiana `sql( … )` na tekst zapytania SQLite, MySQL i PostgreSQL z wartościami jako parametrami; tekst dla SQLite sprawdzony na lokalnej bazie, dla MySQL i PostgreSQL jeszcze nie | wykonany 2026-12-20 (bez przebiegu na MySQL i PostgreSQL) |
| 4b2 | baza w maszynie: `run.Database`, pakiet `sqldb` nad `database/sql`, transakcja na zdarzenie, zapytania i pętla po wierszach, rekord okna, `save` i `delete` z `before` i `after`; siatki tylko do odczytu, `new` i `open` z blokiem `as` i z wynikiem okna; narzędzie `tools/demo` ze sterownikiem SQLite; pole wyboru z klucza obcego; przykłady `contacts`, `holidays`, `issues`, `products` działają w przeglądarce | wykonany 2026-12-20 (tylko SQLite) |
| 4c | edycja wierszy siatki (pkt 144): bufor `detail` zapisywany przy `save`, siatka tabeli zapisywana od razu, reguły wiersza, pole wyboru w kolumnie siatki, `fill` wiersza, pętla po wierszach siatki, `.count`; przykłady `shop`, `orders`, `invoices` w przeglądarce | 2026-12-20 |
| 4d | zostaje: `first`/`prior`/`next`/`last`, `.old`/`.changed`, `fill` okna, pole wyboru z `source` bez klucza obcego, przeliczenie wierszy po zmianie pola okna, filtr kolumn w siatce `detail`; przebieg na żywym MySQL i PostgreSQL | — |
| 5 | v0.1.0 (ADR 0002 pkt 8): przejście na wydany tag `gosformgo` bez znacznika `sform`, fuzzery zapytań, sprawdzania i maszyny, kampania na stacjach (K6), `TestDeterministic` (K9), CI, README; potem tagi `tools/slrun` i `libraries` oraz źródła z tagu w `slogic compile` | — |
| 6 | reszta K1–K11 (K1, K2, K4, K5, K8, K10, K11) przed wdrożeniem QMS u klienta | — |
| — | edytor projektu: prototyp powstał tu jako `tools/studio` i 2026-12-21 przeszedł do własnego repozytorium `gostudiogo` | przeniesione |

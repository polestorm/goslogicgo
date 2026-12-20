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
| 3c | to, czego 3b nie obejmuje: ostrzeżenia (przycisk bez obsługi, pisownia nazw, pusta wartość w warunku), typy wartości w `insert` i `update`, edytowalność siatki z zapytaniem (pkt 119), pole z regułą na wartości tylko do odczytu (pkt 58), zgodność `source` z kluczem obcym (pkt 117) | — |
| 4 | wykonanie: zdarzenia, czynności, transakcja na uruchomienie, limity kroków i pamięci (ADR 0002 pkt 5); wymaga ustalenia z sform wejścia dla programu bez struktury Go | — |
| 5 | fuzzing na stacjach, pomiar K8, pierwsze wydanie z podpisanym tagiem | — |

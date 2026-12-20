# 0002 Kryteria gotowości

Status: **propozycja** · 2026-12-20. Tabela kryteriów jest propozycją Claude'a **[P]** i czeka na decyzję Michała;
progi liczbowe są wstępne. Decyzje towarzyszące mają własne oznaczenia.

## Kontekst

Język jest opisany w [`../spec.md`](../spec.md) i sprawdzony na papierze przykładami w `examples/`. Zanim
powstanie kod, trzeba ustalić, po czym poznamy, że wersja 0.1.0 jest gotowa. Wzór tabeli: `gozipgo`. slogic nie
ma kompilatora odniesienia (ADR 0001 pkt 13), więc poprawność opiera się na specyfikacji, przykładach
i porównaniu wyników z bazami uruchamianymi jako czarne skrzynki.

## Kryteria

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | Inwentarz języka: każda reguła specyfikacji ma wymaganie i test, w tym test odrzucenia; nic nie jest przyjmowane po cichu | `TestSpecInventory` | I |
| K2 | Diagnostyka: każdy błąd i każde ostrzeżenie z rozdziału 15 specyfikacji ma stały kod, test z dokładnym miejscem w pliku i komunikat po angielsku; kompilator zgłasza najwyżej 20 błędów na plik (limit do zmiany przy kompilacji), po jednym na instrukcję, a plik, który nie zaczyna się jak slogic, odrzuca jednym komunikatem | `TestDiagnostics`, `TestErrorLimit`, `TestForeignFile` | R |
| K3 | Przykłady: wszystkie programy z `examples/` kompilują się bez błędów i bez ostrzeżeń; każdy ma scenariusz (zdarzenia → oczekiwany stan okna i bazy), który przechodzi | `TestExamples` | R |
| K4 | Zgodność silników: każda konstrukcja SQL z zakresu i każda funkcja wbudowana daje ten sam wynik w slogic, SQLite, MariaDB i PostgreSQL; każda różnica jest opisana w `docs/differences.md` | `tools/compare` (osobny moduł, bazy jako czarne skrzynki) | R |
| K5 | Każde wymaganie z `requirements/` ma test; publiczne API zgodne z zapisanym wzorcem | `TestRequirementsCovered`, `TestAPISnapshot` | R |
| K6 | Fuzzing ≥ 24 h rdzenia na każdy fuzzer bez paniki; program przyjęty przez kompilator nie narusza niezmienników maszyny | `FuzzParse`, `FuzzSQL`, `FuzzCompile`, `FuzzRun` | I |
| K7 | Bezpieczeństwo: limit kroków i pamięci na jedno uruchomienie; wrogi skrypt zatrzymany w < 1 s; wartość ze skryptu nigdy nie trafia do tekstu zapytania, tylko do parametrów; jądro nie importuje `os` ani `net` | `TestLimits`, `TestNoSplicedValues`, `TestNoIOImports` | I |
| K8 | Wydajność: obsługa zdarzenia bez zapytań < 1 ms; kompilacja programu wielkości `examples/invoices` < 100 ms; pamięć okna zmierzona i zapisana | `tools/bench` | E |
| K9 | Powtarzalność: ten sam skrypt i schemat dają ten sam wynik kompilacji i ten sam tekst zapytań w 10 przebiegach i na każdym systemie z CI | `TestDeterministic`, `TestGolden` | D |
| K10 | Konsument: przykład `invoices` działa od początku do końca w przeglądarce na wydanym, podpisanym tagu `gosformgo`, na każdym z trzech silników | scenariusz w `tools/e2e` | O |
| K11 | Pakiet dowodów: wymagania → testy → wynik ostatniego przebiegu, tabela K1–K11 ze źródłem każdej liczby | `tools/evidence` | R |

## Decyzje towarzyszące

1. **[P] Bez tabeli porównania z konkurencją.** Nie ma podobnego języka w Go, z którym pomiar czasu albo rozmiaru
   miałby sens; README pokazuje różnice wobec innych podejść tabelą cech bez liczb (reguła wspólna z 2026-12-07).
2. **[U] Sterowniki baz nie są zależnością modułu** (Michał, 2026-12-20). Jądro i wiązanie bazy używają `database/sql` z biblioteki
   standardowej; sterownik wybiera i dołącza program, który slogic uruchamia. Sterowniki potrzebne do testów
   porównujących leżą w osobnych modułach w `tools/`. Dzięki temu moduł główny zależy tylko od `gosformgo`.
3. **[P] Zależność od `gosformgo`** dopiero od jego wydanego, podpisanego tagu; do tego czasu praca lokalna przez
   `go.work`, a K10 czeka na wydanie sform.

4. **[U] Liczba zgłaszanych błędów jest ograniczona** (Michał, 2026-12-20, po pytaniu, co kompilator zrobi
   z długim plikiem w Pascalu, C++ albo XML). Domyślnie najwyżej 20 błędów na plik, potem komunikat „za dużo
   błędów, pokazano pierwsze 20”; limit można podać przy kompilacji (np. 2 albo 100). Po błędzie kompilator
   pomija resztę instrukcji i wznawia od następnego średnika albo klamry, więc jeden błąd nie daje kaskady.
   Plik, który nie zaczyna się od `form [Nazwa] …;` ani od deklaracji funkcji, dostaje jeden błąd „to nie
   wygląda na plik slogic” i nie jest czytany dalej. Ostrzeżeń limit nie dotyczy. Czas kompilacji jest
   ograniczony także dla bezsensownego wejścia (K7).

## Konsekwencje

- K4 wymaga działających baz MariaDB i PostgreSQL w CI (usługi kontenerowe) i lokalnie; SQLite wystarcza do
  większości testów.
- K10 zależy od tego, czy sform da wejście dla programu, który nie jest strukturą Go (ADR 0001 pkt 99).

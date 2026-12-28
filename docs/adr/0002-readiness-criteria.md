# 0002 Kryteria gotowości

Status: **przyjęta** · 2026-12-20. Tabelę kryteriów zaproponował Claude, a Michał przyjął ją po poprawkach K2, K7
i K8 (decyzje 4, 5 i 7 niżej).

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
| K7 | Bezpieczeństwo: limit kroków i pamięci na jedno uruchomienie jest liczony, nigdy mierzony zegarem, więc skrypt zatrzymuje się w tym samym miejscu na każdej maszynie; wartość ze skryptu nigdy nie trafia do tekstu zapytania, tylko do parametrów; skrypt nie ma dostępu do plików ani sieci, jego jedynym wyjściem na świat są formularz i baza | `TestLimits`, `TestNoSplicedValues`, `TestNoIOImports` | I, D |
| K8 | Wydajność: czas obsługi zdarzenia bez zapytań, czas kompilacji przykładu `invoices`, czas dojścia do limitu kroków i pamięć jednego okna są zmierzone na nazwanej maszynie odniesienia i zapisane z datą i commitem; obsługa zdarzenia bez zapytań ≤ 50 ms; pozostałe progi po pierwszym pomiarze, a pogorszenie o więcej niż dwa razy wobec zapisanego wyniku zatrzymuje wydanie | `tools/bench` | E |
| K9 | Powtarzalność: ten sam skrypt i schemat dają ten sam wynik kompilacji i ten sam tekst zapytań w 10 przebiegach i na każdym systemie z CI | `TestDeterministic`, `TestGolden` | D |
| K10 | Konsument: przykład `invoices` działa od początku do końca w przeglądarce na wydanym, podpisanym tagu `gosformgo`, na każdym z trzech silników | scenariusz w `tools/e2e` | O |
| K11 | Pakiet dowodów: wymagania → testy → wynik ostatniego przebiegu, tabela K1–K11 ze źródłem każdej liczby | `tools/evidence` | R |

## Decyzje towarzyszące

1. **[U] Bez tabeli porównania z konkurencją** (Michał, 2026-12-20). Nie ma podobnego języka w Go, z którym pomiar czasu albo rozmiaru
   miałby sens; README pokazuje różnice wobec innych podejść tabelą cech bez liczb (reguła wspólna z 2026-12-07).
2. **[U] Sterowniki baz nie są zależnością modułu** (Michał, 2026-12-20). Jądro i wiązanie bazy używają `database/sql` z biblioteki
   standardowej; sterownik wybiera i dołącza program, który slogic uruchamia. Sterowniki potrzebne do testów
   porównujących leżą w osobnych modułach w `tools/`. Dzięki temu moduł główny zależy tylko od `gosformgo`. Od 2026-12-23 także od `gosqldiffgo`
   (wydany tag rodziny, ADR 0001 pkt 163).
3. **[U] Zależność od `gosformgo`** (Michał, 2026-12-20) dopiero od jego wydanego, podpisanego tagu; do tego czasu praca lokalna przez
   `go.work`, a K10 czeka na wydanie sform.

4. **[U] Liczba zgłaszanych błędów jest ograniczona** (Michał, 2026-12-20, po pytaniu, co kompilator zrobi
   z długim plikiem w Pascalu, C++ albo XML). Domyślnie najwyżej 20 błędów na plik, potem komunikat „za dużo
   błędów, pokazano pierwsze 20”; limit można podać przy kompilacji (np. 2 albo 100). Po błędzie kompilator
   pomija resztę instrukcji i wznawia od następnego średnika albo klamry, więc jeden błąd nie daje kaskady.
   Plik, który nie zaczyna się od `form [Nazwa] …;` ani od deklaracji funkcji, dostaje jeden błąd „to nie
   wygląda na plik slogic” i nie jest czytany dalej. Ostrzeżeń limit nie dotyczy. Czas kompilacji jest
   ograniczony także dla bezsensownego wejścia (K7).

5. **[U] Żadne zachowanie programu nie zależy od zegara** (Michał, 2026-12-20: „limitowanie czasem nie da
   determinizmu, bo zegary chodzą różnie w różnych komputerach”). Maszyna liczy wykonane kroki i zajętą pamięć;
   po przekroczeniu limitu zatrzymuje uruchomienie stałym błędem i cofa transakcję. Nieskończona pętla kończy
   się na każdym komputerze po tej samej liczbie kroków. Czas jest tylko pomiarem (K8), nigdy warunkiem.
   Wyjątek poza naszą kontrolą: czas, który zapytanie spędza w bazie, ogranicza baza albo sterownik; skrypt
   dostaje wtedy zwykły błąd zapytania.
6. **Co znaczy `TestNoIOImports`.** Pakiety jądra (kompilator i maszyna) nie mogą importować pakietów Go `os`
   (pliki, procesy, zmienne środowiska) ani `net` (sieć). Test sprawdza to mechanicznie i jest dowodem, że
   skrypt nie ma jak sięgnąć do plików ani sieci inaczej niż przez wiązania formularza i bazy (ADR 0001
   pkt 12). Wzór: `gozipgo`.

7. **[U] K8 jest bezpiecznikiem dla wydania, nie celem optymalizacji i nie częścią działania programu**
   (Michał, 2026-12-20). Pomiar robimy my, przed wydaniem, na maszynie odniesienia; służy do wykrycia, że coś
   się zepsuło (okno reaguje z odczuwalnym opóźnieniem, zmiana w kompilatorze spowolniła wszystko), i do
   poprawienia tego przed wydaniem. Na to, co program robi u użytkownika, pomiar nie wpływa: na wolniejszym
   komputerze program działa wolniej, ale daje ten sam wynik. Determinizm zapewniają K7 i K9, nie K8.
   Próg 50 ms to granica, poniżej której reakcję odbiera się jako natychmiastową; liczby bez pomiaru
   (wcześniejsze 1 ms i 100 ms) usunięte.

8. **[U] Wczesne v0.1.0, a pełne K1–K11 przed wdrożeniem QMS u klienta** (Michał, 2026-12-28: „A”). Do v0.1.0 potrzebne są:
   fuzzing (K6), bezpieczeństwo (K7), powtarzalność (K9) i działające CI na trzech systemach. Pozostałe kryteria obowiązują dalej,
   ale jako warunek wdrożenia QMS.Studio u klienta, a nie pierwszego tagu; README wydania mówi, czego brakuje. Powód: QMS potrzebuje
   dokładnych wersji już przy budowie, a zapewne wymusi zmiany języka, więc spis reguł i pakiet dowodów trzeba by robić dwa razy.
   **CI** jest wyłączone (ustawienie na GitHubie), dopóki repozytoria są prywatne; włączamy je przy upublicznieniu, a tag
   powstaje po jego przejściu. Upubliczniamy sform i slogic po uzupełnieniu README (bez porównań: to biblioteki
   specjalistyczne), sprawdzeniu licencji Apache 2.0 i po fuzzingu (Michał, 2026-12-28).
   Odrzucone: komplet kryteriów przed pierwszym wydaniem. K10 (przykład na wydanym `gosformgo`) wymaga jego tagu, który
   i tak powstaje wcześniej.

## Konsekwencje

- K4 wymaga działających baz MariaDB i PostgreSQL w CI (usługi kontenerowe) i lokalnie; SQLite wystarcza do
  większości testów.
- K10 zależy od tego, czy sform da wejście dla programu, który nie jest strukturą Go (ADR 0001 pkt 99).

# Testy i pomiary

Każda własność, którą obiecujemy, ma test uruchamialny z czystego klonu.

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| wymagania | `requirements/*.md`, `TestRequirementsCovered` | każde przyjęte wymaganie ma test; każde `REQ:` wskazuje istniejące wymaganie |
| układ repozytorium | `TestRootFiles`, `TestGoVersion` | pliki katalogu głównego, szkielet `docs/`, `go 1.26`, wersje Go w CI |
| zależności | `TestDependencies`, `TestImports` | brak zależności; biblioteka bez `os`, sieci, procesów, `unsafe` |
| kody błędów | `TestErrorCodesDocumented` | kody w `syntax/errors.go` i w `docs/errors.md` są te same |
| przykłady | `syntax`: `TestExamples` | wszystkie pliki `examples/*/*.slogic` czytają się bez błędu |
| błędy składni | `syntax`: `TestErrors`, `TestForeignFile`, `TestErrorLimit`, `TestPositions` | rodzaj błędu, jeden błąd na instrukcję, obcy plik, limit, wiersz i kolumna |
| drzewo | `syntax`: `TestTree`, `TestKeywordCase` | wiązania, `as`, pierwszeństwo działań, wstawki, zapytania |
| wrogie wejście | `syntax`: `TestHostile`, `TestTruncated`, `FuzzParse` | głębokie zagnieżdżenie, urwane pliki, dowolne bajty |

Przykładów nie sprawdza jeszcze nic poza składnią: nazwy kontrolek, tabel i typy czekają na etap 3.

## Pomiary

| Data | Stan kodu | Co | Wynik | Jak |
|---|---|---|---|---|
| 2026-12-20 | drzewo robocze na `abd2b92` (parser przed pierwszym commitem) | `TestExamples` | 16 plików `.slogic` z `examples/` (stan z tego dnia przed dodaniem `calculator/`), 0 błędów | `go test ./syntax/ -run TestExamples -v` |
| 2026-12-20 | jak wyżej | krótkie sprawdzenie `FuzzParse` (nie kampania) | 60 s, 2 procesy, 5 841 804 wykonania, 0 błędów | MacBook Air M4, go1.26.6, `go test ./syntax/ -run xxx -fuzz FuzzParse -fuzztime 60s -parallel 2` |

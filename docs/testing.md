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
| zapytania | `syntax`: `TestSQLScope`, `TestSQLErrors`, `TestSQLTree`, `TestSQLHostile` | zakres SQL, konstrukcje spoza zakresu z nazwą, drzewo zapytania, głębokie zagnieżdżenie |
| plik schematu | `schema`: `TestExamples`, `TestModel`, `TestErrors`, `TestErrorLimit`, `TestTruncated`, `FuzzParse` | schematy z przykładów, model, kody błędów, limit, urwane pliki |
| katalog programu | `check`: `TestExamples`, `TestNames`, `TestProgramRules`, `TestLimitAndOrder` | przykłady jako całe programy, nazwy z bazy, okna, funkcje, reguły `app.slogic`, kolejność i limit błędów |
| kontrolki | `check`: `TestControls` | nazwy kontrolek, zdarzenia, rodzaje, właściwości i `var` na formularzu zbudowanym w teście, bez biblioteki formularzy |
| typy | `check`: `TestTypesAccepted`, `TestTypes` | poprawne programy bez uwag; pomyłki w typach, zmiennych, kolumnach po kropce, funkcjach, oknach i regułach z kodami |
| atrybuty formularza i ostrzeżenia | `check`: `TestFormAttributes`, `TestControls` | siatka edytowalna nad zapytaniem, lista pola wyboru, reguła na polu do odczytu, typ pola liczbowego; ostrzeżenia o przycisku bez obsługi i o pisowni nazw |
| wiązanie sform | `sformbind`: `TestExamples`, `TestModel` (tylko z `-tags sform`) | przykłady z prawdziwymi plikami sform, model formularza |
| wrogie wejście | `syntax`: `TestHostile`, `TestTruncated`, `FuzzParse` | głębokie zagnieżdżenie, urwane pliki, dowolne bajty |

Przykłady są sprawdzane jako całe programy: składnia, nazwy tabel i kolumn, okna i funkcje, a z wiązaniem sform
także nazwy kontrolek, zdarzenia i właściwości, oraz typy. Sprawdzanie typów zgłasza tylko to, czego jest pewne:
wartość o nieznanym typie nie daje błędu.

### Sprawdzenie z sform przed jego wydaniem

Moduł nie ma jeszcze zależności od `gosformgo` (ADR 0002 pkt 3: dopiero od wydanego, podpisanego tagu). Pakiet
`sformbind` i jego użycie w `cmd/slogic` są więc za znacznikiem budowania `sform` i wymagają lokalnej przestrzeni
roboczej Go z oboma repozytoriami obok siebie. Plik `.work/go.work` (poza gitem):

```
go 1.26

use (
	..
	../../gosformgo
)
```

```
GOWORK=$PWD/.work/go.work go test -tags sform ./...
GOWORK=$PWD/.work/go.work go run -tags sform ./cmd/slogic check examples/invoices
```

Bez znacznika `slogic check` nie czyta zawartości formularzy, a CI nie uruchamia testów `sformbind`. Po wydaniu
`gosformgo` znacznik znika, a `go.mod` dostaje zależność.

## Pomiary

| Data | Stan kodu | Co | Wynik | Jak |
|---|---|---|---|---|
| 2026-12-20 | drzewo robocze na `abd2b92` (parser przed pierwszym commitem) | `TestExamples` | 16 plików `.slogic` z `examples/` (stan z tego dnia przed dodaniem `calculator/`), 0 błędów | `go test ./syntax/ -run TestExamples -v` |
| 2026-12-20 | jak wyżej | krótkie sprawdzenie `FuzzParse` (nie kampania) | 60 s, 2 procesy, 5 841 804 wykonania, 0 błędów | MacBook Air M4, go1.26.6, `go test ./syntax/ -run xxx -fuzz FuzzParse -fuzztime 60s -parallel 2` |
| 2026-12-20 | drzewo robocze na `6fe3610` (parser zapytań i schematu przed commitem) | `TestExamples` w `syntax` i `schema` | 16 plików `.slogic` z 15 zapytaniami i 3 pliki `schema.sql`, 0 błędów | `go test ./...` |
| 2026-12-20 | jak wyżej | krótkie sprawdzenie `FuzzParse` w `syntax` i w `schema` (nie kampania) | po 50 s, 2 procesy, 0 błędów | MacBook Air M4, go1.26.6, `go test ./<pakiet>/ -run xxx -fuzz FuzzParse -fuzztime 50s -parallel 2` |
| 2026-12-20 | drzewo robocze na `6662e9b` (pakiet `check` przed commitem) | `TestExamples` w `check` | 4 programy z `examples/`, 0 uwag; formularze po przeniesieniu na układ sform `805fdb6` przechodzą `sform check` | `go test ./check/`; `go run ./cmd/sform check PLIK` w `gosformgo` |
| 2026-12-20 | drzewo robocze na `99d9f1f` (kontrolki przed commitem) | `TestExamples` w `sformbind` | 4 programy z `examples/` z prawdziwymi formularzami, 0 uwag; na zepsutej kopii `invoices` 10 podłożonych błędów znalezionych | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go test -tags sform ./...` |
| 2026-12-20 | drzewo robocze na `4b7ed15` (typy przed commitem) | `TestExamples` w `check` i w `sformbind` po dodaniu typów | 4 programy z `examples/`, 0 uwag; na zepsutej kopii `invoices` 30 podłożonych błędów typów, zmiennych i reguł znalezionych | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go test -tags sform ./...` |
| 2026-12-20 | drzewo robocze na `32a748f` (etap 3c przed commitem) | `slogic check` na przykładach z prawdziwymi formularzami | 4 programy, 0 błędów i 0 ostrzeżeń po dodaniu obsługi `[Cancel]` w `invoices` (ostrzeżenie znalazło dwa przyciski bez działania) | gosformgo `515555f`; `GOWORK=$PWD/.work/go.work go run -tags sform ./cmd/slogic check KATALOG` |

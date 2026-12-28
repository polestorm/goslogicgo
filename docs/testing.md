# Testy i pomiary

Każda własność, którą obiecujemy, ma test uruchamialny z czystego klonu.

## Warstwy

Moduł `libraries/` ma własny `go.mod`, więc `./...` z katalogu głównego go nie obejmuje: `cd libraries && GOWORK=$PWD/../.work/go.work
GOPROXY=off go test ./...`. `TestReadBack` korzysta z `zbarimg` i `dmtxread` (`brew install zbar dmtx-utils`), a bez nich pomija swoje
kody; PDF417 nie czyta żaden z nich.

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| wymagania | `requirements/*.md`, `TestRequirementsCovered` | każde przyjęte wymaganie ma test; każde `REQ:` wskazuje istniejące wymaganie |
| układ repozytorium | `TestRootFiles`, `TestGoVersion` | pliki katalogu głównego, szkielet `docs/`, `go 1.26`, wersje Go w CI |
| zależności | `TestDependencies`, `TestImports` | jedna zależność: wydany tag `gosqldiffgo` (tylko w `sqldb` i `sqlimport`); biblioteka bez `os`, sieci, procesów, `unsafe` |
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
| fuzzery | `FuzzParse` (`syntax`, `schema`, `connection`), `FuzzSQL` (`sqltext`), `FuzzCompile` (`check`), `FuzzRun` (`run`), `FuzzConvert` (`sqlimport`) | brak paniki, limity, powtarzalność; tyle miejsc na wartości, ile parametrów; program przyjęty przez sprawdzenie nigdy nie daje `run.internal`; schemat z importu czyta się bez błędu |
| powtarzalność | `run`: `TestDeterministic` | dziesięć przebiegów na przykładach, także z błędami: te same problemy, zdarzenia i teksty zapytań |
| maszyna | `run`: `TestDecimal`, `TestExpressions`, `TestStatements`, `TestRules`, `TestErrors`, `TestLimits` | wykonanie na atrapie okna: rachunek, polecenia, reguły, kody błędów, limity liczone |
| program sform | `sformbind`: `TestCalculatorOpens` (znacznik `sform`) | przykład `calculator` jako program sform, strona z wartościami reguł |
| tekst zapytań | `sqltext`: `TestGolden`, `TestNoSplicedValues` | stały tekst dla trzech silników, wartości i teksty jako parametry |
| przykłady z bazą | `tools/slrun`: `TestContacts`, `TestHolidays`, `TestIssues`, `TestProducts`, `TestLogin`, `TestOrders`, `TestInvoices`, `TestShopCategories` (osobny moduł, znacznik `sform`) | pięć przykładów na SQLite w pamięci, bez przeglądarki: zapis, odmowa, transakcja, siatki, okna |
| wiązanie sform | `sformbind`: `TestExamples`, `TestModel` (tylko z `-tags sform`) | przykłady z prawdziwymi plikami sform, model formularza |
| wrogie wejście | `syntax`: `TestHostile`, `TestTruncated`, `FuzzParse` | głębokie zagnieżdżenie, urwane pliki, dowolne bajty |

Przykłady są sprawdzane jako całe programy: składnia, nazwy tabel i kolumn, okna i funkcje, a z wiązaniem sform
także nazwy kontrolek, zdarzenia i właściwości, oraz typy. Sprawdzanie typów zgłasza tylko to, czego jest pewne:
wartość o nieznanym typie nie daje błędu.

### Przykłady na żywym MySQL i PostgreSQL

Testy `tools/slrun` biegną domyślnie na SQLite w pamięci. Te same testy na serwerze:

```
cd tools/slrun
SLOGIC_TEST_ENGINE=postgresql SLOGIC_TEST_POSTGRES=postgres://localhost/postgres \
  GOWORK=$PWD/../../.work/go.work go test -count=1 -tags sform ./runner
SLOGIC_TEST_ENGINE=mysql SLOGIC_TEST_MYSQL='root@tcp(127.0.0.1:3306)/' \
  GOWORK=$PWD/../../.work/go.work go test -count=1 -tags sform ./runner
```

Adres serwera podaje tylko zmienna środowiska; w repozytorium go nie ma. Każdy program testu dostaje własną
bazę `slogic_test_<program>_<proces>_<numer>`, usuwaną po teście; innych baz testy nie dotykają. Konto musi
móc zakładać i usuwać bazy. Program dla SQLite (`schema for sqlite;`) biegnie wtedy na innym silniku bez zmian
w plikach: test podmienia tylko silnik schematu.

Z tą samą zmienną biegnie `TestServerProgram`: kopia przykładu `cards` z plikiem `connection.ini` rusza na
serwerze przez `program.Build`, tak jak uruchamia ją `slrun`. Test sprawdza zaszyfrowanie hasła w pliku,
pierwszeństwo zmiennej `SLOGIC_DATABASE_PASSWORD`, założenie tabel w pustej bazie, błąd przy bazie z częścią tabel i odmowę z kluczem
innej maszyny. Klucz maszyny test trzyma w katalogu tymczasowym, nie w katalogu ustawień użytkownika.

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
| 2026-12-20 | drzewo robocze na `d771c96` (etap 4a przed commitem) | `slogic run examples/calculator` w Chrome, ręcznie | netto 123,45 → VAT 28,39 i brutto 151,84; stawka 8 → VAT 9,88 i brutto 133,33; „Wyczyść” → pola puste, VAT i brutto 0,00 | gosformgo `f0ebf9a` z niezacommitowanym krokiem 3 sesji SFORM; `GOWORK=$PWD/.work/go.work go build -tags sform ./cmd/slogic` |
| 2026-12-20 | drzewo robocze na `d771c96` (pakiet `sqltext` przed commitem) | teksty SQLite z `TestGolden` uruchomione ręcznie w `sqlite3` 3.54.0 na bazie z 2 klientami i 3 zamówieniami, parametry wpisane ręcznie | zgodne z maszyną: `/` (3,3333333333; -3,5; 0,625), `div(-7, 2)` = -3, `mod(-7, 2)` = -1, `round(2.5)` = 3, `round(-2.5)` = -3, 31 stycznia + miesiąc = 28 lutego, 29 lutego 2024 + rok = 28 lutego 2025, `.isEmpty` łapie pusty tekst. **Niezgodne:** `round(2.675, 2)` daje w SQLite 2,67, a w maszynie 2,68, bo SQLite liczy na ułamkach binarnych; `round(Total, 1)` oddaje liczbę rzeczywistą (`10.0`) | tekst dla MySQL i PostgreSQL pochodzi z dokumentacji silników i nie był uruchomiony na żywej bazie |
| 2026-12-20 | drzewo robocze na `57beedf` (etap 4b2 przed commitem) | `tools/demo` na `examples/contacts`, `holidays`, `issues` w Chrome, ręcznie | kontrahenci: lista, szukanie „ań”, filtr aktywnych, edycja, komunikat „NIP ma 10 cyfr” przy polu, nowy rekord z wartościami domyślnymi; święta: 14 świąt 2026, Wielkanoc 5 kwietnia, Boże Ciało 4 czerwca, licznik dni roboczych; rejestr: liczniki, reguły widoczności przycisków, zamknięcie z odmową bez przyczyny, numer NC/2026/004 z licznika | gosformgo `f0ebf9a` z niezacommitowanymi krokami 3 i 4 sesji SFORM; sterownik `modernc.org/sqlite` v1.56.0 z lokalnej pamięci modułów |
| 2026-12-20 | drzewo robocze na `0a26656` | `tools/demo` na `examples/products` w Chrome, ręcznie | lista ze złączeniem i ceną brutto; okno produktu pokazuje kategorię w polu wyboru; zmiana kategorii na „Książki” zmienia VAT z 23 na 5 i brutto z 306,27 na 261,45; zapis wraca do listy z nową kategorią. Znaleziony i poprawiony błąd: puste pole daty nie było dla skryptu puste | jak wyżej |
| 2026-12-20 | drzewo robocze na `257db8a` | `slogic run examples/hello` i `tools/demo` na `examples/login` w Chrome, ręcznie | hello: „Witaj, świecie!”, po wpisaniu imienia „Witaj, Michał!”; login: złe hasło daje komunikat „Nieprawidłowy login lub hasło” u góry okna, dobre otwiera okno „Witaj” z danymi użytkownika i czasem logowania. Znalezione: pole `<edit>` na kolumnie `datetime` przechodzi `slogic check`, a pada dopiero przy otwarciu okna | jak wyżej |
| 2026-12-20 | drzewo robocze na `9552cc4` | `tools/demo` na `examples/orders` i `examples/shop` w Chrome, ręcznie | orders: zamówienie z dwiema pozycjami i wyliczoną wartością; nowa pozycja: szukanie „słu” w kolumnie wyboru, wybór towaru podpowiada cenę 259,00, ilość 2 daje wartość 518,00; usunięcie pozycji; po „Zapisz” lista pokazuje 2 916,00. shop: nowa kategoria „Kable” z domyślnym „Aktywna”, zapisana od razu i posortowana. Nie klikane: invoices (okno faktury), zmiana istniejącej pozycji, odmowa usunięcia kategorii |
| 2026-12-21 | drzewo robocze na `30ea6d7`, gosformgo `4731538` z niezacommitowanym zwijaniem dziennika | `tools/studio` na kopii `examples/products` w Chrome, ręcznie | lista plików, kolory slogic i XML, wpisanie błędu w skrypcie (znacznik przy wierszu, wpis w „Problemy”), wstawienie `<check>` z palety (podgląd pokazuje pole od razu), zmiana `caption` i `readonly` z listy właściwości (tekst i podgląd), kliknięcie pola i etykiety w podglądzie (zaznaczony wiersz znacznika), zdarzenie `change` dopisane do skryptu, przeciągnięcie `check` z palety pod pole „Kod” w podglądzie (nowy wiersz w pliku, pole w podglądzie, właściwości `<check>`), przeciągnięcie obu rozdzielaczy i schowanie panelu problemów, nowe okno `NotesWindow`, zapis przyciskiem i Cmd+S, karta „Program” z listą produktów, `app.slogic` w jednym panelu. Nie sprawdzone: upuszczenie do środka kontenera w przeglądarce (tylko test), Safari, Windows |
| 2026-12-20 | drzewo robocze na `015d064`, gosformgo `97c939d` | `tools/demo -watch -debug` na `examples/products`, ręcznie | `go build` w to samo miejsce przy działającym programie: po 4 s ten sam port odpowiada z nowej wersji (dziennik: „the program was built again: starting the new version”), numer procesu bez zmian; `/fonts/encode-sans-condensed-latin.woff2` daje 200 i 16600 B, arkusz okna nazywa krój w `--sf-figures`. W Chrome nie oglądane |
| 2026-12-20 | drzewo robocze na `257db8a` | `sqlite3` 3.54.0, ręcznie: tekst `date` i `weekday` dla SQLite | `date(2026, 2, 3)` = 2026-02-03; `weekday` 20.12.2026 = 7, 21.12.2026 = 1; **`date(2026, 2, 30)` = 2026-03-02** (SQLite przesuwa, kod zgłasza błąd; pkt 137). Tekst dla MySQL i PostgreSQL nieuruchomiony | — |
| 2026-12-20 | drzewo robocze na `257db8a` z decyzjami 134–140 | `tools/demo` na `examples/products` w Chrome, ręcznie | szukanie „SŁUCH” znajduje „Słuchawki nauszne” (pkt 139); brutto 306,27 jako liczba (pkt 138); zmiana stanu z 4 na 10 i zapis: po powrocie z okna wartość magazynu z reguły zmienia się z 3949,80 na 5443,80 (pkt 134 i 136) | jak wyżej |
| 2026-12-21 | drzewo robocze na `3aede58`, gosformgo z drzewa roboczego | `tools/studio` w Chrome, ręcznie, od pustego katalogu | „Baza danych” → „Utwórz bazę SQLite” (powstaje `schema.sql` i wiersz `database` w `app.slogic`); nowa tabela, zmiana nazwy, dodanie i usunięcie kolumny, typ wybrany pisaniem w liście (po poprawce kolejki zmian tekst schematu zostaje poprawny), klucz obcy do drugiej tabeli; „Utwórz okna z tabeli” zapisuje schemat, tworzy `TasksWindow` i `TaskForm`, ustawia `start` i otwiera okno w edytorze; karta „Program” pokazuje działającą listę. Na kopii „Faktur”: podgląd wierszy z `seed.sql`. Nie sprawdzone: Safari, Windows, schemat dla MySQL/PostgreSQL w oknie bazy |
| 2026-12-22 | drzewo robocze na `6e52424` z decyzją 158 | testy `tools/demo` z `SLOGIC_TEST_ENGINE`, serwery z Homebrew na Macu właściciela (darwin/arm64): PostgreSQL 19.0, MySQL 9.6.0 | wszystkie testy przykładów przechodzą na SQLite, PostgreSQL i MySQL | pierwszy przebieg na żywych serwerach; po drodze poprawione: klucz nowego wiersza na PostgreSQL, `like` na MySQL |

### Przykłady z bazą

Sterownik SQLite nie jest zależnością modułu (ADR 0002 pkt 2), więc program, który uruchamia przykłady, jest
osobnym modułem `tools/slrun`. Lokalna przestrzeń robocza musi go obejmować: w `.work/go.work` dochodzi wiersz
`../tools/slrun`. Testy i uruchomienie:

```
cd tools/slrun
GOWORK=$PWD/../../.work/go.work go test -tags sform ./runner
GOWORK=$PWD/../../.work/go.work go run -tags sform . ../../examples/issues
```

### Pliki `slrun` dla `slogic build`

`slogic build -os SYSTEM` kopiuje gotowy plik z katalogu `runners/` obok pliku `slogic` (ADR 0001 pkt 169).
Sterowniki są w czystym Go, więc pliki dla wszystkich systemów powstają na jednej maszynie jednym poleceniem:

```
cd tools/slrun
GOWORK=$PWD/../../.work/go.work go run ./release -o RUNNERS
GOWORK=$PWD/../../.work/go.work go run ./release -o RUNNERS linux-arm64 macos-amd64
```

Bez nazw powstają `windows-amd64`, `macos-arm64` i `linux-amd64`; w katalogu dochodzi `SHA256SUMS` i `LICENSES.txt` (licencje modułów z tych plików). Polecenie
woła `go build -tags sform -trimpath -ldflags="-s -w"` z `CGO_ENABLED=0` dla każdego celu.

Rozmiar 2026-12-23 na `fac9c1d` z gosformgo `a7da0f9`: 23,4 MB (Windows), 22,0 MB (macOS), 22,8 MB (Linux).
2026-12-23, drzewo robocze na `5ee6865` ze znacznikiem `Secure`: pakiet `slogic build -os linux` z przykładami
`contacts` i `login` uruchomiony ręcznie na P16 (linux/amd64, Ubuntu 24.04) w trybie `server`: baza SQLite
powstała ze schematu, lista kontrahentów odpowiada 200 z wierszami, ciasteczko sesji ma `Secure` tylko z
`X-Forwarded-Proto: https`, `slrun -runmode server` bez katalogu odmawia. Tego samego dnia na `adaf057`: pakiety `slogic build -os windows` (arm64 i amd64, ten drugi przez emulację)
uruchomione poleceniami w Windows 11 na ARM (maszyna Parallels na Macu właściciela, 10.0.26300) w trybie `server`,
z dysku maszyny: wyniki jak na Linuksie, a drugi program pod tym samym dokładnym adresem odmawia. Właściciel potwierdził na pulpicie tej maszyny, że dwuklik na `slrun.exe` (arm64, katalog na dysku `C:`)
pokazuje listę trzech programów, a wybrany program otwiera się i okno listy się zamyka; ekran mignął przy tym
około dwóch razy (do sprawdzenia: okna konsoli procesu listy i procesu programu, pkt 172). Nie sprawdzone na
Windows: ile okien konsoli zostaje i co się z nimi dzieje po zamknięciu programu, tryb `browser`, prawdziwy
procesor amd64. Plików dla linux-arm64 i macos-amd64 nikt nie uruchomił.

### Edytor projektu

Edytor ma od 2026-12-21 własne repozytorium `gostudiogo` (wcześniej `tools/studio`); jak go budować, mówi jego
`docs/testing.md`. Wpisy o `tools/studio` w tabeli wyżej dotyczą stanu sprzed przeniesienia.


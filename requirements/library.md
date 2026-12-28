# Biblioteki w Go

Decyzje: ADR 0001 pkt 176.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| LIB-001 | Biblioteka to nazwa, wersja i funkcje Go; typy slogic wynikają z sygnatury funkcji. Nazwa, której skrypt nie napisze, brak wersji, powtórzenie i typ spoza slogic są odrzucane przy składaniu zestawu, przed uruchomieniem czegokolwiek. |
| LIB-002 | Wywołanie przekazuje wartości maszyny jako wartości Go i z powrotem; wskaźnik przyjmuje i oddaje wartość pustą; panika funkcji wraca jako błąd. |
| LIB-003 | `library nazwa;` stoi tylko w `app.slogic`, także jako pierwszy wiersz; `library` nie jest słowem zastrzeżonym, a biblioteka w Pascalu dalej nie jest plikiem slogic. |
| LIB-004 | Program widzi tylko biblioteki, które nazwał. Nazwanie biblioteki, której narzędzie nie ma, nazwanie dwa razy i plik programu o tej samej nazwie są błędem `program.library`; wywołanie funkcji biblioteki nienazwanej mówi, jaki wiersz dopisać. |
| LIB-005 | Wywołanie funkcji biblioteki i wartości typu `file` podlegają sprawdzaniu typów: liczba i typy argumentów, `null` tam, gdzie potrzebna jest wartość, plik w tekście, w porównaniu `<`, w zapytaniu i w podglądzie z `from`. |
| LIB-006 | Plik jest wartością maszyny: stoi w zmiennej i w polu, ma `name`, `size`, `isSet`, `isEmpty`, a dwa pliki są równe, gdy mają tę samą nazwę i zawartość. |
| LIB-007 | Nieudana funkcja biblioteki zatrzymuje zdarzenie i cofa jego zmiany: odmowa danych (`Refusal`) i brak potrzebnej wartości jako komunikat dla użytkownika, każdy inny błąd i panika jako `run.library` z miejscem w skrypcie. Wywołania liczą się do limitu kroków, a wynik do limitów tekstu, liczby i pliku. |
| LIB-008 | Paczka programu z bibliotekami ma plik `libraries.txt` z ich nazwami i wersjami; `slrun` z inną wersją albo bez biblioteki nie uruchamia paczki i wymienia różnice. Katalog bez tego pliku nie jest porównywany. |
| LIB-009 | Aplikacja buduje własny `slrun` z listą bibliotek; ma on wszystkie polecenia zwykłego oraz `check` i `build`. |
| LIB-010 | Skrypt czyta plik z pola `<file>` i wpisuje go do `<viewer>`; komunikat biblioteki dla użytkownika idzie w języku programu, gdy biblioteka ma jego tłumaczenie. |
| LIB-011 | Wiersz `library` podaje w `from` ścieżkę pakietu Go z wersją modułu albo katalog od `./` lub `../` bez wersji, a `binary` nazwę pliku uruchamiającego bez `.exe`; coś innego jest błędem `program.library-source` albo `program.binary`. |
| LIB-012 | Plik uruchamiający opisuje swoje biblioteki (`describe`), a z opisu powstaje zestaw do sprawdzania programów, którego funkcji nie da się wywołać. |
| LIB-013 | `slogic compile`, `check` i `build` same kompilują plik z bibliotekami programu dla tej maszyny i dla wskazanych systemów. Sumy modułów zostają w `go.sum` programu, a moduł o tej samej wersji i innej zawartości jest odrzucany. Brak kompilatora Go i brak źródeł slogic mają własne komunikaty. |
| LIB-014 | `slrun embed` uruchamia program pod edytorem: pierwszy wiersz wyjścia podaje adres albo powód, dla którego program nie ruszył, dalsze niosą problemy i dziennik debugowania jako JSON, zmiana plików jest widoczna przy wejściu na stronę, a proces kończy się z końcem wejścia. Zmiany bazy edytor wykonuje, mając tylko opis bibliotek. |
| LIB-015 | Biblioteki należące do slogic (`libraries/`, lista w `check.IncludedLibraries`) dołącza się wierszem `library nazwa;` bez `from`; `slogic check`, `compile` i `build` biorą je ze źródeł slogic i nie zostawiają po nich `go.sum` przy programie. |

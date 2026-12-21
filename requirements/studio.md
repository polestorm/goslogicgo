# Edytor projektu (studio)

Źródło: [ADR 0003](../docs/adr/0003-studio.md). Narzędzie `tools/studio`, osobny moduł.

Status: szkic

| Id | Wymaganie |
|---|---|
| STUDIO-001 | Lista plików projektu pokazuje plik programu, okna (formularz i skrypt o tej samej nazwie) i pozostałe pliki do edycji; plik spoza katalogu, ukryty, o innym rozszerzeniu albo nieistniejący nie daje się otworzyć. |
| STUDIO-002 | Nowe okno po nazwie tworzy formularz i skrypt, które razem są poprawnym programem; `app.slogic` powstaje tylko wtedy, gdy program dostaje drugie okno i nie ma pliku programu, i nazywa dotychczasowe okno startowym. Nazwa zajęta (bez względu na wielkość liter), zastrzeżona albo niepoprawna jest odrzucana z komunikatem i nie tworzy plików. |
| STUDIO-003 | Zapis zmienia tylko istniejący plik programu o dozwolonym rozszerzeniu; odmowa nie zostawia w katalogu żadnego pliku. |
| STUDIO-004 | Sprawdzanie widzi teksty z edytora zamiast plików z dysku i nie zmienia dysku; błąd formularza ma wiersz i kod biblioteki formularzy. |
| STUDIO-005 | Podgląd formularza powstaje z tekstu z edytora i podaje wiersz znacznika każdego elementu; formularz z błędem nie daje podglądu, tylko komunikat z wierszem. |
| STUDIO-006 | Edytor podaje działający program z plików na dysku; program z błędami dostaje ich listę zamiast okna. |
| STUDIO-007 | Podświetlanie rozpoznaje słowa, typy, zmienne, tabele, komentarze i wstawki w napisach slogic oraz znaczniki sform; każde słowo języka z pakietu `syntax` jest w opisie dla podświetlania. |
| STUDIO-008 | Serwer odmawia żądaniu z innej maszyny, do nazwy innej niż lokalna i z obcej strony; odmowa niczego nie zapisuje. |
| STUDIO-009 | Paleta wymienia elementy formatu poza elementem głównym; zapis zwykłej kontrolki z palety wstawiony w formularz daje poprawny plik. |
| STUDIO-010 | Lista właściwości opisuje znacznik pod kursorem według słownika formatu (bez atrybutów zdarzeń, z nazwą kontrolki i jej zdarzeniami); zmiana atrybutu zmienia tylko ten znacznik, z poprawnym zapisem znaków specjalnych; tekst w trakcie pisania nie wywraca czytania. |
| STUDIO-011 | Kontrolka upuszczona przy elemencie staje przed nim, za nim (za jego zamknięciem) albo jako ostatnie dziecko kontenera, w osobnym wierszu z właściwym wcięciem; wynik jest poprawnym formularzem, a wiersz bez znacznika nie przyjmuje upuszczenia. |
| STUDIO-012 | Edytor tabel zmienia w pliku schematu tylko polecenie `create table` jednej tabeli (zapis, dopisanie na końcu, usunięcie); komentarze i pozostałe tabele zostają. Tabela zapisana przez edytor i odczytana ponownie jest tą samą tabelą; polecenie w komentarzu nie jest tabelą. |
| STUDIO-013 | Z tabeli z kluczem z jednej kolumny powstają cztery pliki: okno listy (siatka, wyszukiwanie po kolumnach tekstowych, nazwa zamiast klucza obcego) i okno rekordu (pole według typu kolumny, lista wyboru dla klucza obcego, bez klucza nadawanego przez bazę). Program z tymi oknami nie ma błędów; istniejących plików edytor nie nadpisuje. |
| STUDIO-014 | Program bez bazy dostaje ją jednym poleceniem: plik schematu dla SQLite i wiersz `database … schema …;` w `app.slogic`; drugi raz polecenie odmawia. Pierwsze okno listy utworzone z tabeli zostaje oknem startowym, gdy program go nie ma. |
| STUDIO-015 | Podgląd danych pokazuje wiersze tabeli z pliku bazy programu (plik powstaje ze schematu i z `seed.sql`, gdy go nie ma); nazwa tabeli spoza schematu jest odrzucana. Założenie bazy od nowa zostawia dotychczasowy plik obok pod nazwą z datą. |

# Pytania otwarte

Stan na 2026-12-19. Rozstrzygnięcie trafia do ADR, a wpis stąd znika. Zapis składni jest rozstrzygnięty
w całości (`docs/syntax.md`); poniżej zostały pytania o działanie i o projekt.

## Język

1. **Słowo na stałą wspólną kilku okien** (ADR 0001 pkt 84): dziś funkcja bez parametrów, `Pricing.vatRate()`.
1b. **Listowanie tabel z katalogu schematu w kodzie** (ADR 0001 pkt 79, poza pierwszą wersją).
2. **`result="…"` na przycisku w sform a `close wartość;`** (ADR 0001 pkt 76): uzgodnić z sesją SFORM.
3. **Podpowiedź z możliwością nadpisania** (pomysł Michała, 2026-12-18, „kiedyś”): reguła ustala wartość pola,
   dopóki użytkownik sam go nie edytował. Zapisy: `[Salary] = [Hours] * [Rate] unless edited;` albo wariant
   Michała bez nowego słowa `[Salary] = if [Salary].edited { [Salary] } else { [Hours] * [Rate] };`, który wymaga
   wyjątku od zakazu cykli (reguła może odwołać się do własnej wartości tylko jako cały wynik jednej gałęzi).
   Do ustalenia: kiedy pole wraca do liczenia (wyczyszczenie?), jak traktować wartość wczytaną z bazy, różnica
   między `.edited` a `.changed`.
5. **Jawny blok transakcji** (`transaction { … }`, ADR 0001 pkt 72): co robi `fail` w bloku i po nim, czy blok
   w pętli zatwierdza się przy każdym obrocie; projektować na konkretnym przypadku.
6. **Liczba wierszy zmienionych** przez `sql(update …)` (ADR 0001 pkt 70).
7. **Jawna lista par pole i kolumna w wiązaniu** (ADR 0001 pkt 73, odłożone).

## Baza

8. **Zachowanie funkcji dat na końcu miesiąca i dla `datetime`** (ADR 0001 pkt 91): potwierdzić propozycję.
10. **Szczegóły pliku ze schematem** (ADR 0001 pkt 86 i 87): domyślne odwzorowanie sześciu typów w każdym silniku, co program porównuje z bazą przy starcie.
    Parser schematu (2026-12-20) przyjął kilka szczegółów jako propozycje, opisane w `docs/spec.md` rozdział 13:
    równoważne nazwy typów, obowiązkową precyzję `decimal`, listę ograniczeń przyjmowanych i odrzucanych
    (m.in. brak `on delete`, `check`, indeksów). Do potwierdzenia.
10b. **Szczegóły zapytań przyjęte przez parser** (`docs/spec.md` rozdział 12, lista „(P)”): m.in. `insert` bez listy kolumn, brak `offset` i `exists`. Do potwierdzenia.
10a. **Zapis pliku `app.slogic`** (ADR 0001 pkt 102): skąd program bierze adres i hasło bazy na serwerze (dla
     SQLite wystarcza ścieżka), czy dialekt wynika z pliku schematu (`schema for …;`), czy z wiersza `database`,
     i czy program może mieć więcej niż jedną bazę.
12. **Osobny moduł `gosqlgo`** (pomysł Michała, 2026-12-19): parser SQL oraz narzędzie, które łączy się z bazą
    (PostgreSQL, SQLite, MySQL/MariaDB) i wypisuje jej strukturę jako SQL. Do ustalenia: jeden moduł czy dwa
    (parser nie potrzebuje zależności, połączenie z bazą wymaga sterowników spoza rodziny, czyli wyjątków
    od litery „I” opisanych w ADR i `NOTICE`), i czy parser zaczyna jako pakiet tego repozytorium.

## Uzgodnienia z sform

13. **Plik sform z `onclick="Nazwa"`** (pisany dla programu w Go) użyty ze slogic: czy skrypt obsługuje wtedy
    `on Nazwa { … }`, czy kompilator każe atrybut usunąć (ADR 0001 pkt 38).
14. **`source` na kolumnie `type="lookup"`** jest w sform wymagane, a w slogic zbędne, bo listę daje klucz obcy.
15. **Pole `required` niewidoczne:** czy sform wstrzymuje wtedy `save`.
16. **Okno otwarte do odczytu** (`open … readonly`, ADR 0001 pkt 63): zablokowanie całego okna z zewnątrz.
16a. **Siatka bez kolumn wypisanych w pliku** (kolumny ze schematu, ADR 0001 pkt 79) i **menu głównego okna
     widoczne przy otwartych oknach** (pkt 78).
17. **Wejście dla programu, który nie jest strukturą Go,** i czynności na wierszach siatki dla skryptu.

## Projekt

18. **Rozszerzenia strony HTML** poza słownik sform: jak wiązanie zgłasza swoje nazwy i typy kompilatorowi.
19. **Los mostu sform ↔ gopasgo** (ADR 0036 sform pkt 1–8): druga droga czy porzucony.
20. **Drugi odbiorca:** czy język ma działać bez sform (skrypt wsadowy na samej bazie, zadanie okresowe).
20a. **Funkcje ogólne działające na kontrolkach dowolnego formularza** (kierunek Michała, ADR 0001 pkt 106).
     Wymaga: typu „okno” i „kontrolka” jako parametru, przez który wolno zmieniać właściwości (dziś parametry są
     tylko do odczytu); przejścia po kontrolkach według rodzaju (`[Kontener].rodzaj`, pkt 100); zgody, żeby plik
     wspólny dostawał kontrolki przez parametr, choć nie zna ich z nazwy (pkt 84); reguły dla atrybutów
     nieoddanych przez `var` (pkt 51: funkcja ogólna działałaby tylko tam, gdzie plik formularza na to
     pozwala); po stronie sform zmiany układu w biegu i ewentualnie wyglądu (kolory).

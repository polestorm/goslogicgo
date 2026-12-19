# Pytania otwarte

Stan na 2026-12-19. Rozstrzygnięcie trafia do ADR, a wpis stąd znika. Zapis składni jest rozstrzygnięty
w całości (`docs/syntax.md`); poniżej zostały pytania o działanie i o projekt.

## Język

1. **Łączenie skryptów i wspólne funkcje kilku okien** (jakaś postać `uses`; ADR 0001 pkt 75).
2. **Wynik okna:** jak okno otwarte przez `open` oddaje wynik (wybrany rekord, „zatwierdzono” albo „anulowano”);
   związek z `result="…"` na przycisku w sform.
3. **Podpowiedź z możliwością nadpisania** (pomysł Michała, 2026-12-18, „kiedyś”): reguła ustala wartość pola,
   dopóki użytkownik sam go nie edytował. Zapisy: `[Salary] = [Hours] * [Rate] unless edited;` albo wariant
   Michała bez nowego słowa `[Salary] = if [Salary].edited { [Salary] } else { [Hours] * [Rate] };`, który wymaga
   wyjątku od zakazu cykli (reguła może odwołać się do własnej wartości tylko jako cały wynik jednej gałęzi).
   Do ustalenia: kiedy pole wraca do liczenia (wyczyszczenie?), jak traktować wartość wczytaną z bazy, różnica
   między `.edited` a `.changed`.
4. **Kolumna liczona w siatce:** zdarzenie `on calc in [Lines] (row)` (wzór `OnCalcFields`) czy reguła
   dla wiersza w `rules`.
5. **Jawny blok transakcji** (`transaction { … }`, ADR 0001 pkt 72): co robi `fail` w bloku i po nim, czy blok
   w pętli zatwierdza się przy każdym obrocie; projektować na konkretnym przypadku.
6. **Liczba wierszy zmienionych** przez `sql(update …)` (ADR 0001 pkt 70).
7. **Jawna lista par pole i kolumna w wiązaniu** (ADR 0001 pkt 73, odłożone).

## Baza

8. **Lista wspólnych funkcji SQL** (daty, tekst) w pierwszej wersji (ADR 0001 pkt 74).
9. **Pusty tekst jako parametr zapytania:** `''` czy `NULL`.
10. **Skąd schemat bazy przy kompilacji:** plik ze schematem w repozytorium i porównanie z żywą bazą przy starcie
    (propozycja) czy odczyt z żywej bazy.
11. **Klucz główny nadawany przez bazę** (autonumeracja): różni się między bazami; jak schemat to deklaruje.
12. **Parser SQL jako osobny moduł go*go** czy pakiet tego repozytorium.

## Uzgodnienia z sform

13. **Plik sform z `onclick="Nazwa"`** (pisany dla programu w Go) użyty ze slogic: czy skrypt obsługuje wtedy
    `on Nazwa { … }`, czy kompilator każe atrybut usunąć (ADR 0001 pkt 38).
14. **`source` na kolumnie `type="lookup"`** jest w sform wymagane, a w slogic zbędne, bo listę daje klucz obcy.
15. **Pole `required` niewidoczne:** czy sform wstrzymuje wtedy `save`.
16. **Okno otwarte do odczytu** (`open … readonly`, ADR 0001 pkt 63): zablokowanie całego okna z zewnątrz.
17. **Wejście dla programu, który nie jest strukturą Go,** i czynności na wierszach siatki dla skryptu.

## Projekt

18. **Rozszerzenia strony HTML** poza słownik sform: jak wiązanie zgłasza swoje nazwy i typy kompilatorowi.
19. **Los mostu sform ↔ gopasgo** (ADR 0036 sform pkt 1–8): druga droga czy porzucony.
20. **Drugi odbiorca:** czy język ma działać bez sform (skrypt wsadowy na samej bazie, zadanie okresowe).

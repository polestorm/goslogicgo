# Pytania otwarte

Stan na 2026-12-18. Rozstrzygnięcie trafia do ADR, a wpis stąd znika.

## Składnia (do oceny na szkicach, `docs/sketches.md`)

1. **Inne formularze:** potwierdzenie ADR 0001 pkt 18 (zmienne rozstrzygnięte: gołe, pkt 17).
2. **Wartość a właściwość kontrolki.** `Customer.NIP` (pole wybranego zapisu) i `Customer.visible` (właściwość
   kontrolki) dzielą kropkę; kolizja nazw to błąd kompilacji czy osobny znak dla właściwości.
3. **Zapis bazy:** własna mała składnia zapytań, SQL w tekście z bezpiecznym wstawianiem, czy tylko kopiowanie po
   nazwach z furtką na SQL.
4. **Nazwa kolumny a nazwa kontrolki w zapytaniu** (`NIP` w tabeli i `NIP` na formularzu).

## Baza (po decyzji o SQL, ADR 0001 pkt 19–21)

- **Zakres SQL w pierwszej wersji** (bazy rozstrzygnięte, ADR 0001 pkt 22): co dokładnie jest „częścią wspólną”.
- **Ogranicznik SQL** (ADR 0001 pkt 24).
- **Dopasowanie nazw** kolumny i pola: `issue_date` a `IssueDate`.
- **Parser SQL jako osobny moduł go*go** czy pakiet tego repozytorium.

- **Plik sform z `onclick="Nazwa"`** (pisany dla programu w Go) użyty ze slogic: czy skrypt obsługuje wtedy
  `on Nazwa { … }`, czy kompilator każe atrybut usunąć (ADR 0001 pkt 38).

## Z przykładu master-detail (`examples/orders/`, 2026-12-18)

- **Klucz główny nadawany przez bazę** (autonumeracja): różni się między bazami; jak schemat to deklaruje.
- **Kolumna liczona:** zdarzenie `on calc in [Tabela] (row)` (wzór `OnCalcFields`) czy inny zapis.
- **`source` na kolumnie `type="lookup"`** jest w sform wymagane (nazwa procedury), a w slogic zbędne, bo listę
  daje klucz obcy; do uzgodnienia z sesją SFORM, jak przy `onclick`.
- **Kolejność i transakcja zapisu** formularza z tabelami: nagłówek, potem wiersze, wszystko albo nic.

- **Podpowiedź z możliwością nadpisania** (pomysł Michała, 2026-12-18, „kiedyś”): reguła ustala wartość pola,
  dopóki użytkownik sam go nie edytował, np. `[Salary] = [Hours] * [Rate] unless edited;`. Wariant Michała bez nowego słowa:
  `[Salary] = if [Salary].edited then [Salary] else [Hours] * [Rate];`; wymaga wyjątku od zakazu cykli (reguła
  może odwołać się do własnej wartości tylko jako cały wynik jednej gałęzi, czyli „zostaw, jak jest”). Do ustalenia: kiedy
  pole wraca do liczenia (wyczyszczenie?), jak traktować wartość wczytaną z bazy (ręczna czy wyliczona), różnica
  między `.edited` (użytkownik pisał w polu) a `.changed` (różni się od `.old`).
- **Pole `required` niewidoczne:** czy sform wstrzymuje wtedy `save`; pytanie do sesji SFORM.


## Znaczenie

6. **Pusty tekst jako parametr zapytania:** `''` czy `NULL`.
7. **Skąd schemat bazy przy kompilacji:** odczyt z żywej bazy czy plik ze schematem w repozytorium (powtarzalność
   kompilacji przemawia za plikiem).
8. **Transakcje:** jedno zdarzenie to jedna transakcja (zatwierdzana po udanym zakończeniu, wycofywana po `fail`
   i błędzie) czy jawny blok.
9. **Zapis wierszy tabeli formularza** (`save Lines to …`): jak rozpoznać wiersze dodane, zmienione i usunięte.
10. **Wartości wyliczane** (nazwy w klamrach z pliku sform): kiedy są przeliczane i czy mogą czytać bazę.
11. **Które bazy:** SQLite, PostgreSQL, inne; czy składnia zapytań ma być od nich niezależna.
12. **Kilka formularzy:** przekazywanie parametrów przy otwarciu, wynik okna modalnego, wspólne funkcje kilku
    formularzy (jakaś postać `uses`).

## Projekt

13. **Rozszerzenia strony HTML** poza słownik sform (np. `gogridgo` wprost): jak wiązanie zgłasza swoje nazwy
    i typy kompilatorowi.
14. **Los mostu sform ↔ gopasgo** (ADR 0036 sform pkt 1–8): druga droga czy porzucony.
15. **Rozszerzenie pliku:** `.slogic` obok `.sform.xml` (`InvoiceForm.sform.xml`, `InvoiceForm.slogic`).
16. **Drugi odbiorca:** czy język ma działać bez sform (np. skrypt wsadowy na samej bazie); jądro to dopuszcza.

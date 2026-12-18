# Pytania otwarte

Stan na 2026-12-18. Rozstrzygnięcie trafia do ADR, a wpis stąd znika.

## Składnia (do oceny na szkicach, `docs/sketches.md`)

1. **Inne formularze:** potwierdzenie ADR 0001 pkt 18 (zmienne rozstrzygnięte: gołe, pkt 17).
2. **Wartość a właściwość kontrolki.** `Customer.NIP` (pole wybranego zapisu) i `Customer.visible` (właściwość
   kontrolki) dzielą kropkę; kolizja nazw to błąd kompilacji czy osobny znak dla właściwości.
3. **Zapis bazy:** własna mała składnia zapytań, SQL w tekście z bezpiecznym wstawianiem, czy tylko kopiowanie po
   nazwach z furtką na SQL.
4. **Nazwa kolumny a nazwa kontrolki w zapytaniu** (`NIP` w tabeli i `NIP` na formularzu).
5. **Klamry czy `begin`/`end`;** `=` i `==` czy `:=` i `=` (średnik rozstrzygnięty, ADR 0001 pkt 15).

## Baza (po decyzji o SQL, ADR 0001 pkt 19–21)

- **Zakres SQL w pierwszej wersji** (bazy rozstrzygnięte, ADR 0001 pkt 22): co dokładnie jest „częścią wspólną”.
- **Ogranicznik SQL** (ADR 0001 pkt 24).
- **Operatory:** SQL ma `=`, `<>`, `and`, `is null`; czy reszta języka przyjmuje te same (wtedy przypisanie `:=`),
  czy w skrypcie jest `==` i `!=`, a w zapytaniu `=` i `<>`.
- **Pustość:** SQL liczy z wartością pustą po swojemu (trójwartościowo), slogic ściśle (pkt 6); gdzie jest granica.
- **Dopasowanie nazw** kolumny i pola: `issue_date` a `IssueDate`.
- **Parser SQL jako osobny moduł go*go** czy pakiet tego repozytorium.

- **Plik sform z `onclick="Nazwa"`** (pisany dla programu w Go) użyty ze slogic: czy skrypt obsługuje wtedy
  `on Nazwa { … }`, czy kompilator każe atrybut usunąć (ADR 0001 pkt 38).

## Z przykładu master-detail (`examples/orders/`, 2026-12-18)

- **Klucz główny nadawany przez bazę** (autonumeracja): różni się między bazami; jak schemat to deklaruje.
- **Kolumna liczona:** zdarzenie `on calc in [Tabela] (row)` (wzór `OnCalcFields`) czy inny zapis.
- **Typ pola wymaganego poza zapisem:** kolumna `required` jest niepusta dopiero w `before save`; w `on change`
  i `on calc` użytkownik mógł jej jeszcze nie wypełnić. Jaki ma wtedy typ i co robi rachunek na pustej wartości.
- **`source` na kolumnie `type="lookup"`** jest w sform wymagane (nazwa procedury), a w slogic zbędne, bo listę
  daje klucz obcy; do uzgodnienia z sesją SFORM, jak przy `onclick`.
- **Kolejność i transakcja zapisu** formularza z tabelami: nagłówek, potem wiersze, wszystko albo nic.

## Znaczenie

6. **Puste pole tekstowe:** wartość pusta czy pusty napis.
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

# Składnia slogic: skąd pochodzi każdy element

Stan na 2026-12-20. Dokument zbiera zapis języka w dwóch tabelach: to, co wzięliśmy z innych języków, i to, co
jest własne. Decyzje i ich powody są w [ADR 0001](adr/0001-scope-and-language.md); tutaj jest tylko przegląd.

**Zasada (ADR 0001 pkt 60):** trzon składni pochodzi z jednej rodziny języków, czyli Go, Rust i Swift. To
współcześni potomkowie C: klamry, warunki bez nawiasów, typ po nazwie. Każde odstępstwo od tej rodziny ma
zapisany powód. Własne elementy dotyczą tylko formularza i bazy, bo tych nie ma skąd wziąć.

Stan: **U** to decyzja właściciela, **P** to propozycja czekająca na potwierdzenie.

## 1. Elementy wzięte z innych języków

| Element | Zapis | Języki, które piszą tak samo | Stan |
|---|---|---|---|
| Koniec instrukcji | `;` | C, PHP, Rust, Delphi | U |
| Blok | `{ … }` | C, PHP, Go, Rust, Swift | U |
| Warunek bez nawiasów, klamry obowiązkowe | `if $a > $b { … } else { … }` | Go, Rust, Swift | U |
| Pętla z warunkiem | `while $a > $b { … }` | Rust, Swift | U |
| Pętla po wierszach | `for $row in [Lines] { … }` | Rust, Swift | U |
| Wyrażenie warunkowe | `if $a { $x } else { $y }` | Rust, Swift | U |
| Deklaracja zmiennej | `let $used = …;` | Rust, Swift, JavaScript | U |
| Zmienna okna | `let $unlocked = false;` na górze pliku, poza blokami | zmienna modułu w większości języków | U |
| Typ po nazwie | `$from: date` | Rust, Swift, Go, Delphi | U |
| Wartość domyślna parametru | `$to: date = today()` | Swift, PHP, Delphi | U |
| Funkcja | `function gross($net: decimal): decimal { return …; }` | PHP, JavaScript, Delphi (`function`); typ wyniku jak w Delphi | U |
| Przypisanie | `=` | C, PHP, Go, Rust, Swift | U |
| Porównanie | `==`, `!=`, `<`, `<=`, `>`, `>=` | C, PHP, Go, Rust, Swift | U |
| Operatory logiczne | `and`, `or`, `not` | SQL, Delphi, Python | U, odstępstwo |
| Wartość zastępcza | `$a ?? $b` | PHP, Swift, C# | U |
| Wartość pusta | `null` | PHP, C#, SQL | U |
| Komentarz do końca wiersza | `// …` | C, PHP, Go, Rust, Swift, Delphi | U |
| Komentarz blokowy | `/* … */` | C, PHP, Go, Rust, Swift | U |
| Właściwość po kropce | `[Lines].count` | wszystkie | U |
| Wywołanie funkcji | `today()` | wszystkie | U |
| Wstawka w napisie | `"ma {$used} towarów"` | Rust, Python, C# | U |
| Nazwy typów | `text`, `int`, `decimal`, `bool`, `date`, `datetime` | SQL | U |

**SQL ma pierwszeństwo tam, gdzie mowa o danych** (ADR 0001 pkt 62): nie jest jednym z równorzędnych wzorów,
tylko częścią języka. Stąd nazwy typów i słowa `and`, `or`, `not`.

**Odstępstwa od rodziny są dwa.** `and`, `or`, `not` zamiast `&&`, `||`, `!`: SQL jest częścią języka, więc te
same słowa działają w `sql( … )` i poza nim. Znak `$` przed zmienną (ADR 0001 pkt 93): w zapytaniu zmienna stoi
obok kolumn i musi się od nich odróżniać, a jeden zapis wszędzie jest prostszy niż dwa.

**Trzy źródła, trzy znaki:** `[x]` to nazwa z formularza, `@x` nazwa z bazy, `$x` to, co powstało w skrypcie.
Gołe są słowa języka, funkcje i kolumny wewnątrz zapytania.

**Wielkość liter** (ADR 0001 pkt 67): słowa języka można pisać dowolnie (standard: małe litery), nazwy
odnajduje się bez względu na wielkość liter, a pisownia inna niż w deklaracji daje ostrzeżenie.

**Pusta wartość** (ADR 0001 pkt 68) działa jak w C#: puste jest równe tylko pustemu, nie jest ani większe, ani
mniejsze od niczego, a rachunek z pustym daje puste. Wewnątrz `sql( … )` obowiązują reguły SQL.

## 2. Elementy własne

| Element | Zapis | Najbliższy wzór | Stan |
|---|---|---|---|
| Nazwa z pliku formularza | `[Price]`, `[OrderForm]` | Access, Excel, SQL Server | U |
| Nazwa z bazy | `@Orders` | własny | U |
| Zapytanie | `sql( select … )` | w środku zwykły SQL | U |
| Wiersz o kluczu | `@Products($row.ProductId).Price` | indeks tablicy | U |
| Przepisanie po nazwach | `fill $row from sql(select Price, Unit …);`, `fill matching [Address] from @Customers([CustomerId]);` | własny | U |
| Zmiana danych | `sql(update … );` jako osobna instrukcja | SQL | U |
| Bieżący rekord okna | `form [CustomerForm] for @Customers as $record;`, potem `$record.Id` | `as` w SQL | U |
| Zapis przy nawigacji | `form [ItemForm] for @Items as $record autosave;` | własny | U |
| Wiązanie okna z tabelą | `form [OrderForm] for @Orders;` | własny | U |
| Wiązanie tabeli podrzędnej | `detail [Lines] for @OrderLines;` | własny | U |
| Wiązanie tabeli na ekranie | `grid [Products] for sql( … );` | własny | U |
| Zdarzenie | `on click in [New] { … }` | Basic, JavaScript | U |
| Zdarzenie dla kontrolek kontenera | `on click in [Digits].* as $b { … }` | gwiazdka jak w SQL i w nazwach plików | U |
| Funkcja z pliku wspólnego | `Pricing.gross($net, $rate)` | Go (pakiet.funkcja), bez `import` | U |
| Zmienna, parametr, argument bloku | `$id`, `$row.Price`; znak zawsze, w kodzie i w zapytaniu | PHP | U |
| Pustość w zapytaniu | `sql(select … where LastName.isEmpty)` | własny (te same słowa co poza zapytaniem) | U |
| Rachunek na datach | `addDays($d, 14)`, `addMonths`, `addYears`, `daysBetween($a, $b)` | własny, w kodzie i w zapytaniu | U |
| Zdarzenie dla kontrolek jednego rodzaju | `on click in [Digits].button as $b { … }` | selektor CSS | U |
| Nadawca zdarzenia | `$b.caption`, `if $b == [Clear] { … }` | własny (w Delphi `Sender` z rzutowaniem) | U |
| Przechwycenie czynności | `before save { … }`, `after save { … }` | wyzwalacze SQL | U |
| Czynności na danych | `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last` | Delphi (`TDataSet`) | U |
| Zatrzymanie z komunikatem | `fail [Price], "…";` | `raise` w Delphi | U |
| Komunikat w oknie modalnym | `message warning "…" title "…";` | `ShowMessage`, `MessageDlg` w Delphi | U |
| Wpis do dziennika debugowania | `log "cena = {$row.Price}";` | `console.log`, `OutputDebugString` | U |
| Okna | `open [ProductForm](7);`, `open [ProductForm](7) readonly;`, `new [ProductForm];`, `close;`, `start [Main];` | dBase | U |
| Nowy rekord z wartościami początkowymi | `new [InvoiceForm] as $inv { $inv.CustomerId = $record.Id; }` | własny | U |
| Nadanie nazwy | `as $row`, `as $record`, `as $inv` | `as` w SQL | U |
| Okno z wartościami od otwierającego | `open [SalesReport] as $r { $r.From = $start; }`, `open [CustomerReport]($id) as $r { … }` | własny | U |
| Klucz złożony | `@Counters("FV", 2026)`, `open [CounterForm]("FV", 2026)` | własny | U |
| Pętla po kontrolkach kontenera | `for $e in [Inputs].number { $e.value = null; }` | własny | U |
| Pytanie do użytkownika | `if ask "Usunąć?" { … }`, `ask "…" answers okcancel`, `ask "…" yes "Usuń" no "Anuluj" skip` | `MessageDlg` w Delphi; opcje jak atrybut `confirm` w sform | U |
| Zalogowana osoba | `login $u.Id as $u.Name;`, `logout;`, `user.id`, `user.name`, `user.isEmpty`; w `app.slogic` `login [LoginWindow];` | sesja użytkownika w aplikacjach sieciowych | U |
| Wynik okna | `let $id = open [CustomerPicker];`, w oknie: `close $row.Id;` | wywołanie funkcji, `ModalResult` w Delphi | U |
| Reguły | `rules { [Rate].visible = …; }`, dla wiersza: `rules in [Lines] as $row { $row."Value" = …; }` | arkusz kalkulacyjny | U |
| Pustość | `.isSet`, `.isEmpty` | własny | U |
| Wartość sprzed zmiany | `.old`, `.changed` | wyzwalacze SQL, Delphi | U |
| Kolumna o nazwie słowa języka | `$row.@count` (z bazy), `$row.[count]` (z formularza); zwykle `$row.Price` | własny | U |

## Przykład ze wszystkim naraz

```
form   [OrderForm] for @Orders;
detail [Lines]     for @OrderLines;

rules {
  [Rate].visible = [Currency] != "PLN";
  [TaxId].caption = if [Kind] == "company" { "NIP" } else { "PESEL" };
}

on click in [Recalculate] {
  let $total = 0.00;
  for $row in [Lines] {
    $total = $total + $row.Quantity * $row.Price;
  }
  [Total] = $total;
}

before save {
  if [Lines].count == 0 {
    fail "Zamówienie musi mieć przynajmniej jedną pozycję";
  }
  if [Price] > [Price].old * 1.10 {
    fail [Price], "Cena nie może wzrosnąć o więcej niż 10%";
  }
}
```

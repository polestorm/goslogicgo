# Szkice programów

Stan na 2026-12-18. Szkice do oceny składni; nie ma kompilatora, więc nic ich nie sprawdzało. Formularze pochodzą
z `gosformgo/docs/examples.md` (9.1 kontrahent, 9.2 faktura, 9.3 lista kontrahentów). Część 1 pokazuje całe
programy w jednym, roboczym zapisie; części 2 i 3 pokazują te same wiersze w wariantach, między którymi wybieramy.

## 1. Programy w zapisie roboczym

Uwaga: szkice powstały przed decyzjami ADR 0001 pkt 15–16 (średnik, `[Nazwa]`) i czekają na przepisanie.

Zapis roboczy: gołe nazwy kontrolek, klamry, `=` i `==`, własna mała składnia zapytań.

### 1.1. Faktura (`InvoiceForm.slogic`)

```
form InvoiceForm(id: int?)          // wiąże InvoiceForm.sform.xml; nazwy kontrolek są od tej chwili znane
database Accounting                 // tabele: Invoices, InvoiceLines, Customers, VatRates

// Wartości, o które plik formularza prosi w klamrach; przeliczane po każdym zdarzeniu.
IsForeignCurrency    = Currency != "PLN"
HasSelectedLine      = Lines.selected != null
RequiresSplitPayment = Currency == "PLN" and GrossTotal > 15000
MaxIssueDate         = today()

// Źródła list (atrybut source).
source Customers  = from Customers where Active order by Name
source Currencies = ["PLN", "EUR", "USD"]
source VatRates   = from VatRates order by Rate

on FormShow {
    if id != null {
        load form from Invoices[id]
        load Lines from InvoiceLines where Invoice == id
    } else {
        IssueDate = today()
        Currency  = "PLN"
    }
}

on CurrencyChange {
    if IsForeignCurrency {
        Rate = nbpRate(Currency, IssueDate)
    } else {
        Rate = null
    }
}

on LineChange(line) {
    line.NetValue = round(line.Quantity * line.NetPrice, 2)   // błąd kompilacji: Quantity i NetPrice bywają puste
    line.NetValue = round((line.Quantity ?? 0) * (line.NetPrice ?? 0), 2)   // tak jest poprawnie
    recalc()
}

func recalc() {
    var vat = 0.00
    for line in Lines {
        vat += round((line.NetValue ?? 0) * VatRates[line.VatRate].Rate / 100, 2)
    }
    NetTotal   = sum(Lines.NetValue)       // kolumna tabeli jako lista; sum pomija puste
    VatTotal   = vat
    GrossTotal = NetTotal + VatTotal
}

on AddLineClick    { Lines.add() }
on RemoveLineClick { Lines.remove(Lines.selected) }

on SaveClick {
    if DueDate != null and DueDate < IssueDate {
        fail DueDate, "Termin płatności nie może być wcześniejszy niż data wystawienia"
    }
    if IsForeignCurrency and Rate == null {
        fail Rate, "Podaj kurs waluty"
    }
    let saved = save form to Invoices[id]             // pola i kolumny o tych samych nazwach; zwraca klucz
    save Lines to InvoiceLines where Invoice == saved // dodaje, zmienia i usuwa wiersze
    close(saved)
}

on CancelClick { close() }
```

### 1.2. Lista kontrahentów (`CustomersWindow.slogic`)

```
form CustomersWindow
database Accounting

source Customers = from Customers
                   where (Name contains Search or NIP contains Search)
                     and (Active or not OnlyActive)
                   order by Name

HasSelection = Selected != null

on FilterChange { }                 // nic do zrobienia: źródło zależy od Search i OnlyActive

on NewExecute { open CustomerForm(null) }

on EditExecute {
    if Selected == null { return }
    open CustomerForm(Selected.Id)  // po warunku wyżej Selected jest niepuste
}

on DeleteExecute {
    if Selected == null { return }
    if ask("Usunąć kontrahenta {Selected.Name}?") {
        delete from Customers[Selected.Id]
    }
}

on CloseExecute { close() }
```

### 1.3. Kontrahent (`CustomerForm.slogic`)

```
form CustomerForm(id: int?)
database Accounting

IsCompany = Kind == "company"
IsPerson  = Kind == "person"
Today     = today()

source Countries = from Countries order by Name

on FormShow {
    if id != null { load form from Customers[id] }
}

on KindChange {
    if IsCompany { PESEL = null } else { NIP = null }
}

on NIPChange {
    if NIP == null { return }
    let other = first from Customers where NIP == form.NIP and Id != id   // lewe NIP to kolumna, form.NIP to pole
    if other != null {
        fail NIP, "Ten NIP ma już kontrahent {other.Name}"
    }
}

on SaveClick {
    if IsCompany and NIP == null { fail NIP, "Firma musi mieć NIP" }
    close(save form to Customers[id])
}

on CancelClick { close() }
```

## 2. Odwołanie do formularza: warianty

Te same trzy wiersze: ustawienie wartości pola, właściwość kontrolki, pole innego formularza, zmienna lokalna.

**A1. Gołe nazwy** (zapis roboczy). Nazwa kontrolki w wyrażeniu to jej wartość, po kropce właściwość.

```
let total = NetTotal + VatTotal
GrossTotal = total
Rate.visible = Currency != "PLN"
CustomerForm.Save.caption = "Zapisz kontrahenta"
```

Najmniej znaków, czyta się jak arkusz. Zmienna nie może nazywać się jak kontrolka (błąd kompilacji).

**A2. Zmienne z `$`, kontrolki gołe** (PHP).

```
$total = NetTotal + VatTotal
GrossTotal = $total
Rate.visible = Currency != "PLN"
```

Od razu widać, co jest zmienną, i nie ma kolizji nazw. Każda zmienna dostaje znak, a zmiennych w skryptach
formularzy jest mało.

**A3. Kontrolki w nawiasach** (pierwotny pomysł Michała).

```
let total = [NetTotal] + [VatTotal]
[GrossTotal] = total
[Rate].visible = [Currency] != "PLN"
[CustomerForm.Save].caption = "Zapisz kontrahenta"
```

Od razu widać, co pochodzi z formularza; nazwa kontrolki może być słowem języka. Kosztem jest gęstość znaków
w wyrażeniach, a kontrolek w skryptach jest dużo. Nawias kwadratowy koliduje z indeksowaniem (`Lines[3]`,
`Customers[id]`).

**A4. Przedrostek `form.`**

```
let total = form.NetTotal + form.VatTotal
form.GrossTotal = total
form.Rate.visible = form.Currency != "PLN"
```

Jednoznaczne i znane z innych języków; najdłuższe.

**Wartość a właściwość** (pytanie otwarte 2). Kontrolka `Customer` typu `<lookup>` ma wartość będącą wierszem,
więc kropka znaczy dwie rzeczy:

```
Customer.NIP        // pole wybranego zapisu
Customer.visible    // właściwość kontrolki
```

Wyjścia: (a) zostaje kropka, a kolumna o nazwie właściwości (`visible`, `enabled`, `label`…) jest błędem
kompilacji z podpowiedzią; (b) właściwości dostają osobny znak, np. `Customer:visible` albo `Customer@visible`;
(c) wartość zawsze jawnie, `Customer.value.NIP`.

## 3. Baza danych: warianty

Te same operacje: wczytanie zapisu do formularza, lista z filtrem, sprawdzenie, zapis.

**B1. Własna mała składnia zapytań** (zapis roboczy). Kompilator zna tabele i kolumny ze schematu.

```
load form from Customers[id]
source Customers = from Customers where Active and Name contains Search order by Name
let other = first from Customers where NIP == form.NIP and Id != id
save form to Customers[id]
```

Pełne typy bez łączenia się z bazą przy kompilacji, niezależność od rodzaju bazy, brak możliwości wstrzyknięcia.
Kosztem jest druga mała gramatyka (filtr, kolejność, limit, złączenie po kluczu obcym) i pokusa jej rozrostu.
Kolizję nazw kolumny i kontrolki trzeba rozstrzygać (`form.NIP`).

**B2. SQL w tekście z bezpiecznym wstawianiem.** Wstawka `{…}` staje się parametrem zapytania, nigdy tekstem.

```
load form from sql"select * from customers where id = {id}"
source Customers = sql"select * from customers where active and name like {'%' + Search + '%'} order by name"
let other = first sql"select name from customers where nip = {NIP} and id <> {id}"
save form to Customers[id]
```

Każdy zna SQL, pełna moc bazy, kolumny i kontrolki się nie mylą. Typy wyniku wymagają albo własnej analizy SQL
(duża praca), albo zapytania bazy o kształt wyniku przy kompilacji (kompilacja zależna od bazy i jej rodzaju).

**B3. Tylko kopiowanie po nazwach,** a zapytania są nazwane i zadeklarowane poza skryptem (plik zapytań z typami
parametrów i wyniku).

```
load form from Customers[id]
source Customers = query ActiveCustomers(Search)
let other = first query CustomerByNIP(NIP, id)
save form to Customers[id]
```

Najmniejszy język i najłatwiejsza walidacja: skrypt nie zawiera żadnego zapytania. Kosztem jest trzeci plik
i skakanie między plikami przy prostym filtrze.

**Propozycja Claude'a:** A1 (gołe nazwy) z wyjściem (a) dla właściwości; dla bazy B1 w małym zakresie (jedna
tabela, filtr, kolejność, limit, `Tabela[klucz]`) i B2 jako furtka z jawnie podanym typem wyniku, gdy B1 nie
wystarcza.

# Sketches of programs

As of 2026-12-18. Sketches for judging the syntax. There was no compiler then, so nothing has checked them. The forms come
from `gosformgo/docs/examples.md` (9.1 customer, 9.2 invoice, 9.3 list of customers). Part 1 shows whole
programs in one working notation. Parts 2 and 3 show the same lines in the variants that we choose between.

## 1. Programs in the working notation

Note: the sketches were made before the decisions of ADR 0001 points 15–16 (semicolon, `[Name]`) and wait to be rewritten.

The working notation: bare names of controls, braces, `=` and `==`, an own small syntax of queries.

### 1.1. Invoice (`InvoiceForm.slogic`)

```
form InvoiceForm(id: int?)          // binds InvoiceForm.sform.xml; the names of the controls are known from here on
database Accounting                 // tables: Invoices, InvoiceLines, Customers, VatRates

// The values that the form file asks for in braces; computed again after every event.
IsForeignCurrency    = Currency != "PLN"
HasSelectedLine      = Lines.selected != null
RequiresSplitPayment = Currency == "PLN" and GrossTotal > 15000
MaxIssueDate         = today()

// Sources of lists (the attribute source).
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
    line.NetValue = round(line.Quantity * line.NetPrice, 2)   // compile error: Quantity and NetPrice can be empty
    line.NetValue = round((line.Quantity ?? 0) * (line.NetPrice ?? 0), 2)   // this is correct
    recalc()
}

func recalc() {
    var vat = 0.00
    for line in Lines {
        vat += round((line.NetValue ?? 0) * VatRates[line.VatRate].Rate / 100, 2)
    }
    NetTotal   = sum(Lines.NetValue)       // a column of the table as a list; sum skips empty values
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
    let saved = save form to Invoices[id]             // fields and columns with the same names; returns the key
    save Lines to InvoiceLines where Invoice == saved // adds, changes and deletes rows
    close(saved)
}

on CancelClick { close() }
```

### 1.2. List of customers (`CustomersWindow.slogic`)

```
form CustomersWindow
database Accounting

source Customers = from Customers
                   where (Name contains Search or NIP contains Search)
                     and (Active or not OnlyActive)
                   order by Name

HasSelection = Selected != null

on FilterChange { }                 // nothing to do: the source depends on Search and OnlyActive

on NewExecute { open CustomerForm(null) }

on EditExecute {
    if Selected == null { return }
    open CustomerForm(Selected.Id)  // after the condition above Selected is not empty
}

on DeleteExecute {
    if Selected == null { return }
    if ask("Usunąć kontrahenta {Selected.Name}?") {
        delete from Customers[Selected.Id]
    }
}

on CloseExecute { close() }
```

### 1.3. Customer (`CustomerForm.slogic`)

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
    let other = first from Customers where NIP == form.NIP and Id != id   // the left NIP is the column, form.NIP is the field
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

## 2. Reference to the form: variants

The same three lines: setting the value of a field, a property of a control, a field of another form, a local variable.

**A1. Bare names** (the working notation). The name of a control in an expression is its value, after a dot comes a property.

```
let total = NetTotal + VatTotal
GrossTotal = total
Rate.visible = Currency != "PLN"
CustomerForm.Save.caption = "Zapisz kontrahenta"
```

The fewest characters, reads like a spreadsheet. A variable cannot have the same name as a control (compile error).

**A2. Variables with `$`, bare controls** (PHP).

```
$total = NetTotal + VatTotal
GrossTotal = $total
Rate.visible = Currency != "PLN"
```

It is visible at once what is a variable, and there are no name collisions. Every variable gets a sign, and there are few variables
in form scripts.

**A3. Controls in brackets** (Michał's original idea).

```
let total = [NetTotal] + [VatTotal]
[GrossTotal] = total
[Rate].visible = [Currency] != "PLN"
[CustomerForm.Save].caption = "Zapisz kontrahenta"
```

It is visible at once what comes from the form; the name of a control can be a word of the language. The cost is the density of signs
in expressions, and there are many controls in scripts. The square bracket collides with indexing (`Lines[3]`,
`Customers[id]`).

**A4. The prefix `form.`**

```
let total = form.NetTotal + form.VatTotal
form.GrossTotal = total
form.Rate.visible = form.Currency != "PLN"
```

Unambiguous and known from other languages; the longest.

**Value and property** (open question 2). The control `Customer` of type `<lookup>` has a value that is a row,
so the dot means two things:

```
Customer.NIP        // a field of the chosen record
Customer.visible    // a property of the control
```

Ways out: (a) the dot stays, and a column named like a property (`visible`, `enabled`, `label`…) is a compile
error with a hint; (b) properties get a separate sign, for example `Customer:visible` or `Customer@visible`;
(c) the value always explicitly, `Customer.value.NIP`.

## 3. Database: variants

The same operations: loading a record into the form, a list with a filter, a check, a save.

**B1. An own small syntax of queries** (the working notation). The compiler knows the tables and columns from the schema.

```
load form from Customers[id]
source Customers = from Customers where Active and Name contains Search order by Name
let other = first from Customers where NIP == form.NIP and Id != id
save form to Customers[id]
```

Full types without connecting to the database at compilation, independence of the kind of database, no possibility of injection.
The cost is a second small grammar (filter, order, limit, join by a foreign key) and the temptation to let it grow.
A collision of the names of a column and a control must be resolved (`form.NIP`).

**B2. SQL in text with safe insertion.** An insertion `{…}` becomes a parameter of the query, never text.

```
load form from sql"select * from customers where id = {id}"
source Customers = sql"select * from customers where active and name like {'%' + Search + '%'} order by name"
let other = first sql"select name from customers where nip = {NIP} and id <> {id}"
save form to Customers[id]
```

Everybody knows SQL, the full power of the database, columns and controls do not get mixed up. The types of the result require either
an own analysis of SQL (a lot of work) or asking the database for the shape of the result at compilation (compilation that depends on the
database and its kind).

**B3. Only copying by names,** and the queries are named and declared outside the script (a file of queries with the types
of parameters and of the result).

```
load form from Customers[id]
source Customers = query ActiveCustomers(Search)
let other = first query CustomerByNIP(NIP, id)
save form to Customers[id]
```

The smallest language and the easiest validation: the script contains no query. The cost is a third file
and jumping between files for a simple filter.

**Claude's proposal:** A1 (bare names) with way out (a) for properties; for the database B1 in a small scope (one
table, filter, order, limit, `Table[key]`) and B2 as a way out with an explicitly given type of the result when B1 is not
enough.

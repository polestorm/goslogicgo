# The syntax of slogic: where each element comes from

As of 2026-12-20. This document collects the notation of the language in two tables: what we took from other languages, and what
is our own. The decisions and their reasons are in [ADR 0001](adr/0001-scope-and-language.md); here is only an overview.

**The principle (ADR 0001 point 60):** the core of the syntax comes from one family of languages: Go, Rust and Swift. They are
the modern descendants of C: braces, conditions without parentheses, the type after the name. Every deviation from this family has
a written reason. Our own elements are only for the form and the database, because there is nowhere to take those from.

Status: **U** is a decision by the owner, **P** is a proposal to be confirmed.

## 1. Elements taken from other languages

| Element | Notation | Languages that write it the same way | Status |
|---|---|---|---|
| End of a statement | `;` | C, PHP, Rust, Delphi | U |
| Block | `{ … }` | C, PHP, Go, Rust, Swift | U |
| Condition without parentheses, braces required | `if $a > $b { … } else { … }` | Go, Rust, Swift | U |
| Loop with a condition | `while $a > $b { … }` | Rust, Swift | U |
| Loop over rows | `for $row in [Lines] { … }` | Rust, Swift | U |
| Conditional expression | `if $a { $x } else { $y }` | Rust, Swift | U |
| Declaration of a variable | `let $used = …;` | Rust, Swift, JavaScript | U |
| Window variable | `let $unlocked = false;` at the top of the file, outside blocks | a module variable in most languages | U |
| Type after the name | `$from: date` | Rust, Swift, Go, Delphi | U |
| Default value of a parameter | `$to: date = today()` | Swift, PHP, Delphi | U |
| Function | `function gross($net: decimal): decimal { return …; }` | PHP, JavaScript, Delphi (`function`); the type of the result as in Delphi | U |
| Assignment | `=` | C, PHP, Go, Rust, Swift | U |
| Comparison | `==`, `!=`, `<`, `<=`, `>`, `>=` | C, PHP, Go, Rust, Swift | U |
| Logical operators | `and`, `or`, `not` | SQL, Delphi, Python | U, deviation |
| Fallback value | `$a ?? $b` | PHP, Swift, C# | U |
| Empty value | `null` | PHP, C#, SQL | U |
| Comment to the end of the line | `// …` | C, PHP, Go, Rust, Swift, Delphi | U |
| Block comment | `/* … */` | C, PHP, Go, Rust, Swift | U |
| Property after a dot | `[Lines].count` | all | U |
| Function call | `today()` | all | U |
| Insertion in a string | `"ma {$used} towarów"` | Rust, Python, C# | U |
| Names of types | `text`, `int`, `decimal`, `bool`, `date`, `datetime`, `file` | SQL | U |

**SQL takes precedence where data is concerned** (ADR 0001 point 62): it is not one of several equal models,
but a part of the language. Hence the names of types and the words `and`, `or`, `not`.

**There are two deviations from the family.** `and`, `or`, `not` instead of `&&`, `||`, `!`: SQL is a part of the language, so the
same words work in `sql( … )` and outside it. The sign `$` before a variable (ADR 0001 point 93): in a query a variable stands
next to columns and must differ from them, and one notation everywhere is simpler than two.

**Three sources, three signs:** `[x]` is a name from the form, `@x` a name from the database, `$x` is what was made in the script.
Bare names are words of the language, functions and columns inside a query.

**Case of letters** (ADR 0001 point 67): the words of the language can be written in any case (standard: lower case), names
are found regardless of case, and a spelling different from the declaration gives a warning.

**The empty value** (ADR 0001 point 68) works as in C#: empty is equal only to empty, it is neither greater nor
less than anything, and arithmetic with empty gives empty. Inside `sql( … )` the rules of SQL apply.

## 2. Our own elements

| Element | Notation | Nearest model | Status |
|---|---|---|---|
| Name from the form file | `[Price]`, `[OrderForm]` | Access, Excel, SQL Server | U |
| Name from the database | `@Orders` | own | U |
| Query | `sql( select … )` | ordinary SQL inside | U |
| Row with a key | `@Products($row.ProductId).Price` | index of an array | U |
| Copying by names | `fill $row from sql(select Price, Unit …);`, `fill matching [Address] from @Customers([CustomerId]);` | own | U |
| Change of data | `sql(update … );` as a separate statement | SQL | U |
| Current record of the window | `form [CustomerForm] for @Customers as $record;`, then `$record.Id` | `as` in SQL | U |
| Save on navigation | `form [ItemForm] for @Items as $record autosave;` | own | U |
| Binding of a window to a table | `form [OrderForm] for @Orders;` | own | U |
| Binding of a child table | `detail [Lines] for @OrderLines;` | own | U |
| Binding of a table on the screen | `grid [Products] for sql( … );` | own | U |
| Structure of the database | `library sqlmeta;`, then `grid [Fields] for sqlmeta.fields($table);` | own | U |
| Event | `on click in [New] { … }` | Basic, JavaScript | U |
| Event for the controls of a container | `on click in [Digits].* as $b { … }` | asterisk as in SQL and in file names | U |
| Function from a shared file | `Pricing.gross($net, $rate)` | Go (package.function), without `import` | U |
| Variable, parameter, argument of a block | `$id`, `$row.Price`; always with the sign, in code and in a query | PHP | U |
| Emptiness in a query | `sql(select … where LastName.isEmpty)` | own (the same words as outside a query) | U |
| Date arithmetic | `addDays($d, 14)`, `addMonths`, `addYears`, `daysBetween($a, $b)` | own, in code and in a query | U |
| Event for controls of one kind | `on click in [Digits].button as $b { … }` | CSS selector | U |
| Sender of an event | `$b.caption`, `if $b == [Clear] { … }` | own (in Delphi `Sender` with a cast) | U |
| Interception of an action | `before save { … }`, `after save { … }` | SQL triggers | U |
| Actions on data | `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last` | Delphi (`TDataSet`) | U |
| Stop with a message | `fail [Price], "…";` | `raise` in Delphi | U |
| Message in a modal window | `message warning "…" title "…";` | `ShowMessage`, `MessageDlg` in Delphi | U |
| Entry in the debug log | `log "cena = {$row.Price}";` | `console.log`, `OutputDebugString` | U |
| Windows | `open [ProductForm](7);`, `open [ProductForm](7) readonly;`, `new [ProductForm];`, `close;`, `start [Main];` | dBase | U |
| New record with initial values | `new [InvoiceForm] as $inv { $inv.CustomerId = $record.Id; }` | own | U |
| Giving a name | `as $row`, `as $record`, `as $inv` | `as` in SQL | U |
| Window with values from the opener | `open [SalesReport] as $r { $r.From = $start; }`, `open [CustomerReport]($id) as $r { … }` | own | U |
| Composite key | `@Counters("FV", 2026)`, `open [CounterForm]("FV", 2026)` | own | U |
| Loop over the controls of a container | `for $e in [Inputs].number { $e.value = null; }` | own | U |
| Counting loop | `for $i = 1 to 10 step 2 { … }` | BASIC, Pascal | U |
| Leaving a loop, its next turn | `break;`, `continue;` | Pascal, C, PHP, JavaScript | U |
| Array | `let $a: text[];`, `list("x", "y")`, `$a[1]`, `add "z" to $a;` | the type as in C# and TypeScript, numbering as in SQL and BASIC | U |
| Question to the user | `if ask "Usunąć?" { … }`, `ask "…" answers okcancel`, `ask "…" yes "Usuń" no "Anuluj" skip` | `MessageDlg` in Delphi; options as in the attribute `confirm` in sform | U |
| Logged-in person | `login $u.Id as $u.Name;`, `logout;`, `user.id`, `user.name`, `user.isEmpty`; in `app.slogic` `login [LoginWindow];` | user session in web applications | U |
| Result of a window | `let $id = open [CustomerPicker];`, in the window: `close $row.Id;` | function call, `ModalResult` in Delphi | U |
| Rules | `rules { [Rate].visible = …; }`, for a row: `rules in [Lines] as $row { $row."Value" = …; }` | spreadsheet | U |
| Emptiness | `.isSet`, `.isEmpty` | own | U |
| Value before a change | `.old`, `.changed` | SQL triggers, Delphi | U |
| Column named like a word of the language | `$row.@count` (from the database), `$row.[count]` (from the form); usually `$row.Price` | own | U |

## An example with everything at once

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

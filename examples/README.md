# Examples

Each directory is one small, complete program: a database schema, an `app.slogic` file and a pair of files per
window (`Name.sform.xml` for the form, `Name.slogic` for its logic). The examples are the reference for the
syntax while the language is being designed, and later the material for learning it.

| Example | Shows |
|---|---|
| [`shop/`](shop/) | a record form read from and written to a table (`ProductForm`), browsing a large table with search, sorting and paging (`ProductsWindow`), editing a table in place (`CategoriesWindow`) |
| [`orders/`](orders/) | master-detail: an order with its lines in one window (`OrderForm`), a calculated column, a default for a new record, saving both in one transaction; a list with a value computed by the database (`OrdersWindow`) |
| [`invoices/`](invoices/) | a whole small application: a main window with a menu (`MainWindow`), lists and record forms, a master-detail invoice with rules (`InvoiceForm`), a window that returns a value (`CustomerForm`), files with shared functions (`Pricing`, `Numbering`), document numbering inside the save transaction, date arithmetic, the engine-neutral schema file |

Design stage: there is no compiler yet, so nothing checks the `.slogic` files. The form files pass `sform check`.
Comments inside the files are in Polish for now.

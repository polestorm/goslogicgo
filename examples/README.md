# Examples

Each directory is one small, complete program: a pair of files per window (`Name.sform.xml` for the form,
`Name.slogic` for its logic) and, when the program needs them, a database schema and an `app.slogic` file. The examples are the reference for the
syntax while the language is being designed, and later the material for learning it.

| Example | Shows |
|---|---|
| [`calculator/`](calculator/) | the smallest program: one window, no database, no `app.slogic`; rules that recalculate fields |
| [`shop/`](shop/) | a record form read from and written to a table (`ProductForm`), browsing a large table with search, sorting and paging (`ProductsWindow`), editing a table in place (`CategoriesWindow`) |
| [`orders/`](orders/) | master-detail: an order with its lines in one window (`OrderForm`), a calculated column, a default for a new record, saving both in one transaction; a list with a value computed by the database (`OrdersWindow`) |
| [`invoices/`](invoices/) | a whole small application: a main window with a menu (`MainWindow`), lists and record forms, a master-detail invoice with rules (`InvoiceForm`), a window that returns a value (`CustomerForm`), files with shared functions (`Pricing`, `Numbering`), document numbering inside the save transaction, date arithmetic, the engine-neutral schema file |

Every example passes `slogic check DIR`: syntax, tables and columns against the schema, windows and functions.
Names of form controls and types are not checked yet.
The form files pass `sform check`.
Comments inside the files are in Polish for now.

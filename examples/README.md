# Examples

Each directory is one small, complete program: a database schema, an `app.slogic` file and a pair of files per
window (`Name.sform.xml` for the form, `Name.slogic` for its logic). The examples are the reference for the
syntax while the language is being designed, and later the material for learning it.

| Example | Shows |
|---|---|
| [`shop/`](shop/) | a record form read from and written to a table (`ProductForm`), browsing a large table with search, sorting and paging (`ProductsWindow`), editing a table in place (`CategoriesWindow`) |

Design stage: there is no compiler yet, so nothing checks the `.slogic` files, and `ProductForm.sform.xml` uses a
button attribute (`type="save"`) that sform does not have yet. Comments inside the files are in Polish for now.

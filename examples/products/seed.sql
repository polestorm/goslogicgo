insert into "Categories" ("Name", "Vat") values ('Książki', 5);
insert into "Categories" ("Name", "Vat") values ('Elektronika', 23);
insert into "Categories" ("Name", "Vat") values ('Żywność', 8);
insert into "Categories" ("Name", "Vat") values ('Biuro', 23);
insert into "Products" ("Code", "Name", "CategoryId", "Net", "Stock", "Withdrawn") values ('K-001', 'Atlas grzybów', 1, 59.90, 12, NULL);
insert into "Products" ("Code", "Name", "CategoryId", "Net", "Stock", "Withdrawn") values ('E-010', 'Słuchawki nauszne', 2, 249.00, 4, NULL);
insert into "Products" ("Code", "Name", "CategoryId", "Net", "Stock", "Withdrawn") values ('E-011', 'Kabel USB-C 2 m', 2, 29.99, 0, NULL);
insert into "Products" ("Code", "Name", "CategoryId", "Net", "Stock", "Withdrawn") values ('Z-100', 'Kawa ziarnista 1 kg', 3, 74.50, 30, NULL);
insert into "Products" ("Code", "Name", "CategoryId", "Net", "Stock", "Withdrawn") values ('B-007', 'Zszywacz', 4, 18.00, 7, '2026-06-30');

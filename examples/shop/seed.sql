insert into "Categories" ("Name", "Active") values ('Akcesoria', 1);
insert into "Categories" ("Name", "Active") values ('Monitory', 1);
insert into "Categories" ("Name", "Active") values ('Wyprzedaż', 0);
insert into "Products" ("Code", "Name", "CategoryId", "Price", "Stock") values ('KAB-01', 'Kabel USB-C 1 m', 1, 19.90, 120);
insert into "Products" ("Code", "Name", "CategoryId", "Price", "Stock") values ('MYS-02', 'Mysz bezprzewodowa', 1, 89.00, 35);
insert into "Products" ("Code", "Name", "CategoryId", "Price", "Stock") values ('MON-04', 'Monitor 27 cali', 2, 1199.00, 8);
insert into "Products" ("Code", "Name", "CategoryId", "Price", "Stock", "Withdrawn") values ('MON-01', 'Monitor 19 cali', 2, 399.00, 0, '2026-06-30');

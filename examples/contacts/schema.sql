/* Baza przykładu „Kontrahenci”: jedna tabela. */

schema for sqlite;

create table Customers (
    Id       int          primary key auto,
    Name     text         not null unique,
    TaxId    text         ,
    City     text         ,
    Email    text         ,
    Discount decimal(5,2) not null default 0,
    Since    date         ,
    Active   bool         not null default true,
    Notes    text
);

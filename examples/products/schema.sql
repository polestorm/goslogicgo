/* The database of the example „Produkty” (products): products with a category chosen from a list. */

schema for sqlite;

create table Categories (
    Id   int  primary key auto,
    Name text not null unique,
    Vat  int  not null default 23
);

create table Products (
    Id         int           primary key auto,
    Code       text          not null unique,
    Name       text          not null,
    CategoryId int           not null references Categories (Id),
    Net        decimal(12,2) not null,
    Stock      int           not null default 0,
    Withdrawn  date
);

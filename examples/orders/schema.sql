/* Baza przykładu „Zamówienia” (master-detail). Część wspólna SQL dla SQLite, MariaDB/MySQL i PostgreSQL. */

create table Customers (
    Id   integer      primary key,
    Name varchar(200) not null,
    City varchar(100)
);

create table Products (
    Id    integer       primary key,
    Code  varchar(20)   not null unique,
    Name  varchar(200)  not null,
    Price decimal(12,2) not null
);

create table Orders (
    Id         integer     primary key,
    Number     varchar(20) not null unique,
    OrderDate  date        not null,
    CustomerId integer     not null references Customers (Id),
    Notes      text
);

create table OrderLines (
    Id        integer       primary key,
    OrderId   integer       not null references Orders (Id),
    ProductId integer       not null references Products (Id),
    Quantity  decimal(12,3) not null,
    Price     decimal(12,2) not null
);

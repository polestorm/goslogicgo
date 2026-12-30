/* The database of the example „Zamówienia” (orders). The notation is neutral to the engine (ADR 0001 points 86 and 87). */

schema for sqlite;

create table Customers (
    Id   int  primary key auto,
    Name text not null,
    City text
);

create table Products (
    Id    int           primary key auto,
    Code  text          not null unique,
    Name  text          not null,
    Price decimal(12,2) not null
);

create table Orders (
    Id         int  primary key auto,
    Number     text not null unique,
    OrderDate  date not null,
    CustomerId int  not null references Customers (Id),
    Notes      text
);

create table OrderLines (
    Id        int           primary key auto,
    OrderId   int           not null references Orders (Id) on delete cascade,
    ProductId int           not null references Products (Id),
    Quantity  decimal(12,3) not null check (Quantity > 0),
    Price     decimal(12,2) not null,
    constraint LinePrice check (Price >= 0)   -- the name comes back in the message of the database
);

-- The index makes reading the lines of one order faster.
create index OrderLinesByOrder on OrderLines (OrderId);

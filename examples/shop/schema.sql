/* The database of the example „Sklep” (shop). The notation is neutral to the engine (ADR 0001 points 86 and 87). */

schema for sqlite;

create table Categories (
    Id     int  primary key auto,
    Name   text not null unique,
    Active bool not null default true
);

create table Products (
    Id         int           primary key auto,
    Code       text          not null unique,
    Name       text          not null,
    CategoryId int           not null references Categories (Id),
    Price      decimal(12,2) not null,
    Stock      decimal(12,3) ,
    Withdrawn  date          ,
    Notes      text
);

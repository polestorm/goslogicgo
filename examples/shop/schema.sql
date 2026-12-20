/* Baza przykładu „Sklep”. Zapis neutralny wobec silnika (ADR 0001 pkt 86 i 87). */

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

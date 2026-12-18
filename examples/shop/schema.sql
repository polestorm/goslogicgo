/* Baza przykładu „Sklep”. Część wspólna SQL dla SQLite, MariaDB/MySQL i PostgreSQL. */

create table Categories (
    Id     integer      primary key,
    Name   varchar(100) not null unique,
    Active boolean      not null default true
);

create table Products (
    Id         integer       primary key,
    Code       varchar(20)   not null unique,
    Name       varchar(200)  not null,
    CategoryId integer       not null references Categories (Id),
    Price      decimal(12,2) not null,
    Stock      decimal(12,3),
    Withdrawn  date,
    Notes      text
);

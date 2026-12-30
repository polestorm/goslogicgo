/* The database of the example „Faktury” (invoices). Notation neutral to the engine; the first line names the database in use. */

schema for sqlite;

create table Customers (
    Id      int  primary key auto,
    Name    text not null,
    TaxId   text unique,
    City    text,
    PayDays int  not null
);

create table Products (
    Id      int           primary key auto,
    Code    text          not null unique,
    Name    text          not null,
    Price   decimal(12,2) not null,
    VatRate decimal(5,2)  not null
);

create table Invoices (
    Id         int  primary key auto,
    Number     text not null unique,
    IssueDate  date not null,
    CustomerId int  not null references Customers (Id),
    PayDays    int  not null,
    DueDate    date not null,
    PaidDate   date,
    Notes      text
);

create table InvoiceLines (
    Id        int           primary key auto,
    InvoiceId int           not null references Invoices (Id) on delete cascade,
    ProductId int           not null references Products (Id),
    Quantity  decimal(12,3) not null,
    Price     decimal(12,2) not null,
    VatRate   decimal(5,2)  not null
);

/* Counters of document numbers: one row per series and year. */
create table Counters (
    Series text not null,
    Period int  not null,
    Value  int  not null,
    primary key (Series, Period)
);

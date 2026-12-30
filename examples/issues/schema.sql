/* The database of the example „Rejestr niezgodności” (nonconformity register): an exercise for a quality system. */

schema for sqlite;

create table Counters (
    Series text not null,
    Period int  not null,
    Value  int  not null,
    primary key (Series, Period)
);

create table Issues (
    Id          int  primary key auto,
    Number      text not null unique,
    Title       text not null,
    Kind        text not null,
    Status      text not null default 'otwarta',
    Reported    date not null,
    Due         date ,
    Owner       text ,
    Description text ,
    RootCause   text ,
    Correction  text ,
    Closed      date
);

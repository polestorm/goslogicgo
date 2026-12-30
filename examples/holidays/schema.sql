/* The database of the example „Kalendarz świąt” (holiday calendar): days free from work by law in Poland. */

schema for sqlite;

create table Holidays (
    Id      int  primary key auto,
    Day     date not null unique,
    Name    text not null,
    Movable bool not null default false
);

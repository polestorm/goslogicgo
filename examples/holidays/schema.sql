/* Baza przykładu „Kalendarz świąt”: dni ustawowo wolne od pracy w Polsce. */

schema for sqlite;

create table Holidays (
    Id      int  primary key auto,
    Day     date not null unique,
    Name    text not null,
    Movable bool not null default false
);

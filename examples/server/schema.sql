/* The database of the example „Kartoteka na serwerze” (card file on a server). */

schema for postgresql;

create table Books (
    Id     int  primary key auto,
    Title  text not null,
    Author text not null,
    Year   int,
    Shelf  text,
    Read   bool not null default false
);

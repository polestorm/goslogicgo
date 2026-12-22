schema for sqlite;

create table Items (
    Id   int  primary key auto,
    Grp  text not null,
    Name text not null
);

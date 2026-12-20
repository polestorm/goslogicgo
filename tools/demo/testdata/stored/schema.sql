schema for sqlite;

create table Notes (
    Id    int  primary key auto,
    Title text not null,
    Body  text ,
    Done  bool
);

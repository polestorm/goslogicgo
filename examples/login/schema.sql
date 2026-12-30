/* The database of the example „Logowanie” (signing in): users with a password record. The password is not in the database. */

schema for sqlite;

create table Users (
    Id        int      primary key auto,
    Login     text     not null unique,
    FullName  text     not null,
    Role      text     not null,
    Password  text     not null,
    Active    bool     not null default true,
    LastLogin datetime
);

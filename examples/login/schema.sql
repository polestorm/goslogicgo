/* Baza przykładu „Logowanie”: użytkownicy z zapisem hasła. Hasła nie ma w bazie. */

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

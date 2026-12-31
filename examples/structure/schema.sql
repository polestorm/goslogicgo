/* The database of the example „Struktura bazy” (the structure of a database): a small library, to have something to look at. */

schema for sqlite;

create table Authors (
  Id    int primary key auto,
  Name  text not null,
  Born  date
);

create table Books (
  Id        int primary key auto,
  AuthorId  int not null references Authors,
  Title     text not null,
  Isbn      varchar(17) unique,
  Price     decimal(12,2),
  InStock   bool not null default true
);

create index BooksTitle on Books (AuthorId, Title);

create table Loans (
  BookId    int not null references Books,
  LoanedOn  date not null,
  Reader    text not null,
  primary key (BookId, LoanedOn)
);

# Running a slogic program where it is used

This page is for the person who installs a program written in slogic on somebody's machine or server. The author
of the program makes the package with `slogic build`; what that command does is described in
[examples/README.md](../examples/README.md).

## What is needed

One file, `slrun` (`slrun.exe` on Windows), and the directory of every program next to it:

```
slogic/
  slrun            the file that runs programs, about 27 MB
  invoices/        a program: scripts, forms, schema.sql
  stock/           another program
```

`slrun` holds the drivers of SQLite, MySQL and PostgreSQL, the forms and the fonts. Nothing else is installed:
no database client, no runtime, no editor. A program is a directory of text files; a new version of a program
is a new set of those files, and a new version of `slrun` is one file for all the programs. All the programs
next to one `slrun` must work with that version.

`LICENSES.txt` next to `slrun` holds the licences of the software inside it (Go, the database drivers, the fonts). Keep the two
together when you pass them on.

A program may give this file a name of its own (`binary "qms";` in `app.slogic` makes it `qms` or `qms.exe`).

A program may need functions written in Go; its author then sends an `slrun` built with them. Another `slrun` refuses to
start such a program and says which library, or which version of it, is missing
([libraries.md](libraries.md)).

`slrun` is a console program: started with a double click it opens a console next to the window of the
program, and that console shows why a program did not start.

## The three ways to run a program

Its language is its own choice too (`language pl;` in `app.slogic`; without the line it is English).
How a program is shown is its own choice (`runmode` in `app.slogic`); `-runmode` on the command line overrides
it.

| Mode | What happens | Who uses it |
|---|---|---|
| `window` | The program opens in a window of its own (Edge or Chrome without tabs and bars) and ends when the window is closed. Started twice, it shows the window that is already open. | One person, one machine. |
| `browser` | The program opens in a tab of the default browser and runs until it is stopped. | One person, one machine. |
| `server` | Nothing is opened; the program waits for browsers at the address given with `-addr`. | Many people. |

`slrun` without a directory runs the program in its own directory, or the only program in the directories next
to it, or shows a list of them. `slrun invoices` runs that program.

A program shown on the same machine listens on `127.0.0.1:8770`, or on the next free port up to 8789 when that
one is taken, so several programs run side by side. It prints its address and opens it, so nobody has to know
the port. `-addr` names an exact address instead; `slrun` then fails when it is taken.

## The database

**SQLite.** The database is one file in the directory of the program, named in `app.slogic`. On the first start
`slrun` creates it from `schema.sql` and fills it from `seed.sql`. The directory must be writable by the
account that runs the program. Keep the file on a disk of the machine itself: several machines opening one
file over a network share is not supported. Several people share a SQLite program through the `server` mode.

**MySQL or PostgreSQL.** The program has `connection.ini` in its directory:

```
[connection]
host = db.example
user = invoices
pass = the-password
base = invoices
```

The server and the database must exist, and the account must be able to create tables in that database. In a
database without any table of the program `slrun` creates them and reads `seed.sql`. On the first start it
replaces the password in the file with a form encrypted with a key of the machine
(`slogic/machine.key` in the configuration directory of the account: `~/.config`, `~/Library/Application
Support` or `%AppData%`). The file then works on that machine and under that account only; to move the
program, write the password again. The variable `SLOGIC_DATABASE_PASSWORD`, when set, is used instead of the
password in the file, which may then leave it out.

**A new version of the program with a changed schema.** When the tables differ from `schema.sql`, the program
does not start: `slrun` lists the differences and writes them to `migration.sql` in the directory of the
program, with the changes that lose data as comments. Make a copy of the database, read the file, then run
`slrun migrate DIR`. The file that ran is kept in `migrations/`. On SQLite and PostgreSQL a failed file changes
nothing; MySQL cannot take back changes of tables, so there the copy is the only way back. `-schema apply`
makes the changes that lose no data without asking, and `-schema ignore` starts the program on the database as
it is.

## A server for many people

One `slrun` process serves one program to all its users; every browser has its own session in that process.
Several programs are several processes, each with its own address.

```
slrun -runmode server -addr 127.0.0.1:8081 /srv/slogic/invoices
```

- **Signing in.** Use the server mode with programs that sign people in (`login [Window];` in `app.slogic`).
  A program without it does not tell browsers apart.
- **Sessions** live in the memory of the process: they end after 12 hours without a request and when the
  process stops, and people sign in again.
- **HTTPS.** `slrun` speaks HTTP only. Put a proxy in front of it that ends HTTPS, keep `slrun` on `127.0.0.1`,
  and have the proxy send `X-Forwarded-Proto: https`: the session cookie is then marked `Secure`.
- **Several programs under one host name**, on different ports, keep their sessions apart: the session cookie
  of every program has a name of its own. A program also works under a path (`example/invoices/`) when the proxy
  takes the path off before it passes the request on: the pages address everything relative to themselves.
- **Open requests.** Every page keeps one request open to hear about changes. The proxy must not buffer
  answers and must not cut idle requests after a short time.

A proxy with Caddy:

```
invoices.example {
	reverse_proxy 127.0.0.1:8081
}
```

Two programs under one host name, each under its path:

```
example {
	handle_path /invoices/* {
		reverse_proxy 127.0.0.1:8081
	}
	handle_path /stock/* {
		reverse_proxy 127.0.0.1:8082
	}
}
```

and with nginx, inside a `server` block that ends HTTPS:

```
location / {
	proxy_pass http://127.0.0.1:8081;
	proxy_http_version 1.1;
	proxy_set_header Host $host;
	proxy_set_header X-Forwarded-Proto $scheme;
	proxy_buffering off;
	proxy_read_timeout 1h;
}
```

### As a service on Linux

An account of its own, which owns the directory of the program and nothing else:

```
useradd --system --home /srv/slogic --shell /usr/sbin/nologin slogic
chown -R slogic: /srv/slogic/invoices
chmod 750 /srv/slogic/invoices
```

`/etc/systemd/system/slogic-invoices.service`:

```
[Unit]
Description=slogic: invoices
After=network.target

[Service]
User=slogic
WorkingDirectory=/srv/slogic
ExecStart=/srv/slogic/slrun -runmode server -addr 127.0.0.1:8081 /srv/slogic/invoices
Environment=SLOGIC_DATABASE_PASSWORD=...
Restart=on-failure
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/srv/slogic

[Install]
WantedBy=multi-user.target
```

Leave `Environment` out for a SQLite program or when the password is in `connection.ini`; with it, keep the
unit file readable by root only. What `slrun` prints, such as the list of differences of a database, goes to
the journal: `journalctl -u slogic-invoices`. A program stopped by a schema difference ends with an error;
`Restart=on-failure` starts it again and again, so after a new version look at the journal.

On Windows `slrun` has no service of its own: start it at sign-in or with the Task Scheduler, or wrap it with
a service manager.

### What the account needs

| Path | Access | Why |
|---|---|---|
| `slrun` | read, execute | |
| the directory of the program | read and write | the SQLite file and its journal, `connection.ini` with the encrypted password, `migration.sql`, `migrations/` |
| the configuration directory of the account | read and write | the key of the machine, what users chose in the forms |
| the cache directory of the account | read and write | the mark of a running program in the `window` mode |

Nobody else needs to read the directory of the program: it holds the database or the way to it.

## Copies of the database

- **SQLite.** The database is the one file named in `app.slogic`. Copy it while the program is stopped, or
  with the SQLite tool while it runs: `sqlite3 invoices.db ".backup copy.db"`. A plain copy of the file of a
  running program may hold half of a change.
- **MySQL and PostgreSQL.** Use the tools of the server (`mysqldump`, `pg_dump`); `slrun` keeps nothing of the
  data outside the database.
- Copy `migrations/` with the database: it says which changes of tables ran, and when.
- Make a copy before `slrun migrate` and before a new version of the program.

## A new version

1. Stop the program.
2. Copy the database.
3. Replace the files of the program (the package from `slogic build`); leave the database, `connection.ini`
   and `migrations/` where they are. Replace `slrun` when the author sent a new one.
4. Start the program. When it stops with a list of differences, follow "A new version of the program with a
   changed schema" above.

## What has been tried

As of 2026-12-23: the examples pass their tests on SQLite, MySQL 9.6 and PostgreSQL 19 on macOS. A packaged
program with SQLite ran as a server on Linux (amd64), on macOS (arm64) and on Windows 11 on ARM (the arm64 file,
and the amd64 file under emulation). Two programs ran under paths of one host name behind a small test proxy, one of them with signing in. On Windows a double click on `slrun.exe` showed the list of programs, and the chosen program opened. Not tried yet: the `browser` mode on Windows, a database server on another machine or with an encrypted connection, the proxy and service files above, and
MariaDB.

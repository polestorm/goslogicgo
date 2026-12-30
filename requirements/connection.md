# The connection file (`connection`)

Source: decision 159 in ADR 0001.

Status: accepted

| Id | Requirement |
|---|---|
| CONN-001 | `Parse` reads `connection.ini`: the section `[connection]`, the fields `engine`, `host`, `port`, `user`, `pass`, `base`, comments from `;` or `#`; a value in quotes keeps its spaces. An unknown field, a field given twice, another section, a bad port, an `engine` other than `mysql` and `postgresql`, and a missing `base` are errors with a line number. |
| CONN-002 | `Seal` replaces a plain password with a notation encrypted with the key of the machine (AES-256-GCM) and changes no other byte of the file; it does not touch an empty password or one already encrypted. `Reveal` gives back the password from both notations, and with another key reports that the password has to be typed again. |
| CONN-003 | `tools/slrun` runs a program with a connection file on MySQL and PostgreSQL: on the first run it encrypts the password in the file, the variable `SLOGIC_DATABASE_PASSWORD` wins over the file, the password does not get into messages, in a database without any table of the schema it creates the tables and reads `seed.sql`, a database with some of the tables is reported as an error, and without the consent of the tool (`Program.Servers`) only programs on SQLite are run. |
| CONN-004 | The key of the machine is made once: programs that start at the same moment get the same key, none reads a key that is half written, and only the key file stays in the directory. |

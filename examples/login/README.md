# Signing in

Sample data. The database holds the record of a password made by `passwordHash` (PBKDF2 with HMAC-SHA-256, the salt and the number
of iterations in the record), and no passwords. The table below exists only so that the example can be tried out.
The salts in `seed.sql` are fixed so that the file does not change. `passwordHash` draws a salt for every password.

| Login | Password | Remarks |
|---|---|---|
| `anna` | `tajne123` |  |
| `jan` | `kontrola!` |  |
| `maria` | `Faktura2026` |  |
| `piotr` | `paleta-7` |  |
| `ewa` | `zażółć gęślą` |  |
| `tomasz` | `dawne-haslo` | account disabled |

The sign-in window ends with the statement `login`, and `login [LoginWindow];` in `app.slogic` closes the rest of the program
to people who are not signed in. The start window reads the signed-in person through `user.id`, lets them change the password (the new
record is made by `passwordHash`) and sign out (`logout`).

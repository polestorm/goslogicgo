# Logowanie

Dane przykładowe. W bazie jest zapis hasła zrobiony przez `passwordHash` (PBKDF2 z HMAC-SHA-256, sól i liczba
iteracji w zapisie), haseł nie ma; tabela niżej istnieje tylko po to, żeby przykład dało się wypróbować.
Sole w `seed.sql` są stałe, żeby plik się nie zmieniał; `passwordHash` losuje sól przy każdym haśle.

| Login | Hasło | Uwagi |
|---|---|---|
| `anna` | `tajne123` |  |
| `jan` | `kontrola!` |  |
| `maria` | `Faktura2026` |  |
| `piotr` | `paleta-7` |  |
| `ewa` | `zażółć gęślą` |  |
| `tomasz` | `dawne-haslo` | konto wyłączone |

Okno po zalogowaniu pozwala zmienić hasło: nowy zapis robi `passwordHash`.

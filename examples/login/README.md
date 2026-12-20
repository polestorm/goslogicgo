# Logowanie

Dane przykładowe. W bazie jest sól i skrót `sha256(sól + hasło)`, haseł nie ma; tabela niżej istnieje tylko po
to, żeby przykład dało się wypróbować.

| Login | Hasło | Uwagi |
|---|---|---|
| `anna` | `tajne123` |  |
| `jan` | `kontrola!` |  |
| `maria` | `Faktura2026` |  |
| `piotr` | `paleta-7` |  |
| `ewa` | `zażółć gęślą` |  |
| `tomasz` | `dawne-haslo` | konto wyłączone |

To pokaz zapisu, nie wzór ochrony haseł: pojedynczy SHA-256 liczy się zbyt szybko, żeby chronić hasła po
wycieku bazy (plan: `docs/adr/open-questions.md`, pkt 20d).

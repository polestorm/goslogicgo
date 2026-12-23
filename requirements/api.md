# Repozytorium i API

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie ma test, a każde odwołanie `REQ:` wskazuje istniejące wymaganie. |
| API-002 | Katalog główny ma najwyżej `LICENSE`, `NOTICE`, `README.md`, `go.mod`; szkielet `docs/` i `requirements/` jest na miejscu. |
| API-003 | Każdy `go.mod` ma `go 1.26`; CI testuje na `["1.26", "stable"]`. |
| API-004 | Błąd ma stały kod, komunikat po angielsku oraz wiersz i kolumnę (w znakach). |
| API-005 | Każdy kod błędu jest opisany w `docs/errors.md`, a każdy kod z tego pliku istnieje w kodzie. |
| API-006 | `syntax.Vocab()` daje narzędziom słownik języka: każde słowo zastrzeżone, czynność, typ i funkcja wbudowana ma w nim wpis z opisem, liczba argumentów funkcji zgadza się z parserem, a dostępność w kodzie ze sprawdzaniem programu. |
| API-007 | `form.Form.Events()` daje narzędziom zdarzenia kontrolek jednego formularza: nazwę, rodzaje elementów i nazwane kontrolki, które je zgłaszają, znacznik zdarzenia wiersza i wzorzec do wstawienia. Lista pochodzi ze słownika biblioteki formularzy, nie z własnej tablicy; zdarzeń samego okna na niej nie ma (są w `syntax.Vocab()`). |

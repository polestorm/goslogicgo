# Biblioteka barcode

Decyzje: ADR 0001 pkt 176. Kod: `libraries/barcode`.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| BAR-001 | Każdy rodzaj kodu ma funkcję o swojej nazwie, która z tekstu daje plik SVG. Nazwę rodzaju w `svg`, `png`, `fits` i `caption` pisze się dowolną wielkością liter. |
| BAR-002 | Tekst, którego kod nie przyjmuje albo nie mieści, daje komunikat dla użytkownika po angielsku i po polsku, z nazwą kodu; `fits` mówi to samo bez komunikatu, a dla pustej wartości `false`. |
| BAR-003 | `caption` daje podpis pod kod liniowy, z cyfrą kontrolną, a dla kodu dwuwymiarowego wartość pustą. |
| BAR-004 | `svg` i `png` przyjmują szerokość modułu w milimetrach i w pikselach; nieznany rodzaj i rozmiar spoza granic to błąd programu. |
| BAR-005 | Kod odczytany obcym czytnikiem daje zapisany tekst. |

# Pytania otwarte

Stan na 2026-12-19. Rozstrzygnięcie trafia do ADR, a wpis stąd znika. Zapis składni jest rozstrzygnięty
w całości (`docs/syntax.md`); poniżej zostały pytania o działanie i o projekt.

## Język

1. **Słowo na stałą wspólną kilku okien** (ADR 0001 pkt 84): dziś funkcja bez parametrów, `Pricing.vatRate()`.
1b. **Listowanie tabel z katalogu schematu w kodzie** (ADR 0001 pkt 79, poza pierwszą wersją).
2. **`result="…"` na przycisku w sform a `close wartość;`** (ADR 0001 pkt 76): uzgodnić z sesją SFORM.
3. **Podpowiedź z możliwością nadpisania** (pomysł Michała, 2026-12-18, „kiedyś”): reguła ustala wartość pola,
   dopóki użytkownik sam go nie edytował. Zapisy: `[Salary] = [Hours] * [Rate] unless edited;` albo wariant
   Michała bez nowego słowa `[Salary] = if [Salary].edited { [Salary] } else { [Hours] * [Rate] };`, który wymaga
   wyjątku od zakazu cykli (reguła może odwołać się do własnej wartości tylko jako cały wynik jednej gałęzi).
   Do ustalenia: kiedy pole wraca do liczenia (wyczyszczenie?), jak traktować wartość wczytaną z bazy, różnica
   między `.edited` a `.changed`.
5. **Jawny blok transakcji** (`transaction { … }`, ADR 0001 pkt 72): co robi `fail` w bloku i po nim, czy blok
   w pętli zatwierdza się przy każdym obrocie; projektować na konkretnym przypadku.
6. **Liczba wierszy zmienionych** przez `sql(update …)` (ADR 0001 pkt 70).
6a. **Odświeżenie listy po zmianie danych gdzie indziej** (ADR 0001 pkt 118): lista faktur po zamknięciu okna
    faktury, w którym coś zapisano. Czy siatka pobiera dane sama po powrocie do okna, czy potrzebne jest
    polecenie `refresh [Siatka];`.
7. **Jawna lista par pole i kolumna w wiązaniu** (ADR 0001 pkt 73, odłożone).

## Baza

10. **Szczegóły pliku ze schematem** (ADR 0001 pkt 86 i 87): domyślne odwzorowanie sześciu typów w każdym silniku, co program porównuje z bazą przy starcie.
    Parser schematu (2026-12-20) przyjął kilka szczegółów jako propozycje, opisane w `docs/spec.md` rozdział 13:
    równoważne nazwy typów, obowiązkową precyzję `decimal`, listę ograniczeń przyjmowanych i odrzucanych
    (m.in. brak `on delete`, `check`, indeksów). Do potwierdzenia.
12. **Osobny moduł `gosqlgo`** (pomysł Michała, 2026-12-19): parser SQL oraz narzędzie, które łączy się z bazą
    (PostgreSQL, SQLite, MySQL/MariaDB) i wypisuje jej strukturę jako SQL. Do ustalenia: jeden moduł czy dwa
    (parser nie potrzebuje zależności, połączenie z bazą wymaga sterowników spoza rodziny, czyli wyjątków
    od litery „I” opisanych w ADR i `NOTICE`), i czy parser zaczyna jako pakiet tego repozytorium.

## Uzgodnienia z sform

13. **Plik sform z `onclick="Nazwa"`** (pisany dla programu w Go) użyty ze slogic: czy skrypt obsługuje wtedy
    `on Nazwa { … }`, czy kompilator każe atrybut usunąć (ADR 0001 pkt 38).
14. **Szukanie w kolumnie wyboru bez `source`** (ADR 0001 pkt 117): sform przyjmuje już taką kolumnę (`515555f`);
    działać zacznie z wejściem dla programów spoza Go (ta sama sprawa co pkt 17).
16. **Okno otwarte do odczytu** (`open … readonly`, ADR 0001 pkt 63): zablokowanie całego okna z zewnątrz.
16a. **Siatka bez kolumn wypisanych w pliku** (kolumny ze schematu, ADR 0001 pkt 79) i **menu głównego okna
     widoczne przy otwartych oknach** (pkt 78).
17. **Druga droga wiązania w sform dla programu, który nie jest strukturą Go** (wariant B: slogic interpretuje,
    wynika z ADR 0002 K7). Sesja SFORM zadała 16 pytań, odpowiedzi wysłane 2026-12-20; API zaproponuje w swoim
    ADR. Uzgodnione wstępnie: jeden obiekt programu, jedno wejście (okno, element, zdarzenie, argumenty),
    sform trzyma stan kontrolek, slogic czyta i pisze go przez okno; `before`/`after` robi slogic wokół własnego
    `save`; okno modalne blokuje wywołanie; wiersze siatki daje slogic. Prośby slogic: osobny rodzaj błędu dla
    `fail`, sprawdzenie pól na żądanie, otwarcie okna w dwóch krokach (utwórz, potem pokaż), zmiana komórek
    wiersza w zdarzeniu. Do Michała w sesji SFORM: kto trzyma wartości pól i typ wyniku okna.
    Stan 2026-12-20: ADR 0047 sform zatwierdzony przez Michała (stan trzyma sform, wynik okna w swoim typie); krok 1
    jest w gosformgo `dd3bedb` (`AddProgram`, `Listens`, `Handle`, `Get`/`Set`, `UserError`), na razie bez siatek,
    pól wyboru i list ze źródłem; następny krok to okna w dwóch krokach i `Validate`.
18. **Rozszerzenia strony HTML** poza słownik sform: jak wiązanie zgłasza swoje nazwy i typy kompilatorowi.
19. **Los mostu sform ↔ gopasgo** (ADR 0036 sform pkt 1–8): druga droga czy porzucony.
20. **Drugi odbiorca:** czy język ma działać bez sform (skrypt wsadowy na samej bazie, zadanie okresowe).
20a. **Funkcje ogólne działające na kontrolkach dowolnego formularza** (kierunek Michała, ADR 0001 pkt 106).
     Wymaga: typu „okno” i „kontrolka” jako parametru, przez który wolno zmieniać właściwości (dziś parametry są
     tylko do odczytu); przejścia po kontrolkach według rodzaju (`[Kontener].rodzaj`, pkt 100); zgody, żeby plik
     wspólny dostawał kontrolki przez parametr, choć nie zna ich z nazwy (pkt 84); reguły dla atrybutów
     nieoddanych przez `var` (pkt 51: funkcja ogólna działałaby tylko tam, gdzie plik formularza na to
     pozwala); po stronie sform zmiany układu w biegu i ewentualnie wyglądu (kolory).
20b. **Tablice jednowymiarowe** (uwaga Michała, ADR 0001 pkt 123): pewnie się przydadzą, gdy slogic będzie robił
     więcej lokalnie, poza bazą. Nie do MVP; wracamy, gdy przykład ich zażąda.
10a. **Plik połączenia i hasła** (ADR 0001 pkt 125): nazwa i układ pliku (wzór INI), które pola (adres, port, baza,
     użytkownik, hasło), czym szyfrowane jest hasło po pierwszym udanym połączeniu i gdzie leży klucz; czy
     nadaje się do tego `gosettingsgo`.
10c. **Klucz obcy z kilku kolumn** (ADR 0001 pkt 126): odrzucany przez plik schematu do pierwszego przykładu; wymaga
     wiązania `detail` i listy pola wyboru po kilku kolumnach.
10d. **Rozstrzygnięcia, które przyjęło sprawdzanie typów (P)** (2026-12-20, do potwierdzenia przez Michała):
     `+` łączy dwa teksty; `round(x)` daje `int`, a `round(x, n)` daje `decimal`; `div` i `mod` dają `int`;
     `date` wchodzi do `datetime` i daje się z nim porównać; pole `<number>` bez kolumny w bazie jest „liczbą”,
     która wchodzi do `int` i do `decimal`; `let $x = sql(select …)` z jedną kolumną daje wartość, a z kilkoma
     wiersz; kolumna nazwana `Value` na wierszu wymaga cudzysłowu (`$row."Value"`, skutek pkt 131, przykład
     `orders` został tak poprawiony).
10e. **Rozstrzygnięcia, które przyjęła maszyna (P)** (2026-12-20, do potwierdzenia przez Michała): `div` i `mod`
     liczb ujemnych obcinają ku zeru (`div(-7, 2)` to -3, `mod(-7, 2)` to -1), jak w silnikach baz; teksty
     porównuje się bajt po bajcie, bez reguł języka; limit to milion kroków na zdarzenie, 200 poziomów wywołań,
     tekst do 1 MiB i liczba do 200 cyfr; liczba całkowita ma 64 bity, a przekroczenie zatrzymuje zdarzenie
     błędem `run.overflow`; pusty tekst odczytany z pola jest wartością pustą; `fail [Pole], "…"` niesie nazwę
     pola, ale sform nie ma jeszcze wejścia, które postawiłoby na nim kursor.
10f. **Liczby dziesiętne w SQLite** (2026-12-20, wynik pomiaru w `docs/testing.md`): SQLite nie ma typu
     dziesiętnego, więc `/` i `round` w zapytaniu liczą na ułamkach binarnych i `round(2.675, 2)` daje 2,67
     zamiast 2,68. W kodzie skryptu rachunek jest dokładny. Możliwości: (a) przyjąć i opisać różnicę dla
     SQLite, (b) trzymać kwoty w SQLite jako liczby całkowite w najmniejszej jednostce i przeliczać w `sqltext`,
     (c) rejestrować w połączeniu własne funkcje dziesiętne (wymaga sterownika, który na to pozwala).
     Dotyczy też pkt 113 (10 miejsc po przecinku) i 114.
     Od 2026-12-27 zapis wyrażenia do kolumny też zaokrągla SQLite, więc wpisane w zapytaniu `1.005` daje 1,00,
     a ta sama liczba ze zmiennej skryptu 1,01.
10g. **Kolejność w `update` na MySQL** (2026-12-27, z testu `TestColumnPlaces`): `update T set A = 1, B = A` daje
     w MySQL `B` równe nowemu `A`, a w SQLite i PostgreSQL staremu, jak w standardzie SQL. Możliwości: (a) opisać
     różnicę, (b) zgłaszać przy sprawdzaniu programu dla MySQL kolumnę użytą po jej zmianie w tym samym `update`.
     Propozycja: (b).
20c. **Braki języka, które wyszły przy działających przykładach** (2026-12-20, do decyzji Michała):
     (1) nie ma funkcji, która składa datę z roku, miesiąca i dnia, ani dnia tygodnia; przykład `holidays`
     obchodzi to funkcjami `Calendar.day` i `Calendar.weekday`; (2) pusty tekst w zapytaniu jest `NULL`, więc
     `'%' || [Search] || '%'` przy pustym polu nie znajduje nic i trzeba pisać `coalesce([Search], '')`;
     (3) polecenie `open [Okno](…);` nie czeka, więc kod po nim biegnie przed zamknięciem okna; żeby
     przeliczyć coś po powrocie, trzeba napisać `let $id = open …;`; (4) słowa czynności (`next`, `first`, …)
     nie mogą być nazwą funkcji, a sform nie pozwala nazwać kontrolki `Action`; (5) reguła nie może pytać
     bazy, więc liczniki pod listą wymagają funkcji wołanej ręcznie po każdej zmianie.     (6) wyszukiwanie w polu wyboru i `like` na SQLite nie zrównują wielkości polskich liter („ż” nie znajduje
     „Żywność”); (7) kolumna wyliczana w zapytaniu siatki ma typ tylko wtedy, gdy mówi go `cast`, `round` albo
     `count`, inaczej siatka pokazuje ją jak tekst.
20d. **Skróty haseł** (2026-12-20, propozycja Claude'a do decyzji Michała). Stan: skrypt ma funkcję
     `sha256(tekst)` (biblioteka standardowa Go, wynik sprawdzony wektorami FIPS 180-4), dopisaną jako
     propozycja, żeby przykład `login` działał; baza trzyma sól i `sha256(sól + hasło)`. Plan:
     (1) **bez MD5 i SHA-1**: oba są złamane jako skróty, a do haseł nie nadaje się żaden szybki skrót;
     funkcję `md5` dopisujemy tylko wtedy, gdy trzeba czytać cudzą, starą bazę, i wtedy pod nazwą, która to
     mówi; (2) **hasła przez funkcję celową, nie przez goły skrót**: `passwordHash(hasło): text` i
     `passwordVerify(hasło, zapis): bool`, zapis w jednym polu `pbkdf2-sha256$iteracje$sól$skrót`
     (PBKDF2-HMAC-SHA256 z RFC 8018 da się napisać na `crypto/hmac` i `crypto/sha256` bez zależności spoza
     biblioteki standardowej; wektory z RFC 7914 §11); sól losuje funkcja, więc skrypt jej nie widzi, a
     liczba iteracji w zapisie pozwala ją podnosić bez migracji; porównanie w stałym czasie
     (`crypto/subtle`); (3) **losowość i koszt a determinizm maszyny**: `passwordHash` potrzebuje źródła
     losowości podanego z zewnątrz jak `Today` (w testach stałe), a koszt PBKDF2 trzeba wliczyć w limit
     kroków jako stałą; (4) **nieudane próby**: `fail` cofa transakcję zdarzenia, więc skrypt nie może dziś
     zapisać nieudanej próby i odmówić w tym samym zdarzeniu; blokada konta po N próbach wymaga decyzji
     (np. zapis, który przeżywa `fail`, albo licznik po stronie hosta); (5) `sha256` zostaje jako zwykła
     funkcja do sum kontrolnych. Do rozstrzygnięcia też: `slogic check` nie zgłasza pola `<edit>` na
     kolumnie `datetime` (błąd wychodzi dopiero przy otwarciu okna).
     **Rozstrzygnięte 2026-12-20** (pkt 20c): siedem braków zamknęły decyzje 134–140 w ADR 0001. Zostają
     do potwierdzenia dwa doprecyzowania Claude'a: wyjątek dla wartości zapisywanej wprost w kolumnie
     (pkt 135) i brak zapisu dla okna, na które blok nie czeka (pkt 134).
20e. **Odświeżanie reguł co jakiś czas** (2026-12-20, Michał: „dodać jakąś składnię pozwalającą odświeżać
     pewne reguły również na bazie timera; nie wiem jeszcze jaka składnia”). Powód: po pkt 141 reguła
     czytająca bazę nie widzi zmian innej sesji do własnego zapisu albo otwarcia okna. Propozycje zapisu
     (Claude): (A) dopisek przy bloku reguł, `rules every 30s { … }`; (B) dopisek przy jednej regule,
     `[Open] = sql(…) every 30s;`; (C) zdarzenie zegara i polecenie, `on timer 30s { refresh; }`. Do
     rozstrzygnięcia razem: czy to samo odświeża siatki, najmniejszy odstęp, co się dzieje, gdy okno czeka
     na inne okno. Wymaga zegara po stronie sform (dziś go nie ma dla programu; do uzgodnienia z SFORM).
     **Odłożone 2026-12-20** (Michał: „zgoda, odkładamy zegar”). Gdy wróci, punktem wyjścia jest zapis B:
     `every` przy regule, która czyta bazę; reguły zależne liczą się same, a `every` przy regule bez
     zapytania jest błędem. Ważniejsza od świeżości widoku jest kontrola nadpisania przy `save` (dziś
     wygrywa ostatni zapis); ta sprawa idzie pierwsza.
     Wyjątek z pkt 135 potwierdzony 2026-12-20 w postaci zrównanej z `save` (opis w pkt 135).
     **Rozstrzygnięte 2026-12-20** (pkt 20d): decyzja 143 w ADR 0001. Zostaje otwarte: zapis nieudanych prób
     logowania mimo `fail` oraz `slogic check` dla pola `<edit>` na kolumnie `datetime`.


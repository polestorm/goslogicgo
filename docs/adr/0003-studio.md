# 0003 Edytor projektu (studio)

Status: **propozycja** · 2026-12-21. Zlecenie Michała z 2026-12-20: „zaprojektuj i zaproponuj (bez mojej
ingerencji) aplikację w Go pozwalającą na tworzenie wizualne skryptów sform oraz pisanie skryptu programu
slogic”. Projekt i prototyp przygotował Claude; żadna decyzja niżej nie jest jeszcze potwierdzona.

Oznaczenia jak w ADR 0001: **[U]** ustalone z Michałem, **[P]** propozycja Claude'a, **[O]** otwarte.

## Kontekst

Program slogic to katalog plików: `app.slogic`, pary `Nazwa.sform.xml` + `Nazwa.slogic`, schemat bazy. Do tej
pory pisało się je w zwykłym edytorze, sprawdzało poleceniem `slogic check` i oglądało przez `tools/demo`.
Michał opisał edytor jednej strony:

    [pliki projektu]   [podgląd formularza]      [treść slogic]
                       [treść formularza sform]

z podświetlaniem składni, rozdzielaczami i chowaniem paneli, z tworzeniem nowego okna po nazwie („new unit”),
a w następnej wersji z wstawianiem kontrolek i listą właściwości działającą na żywo w kodzie i w podglądzie.
Biblioteka formularzy zdecydowała już wcześniej o własnym kreatorze webowym, który jest edytorem pliku sform
i zachowuje komentarze oraz formatowanie (gosformgo, ADR 0006 pkt 28–29).

## Co jest zbudowane

`tools/studio`, osobny moduł jak `tools/demo`. Uruchomienie: `studio [-addr HOST:PORT] KATALOG`, strona pod
`http://127.0.0.1:8779/`. Prototyp działa na przykładach z `examples/`.

| Część | Stan |
|---|---|
| lista plików projektu: plik programu, okna (formularz + skrypt), pliki bazy | działa |
| nowe okno po nazwie: dwa pliki ze szkieletem, od razu poprawny program | działa |
| edytor tekstu z podświetlaniem slogic, sform (XML) i SQL, numery wierszy, wcięcia, cofanie | działa |
| podgląd formularza na żywo z niezapisanego tekstu (`sform.Preview`) | działa |
| błędy i ostrzeżenia całego programu podczas pisania, z wierszem; kliknięcie prowadzi do miejsca | działa |
| działający program w panelu podglądu albo w nowej karcie, z dziennikiem debug | działa |
| zapis (Ctrl+S) wszystkich zmienionych plików | działa |
| rozdzielacze paneli i chowanie każdego panelu; układ pamięta przeglądarka | działa |
| paleta kontrolek ze słownika sform: kliknięcie wstawia pod kursorem w pliku | działa |
| przeciągnięcie kontrolki z palety do podglądu: przed elementem, za nim albo do środka kontenera | działa |
| lista właściwości znacznika pod kursorem; zmiana trafia do tekstu i do podglądu | działa |
| kliknięcie elementu w podglądzie zaznacza jego znacznik w pliku i odwrotnie | działa |
| zdarzenia kontrolki: kliknięcie prowadzi do bloku `on … in [Nazwa]` albo go dopisuje | działa |
| zmiana kolejności elementów myszą w podglądzie | nie ma (pkt 9) |
| okno bazy: tworzenie bazy SQLite, edytor tabel, podgląd wierszy, zakładanie bazy od nowa | działa (pkt 13–16) |
| okno listy i okno rekordu tworzone z tabeli | działa (pkt 17) |
| usuwanie i zmiana nazwy okna albo kontrolki | nie ma (pkt 10) |
| podpowiadanie nazw w skrypcie | nie ma (pkt 11) |

## Decyzje projektu

1. **[P] Tekst pliku jest jedynym źródłem prawdy.** Edytor nie ma własnego modelu formularza. Lista właściwości
   i paleta zmieniają tekst: jeden znacznik albo jeden atrybut, reszta pliku (wcięcia, komentarze, kolejność)
   zostaje nietknięta. Plik pisany ręcznie i plik klikany to ten sam plik, a praca ręczna i wizualna mogą się
   przeplatać, tak jak zakłada ADR 0006 biblioteki formularzy. Cofanie (Ctrl+Z) obejmuje też zmiany z listy
   właściwości, bo trafiają do pola tekstowego jak wpisane z klawiatury.

2. **[P] Strona nie zna języków.** Kolory, błędy, lista kontrolek, lista właściwości i znacznik pod kursorem
   pochodzą z serwera w Go. Strona trzyma tylko teksty otwartych plików i układ paneli. Nic nie jest utrzymywane
   równolegle w Go i w JavaScripcie:
   - słowa języka dla podświetlania daje `syntax.Keywords()` i `syntax.Types` (opis dla `gohighlightgo` powstaje
     z nich przy starcie);
   - paletę i właściwości daje `sform.Vocabulary()`, więc nowy element albo atrybut biblioteki pojawia się
     w edytorze sam;
   - błędy daje `check.Load`, ten sam co w `slogic check`.

3. **[P] Szkice żyją w pamięci, dysk zmienia dopiero zapis.** Sprawdzanie i podgląd widzą tekst z edytora przez
   nakładkę na katalog programu. Program uruchomiony w panelu działa z plików zapisanych. Nie ma zapisu
   samoczynnego: plik w połowie napisany nie powinien trafiać na dysk ani do działającego programu. Strona
   ostrzega przy zamykaniu karty z niezapisanymi zmianami.

4. **[P] Dwa podglądy.** „Podgląd formularza” pokazuje okno bez programu, z przykładowymi danymi, i odświeża się
   przy każdej zmianie tekstu. „Program” to prawdziwy program z bazą, taki jak w `tools/demo -watch -debug`;
   po zapisie wczytuje się od nowa. Program z błędami działa w ostatniej poprawnej wersji, a panel mówi o tym.

5. **[P] Nowe okno to dwa pliki i nic więcej.** Michał opisał to jako „tworzy 2 pliki i dopisuje do app”. W języku
   `app.slogic` nie ma listy okien: okno dołącza się przez użycie nazwy (ADR 0001 pkt 78, 83, 102). Edytor
   tworzy więc `Nazwa.sform.xml` i `Nazwa.slogic`, a `app.slogic` zakłada tylko wtedy, gdy język tego wymaga:
   program dostaje drugie okno i nie ma jeszcze pliku programu; wpisuje wtedy `start [PierwszeOkno];`.
   Istniejącego `app.slogic` nie zmienia. Lista okien w panelu pochodzi z katalogu.

6. **[P] Własny edytor tekstu, bez cudzej biblioteki.** Pole tekstowe z przezroczystym tekstem leży na
   pokolorowanym tekście; kolory liczy serwer (`gohighlightgo`). Rodzina go*go nie bierze zależności spoza
   rodziny, a edytory w rodzaju CodeMirror to duże cudze biblioteki JavaScript. Cena: nie ma wielu kursorów,
   zwijania bloków ani wyszukiwania z zamianą, a przy bardzo dużych plikach kolorowanie po każdym znaku
   będzie widoczne. Pliki programu slogic są małe, więc na dziś to wystarcza.

7. **[P] Tylko ta maszyna, tylko pliki programu.** Serwer odpowiada wyłącznie na żądania z adresu lokalnego,
   skierowane do nazwy lokalnej i pochodzące z własnej strony (obca strona w przeglądarce nie może nic zapisać).
   Czyta i zapisuje tylko pliki `.slogic`, `.sform.xml` i `.sql` leżące wprost w katalogu programu; zapis idzie
   przez plik tymczasowy, a nowe okno nigdy nie nadpisuje istniejącego pliku.

8. **[P] Miejsce w repozytorium.** `tools/studio` jest osobnym modułem w `goslogicgo`, bo potrzebuje obu
   bibliotek (slogic i sform), sterownika SQLite i `gohighlightgo`, a moduł główny nie ma żadnej z tych
   zależności. Uruchamianie programu dzieli z `tools/demo` przez nowy pakiet `tools/demo/program`. Zmiany
   w istniejącym kodzie są dwie i małe: ten pakiet (przeniesienie kodu z `tools/demo/main.go`) oraz
   `syntax.Keywords()`. W gosformgo nic nie zmieniono.

## Plan następnej wersji

9. **[P] Zmiana kolejności myszą.** Wstawianie przez przeciągnięcie już działa: kontrolkę z palety upuszcza się
   w podglądzie przed elementem, za nim albo w kontenerze, a serwer zamienia to na wstawienie jednego wiersza
   tekstu z właściwym wcięciem. Brakuje przenoszenia: przeciągnięcie elementu w podglądzie ma wyciąć zakres jego
   znacznika razem z dziećmi i wstawić go w nowym miejscu. Zakres serwer już umie wyznaczyć; do zrobienia jest
   chwyt elementu w podglądzie (tak, żeby nie kolidował z pisaniem w polach) i reguła, co wolno włożyć w co
   (`ElementInfo.Children` ze słownika; dziś wstawienie w złe miejsce zgłasza dopiero lista problemów).

10. **[P] Usuwanie i zmiana nazwy.** Usunięcie okna (dwa pliki, po potwierdzeniu) i zmiana nazwy okna albo
    kontrolki razem z poprawieniem odwołań `[Nazwa]` w skryptach. Zmiana nazwy wymaga drzewa składni, nie
    zamiany tekstu, żeby nie ruszyć napisów i komentarzy.

11. **[P] Podpowiadanie w skrypcie.** Po `[` nazwy kontrolek okna, po `@` tabele ze schematu, po kropce kolumny
    i właściwości. Dane ma już `check.Loaded`.

12. **[P] Dalsze drobiazgi:** szukanie w pliku i w projekcie, skok do definicji funkcji i okna, wybór stylu
    podglądu, podgląd schematu bazy jako tabel.


## Okno bazy danych (dopisane 2026-12-21, na polecenie Michała; decyzje podjęte samodzielnie, do potwierdzenia)

Drugie okno edytora („Baza danych” obok „Okna”) pokazuje plik schematu jako tabele do klikania, wiersze z pliku
bazy i przycisk tworzący okna z tabeli.

13. **[P] Źródłem prawdy jest tekst pliku schematu**, tak jak w formularzach (pkt 1). Edytor tabel prosi serwer
    o przepisanie jednego polecenia `create table`; reszta pliku zostaje. Polecenie zmienionej tabeli jest
    zapisywane w układzie przykładów (wyrównane kolumny), więc komentarze *wewnątrz* tego polecenia giną;
    komentarze między poleceniami zostają.
14. **[P] Edytor tabel zna to, co zna plik schematu, i nic więcej:** sześć typów slogic, rozmiar, klucz, `auto`,
    `not null`, `unique`, wartość domyślną, klucz obcy z `on delete`. `native` i `unique (a, b)` tabeli edytor
    przepisuje, ale ich nie pokazuje. Kolumna wskazująca na tabelę dostaje typ jej klucza.
15. **[P] Nowa baza to SQLite.** „Utwórz bazę” zakłada `schema.sql` i dopisuje do `app.slogic` wiersz
    `database "<katalog>.db" schema "schema.sql";`. Innych silników edytor nie zakłada, bo nie ma jak ich
    uruchomić; istniejący schemat dla MySQL albo PostgreSQL da się edytować, bez podglądu danych.
16. **[P] Podgląd danych czyta plik bazy programu** (do 200 wierszy), a nie tekst w edytorze. Gdy schemat się
    zmienił, edytor **nie migruje bazy**: mówi o tym i daje „Załóż bazę od nowa” (ze schematu i z `seed.sql`),
    zostawiając dotychczasowy plik obok jako `.bak` z datą. Migracje to osobny temat języka i tu go nie otwieram.
17. **[P] „Utwórz okna z tabeli” pisze zwykłe pliki**, takie jak w przykładzie `contacts`: `<Tabela>Window`
    (siatka `List`, pole `Search`, przycisk `New`) i `<Rekord>Form` (pole dla każdej kolumny, `Save`, `Delete`,
    `Cancel`). To jednorazowy punkt wyjścia: po utworzeniu okna nie są związane z tabelą i późniejsza zmiana
    schematu ich nie zmienia (zgłosi ją lista problemów). Istniejących plików edytor nie nadpisuje. Nazwa okna
    rekordu to nazwa tabeli bez końcówki liczby mnogiej (`Customers` → `CustomerForm`), tytuły pól powstają
    z nazw kolumn (`PayDays` → „Pay days”); teksty przycisków są po polsku, jak w przykładach.
18. **[P] Dane edytuje program, nie edytor.** Okno bazy pokazuje wiersze, a dopisuje się je w oknach
    utworzonych z tabeli, bo te sprawdzają to, co sprawdza program. Edycja komórek w podglądzie byłaby drugą,
    gorszą drogą do tych samych danych.

Pytania do Michała z tej części: czy okna z tabeli mają mieć angielskie, czy polskie teksty przycisków; czy
tytuły pól brać z nazw kolumn, czy schemat ma dostać miejsce na tytuł kolumny (zmiana formatu pliku); czy
edytor ma kiedyś migrować bazę (`alter table`), czy zawsze zakładać ją od nowa.

## Pytania do Michała

Od najważniejszego. Każde ma rekomendację; do czasu odpowiedzi prototyp działa według niej.

1. **Czy kierunek z pkt 1 (tekst jedynym źródłem, edytor zmienia tekst) zostaje?**
   - A. Tak (rekomendacja): prosty edytor, pliki zawsze czytelne i porównywalne w git, ręczna i wizualna praca
     razem.
   - B. Osobny model formularza zapisywany do pliku: łatwiejsze przeciąganie, ale edytor formatuje plik po
     swojemu i gubi komentarze albo musi je sztucznie przenosić.

2. **„Dopisuje do app”: czy `app.slogic` ma wymieniać okna programu?**
   - A. Nie, zostaje jak dziś (rekomendacja, pkt 5): nic nie trzeba utrzymywać, a katalog jest listą.
   - B. Tak, np. `window [Nazwa];`: jawna lista, ale to zmiana języka i druga lista obok katalogu, która może
     się z nim rozjechać.

3. **Gdzie ma mieszkać edytor?**
   - A. W `goslogicgo/tools/studio` do pierwszego wydania (rekomendacja): jeden commit zmienia język i edytor.
   - B. Własne repozytorium rodziny (np. `gostudiogo`): czystszy podział, ale trzy repozytoria do zgrania przy
     każdej zmianie, dopóki sform i slogic nie mają wydanych tagów.

4. **Opis języka slogic dla `gohighlightgo`.** Dziś edytor rejestruje go sam przy starcie.
   - A. Zostaje w edytorze, a po ustabilizowaniu języka trafia do `gohighlightgo` jako język wbudowany
     (rekomendacja): README i dokumentacja też pokolorują slogic.
   - B. Od razu do `gohighlightgo`: szybciej dostępne wszędzie, ale każda zmiana słów języka wymaga wydania
     tamtej biblioteki.

5. **Zdarzenia sform, których skrypt nie używa** (`hover`, `enter`, `exit` przy każdym polu): pokazywać wszystkie
   ze słownika (dziś) czy krótszą listę najczęstszych, z resztą pod „więcej”?

6. **Czy edytor ma kiedyś być napisany w sform i slogic** (własne narzędzie jako dowód)? Dziś to zwykła strona,
   bo sform nie ma kontrolki edytora kodu. Rekomendacja: nie teraz; wrócić, gdy sform dostanie taką kontrolkę.

## Znane ograniczenia prototypu

- Podgląd formularza pokazuje pasek aplikacji z nazwą „Aplikacja”, bo działa bez programu.
- Każda zmiana tekstu formularza tworzy nowy podgląd; biblioteka trzyma typy podglądu w pamięci do końca
  działania edytora (opis `sform.Preview`). Przy długiej sesji pamięć rośnie powoli.
- Podświetlanie nie koloruje wnętrza `sql( … )` jako SQL.
- Lista właściwości pomija atrybuty zdarzeń (`onclick` i inne), bo w slogic zdarzenia wiąże skrypt.
- Jedna karta na katalog: dwie karty z tym samym plikiem nadpiszą sobie zapis.
- Sprawdzone w Chrome na macOS; Safari i Windows nie.

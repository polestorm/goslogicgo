# 0001 Zakres i język

Status: **szkic** · 2026-12-18 (rozmowa Michała z Claude'em, sesja „XFORM”). **[U]** ustalił Michał, **[P]** to
propozycja Claude'a do potwierdzenia, **[O]** otwarte. Każda decyzja ma nagłówek z numerem, żeby można było do niej
odesłać odnośnikiem (`0001-scope-and-language.md#92`).

## Kontekst

`gosformgo` (sform) opisuje okno w pliku `*.sform.xml`, a logikę pisze się dziś w Go. Do logiki poza Go
przewidziany był `gopasgo` (Pascal wzorowany na Delphi, bez obiektów) i osobny most (ADR 0036 sform). W rozmowie
z 2026-12-18 wyszło, że to połączenie byłoby poprawne, ale niedopasowane:

- Pascal nie ma wartości pustej w typach prostych, a pole formularza i kolumna bazy bywają puste;
- kwota `sform.Decimal` mieści się w `Currency` tylko do 4 miejsc;
- wynik zapytania o kolumnach znanych z bazy jest w Pascalu bez obiektów niewygodny;
- skrypt trzech wierszy wymaga `unit … interface … implementation`;
- zgodność z Delphi (ADR 0001 gopasgo pkt 1) nie pozwala tego poprawić w samym języku;
- Pascal jest mniej znany niż składnia z rodziny C, a język ma być dla wszystkich.

Michał: oba projekty „były tworzone do innych celów i trochę przypadkowo się spotkały […] zawsze będzie widać, że
coś jest jedynie poprawne, ale nie idealne”. Stąd osobny język, dopasowany do jednego zastosowania.

## Decyzje

#### 1

**[U] Osobny, mały język `slogic`** w repozytorium `goslogicgo` (rodzina go*go). Nazwy `xform` (standard W3C
XForms) i `sformx` (myli się z `gosformgo`) odrzucone.

#### 2

**[U] Cele:** oprogramowanie formularzy sform, połączenie ich z bazami danych, bezpieczeństwo przez typy,
wyrażenia logiczne i arytmetyczne. Język jest „bezpośrednio i ściśle powiązany z sform, bazami danych oraz
reprezentacją na stronie HTML”.

#### 3

**[U] Ścisłe typy.** Wariant bez typów (zmienne z `$` jak w PHP) odrzucony: przenosi błędy z kompilacji do
chwili kliknięcia u użytkownika i szkodzi walidowalności. **[P]** Typy są wnioskowane, więc deklaracji prawie
nie ma (`let x = Amount`).

#### 4

**[U] Kierunek zależności:** slogic zależy od `gosformgo` (wydany, podpisany tag; do wydania sform v0.1.0 praca
lokalna przez `go.work`). sform o slogic nie wie i działa z samym Go jak dotąd. Osobnego mostu nie ma.
Kompilator skryptu czyta plik formularza przez publiczne API sform i bierze z niego kontrakt; skompilowany
skrypt jest „programem” formularza w miejscu struktury Go (ADR 0003 sform pkt 10). Od sform potrzebne będzie
ogólne wiązanie celu, który nie jest strukturą Go.

#### 5

**[P] Typy pochodzą z kontraktu.** Nazwy kontrolek, ich rodzaje, kolumny tabel i nazwy zdarzeń daje plik
formularza; tabele i kolumny daje schemat bazy. Literówka w nazwie to błąd kompilacji.

#### 6

**[P, zastąpione przez pkt 53] Wartość pusta u podstaw, ścisła.** Każdy typ ma odmianę pustą (`decimal?`). Pole z `required` i kolumna
`NOT NULL` dają typ niepusty, pozostałe pusty. Wartość pustą trzeba obsłużyć przed rachunkiem (`??`, warunek
z zawężeniem typu); pominięcie to błąd kompilacji. Nie jest to trójwartościowa logika SQL. Odrzucone wzory
z Delphi: `nil` (brak adresu), `Null` wariantów (znosi typy), `TField.IsNull` (pustość poza typem).

#### 7

**[P] Typy (7):** `text`, `int`, `decimal` (dziesiętny, bez zmiennoprzecinkowego), `bool`, `date`, `datetime`,
wiersz i lista wierszy. Własnych typów użytkownik nie deklaruje.

#### 8

**[P] Instrukcje (8):** deklaracja zmiennej, przypisanie, `if`/`else`, `for … in`, `while`, `return`,
`fail` (błąd dla pola, ADR 0005 sform pkt 26), wywołanie. Do tego funkcje i procedury zdarzeń.

#### 9

**[P] Czego nie ma:** klas, wskaźników, modułów z sekcjami, konsoli, plików, zbiorów, podzakresów, liczb
zmiennoprzecinkowych, własnych rekordów, parametrów przez referencję, dynamicznego wykonywania kodu.

#### 10

**[P] Baza tylko przez zapytania z parametrami;** wartości nigdy nie są sklejane z tekstem zapytania. Kształt
zapisu jest przedmiotem szkiców (`docs/sketches.md`).

#### 11

**[P] Jądro i wiązania.** Pakiety jądra (typy, kompilator, maszyna) nie importują sform. Wiązania (sform,
baza, później np. `gogridgo`) to osobne pakiety tego repozytorium: każde daje kompilatorowi nazwy i typy,
a maszynie wykonanie. To jest droga na „dodatkowe możliwości dostosowania, gdyby sform było za mało” (Michał).

#### 12

**[P] Bezpieczeństwo wykonania:** limity kroków i pamięci na jedno zdarzenie, żadnego wejścia i wyjścia poza
wiązaniami (wzór: K6 gopasgo).

#### 13

**[P] Bez kompilatora odniesienia.** Języka broni specyfikacja i testy, dlatego ma być na tyle mały, żeby
specyfikacja mieściła się na kilku stronach i każda reguła miała test.

#### 14

**[P] Z gopasgo bierzemy doświadczenie, nie kod:** limity, układ testów i fuzzerów, sposób wiązania gospodarza.
Maszyny nie przenosimy wprost, bo pustość i `decimal` zmieniają reprezentację wartości. gopasgo zostaje
Pascalem do programów samodzielnych.

#### 15

**[U] Średnik kończy instrukcję, odstępy i podział na wiersze nie mają znaczenia** (Michał, 2026-12-18), jak
w C, PHP i Pascalu. Powody: znaczenie programu nie zależy od znaków niewidocznych (walidacja), odbiorcy znają
średnik, kompilator po błędzie wznawia od następnego średnika. Odrzucone: koniec wiersza jako koniec
instrukcji (BASIC, Go) i wcięcia (Python). **[P]** Bloki w klamrach (do potwierdzenia wobec `begin`/`end`).

#### 16

**[U] Nazwa z formularza w nawiasach kwadratowych: `[Rate]`** (pomysł Michała, przyjęty 2026-12-18). Element
formularza jest w kodzie jawnie odróżniony od zmiennej skryptu. `[` w miejscu, gdzie spodziewana jest wartość,
zaczyna nazwę z formularza; `[` po wartości to indeks (`a[7]`, `[Lines][3]`), ze spacją czy bez, jak w C, PHP
i Pascalu. Reguła „spacja przed nawiasem zmienia znaczenie” odrzucona. Zapomniany średnik (`x = a [Rate] = 1`)
to błąd kompilacji, bo przypisanie nie jest wyrażeniem. **[P]** Skutek: lista nie jest zapisywana nawiasem
kwadratowym (np. `list("PLN", "EUR")`).

#### 17

**[U] Zmienne skryptu są gołe** (`id`, `total`), bez `$` (Michał, 2026-12-18). Kontrolki odróżnia nawias,
więc zmienna nie potrzebuje znaku. **[P]** Deklaracja słowem (`let`); zmienna o nazwie kolumny użyta
w zapytaniu to błąd kompilacji.

#### 18

**[P] Do potwierdzenia przy nazwach:** nazwa bez kwalifikacji to zawsze formularz skryptu, inny formularz z tej
samej strony to `[Formularz.Nazwa]`; z oknem otwieranym osobno skrypt rozmawia przez parametry i wynik.

#### 19

**[U] Podstawą dostępu do bazy jest SQL, z własnym parserem** (Michał, 2026-12-18: „każdy zna SQL, nikt nie
zna naszego dialektu”; „lepiej teraz więcej pracy i niższy próg wejścia”). Nie tworzymy nowego języka
zapytań podobnego do SQL. SQL jest zawsze dostępny; ewentualne skróty obok niego muszą być łatwe i intuicyjne.
Zastępuje to propozycję własnej składni zapytań (wariant B1 ze szkiców) i zmienia pkt 10: parser SQL służy
do sprawdzenia nazw tabel i kolumn ze schematem, wyznaczenia typów i pustości kolumn wyniku oraz znalezienia
parametrów. Michał zastrzega, że może zmienić zdanie, „jeśli zostanie czymś oczarowany”.

#### 20

**[P] SQL jest wpisany w język wprost, nie w napisie:** `let other = select Name from Customers where
NIP = [NIP] and Id <> id;`. Nazwa w nawiasie i zmienna skryptu wewnątrz zapytania stają się parametrami;
wartości nie da się skleić z tekstem zapytania, bo tekstu nie ma. Wzory: PL/SQL, PL/pgSQL, xBase.

#### 21

**[O] Formularz „data aware”** (pomysł Michała, 2026-12-18, na wzór `DataSource`/`Field` z Delphi): nazwy pól
formularza równe nazwom kolumn, bez warstwy tłumaczącej. **[P]** Wiązanie deklaruje skrypt, nie plik sform
(sform nie zna programu, ADR 0003 sform pkt 6): jedno zapytanie jako dane formularza, kontrolki o nazwach
kolumn wiążą się same, a kompilator wypisuje pola bez kolumny i kolumny bez pola. Warstwą tłumaczącą, gdy
jest potrzebna, jest alias SQL (`select client_since as Since`).

#### 22

**[U] Bazy: SQLite, MariaDB/MySQL i PostgreSQL; język jest od bazy niezależny** (Michał, 2026-12-18). Na
początek część wspólna, zgodna ze standardem SQL; różnice między bazami później albo przez adaptery, które je
obsługują. Zastosowania: SQLite dla programów jednostanowiskowych, przenośnych i do testów; PostgreSQL m.in.
dla QMS.Studio; MariaDB/MySQL dla hostingów i istniejących programów Michała.

#### 23

**[U] Warunek i nagłówek pętli bez nawiasów, ciało w klamrach** (Michał, 2026-12-18: „chyba mi to pasuje”):
`if x > 1 { … }`, `for c in … { … }`, `while … { … }`. **[U]** Klamry są obowiązkowe także przy jednej
instrukcji (Michał, 2026-12-18); to one kończą warunek. Wzór: Go, Rust, Swift.

#### 24

**[U] SQL jest w kodzie wyróżniony własnym ogranicznikiem** (uwaga Michała, 2026-12-18: pisany wprost jest
trudniejszy do czytania; klamry zostają dla bloków). Zmienia to pkt 20: zapytanie nadal nie jest napisem
i nadal jest sprawdzane, ale stoi w ograniczniku. Kandydaci: `sql( … )`, samo `( select … )`, osobna para
znaków. **[U] Ogranicznikiem jest `sql( … )`** (Michał, 2026-12-19: „czytelny i w miarę krótki”):
słowo mówi, że w środku obowiązują reguły SQL (także pustość, pkt 68), a zapytanie kończy się na nawiasie
zamykającym ten pierwszy.

#### 25

**[U] Wewnątrz SQL nie ma komentarzy SQL** (`--`, `#`); obowiązują komentarze języka (Michał, 2026-12-18).
**[P]** Komentarze języka to `//` do końca wiersza i `/* … */`, także wewnątrz zapytania. Dzięki temu `#`
i `--` nie mają w zapytaniu znaczenia i ogranicznik SQL jest jednoznaczny.

#### 26

**[U] Zasada ogólna: język ma być intuicyjny i podobny do innych wszędzie, gdzie to możliwe;** własne są
tylko dwa „smaczki”: pola formularza i SQL (Michał, 2026-12-18).

#### 27

**[O] Krótkie odwołanie do bazy bez całego SQL** (pomysł Michała, 2026-12-18): np. `$(products.id)`,
`$(name)`, obok pełnego `sql( … )`. Do ustalenia, co dokładnie znaczy (który wiersz) i gdzie jest granica,
za którą trzeba już pisać SQL, żeby nie powstał drugi język zapytań (pkt 19).

#### 28

**[P] Przykład odniesienia: `examples/shop/`** (2026-12-18, na prośbę Michała o zaczepienie rozmowy w kodzie):
baza (`schema.sql`), plik programu (`app.slogic`) i trzy okna, każde jako para `*.sform.xml` + `*.slogic`:
formularz z bazy i do bazy (`ProductForm`), przegląd dużej tabeli (`ProductsWindow`), tabela do edycji
(`CategoriesWindow`). Pliki sform przechodzą `sform check`; plików slogic nic jeszcze nie sprawdza. Składnię
oceniamy na tym przykładzie i poprawiamy go po każdej decyzji. Zasada Michała: proste zamiary mają mieć
prosty zapis („pokaż w formularzu pierwszy wiersz tabeli”), złożone mają być jak najłatwiejsze do czytania.

#### 29

**[P] Trzy znaki szczególne:** `[Nazwa]` to nazwa z formularza, `@Nazwa` to nazwa z bazy (bez nawiasu: ścieżka
nazw kończy się sama; `@Products`, `@Products.byKey(id)`, `@Products.byKey(id).Name`), `sql( … )` to całe zapytanie.
W `$…` są tylko nazwy i klucz; warunek, kolejność i złączenie wymagają `sql( … )`.

#### 30

**[P] Dane formularza i tabeli:** `data …;` wiąże formularz z wierszem albo ze zbiorem wierszy (wtedy formularz
stoi na pierwszym, a `first`, `next`, `prior`, `last` zmieniają bieżący); `[Tabela].source = …;` daje źródło
tabeli formularza, a tabela dopisuje do zapytania sortowanie, filtry i stronę. `save;` zapisuje dane formularza.

#### 31

**[P] Pole wyboru zapisu (`<lookup>`) bez osobnego opisu:** powiązanie daje klucz obcy ze schematu bazy,
kolumny listy i pole pokazywane daje plik sform, a skrypt podaje tylko wyjątki (np. zawężenie listy).
Czwartego dokumentu nie ma.

#### 32

**[U] Okno zapisu deklaruje zamiar: `form ProductForm for @Products;`** (Michał, 2026-12-18: „chyba podoba mi
się”). Czyta się „formularz dla tabeli”; zastępuje parę `form X(id: int?);` + `data @Products.byKey(id);`, w której
parametr służył tylko jednemu wierszowi. Osobny wiersz `data …;` zostaje jako drugi zapis dla tych, którzy
potrzebują miejsca (długie zapytanie): `form X;` i niżej `data sql( … );`.

#### 33

**[P] Otwarcie okna:** `open ProductForm(7);` (zapis o kluczu 7), `open ProductForm(new);` (nowy zapis),
`open ProductForm;` (pierwszy zapis, dalej `next`, `prior`). Wartość sprawdza się z typem klucza tabeli.
`let r = open …;` czeka na zamknięcie i dostaje wynik z `close(wynik);` albo z `result="…"` przycisku sform.

#### 34

**[P] Zwykłe parametry okna jak parametry funkcji, z wartościami domyślnymi:** `form SalesReport(from: date,
to: date = today());`; można łączyć z `for`. Tabela bazy może być wartością (`form AnyTable(t: table);`,
`open AnyTable(@Products);`), co daje jedno okno do edycji dowolnej tabeli bez makr.

#### 35

**[P] Nazwa pliku jak w Delphi:** `ProductForm.slogic` zaczyna się od `form ProductForm …;` i należy do
`ProductForm.sform.xml` z `<form name="ProductForm">`; wielkość liter musi się zgadzać dokładnie (systemy
plików różnią się w tym), niezgodność to błąd kompilacji. (Wymóg dokładnej wielkości liter zastąpiony przez pkt 67.) `form` jest pierwszą instrukcją pliku okna.

#### 36

**[U] Czynności na danych są słowami języka, a zdarzenia je przechwytują** (Michał, 2026-12-18, wzór Delphi:
„zdarzenia to interceptory, bez których i tak proces zajdzie”, zatrzymuje `Abort`). Czynności: `save`, `delete`,
`new`, `cancel`, `first`, `prior`, `next`, `last`, dostępne w oknie z danymi. `before save { … }` wykonuje się
przed czynnością i `fail` ją zatrzymuje; `after save { … }` po udanej. Dotyczą czynności, nie przycisku: nie
ma znaczenia, co ją uruchomiło. `save` nie zamyka okna (`after save { close; }`). Nazwa `save`, nie `post`.

#### 37

**[U] Przycisk nazywa czynność rodzajem: `<button type="save"/>`** (droga B; Michał, 2026-12-18), jak
`type="submit"` w HTML: plik formularza mówi, że to czynność standardowa, a skrypt nie ma o przycisku ani
wiersza. Znaczenie czynności leży w definicji języka, nie w plikach projektu. Atrybut jest w sform
od 2026-12-18 (gosformgo `065fcc9`, ADR 0041 sform): na `<button>`, `<menuitem>` i `<tool>`, lista `save`,
`delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`; `type` z `onclick` to błąd; `save` rusza tylko przy
poprawnym formularzu (ograniczenia z pliku), więc w `before save` pole z `required` jest niepuste. sform ma
też `confirm="Pytanie?"` i `confirmdelete` (ADR 0040 sform): pytanie Tak/Nie przed czynnością bez kodu. Drogą zastępczą,
działającą bez zmian w sform, jest `onclick="SaveClick"` i `on SaveClick { save; }`.

#### 38

**[U] Zdarzeń nie deklaruje się w pliku sform; obsługa pojawia się dopiero w skrypcie, albo wcale** (Michał,
2026-12-18: „czy w ogóle potrzebujemy dopisywać onclick w sform, aby go obsłużyć? uważam, że nie”). Przycisk
to `<button name="Calculate"/>`, a skrypt pisze `on click in [Calculate] { … }`. Znikają wymyślane nazwy
procedur (`CalculateClick`) wpisywane w dwóch plikach. Uzasadnienie Michała: plik sform pokazuje część wizualną, a nie zamiary
i oprogramowanie zdarzeń, więc zostaje schludny; `onclick` w pliku i tak nie dawał pewności, że przycisk coś
robi; kontrolki mają wiele zdarzeń i deklarowanie wszystkich zaśmiecałoby formularz. O tym, co robi kontrolka,
mówi slogic. sform ma zalążek tego samego: `<form events="by-name">`
(ADR 0004 sform pkt 18, na razie tylko kliknięcie, nazwa `{Name}Click`).

#### 39

**[P] Jeden kształt zdarzeń i przechwyceń:** `on <zdarzenie> [in [Kontrolka]] [(argumenty)] { … }` oraz
`before|after <czynność> [in [Tabela]] [(row)] { … }`. Część po nazwie jest opcjonalna: bez `in` chodzi
o sam formularz i jego dane (`on show { … }`, `before save { … }`), bez nawiasu skrypt nie potrzebuje
argumentów. Michał skłania się do tego zapisu („before i delete stanowią całość”), bez ostatecznej decyzji
wobec `before [Lines].delete`. Kompilator sprawdza, że kontrolka istnieje i ma takie zdarzenie. **[P]**
Ostrzeżenie kompilatora dla nazwanego przycisku bez obsługi, bez `type` i bez `result` (przycisk nic nie robi).

#### 40

**[U] Kontrolek sform nie przepisujemy na slogic** (Michał, 2026-12-18, po rozważeniu własnego pomysłu). Powody:
język musiałby urosnąć do ogólnego (budowanie HTML, listy, własne typy, stan), kontrolka to w większości nie
HTML (sprawdzanie pliku, wartości, walidacja, zachowanie w przeglądarce), a sform ma już przetestowane
elementy. Furtka na później, bez terminu: (a) kontrolka złożona z istniejących, jak `TFrame` (fragment sform
i plik slogic, użyta jako własny element), (b) kontrolka z własnym wyglądem przez szablon HTML wypełniany
i zabezpieczany przez sform. Obie wymagają decyzji po stronie sform.

#### 41

**[U] Porządek słów `on`, `before`, `after`** (Michał, 2026-12-18: „zgoda na ten czas”). Czynność na danych
(osiem słów z listy `type`: `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`) ma `before`
i `after`, bo ma domyślny przebieg, w który się wchodzi. Wszystko inne to zdarzenie i ma tylko `on`
(`on click`, `on change`, `on show`, `on calc`). Nie ma `after click` ani `on save`.

#### 42

**[U] Znakiem nazwy z bazy jest `@`, nie `$`** (uwaga Michała, 2026-12-18: `$` miesza się ze zmiennymi PHP).
Zmienia pkt 29; w tym dokumencie i w przykładach zapis jest już poprawiony. **Wewnątrz `sql( … )` znaku nie
ma:** tabele i kolumny pisze się jak w SQL. Zmienne sesji MySQL (`@x`) nie są dostępne.

#### 43

**[U] Bieżący rekord okna w zapytaniu to nazwa jego tabeli: `where OrderId = Orders.Id`** (pomysł Michała,
2026-12-18), jak odwołanie podzapytania skorelowanego do wiersza zewnętrznego; okno `for @Orders` jest tym
wierszem. Gdy zapytanie samo ma tę tabelę we `from`, nadaje jej alias, jak w SQL.

#### 44

**[U] Powiązanie master-detail to zwykłe `source` z takim zapytaniem** (Michał, 2026-12-18: „podoba mi się”):
`[Lines].source = sql(select * from OrderLines where OrderId = Orders.Id);`. Kompilator czyta z `where`
równości: nowy wiersz dostaje z nich wartości (także ze stałych, `Active = true`), a równość z bieżącym
rekordem czyni tabelę podrzędną; klucz złożony to kolejne równości po `and`. Osobnej właściwości `detail`
nie ma. **[P]** Zgodność z kluczem obcym ze schematu kompilator sprawdza i ostrzega; skrót
`[Lines].source = @OrderLines;` z powiązaniem wziętym z klucza obcego jest możliwy później.

#### 45

**[U] Wiersz o kluczu: `@Products(klucz)`** (Michał, 2026-12-19, po wstrzymaniu 2026-12-18: „argumentem
jest klucz, tak jak element tablicy”). W nawiasie stoi tylko wartość klucza; kolumnę klucza zna katalog
schematu. Daje jeden wiersz: `@Products(row.ProductId).Price`. Jeden zapis z nawiasem to jedno zapytanie,
więc kilka pól bierze się raz do zmiennej: `let p = @Products(row.ProductId);`, potem `p.Price`, `p.Unit`.
Wyszukiwania po innych polach w nawiasie nie ma (`@Products(Name = x)` odrzucone: byłaby to osobna składnia
zapytań, a warunek nie gwarantuje jednego wiersza); służy do tego pełne `sql( … )`. Nawias okrągły jak
w `open [ProductForm](klucz)`; kwadratowy znaczy nazwę z formularza. Odrzucone: `.byKey(…)`.

#### 46

**[P] Kiedy tabela z zapytaniem jest edytowalna:** zapytanie czyta jedną tabelę i zwraca jej klucz główny.
Kolumna obowiązkowa bez wartości domyślnej musi być w wyniku albo dostać wartość z równości w `where`;
kompilator to sprawdza. Zapytanie ze złączeniem daje tabelę tylko do odczytu, a `editable`, `insertable`
albo `deletable` na niej to błąd kompilacji. Przy nowym, niezapisanym rekordzie nadrzędnym wiersze czekają
w oknie; `save` zapisuje rekord nadrzędny, potem wiersze z jego nowym kluczem, w jednej transakcji.
**[P]** Polecenie kompilatora wypisujące, co zrozumiał z każdego źródła (tabela podrzędna czego, po jakich
kolumnach, co dostaje nowy wiersz).

#### 47

**[U] Katalog schematu** (pomysł Michała, 2026-12-18): mechanizm, który zna tabele, kolumny, typy, klucze
główne i obce przez całe życie programu i pozwala wiązać dane bez zapytań w skrypcie; SQL zostaje zapisem
„po staremu” na przypadki nietypowe. **[P]** Źródłem przy kompilacji jest plik schematu w repozytorium
(powtarzalność), a żywa baza jest z nim porównywana przy starcie programu (rozbieżność to jeden błąd na
starcie). Czego katalog nie wie: która kolumna jest „nazwą” rekordu do pokazania zamiast klucza.

#### 48

**[U] Wiązanie z danymi ma jeden kształt: rzecz z ekranu, `for`, dane** (zapis Michała, 2026-12-18, po uwadze,
że `[Lines].source = …` „sięga lewą ręką do prawej kieszeni”):
`form [OrderForm] for @Orders;` (okno pokazuje jeden rekord), `detail [Lines] for @OrderLines;` (tabela na
ekranie: wiersze należące do rekordu okna, klucz z katalogu, przy kilku kluczach `by OrderId`),
`table [Categories] for @Categories;` (cała tabela bazy), a po `for` może stać `sql( … )`. Zastępuje to
`.source =` (pkt 30, 44) i `data` z pkt 32; reguły o równościach w `where` z pkt 44 i o edytowalności z pkt 46
zostają. Trzeci poziom: `detail [Parts] for @LineParts of [Lines];`. Odrzucone: `sub form` (tabela nie jest
formularzem), osobna właściwość `.detail`, zapis `@OrderLines of @Orders` (parser nie potrzebuje mastera).

#### 49

**[U] Nazwa okna też stoi w nawiasie: `form [OrderForm] for @Orders;`** (Michał, 2026-12-18, dla symetrii:
nazwa okna pochodzi z pliku sform). **[P]** Bez wyjątków, także `open [ProductForm](7);` i
`start [ProductsWindow];`. Reguła nazw ma wtedy trzy przypadki i żadnego wyjątku: w nawiasie to, co z plików
sform; z `@` to, co z bazy; gołe to zmienne i słowa języka.

#### 50

**[U] Atrybuty zapisane w pliku sform są z definicji stałe; zmienianie z programu wymaga jawnego ruchu
w pliku** (Michał, 2026-12-18, zmiana wcześniejszej decyzji tego samego dnia po uwadze sesji SFORM: plik
dotąd zawsze pokazywał, co jest stałe, a co pochodzi od programu, bo wartość od programu stoi w klamrach,
`editable="{CanEdit}"`). Dzisiejsze pliki sform działają bez zmian. Te same nazwy co w pliku są w skrypcie
właściwościami (`[Categories].deletable`), ale przypisanie do atrybutu, którego plik nie oddał programowi,
to błąd kompilacji. Kto czyta sam plik, widzi, czym może rządzić skrypt (walidacja).
Rozważone i odrzucone tego dnia: „wartość z pliku jest początkowa, a `const` ją zamraża” (odwrotna wartość
domyślna), „skrypt tylko zawęża”, zapisy `editable="false:strict"`, `editablefixed`, `editable*`.

#### 51

**[U] Skrypt może zmieniać tylko te atrybuty, które plik formularza wymienia w `var`** (Michał, 2026-12-18:
„wszystko ma być prosto i zrozumiale”). `var="all"` albo lista nazw na elemencie: `<table name="Categories"
editable="true" deletable="false" var="deletable"/>`, `<number name="Rate" var="visible"/>`,
`<form name="Scratch" var="all">` (obejmuje wszystko w środku; tak samo grupa). Jedna reguła dla każdego
atrybutu, bez podziału na możliwości i stan. Atrybut z wartością w pliku zaczyna od niej, bez wartości od
domyślnej. Przypisanie do atrybutu spoza `var` to błąd kompilacji. Znaczenie w sform jest ogólne: „program
może zmieniać te atrybuty”. Klamry (`visible="{IsCompany}"`) zostają w sform dla programów w Go i dzisiejszych
plików; slogic je obsługuje, ale przykłady i nauka języka pokazują tylko `var`. Odrzucone nazwy: `changeable`
(końcówka `-able` znaczy w sform możliwość użytkownika), `logiccontrol` (sform nie zna slogic). Stan w sform:
`var` działa od 2026-12-18 (gosformgo `d4e1326`, ADR 0043 sform; opis słownika i XSD: `22f6007`, ADR 0042).
Tam: `var` działa w dół i tylko dodaje; klamrę przyjmuje każdy atrybut wartości, także `-able`, i jest ona
liczona przy każdym rysowaniu, a przypisanie na takim atrybucie to błąd; stałe zawsze są `name`, `type`,
`multiple`. Kompilator slogic bierze listę zmiennych atrybutów każdej kontrolki z `Contract.Variables`,
a zdarzenia i wartości domyślne z `sform.Vocabulary()`, bez własnej kopii listy.

#### 52

**[U] Reguły** (Michał, 2026-12-18: „tak, wprowadź reguły”). Przypisanie właściwości kontrolki w bloku `rules`
nie jest poleceniem wykonywanym raz, tylko stwierdzeniem obowiązującym zawsze:
`[Rate].visible = [Currency] != "PLN";`. Program przelicza regułę po otwarciu okna i wczytaniu danych, po
każdym zdarzeniu i czynności (przed odświeżeniem ekranu) oraz gdy skrypt ją odczytuje; autor nie wskazuje
momentu. Reguła jest samym wyrażeniem: nie zapisuje, nie pyta użytkownika, nie zgłasza błędu, a jej
przeliczenie nie jest zdarzeniem. Właściwość z regułą nie przyjmuje polecenia (błąd kompilacji); reguły
zależne od siebie liczą się w kolejności zależności, a zależność w kółko to błąd kompilacji. Polecenia
w blokach zostają dla stanu wynikającego z działań użytkownika („odblokuj po kliknięciu”). Powód: stan
zależny od danych zapisany poleceniami trzeba powtarzać w każdym zdarzeniu, które może go zmienić, a pominięte
miejsce to okno w złym stanie; wywoływanie `on change` dla każdej kontrolki przy starcie odrzucone (nadpisuje
wczytane dane, daje komunikaty bez powodu). Odpowiada klamrom w sform (wartość liczona przy każdym rysowaniu),
bez wymyślania nazwy. Atrybut musi być w `var` (pkt 51). **[U]** Reguły stoją tylko w bloku `rules { … }` (Michał, 2026-12-18;
pomysł bloku jego): wszystkie reguły okna w jednym miejscu, w środku wolno tylko przypisania właściwości,
kolejność wierszy nie ma znaczenia, bloków może być kilka. Pojedynczego słowa `rule` nie ma; przypisanie
właściwości poza blokami to błąd z podpowiedzią. **[U] Reguła nie może zawierać zapytania do bazy** (Michał, 2026-12-19:
„nie na początek”): przeliczana po każdym zdarzeniu łączyłaby się z bazą także przy przejściu między
kontrolkami. Dane z bazy pobiera polecenie w zdarzeniu do zmiennej, a reguła czyta zmienną. Zakaz można
później poluzować bez psucia skryptów.

#### 53

*(Porównania i zaprzeczenie zmienione przez pkt 68: reguły jak w C#, nie jak w SQL.)* **[U] Pusta wartość przechodzi przez obliczenia, a warunek z pustą wartością nie jest spełniony** (Michał,
2026-12-18; zastępuje ścisłą pustość z pkt 6). Powód: pole obowiązkowe jest niepuste dopiero przy zapisie,
a zdarzenia (`on change`, `on calc`) biegną, zanim użytkownik je wypełni; puste pole w trakcie pracy to stan
zwykły, nie błąd. Reguły jak w SQL: rachunek na liczbach i datach z pustym składnikiem daje pusty wynik (dla tekstu inaczej, pkt 55)
(`row.Value = row.Quantity * row.Price;` jest puste, dopóki brakuje składnika); warunek, którego wynik nie
jest prawdą, prowadzi do `else` (`and`, `or`, `not` liczą się trójwartościowo, więc `pusty or true` to
prawda, a zaprzeczenie pustego warunku też nie jest spełnione). `??` daje wartość zastępczą, `== null`
sprawdza pustość. Obowiązkowości pilnuje zapis: sform nie dopuści `save` z pustym polem `required`, baza
pustej wartości w kolumnie `not null`. Kompilator ostrzega (bez błędu), gdy wartość, która może być pusta,
trafia do warunku `if`. Typy nadal łapią literówki w nazwach i niezgodność rodzajów wartości.

#### 54

**[U] Warunek musi być wartością logiczną;** data, liczba ani napis nie stoją same w `if` (błąd kompilacji
z podpowiedzią). Reguły „niepuste znaczy prawda” nie ma, bo `if [Stock]` przy zerze znaczyłoby co innego niż
w C i PHP. **Pustość sprawdza się kropką: `.isSet` i `.isEmpty`** (pomysł Michała, 2026-12-18); `x.isSet` to
`not x.isEmpty`. Porównanie z `null` zostaje poprawne (`null` jest potrzebne do czyszczenia pola), ale
przykłady pokazują zapis z kropką. **[P]** Po kropce wielka litera to dane (`[Customer].NIP`, `row.Price`),
mała to język (`[Customer].visible`, `.isSet`, `.count`), więc kolizji nazw nie ma.

#### 55

**[U] W skrypcie jest jeden pusty tekst** (Michał, 2026-12-18): `NULL` i `''` z bazy stają się tym samym,
a `.isEmpty`, `== ""` i `== null` znaczą dla tekstu to samo. W łączeniu pusty tekst zachowuje się jak pusty
napis (nic nie dokłada, niczego nie kasuje); reguła „pusty składnik daje pusty wynik” dotyczy liczb i dat.

#### 56

**[U] `save` zapisuje tylko kolumny, których wartość różni się od wczytanej** (Michał, 2026-12-18). Pole
nietknięte, także wpisane i z powrotem wyczyszczone, nie jest zapisywane, więc `NULL` zostaje `NULL`, a `''`
zostaje `''`; okno bez zmian nie wykonuje zapisu. Pole naprawdę opróżnione trafia do bazy jako `NULL`, gdy
kolumna na to pozwala, a jako `''`, gdy jest `not null`. Skutki uboczne: mniej kolizji przy jednoczesnej
pracy, czysta historia zmian. Opiera się na śledzeniu zmian wartości w sform (ADR 0030 sform).

#### 57

**[U] Wartość sprzed zmiany: `[Price].old`** (Michał, 2026-12-18: „podoba mi się”; wzór `TField.OldValue`).
Reguły porównują nową wartość z wczytaną: `if [Price] > [Price].old * 1.10 { fail … }`. W nowym rekordzie
`.old` jest puste, więc taki warunek nie jest spełniony (pkt 53) i reguła sama nie dotyczy nowych rekordów.
**[U]** `.changed` (Michał, 2026-12-19) to skrót zapisu `[DueDate] != [DueDate].old`; po pkt 68 oba dają
to samo także dla pustych wartości. Przyjęte, bo pytanie „czy pole zmieniono” pada w regułach często,
a zapis słowem jest bardziej zrozumiały (pkt 66).
**[U]** (Michał, 2026-12-18) `.old` to wartość ostatnio wczytana z bazy albo ostatnio w niej zapisana, nie
wartość sprzed ostatniego naciśnięcia klawisza: zmiana z a na b i z powrotem na a nie jest zmianą. Zdarzenie
`on change` (coś się właśnie stało) to co innego niż właściwość `.changed` (różni się od zapisanego). Po `save`
wartością `.old` staje się wartość zapisana; w tabeli edytowalnej dzieje się to dla wiersza przy jego zapisie.
Nazwa `.old` potwierdzona przez Michała po rozważeniu `.initial`, `.genuine`, `.source`, `.saved`
i `.original`; wzór: `OLD.kolumna` w wyzwalaczach SQL i `OldValue` w Delphi.

#### 58

**[U] Reguła może ustalać także wartość pola** (Michał, 2026-12-18): `rules { [GrossTotal] = [NetTotal] +
[VatTotal]; }` daje pole wyliczane, zawsze aktualne. Pole z regułą na wartości musi być tylko do odczytu
(inaczej wpis użytkownika byłby nadpisywany); kompilator tego wymaga. **[U] Reguły cykliczne są zabronione.**
Kompilator buduje graf zależności (reguła czyta właściwość albo wartość ustalaną przez inną regułę), liczy
reguły w kolejności zależności i zgłasza cykl jako błąd ze wskazaniem wszystkich reguł w pętli. Wykrywa też:
dwie reguły dla tej samej właściwości, regułę i polecenie dla tej samej właściwości, atrybut spoza `var`,
zły rodzaj wartości. Nie wykryje sprzeczności zależnych od danych (np. pole `required` ukryte regułą);
**[P]** ostrzega, gdy pole wymagane ma regułę widoczności. Stan kontenera wygrywa ze stanem kontrolki
w środku, jak w sform.

#### 59

**[U] Wyrażenie warunkowe: `if a { x } else { y }`** (Michał, 2026-12-19; zastępuje przyjęte tego samego
dnia `if a then x else y`). Ta sama konstrukcja co instrukcja, w roli wartości, jak w Rust i Swift:
`[TaxId].label = if [Kind] == "company" { "NIP" } else { "PESEL" };`. W roli wartości `else` jest
obowiązkowe, a każda gałąź jest jednym wyrażeniem tego samego typu. Zapisy `a ? x : y` i `then` odrzucone.

#### 60

**[U] Trzon składni pochodzi z jednej rodziny: Go, Rust, Swift** (Michał, 2026-12-19, po zestawieniu,
skąd jest każdy element; zestawienie: `docs/syntax.md`). Każde odstępstwo od rodziny ma zapisany powód.
Dziś jest jedno: `and`, `or`, `not` zamiast `&&`, `||`, `!`, bo SQL jest częścią języka i te same słowa
mają działać w `sql( … )` i poza nim. Tym samym potwierdzone **[U]**: deklaracja `let`, typ po nazwie
(`from: date`), wartość domyślna parametru, `=` jako przypisanie oraz `==` i `!=` jako porównanie,
komentarze `//` i `/* */`, wstawka `{nazwa}` w napisie, pętla `for row in [Lines] { … }`.

#### 61

**[U] Jedna zmienna na `let`** (Michał, 2026-12-19). Zapis `let a, b, c = 12;` odrzucony, bo w JavaScripcie
wartość dostaje tylko ostatnia nazwa; zapis `let a = 12, b = 12;` odłożony (zakaz można znieść bez psucia
skryptów). **[P]** Typ zmiennej wynika z wartości początkowej i jest ustalany raz (`let count = 0;` to
`int`, `let total = 0.00;` to `decimal`); można go podać jawnie (`let total: decimal = 0;`). Nie ma cichych
zamian między tekstem a liczbą; `int` wchodzi do rachunku z `decimal` bez pytania. Zmienną z `let` można
zmieniać, jak w JavaScripcie (w Rust i Swift `let` to wartość stała; drugiego słowa nie wprowadzamy).
**[U] Wartość początkowa jest zawsze wymagana** (Michał, 2026-12-19): każde `let` ma `=`, więc nie ma
zmiennych pustych przez zapomnienie; pustą zapisuje się wprost, z typem: `let total: decimal = null;`.

#### 62

**[U] Typy proste: `text`, `int`, `decimal`, `bool`, `date`, `datetime`** (Michał, 2026-12-19). Nazwy
dyktuje SQL, bo slogic powstaje dla bazy i formularza; SQL nie jest jednym z równorzędnych wzorów składni,
tylko częścią języka, i tam, gdzie mowa o danych, ma pierwszeństwo przed rodziną Go, Rust, Swift (ten sam
powód co przy `and`, `or`, `not`, pkt 60). `int` i `bool` to skróty przyjęte w C, PHP, Go i Rust. Typu
zmiennoprzecinkowego nie ma: pieniądze i ilości liczy się dokładnie, a kolumny `float` i `double` czyta
się jako `decimal`.

#### 63

**[U] Otwarcie okna: `open [ProductForm](row.Id);`, `open [ProductForm](new);`, `open [CategoriesWindow];`**
(Michał, 2026-12-19: „na razie zostaje, z możliwością przyszłej zmiany, jeśli coś nie zadziała”). Nawias
mówi, który rekord: klucz istniejącego, `new` albo nic. Rozważone i odłożone: zamiar słowem przed oknem
(`edit [X](k)`, `new [X]`) i po oknie (`open [X] for k`). **[U] Tryb odczytu dopiskiem:
`open [ProductForm](row.Id) readonly;`** (Michał, 2026-12-19; pomysł trybu otwarcia jego). Zwykłe `open`
otwiera do edycji, bo okno powiązane z tabelą służy zwykle do zmiany danych. W trybie odczytu pola są
zablokowane, a czynności zmieniające dane (`save`, `delete`, `new`) niedostępne, bez żadnego wiersza
w skrypcie okna. Wskazanie rekordu (nawias) i tryb (dopisek) to dwie niezależne sprawy. Słowo `readonly`
jest tym samym co atrybut w sform. Odłożone: oba tryby jawnie (`for edit`, `for view`).

#### 64

**[U] Zdarzenie i przechwycenie zapisuje się z `in`** (Michał, 2026-12-19: „`in` jest ok, nie mam lepszego
pomysłu obecnie”): `on <zdarzenie> [in [Kontrolka]] [(argumenty)] { … }` oraz
`before|after <czynność> [in [Tabela]] [(row)] { … }`. Bez `in` dotyczy całego okna. Odrzucony zapis
z kropką (`on [New].click`), bo rozdziela `before` i nazwę czynności nazwą kontrolki.

#### 65

**[U] Po kropce dane pisze się bez znaku; znak tylko przy kolizji** (Michał, 2026-12-19): `row.Price`.
Gdy kolumna nazywa się jak słowo języka (`count`, `old`), słowo języka wygrywa, a kolumnę zapisuje się ze
znakiem jej pochodzenia: `row.@count` dla kolumny z bazy, `row.[count]` dla kolumny z pliku sform;
kompilator podpowiada ten zapis. Znaki mają stałe znaczenie (uwaga Michała): `[…]` to nazwa z pliku sform
(albo indeks), `@` to nazwa z bazy; żaden nie znaczy ogólnie „nazwa z zewnątrz”. Odrzucone: znak zawsze
(`row.@Price`: szum, a wiersz tabeli ma też kolumny, których w bazie nie ma), `@row.Price`, `row@Price`.
**Wielkość litery nie jest regułą** rozróżniającą dane od języka (zastępuje propozycję z pkt 54).

#### 66

**[U] Gdy trzeba wybrać, zrozumiałość ma pierwszeństwo przed zwięzłością** (Michał, 2026-12-19): zwięzły
zapis przyspiesza pisanie, zrozumiały ułatwia wejście do języka, a to drugie jest ważniejsze.

#### 67

**[U] Wielkość liter: nazwy odnajduje się bez względu na nią, a inna pisownia niż w deklaracji daje
ostrzeżenie** (Michał, 2026-12-19, po rozmowie o niefrasobliwości i o tabelach MyISAM, które po przeniesieniu
na Linuksa przestawały się otwierać). Trzy warstwy:
- słowa języka: wielkość liter bez znaczenia (`LET`, `Let`, `let`); standard to małe litery;
- nazwy z formularza i bazy: `[price]` znajduje pole `Price`; do bazy i do sform trafia zawsze pisownia
  z deklaracji (kompilator zna ją z katalogu schematu i kontraktu formularza), więc skrypt nie zależy od
  tego, jak litery traktuje baza ani system plików;
- zmienne: `total` i `Total` to jedna zmienna; zadeklarowanie obu to błąd.

Pisownia inna niż w deklaracji to ostrzeżenie („napisano `[price]`, pole nazywa się `Price`”), nie błąd.
Gdy formularz albo baza mają dwie nazwy różniące się tylko wielkością liter, te dwie wymagają pisowni
dokładnej. Plik okna kompilator odszukuje bez względu na wielkość liter, a dwa pliki różniące się tylko nią
to błąd (zastępuje wymóg dokładnej zgodności z pkt 35). **[P]** Polecenie porządkujące poprawia pisownię samo.

#### 68

**[U] Pusta wartość poza `sql( … )` działa jak w C#, nie jak w SQL** (Michał, 2026-12-19: „SQL jest mylący,
idźmy w C#”; zmienia pkt 53). Reguła w jednym zdaniu: **puste jest równe tylko pustemu, nie jest ani większe,
ani mniejsze od niczego, a rachunek z pustym daje puste.**
- `==` i `!=` zawsze odpowiadają: `puste == puste` to prawda, `puste != 15 stycznia` to prawda;
- `<`, `>`, `<=`, `>=` z pustą wartością dają zwykły fałsz;
- każde porównanie daje prawdę albo fałsz, więc „nie wiadomo” poza zapytaniem nie istnieje:
  `not ([Stock] > 0)` przy pustym stanie jest prawdą (w SQL nie byłoby);
- rachunek bez zmian: `puste + 1` to puste; tekst według pkt 55.

Powód: reguła SQL zawodzi po cichu w regułach formularza (`[DueDate] != [DueDate].old` nie było spełnione,
gdy termin był pusty, a został wpisany), wymaga pojęcia „nie wiadomo” i myli także znających SQL. Koszt:
to samo porównanie wewnątrz `sql( … )` działa po staremu, według SQL. Ostrzeżenie kompilatora o wartości
mogącej być pustą w warunku zostaje. **[P]** Puste pole logiczne użyte jako warunek liczy się jak fałsz.

#### 69

**[U] Tabela na ekranie nazywa się `grid`, nie `table`** (Michał, 2026-12-19; decyzja zapadła w sesji SFORM
i stamtąd ją przekazano: element `<table>` w sform zmienia się na `<grid>`, bez aliasu). Powód: słowo
`table` znaczy co innego w SQL i w formularzu i myliło przy czytaniu `table [Products] for sql( … from
Products … )`; wzór Delphi: `TDBGrid` na formularzu, `TTable` w bazie. Wiązanie: `grid [Products] for
@Products;` albo `grid [Products] for sql( … );`; `form` i `detail` bez zmian. Odrzucone: nadawanie
kontrolkom innych nazw niż tabelom bazy tylko po to, żeby się nie myliły. Starsze punkty tego dokumentu
piszą jeszcze `table`. W sform: commit `c69354b`, ADR 0044 sform; zmieniły się też
nazwy w API Go (`Grid[R]`, `GridContract`, `Contract.Grids`, `Finder.Grid`). Przykłady poprawione.

#### 70

**[U] `sql( … )` może zmieniać dane (`insert`, `update`, `delete`), ale tylko jako polecenie**
(Michał, 2026-12-19): osobna instrukcja w bloku zdarzenia albo przechwycenia, np.
`sql(update Orders set Status = 'closed' where OrderDate < [Until]);`. Kompilator sprawdza ją jak `select`
(nazwy, typy, kolumny obowiązkowe). Zapytanie zmieniające dane jest błędem kompilacji wszędzie tam, gdzie
program wykonuje zapytanie sam albo gdzie oczekuje wartości: w wiązaniach (`grid`, `detail`, `form … for`),
w `rules` (tam nie ma żadnego zapytania), jako wartość w wyrażeniu (`let x = sql(update …)`, warunek `if`),
jako źródło pętli `for`. Powód: operacje zbiorcze (zamknięcie okresu, przeliczenie cen) są zwykłą potrzebą,
a zmiana danych ma się zdarzać tylko wtedy, gdy autor wprost ją zlecił, raz, w znanym momencie.
**[U]** (Michał, 2026-12-19) To dwa rozłączne przypadki, jak funkcja i procedura: `select` daje wartość
albo wiersze i stoi tam, gdzie są potrzebne; `insert`, `update`, `delete` nie dają nic i stoją same.
`select`, którego wynik nie jest użyty, to błąd. Jedno `sql( … )` dla obu; osobne słowo dla zmiany danych
(`exec( … )`) odrzucone, bo pierwsze słowo zapytania mówi to samo. `replace` nie wchodzi (nie ma go
w PostgreSQL), polecenia zmieniające schemat też nie (`create`, `alter`, `drop`).
**[P]** Liczbę zmienionych wierszy daje osobny zapis, do ustalenia.

#### 71

**[U] Przepisanie po nazwach: `fill`** (Michał, 2026-12-19; pomysł „rzutowania” wyniku zapytania na pola,
dwie postacie i cel jego). Cel stoi zawsze: wiersz siatki (`row`), grupa albo panel (`[Address]`) albo okno
(`[OrderForm]`); postaci bez celu nie ma.
- `fill <cel> from sql(select Price, Unit …);` wymaga listy kolumn; każda musi mieć pole w celu (literówka
  to błąd kompilacji); `*` tutaj to błąd kompilacji.
- `fill matching <cel> from sql(select * …);` wypełnia te pola celu, których nazwy pasują, resztę pomija;
  słowo `matching` jest jawną zgodą autora. Tak samo ze źródłem `@Customers([CustomerId])`, które nie ma
  listy kolumn. Klucz wiersza docelowego nigdy nie jest nadpisywany.

Powód listy jako postaci domyślnej: przy `*` kolumna o przypadkowo pasującej nazwie (albo dopisana później
do tabeli) nadpisuje pole po cichu. Słowo `full` zastąpione przez `matching`, bo wypełniane są pola
pasujące, nie wszystkie. `fill` jest poleceniem, więc stoi w bloku.

Stan: zrobione 2026-12-22 dla wszystkich trzech celów; sprawdzanie zgłasza `type.fill`. [P] Kolumna liczona
bez nazwy (`select A + B`) to też `type.fill`; typ kolumny musi pasować do pola jak przy przypisaniu.

#### 72

**[U] Jedno uruchomienie kodu to jedna transakcja** (Michał, 2026-12-19). Uruchomieniem jest zdarzenie
albo czynność z jej przechwyceniami (`save` razem z `before save` i `after save`), a w przyszłości także
start programu, zadanie okresowe i skrypt bez okna. Wszystko, co uruchomienie zmieniło w bazie, zatwierdza
się po udanym zakończeniu, a po `fail` albo błędzie jest cofane w całości: `fail` znaczy „zatrzymaj i nic
się nie stało”. Autor nie pisze nic. Polecenia stoją tylko w blokach `on`, `before`, `after` (góra pliku to
deklaracje, funkcję wywołuje blok), więc nie ma miejsca, w którym zmiana danych działałaby poza transakcją.
Same klamry nie oznaczają transakcji. **Odłożone:** jawny blok (roboczo `transaction { … }`) dla trzech
znanych przypadków: przetwarzanie zbiorcze w pętli (jeden błąd nie cofa reszty, krótkie blokady), zapis,
który ma przetrwać błąd (dziennik prób), nadawanie numerów dokumentów. Dodanie bloku nie psuje skryptów.

#### 73

**[U] Pole łączy się z kolumną tylko wtedy, gdy nazywa się tak samo** (Michał, 2026-12-19), z dokładnością
do wielkości liter (pkt 67). Kolumna `issue_date` wymaga pola `issue_date`; kompilator nie usuwa
podkreślników ani niczego nie zgaduje („żadnych usuwań podkreślników”). Inną nazwę na ekranie daje `as`
w zapytaniu: `select issue_date as IssueDate`. Wzór: kontrolki powiązane z danymi w Delphi. **Odłożone:**
jawna lista par w wiązaniu (`form [OrderForm] for @Orders (IssueDate = issue_date, …);`) dla baz, których
nazw nie da się użyć wprost.

#### 74

**[U] Zakres SQL w pierwszej wersji** (Michał, 2026-12-19); wszystko poniżej działa tak samo w SQLite,
MariaDB/MySQL i PostgreSQL, bez adapterów.
- Wchodzi: `select` z listą kolumn, `as`, `distinct`; `from` z `inner join` i `left join`; `where`
  z `and`, `or`, `not`, porównaniami, `like`, `in (…)`, `between`, `is null`; `group by`, `having`, `count`,
  `sum`, `min`, `max`, `avg`; `order by`, `limit`; podzapytania w `where` i w liście kolumn;
  `insert … values`, `update … set … where`, `delete … where`; `case when … then … else … end`; `||`.
- Nie wchodzi: `union`, `intersect`, `except`; `with`; funkcje okna; `insert … select`; `right join`,
  `full join`; funkcje własne baz poza krótką listą wspólną (do ustalenia osobno).

Konstrukcja spoza zakresu to błąd kompilacji z jej nazwą. Zakres rozszerzamy, gdy pojawi się potrzeba.

#### 75

**[U] Funkcje własne autora są w pierwszej wersji, w obrębie jednego pliku** (Michał, 2026-12-19): autor
pisze funkcję raz i używa jej w blokach tego okna. Funkcję wywołuje blok, więc jej zapytania należą do
transakcji uruchomienia (pkt 72). Wspólne funkcje kilku okien i łączenie skryptów: osobna rozmowa,
zapowiedziana przez Michała. **[U] Słowo `function`** (Michał, 2026-12-19):
`function gross(net: decimal, rate: decimal): decimal { return net * (1 + rate / 100); }`. Rodzina różni
się tu sama (`func` w Go i Swift, `fn` w Rust), więc rozstrzyga zrozumiałość (pkt 66); słowo znane z PHP,
JavaScriptu i Delphi. **[P]** Typ wyniku po dwukropku, jak typ parametru; funkcja bez wyniku go nie ma;
wynik oddaje `return`.

#### 76

**[U] Okno oddaje wynik: `open` jest wyrażeniem, a okno zamyka się przez `close wartość;`** (Michał,
2026-12-19). W oknie wyboru: `on open in [Customers] (row) { close row.Id; }`; w oknie wywołującym:
`let id = open [CustomerPicker];`. Zamknięcie bez wartości (krzyżyk, Anuluj, samo `close;`) daje wartość
pustą, więc `id.isSet` obsługuje rezygnację. Okno działa jak funkcja: przyjmuje argumenty i oddaje wartość,
a kompilator sprawdza typ wyniku. `open` bez użycia wyniku zostaje zwykłym poleceniem. Odrzucony blok po
zamknięciu (`open … then (id) { … }`). **[P]** Typ wyniku okna wynika z jego instrukcji `close`; wszystkie
muszą oddawać ten sam typ. Związek z `result="…"` na przycisku w sform: do uzgodnienia z sesją SFORM.

#### 77

**[U] Kolumna liczona w siatce jest regułą dla wiersza; zdarzenia `on calc` nie ma** (Michał, 2026-12-19:
„reguła jako pierwszy wybór i jedyny”): `rules in [Lines] (row) { row.Value = row.Quantity * row.Price; }`.
Ten sam blok `rules` z dopiskiem `in [Siatka] (row)` znanym ze zdarzeń; te same zasady co w pkt 52 i 58
(samo wyrażenie, bez zapytań, cykle to błąd). Reguła wiersza może czytać pola okna, więc rachunek zależny
od przełącznika użytkownika (przypadek Michała) zapisuje się wyrażeniem warunkowym i przelicza po każdej
zmianie przełącznika. Uzasadnienia dla `on calc` nie znaleziono: dane z innej tabeli daje `join`
w zapytaniu wiązania albo polecenie w `on change`, a zdarzenie pozwalałoby na zapytanie dla każdego wiersza
przy każdym odświeżeniu.

#### 78

**[U] Okno dołącza się przez samo użycie nazwy; `uses` ani `import` dla okien nie ma** (Michał, 2026-12-19).
`open [ProductsWindow];` wystarcza: nazwa okna to nazwa pliku (pkt 35), więc kompilator sam znajduje
`ProductsWindow.sform.xml` i `ProductsWindow.slogic`, sprawdza parametry i dołącza okno. Menu aplikacji to
zwykły formularz z elementem `<menu>` sform (`Main.sform.xml`, `Main.slogic` z `on click in [Products]
{ open [ProductsWindow]; }`): menu zna okna, okna nie wiedzą o menu. Słowo w rodzaju `uses` będzie
potrzebne tylko dla plików z funkcjami wspólnymi, których nie wskazuje żadne `open` (do omówienia).

#### 79

**[U] Kierunek: ogólne okno dla dowolnej tabeli** (Michał, 2026-12-19, „OK”): `form [Crud](t: table);
grid [Rows] for t;`, wywołanie `open [Crud](@Categories);`. Kolumny, typy, klucz i listy wyboru daje
katalog schematu. Wymaga typu `table` jako parametru i siatki w sform bez kolumn wypisanych w pliku
(do uzgodnienia z sesją SFORM). **Odłożone poza pierwszą wersję** (życzenie Michała): listowanie tabel
z katalogu w kodzie zamiast wypisywania ich nazw. Okno bez `for` nie ma związku z bazą
(`form [Calculator];`).

#### 80

**[U] Zmienna okna to `let` na górze pliku, poza blokami** (Michał, 2026-12-19). To samo słowo co w bloku;
o czasie życia decyduje miejsce: zmienna w bloku żyje do końca bloku, zmienna poza blokami od otwarcia do
zamknięcia okna. Każde otwarte okno ma własne zmienne. Reguły mogą je czytać, a zmiana zmiennej w bloku
przelicza reguły jak zmiana pola: `let unlocked = false; rules { [Lines].readonly = not unlocked; }
on click in [Unlock] { unlocked = true; }`. Odrzucone osobne słowo (`state`).

#### 81

**[U] Jedno zdarzenie dla kontrolek kontenera: `on click in [Digits].* (b) { … }`** (Michał, 2026-12-19).
`[Kontener].*` oznacza wszystkie kontrolki wewnątrz kontenera, na dowolnej głębokości, które dane zdarzenie
zgłaszają; zapis z gwiazdką pokazuje, że chodzi o dzieci, nie o sam kontener (uwaga Michała). Blok dostaje
kontrolkę, której zdarzenie dotyczy (`b.caption`), jak blok siatki dostaje wiersz. Poziomów i ścieżek
w stylu XPath nie ma: nazwy w formularzu są jednoznaczne, więc wskazuje się po nazwie ten kontener,
o który chodzi (`[TwoCalc].*` to oba kalkulatory, `[Digits1].*` jeden). Kompilator zna z sform, które
kontrolki zgłaszają które zdarzenie, i zgłasza błąd, gdy w kontenerze nie ma żadnej takiej. Odrzucone:
`any button of [Digits]`, `each [Digits]`, tylko bezpośrednie dzieci. **Uwaga:** Michał chce, żeby
w sform każda kontrolka zgłaszała `click`, `hover`, `enter`, `exit` (przekazane sesji SFORM 2026-12-19);
gdy to nastąpi, samo zdarzenie przestanie wybierać rodzaj kontrolki i `[Kontener].*` z `click` obejmie
także pola, więc może być potrzebne zawężenie do rodzaju.

#### 82

**[U] Nadawca zdarzenia to argument bloku; udostępnia właściwości wspólne i daje się porównać**
(Michał, 2026-12-19). W `on click in [Digits].* (b) { … }` nazwa `b` oznacza kontrolkę, która zgłosiła
zdarzenie. Kompilator zna z pliku sform dokładną listę kontrolek, które łapie `[Digits].*`, więc nadawca
nie jest niewiadomą jak `Sender` w Delphi i rzutowania nie ma. Dozwolone: (1) właściwości, które mają
wszystkie złapane kontrolki (`b.caption`, `b.name`); gdy jedna z nich danej właściwości nie ma, to błąd
kompilacji wskazujący tę kontrolkę po nazwie; (2) porównanie z konkretną kontrolką: `if b == [Clear] { … }`.
Zmieniać wolno tylko atrybut, który każda złapana kontrolka ma w `var` (pkt 51); odczyt działa zawsze.
Sam kontener do `[Digits].*` nie należy: jego zdarzenie obsługuje osobny blok `on click in [Digits]`.
Odłożone: zawężenie do rodzaju przy wyborze (`[Digits].button`, pytanie 1a) oraz sprawdzenie rodzaju
w kodzie (`if b is button { … }`), które wymaga osobnej reguły typów.

#### 83

**[U] Funkcję z pliku wspólnego wywołuje się z nazwą pliku: `Pricing.gross(net, rate)`** (Michał,
2026-12-19: „krótka, jasna”). Plik `Pricing.slogic` bez okna zawiera funkcje wspólne kilku okien. Dołącza
się go przez samo użycie nazwy, jak okno w `open [ProductForm];` (pkt 78); słowa `uses`, `import` ani
`include` nie ma. Przy wywołaniu widać, skąd funkcja pochodzi, a dwa pliki mogą mieć funkcje o tej samej
nazwie. Funkcję z własnego pliku okna wywołuje się gołą nazwą (`gross(…)`), więc zapis odróżnia jedną od
drugiej. Odrzucone: `uses Pricing;` z gołym wywołaniem (drugi sposób dołączania obok okien, nie widać
pochodzenia), widoczność wszystkich funkcji katalogu bez nazwy pliku.

#### 84

**[U] Plik wspólny zawiera tylko funkcje; funkcje mogą pytać bazę** (Michał, 2026-12-19). Funkcja z pliku
wspólnego może użyć `sql( … )` i `@Tabela(klucz)`; działa w transakcji tego uruchomienia, które ją wywołało
(pkt 72). W pliku wspólnym nie ma odwołań `[Kontrolka]`, bloków `on`, `before`, `after`, `rules` ani `let`
na górze pliku: wszystko z okna funkcja dostaje parametrem, więc plik da się zrozumieć bez znajomości okien.
Odrzucone: `let` na górze pliku wspólnego (stan dzielony między oknami), plik bez dostępu do bazy (odpada
np. numeracja dokumentów). Stałą wspólną zapisuje się funkcją bez parametrów (`Pricing.vatRate()`); osobne
słowo na wartość niezmienną jest odłożone.

#### 85

**[U] Kompilator zna bazę z pliku ze schematem w repozytorium** (Michał, 2026-12-19). Kompilacja nie łączy
się z bazą, więc daje ten sam wynik u każdego i w CI, a zmiana schematu jest w historii obok zmiany
skryptów. Przy starcie program porównuje bazę z plikiem i odmawia pracy, gdy się różnią. Plik powstaje
ręcznie albo poleceniem, które wypisuje go z istniejącej bazy; to polecenie pokrywa życzenie Michała
(„w przyszłości chciałbym również czytać z bazy”, np. gdy nie ma skryptu tworzącego bazę, a jest do niej
dostęp). Odrzucone: odczyt z żywej bazy przy każdej kompilacji (wynik zależy od podłączonej bazy),
deklaracje tabel w skryptach. Format pliku i miejsce narzędzia czytającego bazę: pytania otwarte 10 i 12.

#### 86

**[U] Plik ze schematem jest neutralny wobec silnika: `create table` z sześcioma typami slogic** (Michał,
2026-12-19). Żaden z trzech silników nie obejmuje pozostałych i żaden nie jest ważniejszy, więc kompilator
pracuje na jednym zapisie wewnętrznym („super SQL”). Jest to standardowy `create table` (SQL-92) tam,
gdzie standard wystarcza i silniki go rozumieją; w miejscach, gdzie się różnią (klucz nadawany przez bazę,
typ logiczny, tekst bez limitu, data z godziną), plik ma jedno ustalone słowo i typy z pkt 62. Baza może
pochodzić z dwóch stron. **Baza własna:** plik pisze programista i on jest źródłem prawdy; narzędzie
wypisuje z niego `create table` wybranego silnika. **Baza z zewnątrz:** źródłem prawdy jest baza; plik
powstaje z jej katalogu (`information_schema`, w SQLite `pragma`), tabel nie tworzymy ani nie zmieniamy,
a dane czytamy i zapisujemy w postaci, którą baza narzuca. Dlatego plik zawsze podaje dialekt, z którego
powstał albo dla którego jest przeznaczony, i pamięta typ rodzimy kolumny tam, gdzie różni się on od
domyślnego odwzorowania typu slogic (np. data trzymana w SQLite jako tekst, wartość logiczna w MySQL jako
`tinyint(1)`). Odłożone: czytanie plików SQL w dialektach (kto ma tylko skrypt, wczytuje go do pustej
bazy i czyta z niej). Odrzucone: prawdziwy SQL docelowej bazy jako plik schematu, XML, własny zapis
niepodobny do SQL.

#### 87

**[U] Plik ze schematem podaje dialekt w pierwszym wierszu, a typ rodzimy dopiskiem `native` przy
wyjątkach** (Michał, 2026-12-19):

```sql
schema for mysql;

create table Products (
    Id        int primary key auto,
    Name      text not null,
    Price     decimal(12,2),
    Active    bool,
    Withdrawn date native varchar(10)
);
```

Kolumna bez dopisku ma odwzorowanie domyślne dla danego silnika (`bool` w MySQL to `tinyint(1)`); `native …`
stoi tylko tam, gdzie baza trzyma dane inaczej, więc plik własnej bazy zwykle nie ma go wcale. Plik
przyjmuje też standardowe nazwy typów jako równoważne naszym (`integer` obok `int`, `boolean` obok `bool`).
**[U]** Klucz nadawany przez bazę oznacza słowo `auto` (Michał, 2026-12-19); odrzucone `identity`,
`auto_increment` (słowo jednego silnika) i pełny zapis standardu. Odrzucone: czysty standard SQL jako plik wczytywany
wprost do baz (standardowe `generated … as identity` przyjmuje tylko PostgreSQL, a standardowego tekstu
bez limitu żaden z trzech silników; ocena z pamięci, do sprawdzenia na żywych bazach przy implementacji),
informacje w komentarzach o umówionej składni (literówka w komentarzu nie jest błędem, a narzędzia
komentarze gubią), typy rodzime w osobnym pliku, typ rodzimy przy każdej kolumnie.

#### 88

**[U] W `sql( … )` kolumna przyjmuje `.isEmpty` i `.isSet`; reszta to czysty SQL** (pomysł Michała,
2026-12-19). `where LastName.isEmpty` znaczy „puste w dowolnej postaci” i mówi wprost, że autor `NULL`
od `''` nie rozróżnia i o tym wie. Kompilator zna kolumnę ze schematu i wysyła `LastName = ''` dla kolumny
`not null`, a `(LastName = '' or LastName is null)` dla kolumny przyjmującej `NULL`; `.isSet` to
zaprzeczenie. Dla liczb, dat i wartości logicznych `.isEmpty` to `is null`. Zapisy `LastName = ''`
i `LastName is null` zachowują dokładne znaczenie SQL, więc baza, która obie postaci rozróżnia (np. `NULL`
= „weź wartość domyślną”, `''` = „celowo puste”), jest obsługiwana bez strat; wolno też pisać pełne
`A = '' or A is null` (uwaga Michała). **Pusta zmienna tekstowa jako parametr** idzie do bazy jako `NULL`,
a przy zapisie do kolumny, która `NULL` nie przyjmuje, jako `''` (jak `save`, pkt 56); gdy taka zmienna stoi
w porównaniu `=`, kompilator ostrzega i podpowiada `.isEmpty`. Do czego służy `NULL` w slogic: jedno
znaczenie „nie wypełniono”, bo formularz nie zna różnicy między „nieznane” i „puste”. Ograniczenie: pole
formularza ma jeden stan pusty (pkt 55), więc okno tej różnicy nie pokaże ani nie pozwoli wybrać; nietknięta
wartość zostaje w bazie bez zmian. Odrzucone: zawsze `''`; ciche zrównanie `NULL` i `''` przez kompilator
w każdym odczycie kolumny tekstowej (gubi rozróżnienie i zmienia zapytanie za plecami autora).

#### 89

**[U] `decimal` w SQLite to liczba całkowita w najmniejszych jednostkach** (Michał, 2026-12-20). SQLite nie
ma dokładnego typu dziesiętnego (ułamki zapisuje zmiennoprzecinkowo), więc w bazie własnej kolumna
`decimal(12,2)` trzyma `19.99` jako `1999`. Kompilator zna skalę ze schematu i przelicza sam: w skrypcie
i w zapytaniu pisze się `19.99`, a `sum` i porównania liczone przez bazę są dokładne. Koszt: inne narzędzie
zobaczy w bazie `1999`; kompilator musi poprawnie przeliczać mnożenie, dzielenie i różne skale wewnątrz
zapytań. W bazie z zewnątrz obowiązuje postać zastana, zapisana przez `native` (pkt 87). Odrzucone: zapis
zmiennoprzecinkowy z zaokrągleniem przy odczycie (poprawność tylko praktyczna), tekst (baza sortuje go
jak napisy, a `sum` i tak liczy zmiennoprzecinkowo).

#### 90

**[U] Funkcje dostępne w `sql( … )` w pierwszej wersji** (Michał, 2026-12-20), w zapisie standardu,
tłumaczone przez kompilator na zapis każdego silnika: puste wartości `coalesce(a, b)`, `nullif(a, b)`;
tekst `upper`, `lower`, `trim`, `length`, `substring(t from 1 for 3)`, `replace(t, a, b)`; liczby `abs`,
`round(n, 2)`; daty `current_date`, `current_timestamp`, `extract(year|month|day from d)`; zamiana typu
`cast(x as typ)` z sześcioma typami slogic; do tego funkcje zbiorcze z pkt 74. Nową funkcję dodaje się
przy potrzebie, razem z tłumaczeniem na trzy silniki. Poza listą: rachunek na datach (osobna decyzja),
funkcje własne silników (pkt 74), wyrażenia regularne, formatowanie liczb (należy do formularza).

#### 91

**[U] Rachunek na datach to funkcje `addDays`, `addMonths`, `addYears`, `daysBetween`** (Michał,
2026-12-20), te same w kodzie i w `sql( … )`: `[DueDate] = addDays([InvoiceDate], 14);`,
`sql(select count(*) from Invoices where addDays(IssueDate, 30) < current_date)`. Jednostka jest w nazwie.
Funkcja o własnej nazwie kosztuje tyle samo co standardowa: jedno tłumaczenie na każdy silnik, napisane
raz w kompilatorze (pytanie Michała o sens funkcji własnych). **[P]** Zachowanie na końcu miesiąca jest
jedno dla wszystkich silników (31 stycznia plus miesiąc to ostatni dzień lutego); kompilator wyrównuje
różnice silników. Odrzucone: `+` i `-` na datach (nie widać jednostki, nie da się dodać miesiąca), zapis
standardu `d + interval '30' day` (nowy rodzaj wartości dla jednego zastosowania).
**Uwaga Michała (2026-12-20):** obawa, że powstaje „esperanto”, czyli język łączący wiele innych, którego
nikt nie używa. Bez alternatywy; miarą jest krótka lista elementów własnych w `docs/syntax.md` (tabela 2)
i to, czy przykłady w `examples/` czyta się bez nauki.

#### 92

**[U] `sql( … )` zostaje jawną granicą między dwoma silnikami** (Michał, 2026-12-20). slogic pracuje na
danych okna, baza na wielu wierszach naraz; nawias `sql( … )` pokazuje na piśmie, gdzie pracuje baza.
Własny parser służy do małych dodatków wewnątrz SQL (`.isEmpty`, `addDays`, `[Pole]`, `$zmienna`), nie do
zastępowania go. Odrzucone: składnia w stylu ORM zamiast zapytań (przy złączeniach i sumach wymaga funkcji
bezimiennych, zapisu obiektu i nawigacji po powiązaniach, czyli więcej nowej składni niż reszta języka,
a SQL czytelnik już zna); brak rozróżnienia z kompilatorem decydującym, co idzie do bazy (jak LINQ: nie
wszystko da się przetłumaczyć, a autor nie widzi, gdzie pracuje baza). Część w stylu ORM już jest:
`form … for @T`, `detail`, `grid … for @T`, `@T(klucz)`, `save`, `delete`. Kolejne skróty dodaje się
pojedynczo, gdy prosty przypadek powtarza się w przykładach (kandydat: liczenie wierszy przed usunięciem).

#### 93

**[U] Znak `$` stoi przed zmienną zawsze, w kodzie i w `sql( … )`** (Michał, 2026-12-20; zmienia pkt 17).
Dotyczy wszystkiego, co powstaje w skrypcie: zmiennych z `let` (`let $id = …;`), parametrów funkcji
(`function gross($net: decimal, $rate: decimal): decimal`), argumentów bloków (`($row)`, `($b)`). Pole po
kropce jest gołe (`$row.Price`), nazwy funkcji też. Trzy źródła mają trzy znaki: `[x]` formularz, `@x`
baza, `$x` skrypt; gołe zostają słowa języka, funkcje i kolumny wewnątrz zapytania. `@` zostaje, bo
`Customers($id)` bez znaku wygląda jak wywołanie funkcji. `let` zostaje: `$` mówi „to zmienna”, `let` mówi
„odtąd istnieje” (chroni przed literówką, ustala typ i zasięg). Powód: większy przykład
(`examples/invoices/`) pokazał, że zmienna `id` przy tabeli z kolumną `Id` to zwykły przypadek, a bez
znaku jedynym wyjściem było przemianowanie zmiennej; `$` daje jeden zapis w kodzie i w zapytaniu. Koszt:
gęstsze reguły wiersza (`$row.Net = $row.Quantity * $row.Price;`) i drugie odstępstwo od rodziny Go, Rust,
Swift (pkt 60). Wcześniejsze punkty tego ADR piszą zmienne bez znaku; obowiązuje zapis stąd. Odrzucone:
`$` obowiązkowy tylko w zapytaniu i opcjonalny poza nim (przyjęte i cofnięte tego samego dnia: ta sama
nazwa wyglądała różnie kilka wierszy od siebie, powstawały dwie szkoły i trzeba było pamiętać, gdzie znak
jest konieczny); `$` opcjonalny wszędzie (w zapytaniu goła dwuznaczna nazwa byłaby cichą pułapką);
dwukropek `:id` w zapytaniu; błąd przy kolizji.

#### 94

**[U] Zdarzenia zgłasza tylko interfejs, nie kod** (Michał, 2026-12-20: „są sklejone z kontrolkami”;
„jeśli się nie sprawdzi, będziemy poprawiać”). Przypisanie z kodu (`[CustomerId] = id;`) nie uruchamia
`on change in [CustomerId]`: zdarzenie znaczy, że użytkownik coś zrobił. Kod robi to, co napisano, bez
łańcuchów i pętli zdarzeń. To, co ma obowiązywać zawsze, należy do reguł (`rules`), które przeliczają się
po każdym uruchomieniu kodu; czynność wspólną dla zdarzenia i dla kodu wynosi się do funkcji. Odrzucone:
każda zmiana wartości zgłasza `change` (zdarzenia wywołują się nawzajem, jak `OnChange` po przypisaniu
w Delphi).

#### 95

**[U] Jedna lista funkcji, ta sama w kodzie i w `sql( … )`** (Michał, 2026-12-20). Funkcje z pkt 90 i 91
(`round`, `length`, `upper`, `lower`, `trim`, `replace`, `abs`, `coalesce`, funkcje dat) działają w obu
miejscach z tym samym wynikiem. Części daty to `year(d)`, `month(d)`, `day(d)`; standardowe
`extract(year from d)` zostaje w zapytaniu jako zapis równoważny. Zasada jak przy `.isEmpty` i `addDays`:
jedno słowo, jedno znaczenie po obu stronach granicy. Koszt: każda funkcja ma wykonanie w slogic i w każdym
silniku, a wyniki muszą się zgadzać (zaokrąglanie połówek, wielkość liter poza ASCII); sprawdzają to testy
porównujące. Odrzucone: dwie osobne listy.

#### 96

**[U] Bieżący rekord okna nazywa się w wierszu `form`: `form [CustomerForm] for @Customers ($record);`**
(Michał, 2026-12-20; zastępuje pkt 43). Nazwę nadaje autor, jak `($row)` w nagłówku bloku (może być
`($customer)`); fragment w nawiasie jest nieobowiązkowy i potrzebny tylko oknu, które sięga do rekordu
w kodzie. `$record` to wiązanie z rekordem, który okno pokazuje, nie kopia: `$record.Name` i `[Name]` to
ta sama wartość, ale `$record` sięga do każdej kolumny tabeli, także bez pola na formularzu (`close
$record.Id;`, `where CustomerId = $record.Id`). **[P]** Przez `$record` można też ustawić kolumnę bez pola
(`$record.ModifiedAt = today();`), zapisuje ją `save`. `$row` to wiersz, którego dotyczy blok (zmieniony,
usuwany, każdy po kolei w regule i w pętli), nie wiersz pod kursorem. Odrzucone: `Customers.Id` z pkt 43
(goła nazwa dla danej; w zapytaniu o tabelę okna, np. `select count(*) from Customers where … and Id !=
Customers.Id`, baza czyta ją jako kolumnę sprawdzanego wiersza); `@Customers.Price` na wzór `TDataSet`
z Delphi (tam nazwa oznaczała kursor, u nas `@Customers` oznacza tabelę: zawodzi, gdy tabela jest w oknie
dwa razy, gdy kod dotyczy wiersza innego niż ten pod kursorem i w oknie ogólnym; myli się
z `@Customers($id)`; `@` znaczyłoby raz bazę, raz okno).
**Druga droga, równorzędna** (Michał, 2026-12-20: „już jest i nie wymaga niczego”): pole niewidoczne
w pliku formularza, `<number name="Id" visible="false"/>`, i wtedy zwykłe `[Id]`, jak ukryte pole
formularza w HTML (`sform check` taki plik przyjmuje; nie sprawdzono, czy wartość trafia do przeglądarki).
Pasuje, gdy okno często sięga do kolumny; `$record` pasuje, gdy nie chcemy ruszać pliku formularza albo
kolumna jest poufna. Odrzucone: `[Id]` dla kolumny, której w pliku formularza nie ma (łamie regułę
„`[x]` to element sform”, daje `[x]` bez właściwości kontrolki i osłabia wykrywanie literówek).

#### 97

**[U] Wstawka w napisie zostaje w klamrach: `"Klient ma {$used} faktur"`** (Michał, 2026-12-20), mimo że
zmienna ma już znak `$`. Jedna reguła dla zmiennych, pól i działań (`{$current + 1}`, `{[Lines].count}`),
koniec wstawki jest zawsze widoczny (`"Masz {$used}."`), a `$` w zwykłym tekście nie wymaga oznaczania.
Odrzucone: `"Klient ma $used faktur"` jak w PHP (dwie postaci wstawki; nie wiadomo, czy kropka po nazwie
kończy zdanie, czy zaczyna pole).

#### 98

**[U] DuckDB nie wchodzi na listę obsługiwanych baz** (Michał, 2026-12-20, „na razie”). Powody: silnik
służy do analizy i raportów, nie do zapisu rekordów przez wielu użytkowników, a jego sterownik dla Go
wymaga cgo, którego rodzina go*go nie używa (oba z wiedzy Claude'a, niesprawdzone). Lista zostaje:
SQLite, MariaDB/MySQL, PostgreSQL.

#### 99

**Stan w sform: zdarzenia wspólne `click`, `enter`, `exit`, `hover`** (wiadomość sesji SFORM, 2026-12-20;
gosformgo `a544c5a`, ADR 0045 sform; decyzje Michała zapadły tam). Kontrolki z kursorem (pola, przyciski,
siatka, drzewo, kalendarz) zgłaszają wszystkie cztery; elementy bierne (`note`, `progress`, `history`)
`click` i `hover`; kontenery (`group`, `fields`, `row`, panele, `buttons`) tylko `enter` i `exit`;
`menuitem`, `submenu`, `tool` i czynność wiersza siatki zostają przy własnym kliknięciu. `hover` to jedno
zdarzenie po ok. 0,5 s spoczynku myszy, bez zdarzenia opuszczenia. Kolejność: `change` przed `exit`,
wyjście z pola przed kliknięciem przycisku. Strona wysyła zdarzenie tylko wtedy, gdy program go słucha.
Kontrakt podaje najbliższy nazwany kontener kontrolki (`Field.Parent`), z czego kompilator wyliczy
`[Kontener].*`. **Skutki dla slogic:** (1) `on click in [Digits].*` łapie teraz także pola leżące
w kontenerze, więc zawężenie do rodzaju (pytanie 1a) przestało być sprawą na później; (2) blok
`on click in [Kontener]` dla samego kontenera (pkt 82) nie ma czego obsłużyć, bo kontener `click` nie
zgłasza; (3) nadal brakuje wejścia dla programu bez struktury Go: przy starcie ma on podać listę
słuchanych zdarzeń (kompilator zna ją z bloków `on`) i dostawać zdarzenie jako kontrolka, zdarzenie,
argumenty; ADR 0045 sform zapisuje to jako następny krok do ustalenia ze slogic.

#### 100

**[U] Zawężenie do rodzaju kontrolki: `on click in [Digits].button ($b) { … }`** (Michał, 2026-12-20).
Po kropce zamiast gwiazdki stoi nazwa elementu sform (`button`, `edit`, `check` i pozostałe). Wszystkie
złapane kontrolki są jednego rodzaju, więc mają te same właściwości (`$b.caption` zawsze działa).
`[Digits].*` zostaje i znaczy „wszystko w kontenerze, co to zdarzenie zgłasza”. Z właściwością kontrolki
(`[Digits].visible`) zapis się nie myli, bo po `in` może stać tylko kontrolka albo wybór kontrolek.
Odrzucone: `on click in button of [Digits]` (nowe słowo i drugi kształt nagłówka), brak zawężenia.
Odłożone nadal: sprawdzenie rodzaju w kodzie (`if $b is button { … }`).

#### 101

**[U] Nazwę nadaje `as`; nowy rekord otwiera `new [Okno]`** (Michał, 2026-12-20; zmienia pkt 63, 64 i 96).
- **`as $nazwa` wszędzie, gdzie nadaje się nazwę:** `form [CustomerForm] for @Customers as $record;`
  (nazwa rekordu tabeli, który okno pokazuje, jak alias tabeli w SQL), `on change in [Lines] as $row { … }`,
  `rules in [Lines] as $row { … }`, `on click in [Digits].button as $b { … }`. Nawias okrągły zawiera
  odtąd zawsze wartości: argumenty funkcji, klucz w `open [X](…)` i w `@T(…)`, parametry okna. Zastępuje
  `($row)`, `($b)`, `($record)`. Powód (Michał): nawias z nazwą czytało się jak argument, a `open [X](k)`
  i `new [X]($n)` miałyby zbyt podobny zapis przy różnym znaczeniu nawiasu; znaczący odstęp odrzucony.
- **`new [InvoiceForm];`** otwiera okno na nowym rekordzie i zastępuje `open [InvoiceForm](new);`, w którym
  słowo języka stało w miejscu wartości. `open` zostaje dla istniejącego rekordu i okna bez rekordu.
  `new;` bez nazwy okna to nadal nowy rekord w bieżącym oknie; `after new` otwieranego okna działa w obu
  przypadkach. `let $id = new [CustomerForm];` oddaje wynik jak `open`.
- **Wartości początkowe:** `new [InvoiceForm] as $inv { $inv.CustomerId = $record.Id; }`. `$inv` to
  rekord, który właśnie powstaje w otwieranym oknie; nazwa działa tylko w klamrach. Blok wykonuje się po
  `after new` otwieranego okna i przed jego pokazaniem; wartości są w buforze okna, do bazy zapisuje je
  dopiero `save` w tym oknie. Kompilator sprawdza kolumny i typy ze schematu. `as` bez bloku, wartość
  zamiast nazwy i nazwa już zajęta to błędy. `open` nie ma bloku: istniejący rekord przychodzi z bazy.
- Potwierdzone po rozważeniu (Michał, 2026-12-20): zostaje `new [InvoiceForm] as $inv`. Odrzucone:
  `$inv = new [InvoiceForm]` (`=` po `new [Okno]` znaczy już wynik okna z `close`, a przypisanie
  sugeruje, że nazwa żyje po instrukcji), `new as $inv [InvoiceForm]` (`as` stałoby przed tym, co
  nazywa, inaczej niż wszędzie indziej i niż w SQL).

#### 102

**[U] Plik `app.slogic` jest potrzebny tylko wtedy, gdy ma co powiedzieć** (Michał, 2026-12-20). Dwie części:

- **Okno startowe.** Gdy w katalogu programu jest jeden plik `.sform.xml`, to on jest oknem startowym
  i `app.slogic` nie jest potrzebny. Gdy jest ich więcej, `start [Nazwa];` w `app.slogic` jest obowiązkowe,
  a jego brak to błąd kompilacji. Kompilator nigdy nie wybiera okna sam („pierwszy z brzegu” odrzucone przez
  Michała: tracimy powtarzalność). Gdy `app.slogic` jest, obowiązuje to, co w nim zapisano, także przy jednym
  oknie. Liczą się pliki `.sform.xml`, nie `.slogic`, bo okno bez logiki też jest oknem.
- **Baza.** `database …;` jest wymagane dopiero wtedy, gdy któryś plik używa `@` albo `sql( … )`; jego brak
  daje błąd przy pierwszym takim użyciu. Program bez bazy (`form [Calculator];`) nie potrzebuje ani tego
  wiersza, ani pliku schematu.

Najmniejszy program to więc dwa pliki: `Calculator.sform.xml` i `Calculator.slogic` (`examples/calculator/`).
Odrzucone: `app.slogic` zawsze obowiązkowy (plik z jednym wierszem, który nic nie wnosi) oraz brak tego pliku
i podawanie bazy z oknem startowym przy uruchomieniu (informacja o bazie znika z repozytorium, wbrew pkt 85).
Sam zapis wierszy `database "…" schema "…";` i `start […];` zostaje propozycją; otwarte są adres bazy na
serwerze, dialekt podany w dwóch miejscach i program z więcej niż jedną bazą (pytania otwarte, 10a). Program
bez okna pozostaje pytaniem otwartym 20.

#### 103

**[U] Klucz złożony: wartości w kolejności kolumn klucza ze schematu** (Michał, 2026-12-20):
`@Counters("FV", 2026)`, `open [CounterForm]("FV", 2026)`. Kolejność daje `primary key (Series, Period)`
w pliku schematu; kompilator sprawdza liczbę i typy wartości. Zapis jest ten sam co przy kluczu prostym.
Znane ograniczenie: gdy kolumny klucza mają ten sam typ, zamiany kolejności kompilator nie wykryje.
Odrzucone: wartości z nazwami kolumn (`@Counters(Series: "FV", Period: 2026)`, nowy i dłuższy zapis) oraz
klucz złożony wyłącznie przez `sql( … )` (tabele łączące nie miałyby okna rekordu).

#### 104

**[U] Okno dostaje wartości od otwierającego blokiem `as $nazwa { … }`; parametrów okna nie ma** (Michał,
2026-12-20; zastępuje propozycję z pkt 34). Nawias po nazwie okna zawiera wyłącznie klucz rekordu, tak samo
jak w `@Customers($id)`, więc:

- okno bez bazy nie ma klucza i nawiasu: `open [Calculator];`
- okno rekordu ma klucz: `open [InvoiceForm]($row.Id);`
- wartości dla okna podaje blok, przy jednym i drugim:

```
open [SalesReport] as $r { $r.From = $start; $r.To = $end; }
open [CustomerReport]($customerId) as $r { $r.From = $start; $r.To = $end; }
```

To ten sam zapis co `new [InvoiceForm] as $inv { … }` (pkt 101). W bloku `$r.Nazwa` to pole otwieranego okna;
blok wykonuje się po wczytaniu rekordu, a przed pokazaniem okna **[P]**. „Parametr” jest więc zwykłym polem
okna (niewidocznym, gdy użytkownik ma go nie widzieć, jak w pkt 96), a wartość domyślna to to, co okno wstawia
samo. Blok można zapisać w jednym wierszu; po klamrze zamykającej średnik nie jest potrzebny. Przy `readonly`
kolejność to `open [X](klucz) readonly as $w { … }`.

Uwaga Michała: zapis jest rozwlekły, ale „w miarę się broni”; to w istocie drugi nawias z nazwanymi
parametrami. Znane koszty: kompilator nie wymusi wartości obowiązkowej (okno sprawdza pole samo), a wpisanie
wartości do pola związanego z kolumną oznacza rekord jako zmieniony zaraz po otwarciu. Odrzucone: parametry
w wierszu `form` podawane w tym samym nawiasie co klucz (dwa znaczenia jednego nawiasu) albo po słowie `with`
(drugi nawias obok pierwszego, dwa sposoby na to samo). Skutek dla pkt 79 (okno dla dowolnej tabeli, poza
pierwszą wersją): zapis `form [Crud](t: table)` odpada razem z parametrami i będzie wymagał własnej decyzji;
parser nie przyjmuje już parametrów okna ani typu `table`.

#### 105

**[U] Typ wiersza zapisuje się nazwą tabeli: `$c: @Customers`** (Michał, 2026-12-20; uściśla pkt 7). Dotyczy
parametru i wyniku funkcji oraz `let` z typem. Taki parametr przyjmuje rekord okna (`$record`), wiersz siatki
związanej z tabelą (`$row` z `detail [Lines] for @InvoiceLines`) i wiersz wzięty z bazy (`@Customers($id)`),
więc jedna funkcja liczy i z tego, co na ekranie, i z tego, co zapisane:

```
function discount($c: @Customers): decimal { … }

Pricing.discount($record);                    // okno klienta: wartości z ekranu
Pricing.discount(@Customers([CustomerId]));   // okno faktury: wartości z bazy
```

Powód: przekazanie samego klucza każe funkcji pytać bazę, a tam nie ma jeszcze wartości właśnie
edytowanych (nowy wiersz nie ma nawet klucza); bez typu wiersza zostawało wypisywanie kolumn w każdym
wywołaniu. Parametr jest tylko do odczytu, jak każdy inny. Wiersz z `sql( … )` nadal nie ma nazwy typu
i do funkcji przekazuje się jego kolumny.

**Kierunek, bez decyzji** (pomysł Michała): typ zapisany nazwą z formularza, `$c: [CustomerForm]` (pola okna),
`$r: [Invoices]` (wiersz siatki, także opartej na zapytaniu). Nazwy w oknie są płaskie (sform odrzuca tę samą
nazwę w dwóch kontenerach), więc byłoby `$c.From`, nie `$c.Dates.From`. Do rozstrzygnięcia wtedy: funkcja
przywiązana do jednego okna, wyjątek od pkt 84 (plik wspólny bez kontrolek) i zapis do takiego parametru.
Podejmujemy, gdy przykład tego zażąda. Odrzucone: wiersz z wypisanymi kolumnami (to deklarowanie własnych
typów, wbrew pkt 7) i typ wyłącznie `[X]` (funkcji nie dałoby się wywołać z rekordem z bazy).

#### 106

**[U] Funkcja w pliku okna zna kontrolki tego okna po nazwie** (Michał, 2026-12-20: „możesz”; dopowiedzenie
pkt 75 i 84). Może czytać ich wartości i zmieniać właściwości tak samo jak blok zdarzenia:
`function lockAll() { [Price].readonly = true; [Name].readonly = true; }`. Obowiązują te same ograniczenia co
w bloku: atrybut musi być oddany skryptowi przez `var` (pkt 51), a właściwość z regułą nie przyjmuje polecenia
(pkt 52). Zakaz kontrolek dotyczy tylko pliku wspólnego (pkt 84). Kontrolki nie da się przekazać jako
argumentu, więc funkcja działa na kontrolkach wymienionych z nazwy.

**Kierunek na przyszłość, bez decyzji** (Michał, 2026-12-20): funkcje ogólnego przeznaczenia, które „rozmawiają”
z kontrolkami dowolnego formularza, np. przycisk na każdej stronie, który wszystkie grupy `tabbed` zmienia na
`horizontal` albo wszystkim polom tekstowym nadaje tło. Kolorów skrypt dziś nie zna i na tym etapie to może
być dobre. Co by to wymagało: pytanie otwarte 20a.

#### 107

**[U] Pętla po kontrolkach kontenera: `for $e in [Kontener].rodzaj { … }`** (Michał, 2026-12-20). Ten sam
zapis co zawężenie zdarzenia do rodzaju (pkt 100); rodzaj to nazwa elementu sform:

```
on click in [Clear] {
    for $field in [Inputs].number {
        $field.value = null;
    }
}
```

W pętli nazwa ma właściwości tego rodzaju kontrolki ze słownika sform, tak jak nadawca zdarzenia (pkt 82).
Kontenerem może być też okno: `for $e in [InvoiceForm].edit`. Powód: „to samo dla wielu kontrolek” bez wiersza
na każdą, a pole dodane później do kontenera jest objęte bez zmiany skryptu. To także pierwszy klocek funkcji
ogólnych z pkt 106 (pytanie otwarte 20a). **[P]** Pętla obejmuje kontrolki zagnieżdżone głębiej, jak
`in [Kontener].*` w zdarzeniach; `for $c in [Kontener].*` przechodzi po wszystkich i daje tylko właściwości
wspólne; wartość pola to właściwość `.value` (atrybut `value` w sform), a `[Net] = 1;` jest jej skrótem;
zmiana właściwości w pętli podlega `var` (pkt 51) i regułom (pkt 52) jak każde przypisanie. Odrzucone na
teraz: kontrolka jako parametr funkcji (wraca z funkcjami ogólnymi).

#### 108

**Stan sform na 2026-12-20 i zapowiedziana zmiana układu** (wiadomość sesji SFORM; informacja, nie decyzja
slogic). Od `a544c5a` format się nie zmienił. Potwierdzone i bez planów zmiany:

- nazwa kontrolki i nazwanego kontenera jest niepowtarzalna w całym formularzu (wyjątek: kolumny w obrębie
  swojej siatki), więc płaskie nazwy w slogic zostają;
- `enabled` i `readonly` kontenera zamykają wszystko w środku, a własny stan kontrolek wraca po otwarciu;
  `readonly` chroni wartości, nie działania (przyciski działają), `enabled="false"` wyłącza też przyciski;
  ukryty kontener ukrywa całe wnętrze (ADR 0034 sform). `[Address].enabled = …;` w regułach wystarcza więc
  do wyłączenia grupy pól.

Plan sform (decyzje Michała z 2026-12-20, jeszcze bez ADR 0046 i kodu; sesja SFORM da znać przed commitem):
`label` znika, wszędzie `caption`; znikają `<fields>`, `<panels>`, `<tabs>`, `<tab>`, a zastępuje je `<group>`
z atrybutami `as="family|area"`, `layout="auto|vertical|horizontal|tabbed"`, `fixed`, `captions`; los `<row>`
nierozstrzygnięty. Skutki dla slogic po wdrożeniu: przepisanie wszystkich plików `.sform.xml` w `examples/`
(`<fields name="X">` → `<group as="area" name="X">`, `label` → `caption`), właściwość `.label` w specyfikacji
staje się `.caption`, a rodzajem kontenera w `[Kontener].rodzaj` i w zdarzeniach zostaje `group`. Plików
`.slogic` zmiana nie dotyka. `layout` może stać w `var`, co jest krokiem w stronę funkcji ogólnych z pkt 106.

#### 109

**[U] `update` i `delete` bez `where` to błąd kompilacji** (Michał, 2026-12-20). Zgubiony warunek nie zmieni
ani nie skasuje całej tabeli. Kto chce wszystkich wierszy, pisze to wprost: `delete from Log where true`.
Jedyna własna reguła slogic w tym miejscu; poza nią zapytanie znaczy to, co w bazie. Odrzucone: czysty SQL
(pomyłka wychodzi dopiero na danych).

#### 110

**Nowy układ sform wdrożony** (wiadomość sesji SFORM, 2026-12-20; gosformgo `805fdb6`, ADR 0046 sform;
informacja, nie decyzja slogic). Zapowiedź z pkt 108 weszła w życie: `label` nie istnieje (wszędzie
`caption`), zniknęły `<fields>`, `<panels>`, `<tabs>`, `<tab>`; `<row>` zostaje. Kontenery to `form`, `group`,
`row`, `buttons` i `split`. Nowe atrybuty: `layout="auto|vertical|horizontal|tabbed"` na `<form>` i `<group>`
(wolno go oddać skryptowi przez `var`), `fixed`, `captions="beside|above"`, `<group as="family|area">`.
Zdarzenia, dziedziczenie `enabled` i `readonly` oraz niepowtarzalność nazw bez zmian. Formularze w `examples/`
przeniesione tego samego dnia: `label` → `caption`, `<fields>` bez nazwy usunięte (pola stoją pod sobą jak
dotąd), `<fields name="Inputs">` → `<group as="area" name="Inputs">`. Dwa formularze miały
`<fields columns="2">`; dwie kolumny zapisuje się teraz jako `<group as="area" layout="horizontal">` z dwoma
`<group as="area">` w środku, każdy z połową pól (wybór Michała; zapis podała sesja SFORM). Sam
`layout="horizontal"` z polami bez wewnętrznych obszarów dwóch kolumn nie daje. Plików `.slogic` zmiana nie dotknęła; w dokumentach właściwość
`.label` stała się `.caption`.

#### 111

**[U] Liczby: poszerzanie samo, zawężanie nigdy** (Michał, 2026-12-20; potwierdza propozycję z pkt 61).
`int` użyty obok `decimal` staje się `decimal` (`[Net] * 2` daje `decimal`). W drugą stronę nic nie dzieje się
samo: `let $count: int = [Net];` to błąd kompilacji, pisze się `round([Net])`, bo tylko autor wie, czy chce
zaokrąglić. Tekst i liczba nigdy się nie mieszają: `"Razem: " + [Total]` to błąd, pisze się
`"Razem: {[Total]}"`. Odrzucone: żadnych zamian (dopisek przy prawie każdym rachunku, który niczego nie
chroni) i zamiany w obie strony (19,99 staje się 20 bez śladu w kodzie).

#### 112

**[U] `/` zawsze daje liczbę dziesiętną; dzielenie całkowite i reszta to funkcje `div` i `mod`** (Michał,
2026-12-20). `7 / 2` to 3,5 w kodzie i w `sql( … )`; `div(7, 2)` to 3, `mod(7, 2)` to 1. Silniki liczą `/`
różnie (PostgreSQL i SQLite dzielą liczby całkowite bez reszty, MySQL daje ułamek; z pamięci, do sprawdzenia
przy implementacji), więc kompilator wyrównuje je do tej reguły (pkt 95). Wynika z pkt 111: nic nie ginie po
cichu, więc `[Half] = [Count] / 2;` przy polu `int` jest błędem typu i pisze się `div([Count], 2)` albo
`round(…)`. Odrzucone: `int / int` daje `int` jak w Go (gubi połówkę bez znaku w kodzie, a wynik zależy od
typu pola, którego w wierszu nie widać) i zakaz `/` między liczbami całkowitymi. Do ustalenia: dokładność
wyniku dzielenia i zachowanie `div` oraz `mod` dla liczb ujemnych.

#### 113

**[U] Wynik dzielenia ma 10 miejsc po przecinku** (Michał, 2026-12-20). Dodawanie, odejmowanie i mnożenie
liczb dziesiętnych są dokładne; dzielenie jest jedynym działaniem, które trzeba uciąć, i ucina się zawsze tak
samo: `1 / 3` to 0,3333333333 w kodzie i w każdej bazie. Ostatnia cyfra jest zaokrąglana „jak w szkole”:
połówka w górę co do wartości bezwzględnej (0,5 → 1; −0,5 → −1). Wynik nie zależy od typów składników.
Liczba 10 jest umowna (propozycja Claude'a, przyjęta). Kompilator wymusza regułę w każdym silniku, bo silniki
ucinają różnie (z pamięci: MySQL dodaje 4 miejsca do dokładności dzielnej, PostgreSQL trzyma kilkanaście cyfr
znaczących, SQLite liczy zmiennoprzecinkowo; do sprawdzenia przy implementacji). Odrzucone: dokładność
z typów składników (`1 / 3` i `1.00 / 3` dawałyby różne wyniki) i dokładność podawana przy każdym dzieleniu
(`1 + [VatRate] / 100` wymagałoby dopisku).

#### 114

**[U] Wartość dziesiętna jest zaokrąglana przy wejściu do pola albo kolumny** (Michał, 2026-12-20). Zmienne
i wyrażenia trzymają pełną dokładność; zaokrąglenie następuje w jednym miejscu, gdy wartość trafia do pola
formularza albo kolumny bazy, do tylu miejsc, ile ono ma, tą samą regułą co w pkt 113 (połówka w górę co do
wartości bezwzględnej). `$row.Net = $row.Quantity * $row.Price;` przy ilości 1,255 i cenie 19,99 daje
25,08745, a kolumna z dwoma miejscami dostaje 25,09. Tam, gdzie chwila zaokrąglenia ma znaczenie (suma
zaokrąglonych pozycji a zaokrąglona suma), autor pisze `round(…, 2)` wprost. Różnica wobec pkt 111: tam
zmieniałby się typ, tutaj typ zostaje, a pole ma swoją dokładność zapisu. Odrzucone: błąd kompilacji, gdy
wynik może mieć więcej miejsc niż cel (parametr `decimal` nie niesie liczby miejsc, więc `round` byłby
potrzebny prawie wszędzie) i błąd w czasie działania (program wywraca się dopiero na danych użytkownika).

Uzupełnienie z 2026-12-27: SQLite nie zaokrągla sam, więc do kolumny trafiały tam wszystkie cyfry. Teraz wartość
skryptu zaokrągla maszyna, a wyrażenie w `insert` i `update` na SQLite dostaje `ROUND` (RUN-049).
Pole sform zaokrągla w chwili przypisania (sform CTL-077), więc reguły liczą na wartości widocznej na ekranie (RUN-050).

#### 115

**[U] Pusta wartość logiczna użyta jako warunek liczy się jak fałsz** (Michał, 2026-12-20). Dotyczy pola
wyboru, którego użytkownik nie tknął, i kolumny `bool` z `NULL`: `if [OnlyUnpaid] { … }` nie wchodzi, a
`not [Locked]` przy pustym `[Locked]` daje prawdę. Zgodne z pkt 68 (porównanie z pustym daje fałsz). Puste
i fałsz są w warunkach nieodróżnialne; kto potrzebuje różnicy, pyta `[Locked].isEmpty`. Odrzucone: błąd
kompilacji, dopóki autor nie napisze `?? false` (dopisek przy każdym polu wyboru), i logika trójwartościowa
jak w SQL (`not puste` nie byłoby ani prawdą, ani fałszem).

#### 116

**[U] Typ wyniku okna wynika z jego instrukcji `close`** (Michał, 2026-12-20; potwierdza propozycję z pkt 76).
Wszystkie `close wartość;` w oknie muszą oddawać ten sam typ; inaczej jest błąd kompilacji w tym oknie.
`close;` bez wartości, krzyżyk i Anuluj dają wartość pustą i z niczym się nie kłócą. Odrzucone: typ wyniku
w wierszu `form` (powtarza to, co kompilator widzi w `close`) i wynik zawsze tekstowy (klucz rekordu
przechodziłby przez tekst). Związek z `result="…"` na przycisku w sform zostaje pytaniem otwartym 2.

#### 117

**[U] Listę pola wyboru daje klucz obcy; `source` w formularzu jest wyjątkiem** (Michał, 2026-12-20; zastępuje
propozycję z pkt 31). Pole `<lookup>` związane z kolumną, która ma w schemacie `references`, nie pisze nic:
lista to wskazana tabela, a zapisywana wartość to jej klucz. Kolumny listy podaje plik formularza
(`<column field="Name"/>`), a kompilator sprawdza, że tabela je ma. Pole bez klucza obcego (okno bez bazy,
pole niezwiązane z kolumną) podaje tabelę atrybutem `source="Warehouses"`, tak jak dziś kolumna siatki. Gdy
jest i klucz obcy, i `source`, a wskazują różne tabele, to błąd kompilacji. Zawężenie listy zostaje sprawą
skryptu i osobną decyzją. Uwaga Michała: formularz i tak nosi nazwy z bazy (nazwy pól to nazwy kolumn,
wpisane przez projektanta), więc powodem nie jest „czystość” pliku, tylko to, żeby tej samej informacji nie
zapisywać dwa razy. Odrzucone: lista zawsze w skrypcie (`lookup [CustomerId] for @Customers;`, powtarza
schemat) i `source` obowiązkowe w formularzu (druga kopia klucza obcego). Prośba do sform: `source`
nieobowiązkowe na kolumnie siatki `type="lookup"` i dozwolone na polu `<lookup>` (pytanie otwarte 14).
**Doprecyzowanie po odpowiedzi sesji SFORM (2026-12-20):** w sform `source` nazywa procedurę szukającą
(`Contract.Finders`), nie tabelę, i na polu `<lookup>` jest już dozwolone (ADR 0013 sform pkt 8); sform
sprawdza tylko, że to identyfikator. W slogic nazwę ze `source` rozumie środowisko uruchomieniowe: jest to
tabela ze schematu, z której samo buduje szukanie. Kolumna siatki bez `source` wymaga zmiany reguły w sform
(wpis w `Contract.Finders` z pustą nazwą, rozpoznawany po siatce i polu), którą Michał potwierdza w sesji
SFORM, oraz wejścia dla programów spoza Go, którego jeszcze nie ma.
**Stan po zmianie w sform** (gosformgo `515555f`, ADR 0013 sform pkt 10, potwierdzone tam przez Michała):
kolumna `type="lookup"` bez `source` przechodzi `sform check`, a `Contract.Finders` ma dla niej wpis z pustą
nazwą i kluczem `<Siatka>.<Pole>`. Przykłady slogic nie piszą już `source` na kolumnach, których listę daje
klucz obcy. Szukanie w takiej kolumnie zacznie działać, gdy sform dostanie wejście dla programów spoza Go.

#### 118

**[U] Zapytanie wiązania przelicza się samo, gdy zmieni się pole, którego używa** (Michał, 2026-12-20).
Kompilator widzi w zapytaniu siatki `[Search]` i `[OnlyUnpaid]`, więc zmiana któregoś z nich pobiera listę na
nowo; autor nie pisze nic. Sortowanie, filtry kolumn i stronę dopisuje do zapytania sama siatka. To ta sama
myśl co reguły (pkt 52): zależność zapisuje się raz. Jak często idzie zapytanie, zależy od pola
(`update="typing"` w formularzu oznacza zapytanie po każdym znaku, bez niego po wyjściu z pola). Polecenia
`refresh` nie ma; dopisujemy je, gdy pojawi się przypadek, którego samo przeliczanie nie obsłuży (pierwszy
kandydat: lista po zamknięciu okna, w którym coś zapisano; pytanie otwarte 6a). Odrzucone: odświeżenie tylko
na polecenie (wiersz na każde pole w warunku, a pominięty daje listę niezgodną z polami).

#### 119

**[U] Siatka z zapytaniem jest edytowalna tylko wtedy, gdy zapytanie czyta jedną tabelę i zwraca jej klucz
główny** (Michał, 2026-12-20; potwierdza propozycję z pkt 46). Zapytanie ze złączeniem daje siatkę tylko do
odczytu, a `editable`, `insertable` albo `deletable` w formularzu na takiej siatce to błąd kompilacji, więc
nie ma siatki, która wygląda na edytowalną, a nie zapisuje. Przy dodawaniu wiersza kolumna obowiązkowa bez
wartości domyślnej musi być w wyniku zapytania albo dostać wartość z równości w `where`
(`where CategoryId = [Category]` nadaje ją nowemu wierszowi); kompilator to sprawdza. Odrzucone: siatka
z zapytaniem zawsze tylko do odczytu (zawężona lista jednej tabeli traci edycję bez powodu) i edycja kolumn
tabeli głównej w złączeniu (trudna reguła, a część kolumn nie daje się kliknąć bez widocznej przyczyny).

#### 120

**[U] `addMonths` i `addYears` dają ostatni dzień miesiąca, gdy dnia nie ma** (Michał, 2026-12-20; potwierdza
propozycję z pkt 91). 31 stycznia plus miesiąc to 28 lutego (29 w roku przestępnym), 29 lutego plus rok to
28 lutego. Wynik nie wychodzi poza miesiąc, o który proszono. Działanie nie jest odwracalne (31 stycznia plus
miesiąc minus miesiąc to 28 stycznia). `addDays` dodaje dni kalendarzowe i zawsze trafia w istniejącą datę.
Dla `datetime` funkcje zmieniają tylko datę, a godzina zostaje: `addMonths(2027-01-31 14:30, 1)` to
2027-02-28 14:30; `daysBetween` dla `datetime` liczy różnicę dat kalendarzowych, nie pełnych dób. Reguła jest
jedna dla kodu i trzech silników (pkt 95). Odrzucone: przelanie na następny miesiąc (31 stycznia plus miesiąc
to 3 marca) i błąd, gdy dzień nie istnieje.

#### 121

**[U] Ostrzeżenie o przycisku, który nic nie robi** (Michał, 2026-12-20; potwierdza propozycję z pkt 39).
Nazwany przycisk bez `type`, bez `result` i bez obsługi `click` w skrypcie daje ostrzeżenie, nie błąd:
kompilacja idzie dalej, więc okno z narysowanym, a jeszcze nieoprogramowanym przyciskiem da się uruchomić.
Blok zbiorczy też jest obsługą: przycisk złapany przez `on click in [Toolbar].button` albo `[Toolbar].*` nie
daje ostrzeżenia. Odrzucone: błąd (nie da się uruchomić niedokończonego okna) i brak uwagi (martwy przycisk
wychodzi dopiero przy klikaniu).

#### 122

**[U] Ostrzeżenie o polu wymaganym z regułą widoczności** (Michał, 2026-12-20; potwierdza propozycję
z pkt 58). Pole z `required` w formularzu i regułą na `visible` w skrypcie daje ostrzeżenie: ukryte pole może
zablokować zapis komunikatem o czymś, czego nie widać. Poprawny zapis uzależnia wymagalność od tego samego
warunku (`[TaxId].required = [Kind] == "company";`); gdy `required` też ma regułę, ostrzeżenia nie ma.
Kompilator nie rozstrzyga tego na pewno, bo zależy to od danych, dlatego nie jest to błąd. Ostrzeżenie
straci sens, jeśli sform pomija przy zapisie pola ukryte (pytanie otwarte 15, zadane sesji SFORM
2026-12-20); wtedy je usuwamy. Odrzucone: błąd (odrzucałby działające okna) i brak uwagi.

**Wycofane tego samego dnia** po odpowiedzi sesji SFORM: ukryte pole wymagane nie wstrzymuje zapisu. sform
sprawdza wyłącznie kontrolki, które użytkownik może teraz zmienić (cały łańcuch kontenerów widoczny, `visible`,
`enabled`, nie `readonly`); przeglądarka nie sprawdza nic. Ostrzeżenia więc nie ma. Skutek dla autora: pole
wymagane ukryte regułą po prostu przestaje być wymagane, bez dodatkowej reguły na `required`. Pole na
nieotwartej karcie albo w zwiniętej grupie jest sprawdzane (sform otwiera kartę i stawia tam kursor).

#### 123

**[U] Czego w języku nie ma** (Michał, 2026-12-20; potwierdza propozycję z pkt 9 i trzy dopiski): klas,
wskaźników, własnych typów i rekordów, liczb zmiennoprzecinkowych, parametrów przez referencję, plików,
konsoli, dynamicznego wykonywania kodu (kod z napisu), modułów z sekcjami, zbiorów i podzakresów; a także
**tablic i słowników** (jedyną listą są wiersze zapytania albo siatki), **wyjątków** (`try` / `catch`; jest
tylko `fail`, które kończy uruchomienie i cofa transakcję) i **zmiennych wspólnych dla kilku okien** (okna
wymieniają wartości blokiem `as $w { … }` i przez `close wartość;`). Każdą pozycję można dodać osobną
decyzją, gdy przykład jej zażąda; usunąć coś z języka byłoby dużo trudniej. Uwaga Michała: tablice, choćby
jednowymiarowe, pewnie się przydadzą; zależy to od tego, jak bardzo slogic będzie służył do budowania
aplikacji i ile trzeba będzie robić lokalnie, poza bazą. Do MVP nie są potrzebne (pytanie otwarte 20b).

#### 124

**[U] Szczegóły zapisu zapytań** (Michał, 2026-12-20; uzupełnia pkt 74). Przyjmowane: `join` bez słowa
`inner` i `left outer join`; `!=` jako `<>`; `select` bez `from`; `count(distinct x)`; `exists (select …)`
(wszystkie trzy silniki je obsługują, a „klienci, którzy mają choć jedną fakturę” to zwykła potrzeba).
Odrzucane z nazwą: `insert` z kilkoma wierszami naraz, `limit` z `offset` (stronicowanie robi siatka),
`case x when …` z wartością po `case`, lista tabel po `from` oddzielona przecinkiem. `==` w zapytaniu to
błąd z podpowiedzią. Nazwy w cudzysłowach: zmienione w pkt 131.
**`insert` zawsze podaje listę kolumn** (`sql.columns-required`): bez niej wartości zależałyby od kolejności
kolumn w schemacie i dodanie kolumny w środku tabeli przesunęłoby je po cichu; ta sama myśl co obowiązkowe
`where` (pkt 109).

#### 125

**[U] Zapis `app.slogic` zostaje: `database "…" schema "…";` i `start [Okno];`** (Michał, 2026-12-20). Silnik podaje pierwszy wiersz pliku schematu, nie wiersz `database`. Napis po
`database` to plik dla SQLite, a dla MariaDB i PostgreSQL nazwa połączenia, którą program uruchamiający
zamienia na adres i dane logowania. Hasła nie ma w skrypcie. **Kierunek dla hasła** (Michał): osobny plik
w rodzaju INI, do którego użytkownik wpisuje hasło jawnie; przy pierwszym odczycie, po potwierdzeniu, że
hasło działa, program przepisuje je do postaci zaszyfrowanej, żeby nie trzeba było go podawać przy każdym
uruchomieniu. Szyfrowanie nie musi być mocne. Uwaga Claude'a: skoro program odszyfrowuje hasło bez pytania,
klucz leży na tej samej maszynie, więc chroni to przed przypadkowym odczytaniem, nie przed kimś z dostępem do
plików; plik czyta program uruchamiający, nie jądro (ADR 0002: biblioteka nie sięga do plików). Szczegóły to
pytanie otwarte 10a. Odrzucone: silnik w wierszu `database` (zapisany dwa razy) i zawsze nazwa połączenia
(baza w pliku obok wymagałaby konfiguracji).

#### 126

**[U] Szczegóły pliku schematu** (Michał, 2026-12-20; uzupełnia pkt 85–87). Pierwszy wiersz: `schema for
sqlite;`, `schema for mysql;` (także MariaDB) albo `schema for postgresql;`. Równoważne nazwy typów:
`integer`, `boolean`, `numeric(p,s)`, `timestamp`, `varchar(n)` (tekst z limitem długości). `decimal` wymaga
precyzji: `decimal(12,2)`. Wartość domyślna to liczba, tekst w apostrofach, `true`, `false`, `null`,
`current_date` albo `current_timestamp`. `auto` stoi tylko na kolumnie `int`, która jest całym kluczem
głównym. Klucz obcy ma jedną kolumnę; `references Customers` bez kolumny znaczy klucz główny tamtej tabeli.
**Klucz obcy przyjmuje `on delete cascade`, `on delete set null` i `on delete restrict`.** Usuwa baza:
usunięcie faktury usuwa jej pozycje, a przechwycenia wierszy siatki (`before delete in [Lines]`) nie
uruchamiają się przy usuwaniu rekordu nadrzędnego; dotyczą usuwania wiersza w siatce, a o całości mówi
`before delete { … }` bez `in`. Bez `on delete` baza odmawia usunięcia rekordu, który ma wiersze podrzędne.
`set null` na kolumnie, która nie może być pusta, to błąd `schema.on-delete`. Odrzucane z nazwą: `check`,
`on update` (kluczy głównych się nie zmienia), nazwane ograniczenia (`constraint`), indeksy, polecenia inne
niż `create table` oraz klucz obcy z kilku kolumn, który czeka na pierwszy przykład (pytanie otwarte 10c).
Do sprawdzenia przy wykonaniu (z pamięci): SQLite pilnuje kluczy obcych dopiero po włączeniu ich przy każdym
połączeniu, a MySQL tylko w tabelach InnoDB; program uruchamiający musi to zapewnić.

#### 127

**[U] Typ zmiennej wynika z wartości początkowej, jest ustalany raz, a zmienną wolno zmieniać** (Michał,
2026-12-20; potwierdza propozycję z pkt 61). `let $count = 0;` to `int`, `let $total = 0.00;` to `decimal`;
typ pisze się tylko tam, gdzie z wartości nie wynika albo ma być szerszy (`let $limit: decimal = null;`,
`let $total: decimal = 0;`). Słowo jest jedno: `let`; stałej nie ma. Skutek pkt 111: `let $total = 0;`
i później `$total = $total + [Price];` to błąd, a komunikat ma podpowiadać `0.00` albo `: decimal`.
Odrzucone: typ zawsze zapisany (dopisek także tam, gdzie jest oczywisty) i drugie słowo na wartość
niezmienną.

#### 128

**[U] Szczegóły pętli po kontrolkach** (Michał, 2026-12-20; potwierdza propozycje z pkt 107). Pętla obejmuje
kontrolki zagnieżdżone głębiej, tak jak `in [Kontener].*` w zdarzeniach: `[Inputs].number` łapie też pole
w grupie wewnątrz, a kto chce tylko jedną grupę, podaje ją (`[Rates].number`). `for $c in [Kontener].*`
przechodzi po wszystkich kontrolkach, także kontenerach, i daje tylko właściwości wspólne (`visible`,
`enabled`, `caption`); `$c.value` jest tam błędem. Wartość pola to `.value`, a `[Net] = 1;` jest skrótem od
`[Net].value = 1;`. Odrzucone: pętla tylko po bezpośrednich dzieciach (przełożenie pola do podgrupy po cichu
wyłączałoby je z pętli, a pętla i zdarzenie zbiorcze znaczyłyby co innego).

#### 129

**[U] Kolejność przy otwieraniu okna: rekord i `after new`, potem blok otwierającego, potem `on show`**
(Michał, 2026-12-20; potwierdza propozycję z pkt 104). Okno wczytuje rekord albo zakłada nowy i wykonuje
`after new`; potem wykonuje się blok `as $w { … }` otwierającego (`open` i `new` tak samo); potem `on show`;
na końcu okno pojawia się na ekranie. Otwierający wygrywa więc z wartościami domyślnymi okna, a `on show`
widzi to, co podał. Przypisanie w bloku nie zgłasza `change`, jak każde przypisanie z kodu, więc logikę
zależną od podanej wartości okno pisze w `on show` albo w regułach. Odrzucone: blok po `on show` (okno nie
ma kiedy skorzystać z podanych wartości) i blok przed `after new` (wartości domyślne nadpisywałyby podane).

#### 130

**[U] Przez `$record` wolno ustawić kolumnę, która nie ma pola na formularzu** (Michał, 2026-12-20;
potwierdza propozycję z pkt 96): `$record.ModifiedAt = today();`. Wartość żyje w rekordzie okna jak każda
inna: `cancel` ją cofa, a do bazy trafia tylko przez `save`, w tej samej transakcji. Kompilator sprawdza
nazwę kolumny i typ ze schematem. Odrzucone: `$record` tylko do odczytu (plik formularza obrastałby ukrytymi
polami technicznymi) i zapis takich kolumn wyłącznie zapytaniem (drugi zapis wiersza po każdym `save`).

#### 131

**[U] Goła nazwa po kropce równa słowu języka to zawsze język; nazwę danych o takim brzmieniu pisze się
w cudzysłowie** (pomysł Michała, 2026-12-20; zastępuje propozycję z pkt 54 o wielkiej i małej literze, która
przestała działać po pkt 67). Słowa języka po kropce to stała lista: `isSet`, `isEmpty`, `old`, `changed`,
`value`, `count` i właściwości kontrolek ze słownika sform. Kolumna `Count` w schemacie nie jest błędem: pisze się
`$row."Count"`, `[CustomerId]."Value"`, `$record."Old"`, a `[Lines].count` zostaje liczbą wierszy. Goła
nazwa, która w danym miejscu nie ma sensu jako słowo języka, daje błąd z podpowiedzią cudzysłowu. Dodanie
kolumny do tabeli nigdy nie zmienia więc znaczenia skryptu. Cudzysłów wolno napisać przy każdej kolumnie,
ale potrzebny jest tylko przy kolizji; w środku stoi jedna nazwa (litery, cyfry, podkreślenie).

**Ten sam zapis w `sql( … )` i w pliku schematu** (zmienia zdanie z pkt 124): `select "Order", Name from
Items where "Group" = $g`, `create table "Order" (…)`. W zapytaniu tekst stoi w apostrofach, więc cudzysłów
jest wolny, i tak mówi standard SQL; kompilator zamienia zapis na właściwy dla silnika. Tabela i kolumna
mogą więc nazywać się jak słowo SQL. Znany koszt: `where Name = "Kowalski"` nie jest już błędem składni,
tylko nazwą nieistniejącej kolumny; sprawdzenie ze schematem zgłasza ją z podpowiedzią o apostrofach.
Odrzucone: zastrzeżenie słów języka w pliku schematu (cudza baza wymagałaby zmiany nazwy kolumny), wielkość
litery jako rozstrzygnięcie (jedyne miejsce, gdzie zmieniałaby znaczenie) i pierwszeństwo danych (nowa
kolumna mogłaby po cichu zmienić znaczenie skryptu).

#### 132

**[U] Typ wyniku funkcji stoi po dwukropku, jak typ parametru; funkcja bez wyniku nic nie pisze** (Michał,
2026-12-20; potwierdza propozycję z pkt 75): `function gross($net: decimal, $rate: decimal): decimal { … }`.
Funkcja z typem wyniku kończy każdą ścieżkę przez `return wartość;`, a funkcja bez typu nie może oddać
wartości; kompilator sprawdza jedno i drugie. Odrzucone: typ wyniku z `return` (nagłówek funkcji jest umową
dla innych plików, więc nie powinien zmieniać się przez poprawkę w treści; inaczej niż okno w pkt 116) i typ
obowiązkowy ze słowem na „nic”.

#### 133

**[U] Zmiana danych przed otwarciem okna, na którego wynik blok czeka, to błąd kompilacji** (Michał,
2026-12-20: „ok, dziś B”, czyli rozstrzygnięcie na teraz). Blok, który napisał `sql(insert …)`, `update`,
`delete` albo wywołał `save`, nie może potem napisać `let $id = new [X];` ani `let $x = open [X];`: czekałby
na użytkownika z otwartą transakcją, a w SQLite okno nie mogłoby nic zapisać. Blok może czytać, otworzyć okno
i dopiero potem zmieniać dane. Zwykłe `open [X];` bez użycia wyniku nie czeka i nie podlega regule. Reguła
z pkt 72 („jedno uruchomienie to jedna transakcja; `fail` znaczy, że nic się nie stało”) zostaje bez wyjątku.
Kompilator liczy to także przez wywołania funkcji, ostrożnie: pętla, która zmienia dane i czeka na okno, też
jest błędem. Uwaga Michała: transakcja niejawna każe programiście znać regułę, której nie widać w kodzie;
dlatego odrzucono ciche zatwierdzenie pierwszej części bloku przy otwarciu okna (drugie ukryte zdanie,
`fail` po powrocie cofałby tylko połowę). Odrzucone też: transakcja trwająca do końca bloku (blokady na czas
pracy użytkownika). Jawny blok `transaction { … }` pozostaje odłożony (pkt 72); ta decyzja go nie zamyka.

#### 134

**[U] Polecenie `open [X](…);` i `new [X];` czeka na zamknięcie okna**, tak samo jak użyte jako wartość
(Michał, 2026-12-20: „1.A”). Kod po poleceniu biegnie dopiero po powrocie, więc przeliczenie po zamknięciu
okna nie wymaga już zapisu `let $id = open …;`. Skutek: reguła z pkt 133 obejmuje teraz każde otwarcie okna,
więc blok, który zmienił dane, nie może potem otworzyć okna. Zmienia to zdanie pkt 133 „zwykłe `open [X];`
bez użycia wyniku nie czeka”. Okno niezależne, na które blok nie czeka, nie ma na razie zapisu; gdy będzie
potrzebne, dostanie osobne słowo (propozycja: `show [X](…)`). Odrzucone: ostrzeżenie o kodzie po `open;` i
jawne słowo `wait`.

#### 135

**[U] Puste pole tekstowe wchodzi do zapytania jako pusty tekst, a puste pole zaznaczenia jako fałsz**
(Michał, 2026-12-20: „2.A – rozumiem, że to ciche rzutowanie null na ""; zgoda”). `'%' || [Search] || '%'`
przy pustym polu znajduje wszystko, a `not [OnlyActive]` przy nieustawionym polu jest prawdą, bez
`coalesce`. Reguła dotyczy pola wpisanego w zapytaniu wprost (`[Pole]`); pusta liczba, data, pole wyboru i
zmienna zostają `NULL`. **Wyjątek [U]** (Michał, 2026-12-20: „zgoda” na wyjątek
zrównany z `save`): wartość, którą `insert` albo `update` zapisuje wprost w kolumnie (`values ([Notes])`,
`set Notes = [Notes]`), trafia do bazy tak samo jak przy `save`: pusta zostaje `NULL`, a w kolumnie
tekstowej `not null` staje się pustym tekstem. Dotyczy każdej wartości zapisywanej wprost, także zmiennej.
Powody: jedna postać pustego w kolumnie bez względu na drogę zapisu; kolumny `unique` z wartością
opcjonalną i tekstowe klucze obce przyjmują wiele `NULL`, a odrzuciłyby drugi pusty tekst; decyzja 135
dotyczyła czytania (wyszukiwarki, filtry), nie danych w bazie.
Odrzucone: zostawić `NULL` jak w SQL; osobny
operator łączenia tekstu.

#### 136

**[U] Reguła może czytać bazę** (Michał, 2026-12-20: „3.A”): `[Open] = sql(select count(*) from …);` i
`@Tabela(klucz).Kolumna` są w regule dozwolone. Reguły przeliczają się po każdym zdarzeniu okna, także po
powrocie z okna, na które blok czekał, oraz po zmianie pola użytego w zapytaniu reguły. Reguła nadal nie
może zmieniać bazy (`insert`, `update`, `delete`), otwierać okna ani wołać funkcji, która to robi
(`rule.query`). Zmienia pkt 58 w części „reguła nie pyta bazy”.

#### 137

**[U] Funkcje `date(rok, miesiąc, dzień)` i `weekday(d)`** w kodzie i w zapytaniu (Michał, 2026-12-20:
„4.A”). `weekday` liczy według ISO 8601: 1 to poniedziałek, 7 to niedziela. W kodzie dzień, którego nie ma
w kalendarzu (`date(2026, 2, 30)`), to błąd `run.overflow`; w zapytaniu silniki odpowiadają różnie (SQLite
przesuwa na 2 marca, MySQL daje `NULL`, PostgreSQL błąd), więc składanie daty z niesprawdzonych liczb robi
się w kodzie.

#### 138

**[U] Typ kolumny wyniku zapytania wyprowadza sprawdzenie programu** tak jak typ wyrażenia w kodzie, a
maszyna z niego korzysta (Michał, 2026-12-20: „5.A”). Kolumna wyliczana w zapytaniu siatki ma więc typ
liczby albo daty bez `cast`; gdy typu nie da się ustalić (np. `case` z gałęziami różnych typów), kolumna
zostaje tekstem i `cast` mówi typ wprost.

#### 139

**[U] `like` nie patrzy na wielkość liter w żadnym alfabecie** (Michał, 2026-12-20: „6.A”): „ż” znajduje
„Żywność”. PostgreSQL dostaje `ILIKE`; MySQL robi tak przy domyślnym porównywaniu; SQLite zrównuje sam tylko
litery a–z, więc program, który uruchamia slogic na SQLite, rejestruje u sterownika funkcję `like` z pakietu
`sqldb` (`sqldb.Like`). Moduł nie łączy sterownika (ADR 0002 pkt 2), dlatego rejestracja należy do programu
uruchamiającego; `tools/demo` ją robi. To samo dotyczy wyszukiwania w polu wyboru i filtra siatki.

#### 140

**[U] Słowa języka zostają zastrzeżone jako nazwy funkcji, z komunikatem, który to mówi** (Michał,
2026-12-20: „niech będzie A”): „"next" is a word of the language and cannot be the name of a function”.
Odrzucone: słowa czynności dozwolone po kropce pliku (`Numbering.next`).

#### 141

**[U] Reguła liczy się od nowa tylko wtedy, gdy mogło zmienić się to, co czyta** (Michał, 2026-12-20, na
propozycję Claude'a: „Tak”). Powód: po pkt 136 reguła może pytać bazę, a liczenie wszystkich reguł po każdym
zdarzeniu oznaczało zapytania przy każdym naciśnięciu klawisza w polu szukania. Sprawdzenie programu podaje
maszynie, co każda reguła czyta. Maszyna ustawia reguły raz w porządku zależności (koło jest błędem, pkt 58),
więc liczy je jednym przebiegiem, i dla każdej porównuje wartości czytanych właściwości z tymi, które reguła
widziała ostatnio. Reguła czytająca bazę liczy się ponadto: przy otwarciu okna, po zdarzeniu, które zapisało
coś do bazy, i po powrocie z okna, na które blok czekał. Reguła, która czyta zmienną, rekord okna albo woła
funkcję programu, liczy się po każdym zdarzeniu (ostrożnie, do czasu analizy odczytów przez wywołania).
Znane ograniczenie: zmiany w bazie zrobionej przez inną sesję reguła nie widzi do następnego własnego
zapisu albo otwarcia okna; odświeżanie co jakiś czas to osobna sprawa (pytanie otwarte 20e).

#### 142

**[U] `save` i `delete` sprawdzają, że rekordu nikt nie zmienił od wczytania: ponowny odczyt i porównanie
w maszynie** (Michał, 2026-12-20: „zgoda, ponowny odczyt i porównanie w maszynie”). Do tej decyzji wygrywał
ostatni zapis: druga osoba po cichu nadpisywała zmianę pierwszej, bo transakcja trwa jedno zdarzenie i między
otwarciem okna a zapisem baza niczego nie trzyma. Teraz okno pamięta rekord taki, jaki przyszedł z bazy.
Przed `UPDATE` i przed `DELETE`, w transakcji zdarzenia, maszyna czyta go ponownie po kluczu (na MySQL
i PostgreSQL z `FOR UPDATE`) i porównuje kolumna po kolumnie na własnych typach. Różnica zatrzymuje zdarzenie
komunikatem dla użytkownika z kodem `run.conflict` i nazwami zmienionych pól; nic nie zostaje zapisane.
Rekord, którego już nie ma: `save` zatrzymuje się z `run.record-gone`, `delete` kończy się jak udane.
Działa na każdej tabeli, bez zmian w schemacie; koszt to jedno zapytanie na zapis. Komunikaty maszyny mają
tekst po angielsku i stały kod; wiązanie z sform podaje je w języku programu. Odrzucone: kolumna wersji
(wymaga zmiany schematu, nie widzi zmian spoza slogic) i warunek na starych wartościach w `UPDATE`
(porównuje baza, więc wracają ułamki binarne SQLite i `NULL`, a komunikat nie nazwie pola).
Po odmowie użytkownik dostaje sam komunikat (Michał, 2026-12-20: „zgoda, sam komunikat”): zamyka okno
i otwiera rekord ponownie. Odrzucone na teraz: przycisk „Wczytaj ponownie” w komunikacie i scalanie pól
(zapis złożyłby rekord, którego reguły i `before save` nie widziały w całości).

#### 143

**[U] Funkcje `passwordHash(hasło)` i `passwordVerify(hasło, zapis)`; `sha256` zostaje** (Michał, 2026-12-20:
„zgoda, dodajemy passwordHash i passwordVerify, nie usuwamy istniejących funkcji”, bo stare bazy uruchamiane
razem z danymi mogą mieć hasła w skrótach SHA-256, MD5 i podobnych). `passwordHash` oddaje jeden tekst do
zapisania w kolumnie: `pbkdf2-sha256$600000$sól$klucz` (PBKDF2 z HMAC-SHA-256 według RFC 8018, sól 16
bajtów, klucz 32 bajty, sól i klucz w base64 bez dopełnienia). Sól losuje funkcja, więc skrypt jej nie widzi,
a liczba iteracji jest w zapisie i można ją podnieść bez zmiany starych zapisów. `passwordVerify` odpowiada
zawsze tak albo nie, porównuje w stałym czasie, a zapisu w nieznanej postaci nie uznaje. Puste hasło nie ma
zapisu (`passwordHash` oddaje wtedy pustą wartość) i nie pasuje do żadnego. Zależności: żadnych spoza
biblioteki standardowej (`crypto/pbkdf2` od Go 1.24, `crypto/sha256`, `crypto/subtle`). Maszyna niczego nie
losuje sama: bajty soli podaje program uruchamiający (`Options.Random`), tak jak datę dla `today()`. Jedno
liczenie kosztuje 10 000 kroków limitu zdarzenia. Funkcje istnieją tylko w kodzie, nie w zapytaniu.
`md5(tekst)` dopisane tego samego dnia (Michał: „dodaj md5 jeśli to nie wymaga kolejnych zależności”;
`crypto/md5` z biblioteki standardowej, wektory z RFC 1321): służy wyłącznie do czytania starych baz, nowych
haseł nim nie zapisujemy. Odłożone: inne stare skróty (SHA-1 i podobne, gdy pojawi się baza, która ich
wymaga), Argon2id (wymaga
zależności spoza biblioteki standardowej albo własnej implementacji; nazwa algorytmu na początku zapisu
pozwala go dodać bez zmiany języka), zapis nieudanych prób logowania (`fail` cofa transakcję zdarzenia).

#### 144

**[P] Edycja wierszy siatki w maszynie** (2026-12-20, po zgodzie Michała na „edycję wierszy w siatce”;
szczegóły niżej to propozycja Claude’a, poza pierwszym punktem). Dwa rodzaje siatek zapisują inaczej:

- **[U] `detail`: wiersze czekają w oknie** (Michał, 2026-12-20: „ok, niech będzie A”; odrzucone: zapis
  wiersza od razu przy istniejącym rekordzie, bo „Anuluj” nie cofałoby pozycji, a `before save` nie
  broniłoby całości; wybór przy wiązaniu słowem w rodzaju `immediate` odłożony do pierwszej potrzeby)
  do `save`, także przy rekordzie, który już jest w bazie (pkt 46
  mówił to tylko o nowym rekordzie). `save` zapisuje rekord, potem wiersze usunięte, zmienione i nowe
  z kluczem rekordu, w jednej transakcji; odmowa w `before save` albo błąd bazy cofa wszystko, a „Anuluj”
  porzuca zmiany wierszy razem ze zmianami pól. Jedna reguła dla obu przypadków i jeden moment zapisu.
- **`grid … for @Tabela`** (albo zapytanie z jednej tabeli, pkt 119) nie ma `save`, więc zatwierdzenie
  wiersza zapisuje go od razu, a usunięcie od razu usuwa; nowy wiersz dostaje klucz nadany przez bazę.
- Zapis wiersza obejmuje tylko kolumny różne od wczytanych i przechodzi kontrolę nadpisania z pkt 142.
- `on change in [Siatka] as $row` dostaje wiersz w edycji; przypisanie do `$row.Kolumna` i `fill $row from …`
  zmieniają komórki na ekranie. Reguły wiersza (pkt 77) liczą się po każdej zmianie komórki i przy każdym
  pokazaniu strony; mogą wołać funkcje programu.
- Nowy wiersz zaczyna pusty, z wartościami domyślnymi ze schematu, które są stałymi.
- Kolumna wyboru (`type="lookup"`) jest w skrypcie kluczem, a listę daje klucz obcy kolumny (pkt 117).
- `[Siatka].count` i `for $row in [Siatka]` widzą wiersze zatwierdzone; wiersz w trakcie edycji jeszcze nie.

Pusta liczba i data w komórce są wartością pustą w obie strony (gosformgo `4be4c29`, jego ADR 0050), więc
`$row.Price.isEmpty` znaczy to samo co dla pola okna; wcześniejsze zgadywanie „zero, które było puste”
zostało usunięte tego samego dnia.
Zostaje: reguła wiersza czytająca pole okna nie przelicza pokazanych wierszy po zmianie tego pola;
`before`/`after save` dla wiersza; filtr kolumn w siatce `detail`.

#### 145

**[U] Nazwa i wersja programu w `app.slogic`** (decyzja Michała z 2026-12-20): `program "Faktury" version "1.0";`.

- Wiersz jest nieobowiązkowy i stoi najwyżej raz; `version "…"` można pominąć.
- Oba teksty są stałe: niepuste i bez `{…}`, bo plik programu nie ma danych, z których mógłby je złożyć
  (`program.name`).
- `program` i `version` nie są słowami kluczowymi; znaczą coś tylko na początku wiersza pliku programu, jak
  `database` i `start` (pkt 125).
- Pasek aplikacji sform (`<appbar>`, jego ADR 0052) pokazuje „Faktury 1.0 [af35]”: nazwę, wersję i cztery znaki
  commitu, z którego zbudowano narzędzie. Bez tego wiersza nazwą jest tytuł okna startowego.
- Wersję podbija autor programu; skrót commitu dotyczy narzędzia, nie skryptów, i nie mówi, która wersja
  jest nowsza.

Zostaje: styl domyślny i lista stylów (`App.Theme`, `App.Themes`), osoba na pasku (`App.User`), zakończenie
programu po zamknięciu (`App.Quit`).

#### 146

**[U] Pytanie w skrypcie: wyrażenie `ask`** (Michał, 2026-12-21, wariant A). Atrybut `confirm` w pliku
formularza pyta zawsze przed kliknięciem; skrypt potrzebuje pytania w środku bloku, zależnie od stanu. `ask` jest
lustrem tego atrybutu: to samo okno sform i te same opcje pod tymi samymi nazwami (gosformgo ADR 0040).

```
if ask "Usunąć fakturę {[Number]}?" {
    delete;
}
let $ok = ask "Zamknąć miesiąc?" answers okcancel;
let $go = ask "Usunąć tabelę?" yes "Usuń" no "Anuluj" skip;
```

- Wynik to prawda przy zgodzie i fałsz przy odmowie. Odmowa jest przyciskiem domyślnym, więc Enter nie potwierdza.
- `answers yesno` (domyślne, „Tak” / „Nie”) albo `answers okcancel`; `yes "…"` i `no "…"` dają własne teksty,
  każdy osobno; `skip` dodaje pole „Nie pokazuj więcej tego komunikatu”. Pole pamięta tylko zgodę, a pominięte
  pytanie zwraca prawdę.
- `ask` nie stoi w regule, bo reguła nie pyta (pkt 52).
- Odrzucone: `ask` z dowolną liczbą odpowiedzi zwracające tekst (wariant B; da się dołożyć później) oraz brak
  słowa w języku (wariant C).

- Pytanie i teksty odpowiedzi są tekstami w cudzysłowie (ze wstawkami), nie dowolnymi wyrażeniami: stały tekst
  pytania razem z nazwą okna jest kluczem zgody przy `skip`, więc zgoda nie zależy od wstawionych wartości.
- **[P]** `ask` po zmianie danych w tym samym bloku jest błędem (`run.write-before-window`), tak jak czekanie na
  okno (pkt 133): transakcja nie stoi otwarta, kiedy użytkownik się zastanawia.

Stan: zrobione 2026-12-21 (parser, sprawdzanie, maszyna, wiązanie z `Window.Confirm` w sform).

#### 147

**[U] Sposób pokazania programu: wiersz `runmode` w `app.slogic`** (Michał, 2026-12-21).

```
runmode window;
```

- Wartości: `browser` (karta w domyślnej przeglądarce), `window` (okno aplikacji bez pasków i kart: Edge albo
  Chrome z `--app=`, a gdy żadnej nie ma, jak `browser`), `server` (program niczego nie otwiera, tylko słucha).
- Wiersz mówi, jak program chce być pokazany, gdy uruchamiający nie powie inaczej; flaga uruchomienia go
  nadpisuje. Ten sam katalog programu działa więc na biurku i na serwerze bez zmiany źródeł.
- Słowo jest rzeczownikiem, jak `program` i `database`, i pasuje do wszystkich trzech wartości. Odrzucone: `show`
  (czasownik), `display`, `ui`, `gui` (nie pasują do `server`), `interface` (w innych językach znaczy typ),
  `environment` (kojarzy się z dev/test/prod), `output`, dopisek do `start`, sama flaga bez wiersza w języku,
  osobny plik ustawień.
- Otwieranie okna należy do narzędzi (`cmd/slogic`, `tools/demo`), nie do pakietów biblioteki, które nie importują
  `os/exec`.

Bez wiersza program działa jak z `runmode browser` (Michał, 2026-12-21).

**[U] `window` działa jak program biurkowy** (Michał, 2026-12-21, „tak” na zakres jak w ksefbridge):

- gdy port z adresu jest zajęty, program bierze jeden z dwudziestu następnych; w pozostałych trybach adres jest
  dokładny;
- program działa raz na katalog: drugie uruchomienie otwiera okno pierwszego i się kończy. Plik instancji leży
  w katalogu podręcznym użytkownika i liczy się tylko wtedy, gdy zapisany adres odpowiada zapisanym żetonem;
- program kończy się kilka sekund po zamknięciu ostatniego okna. Sygnał daje sform (`App.LastPageClosed`, jego
  ADR 0053); przeładowanie strony i przejście między oknami programu go nie wywołują;
- krzyżyk paska aplikacji (`<close>` w `<appbar>`) zamyka okno i kończy program (`App.QuitCloses` w sform, jego
  ADR 0052 pkt 8). Skutek: w tym trybie okno nie ma historii, więc Alt+← nie cofa do poprzedniego formularza.

Stan: zrobione 2026-12-21: parser, sprawdzanie (`program.runmode`),
`check.Loaded.RunMode`, flaga `-runmode`, otwieranie, zapasowe porty, jedna instancja i koniec po zamknięciu okna w `slogic run`
i w `tools/demo` (plik `show.go`, taki sam w obu).

#### 148

**[U] Ustawienia użytkownika leżą w plikach, poza katalogiem programu** (Michał, 2026-12-21).

Ustawienia użytkownika to to, co użytkownik ustawił sobie w programie, a co nie jest danymi: zgody „Nie pokazuj
więcej tego komunikatu”, układ tabel, stan przypiętych formularzy. Zapisuje je sform przez `App.Settings`, pod
kluczem „właściciel i formularz”; narzędzia (`slogic run`, `tools/demo`) podają mu magazyn plikowy
(`sform.FileSettings`).

- Miejsce: katalog ustawień użytkownika systemu (`os.UserConfigDir`), w nim `slogic/settings/<klucz>/`. Program na
  wspólnym dysku ma więc osobne ustawienia dla każdego użytkownika systemu.
- Klucz programu to skrót ścieżki jego katalogu, ten sam co w pliku instancji (pkt 147): każda kopia programu ma
  własne ustawienia, a przeniesienie katalogu je gubi (Michał, 2026-12-21).
- Język nie ma dziś wiersza ustawień: magazyn plikowy działa zawsze, w każdym `runmode`. W trybie `server` pliki
  leżą po stronie serwera i są wspólne dla wszystkich, dopóki język nie zna użytkownika.

**[U] Magazyn w bazie programu tylko na wyraźne polecenie autora** (Michał, 2026-12-21). Bez osobnego wiersza
w `app.slogic` slogic nigdy nie dotyka struktury bazy: baza może nie być nasza, a konto może nie mieć uprawnień.
Żaden tryb domyślny ani `auto` nie wybiera bazy. Gdy dojdzie pojęcie użytkownika, wiersz `settings database;`
będzie zgodą autora: narzędzie założy wtedy tabelę ustawień pod zastrzeżoną nazwą, jeśli jej nie ma, a gdy konto
nie może tworzyć tabel, program nie ruszy i poda gotowy SQL dla administratora (bez cichego przejścia na pliki).
Do tego czasu wiersza `settings` nie wprowadzamy.

Stan: magazyn plikowy zrobiony 2026-12-21 (`settingsDir` w `show.go`, pole `Settings` w `program.Program`);
magazyn w bazie czeka na użytkowników.

#### 149

**[U] Plik schematu przyjmuje indeksy, nazwane ograniczenia i proste `check`** (Michał, 2026-12-21). Powód:
prawdziwe skrypty SQL prawie zawsze je mają, a import (edytor, sesja STUDIO) gubiłby je po cichu.

- `check ( … )` przy kolumnie i w tabeli, z warunkiem ograniczonym do tego, co znaczy to samo w trzech silnikach:
  porównania kolumn i wartości, `and`, `or`, `not`, `in`, `between`, `is null`. Funkcje i arytmetyka to
  `schema.unsupported`; kolumna, której tabela nie ma, to `schema.check`. Odrzucone: warunek przekazywany bazie
  bez czytania (schemat przestałby być neutralny) i warunek pisany wyrażeniem slogic (duża praca, a import nie
  zawsze umiałby przepisać warunek z dialektu); droga do tego drugiego zostaje otwarta.
- Warunku pilnuje baza. Odmowa wraca do programu jako błąd bazy, bez wskazania pola [P]; komunikat przy polu
  wymagałby sprawdzania warunku przez maszynę przed zapisem.
- `constraint Nazwa` przed kluczem głównym, `unique`, kluczem obcym i `check`. Model zachowuje tylko nazwę
  `check`, bo ta wraca w komunikacie bazy; pozostałe nazwy niczego w programie nie zmieniają [P].
- `create [unique] index Nazwa on Tabela (kolumny);` po tabeli. Bez kierunku, wyrażeń i warunku.
- Nadal poza plikiem: `on update`, klucz obcy z kilku kolumn, indeks zapisany wewnątrz tabeli.

Stan: zrobione 2026-12-21 (pakiet `schema`: `Table.Checks`, `Schema.Indexes`; `sqldb.CreateSQLite` pisze warunki,
indeksy i, czego wcześniej brakowało, `unique (a, b)` tabeli). Zapis dla MySQL i PostgreSQL powstanie razem
z uruchamianiem tych silników.

#### 150

**[U] Zalogowana osoba: `login`, `logout`, `user` i wiersz `login [Okno];`** (Michał, 2026-12-21).

- **Polecenie w skrypcie, nie deklaracja.** Skrypt sam sprawdza hasło w swojej tabeli i pisze
  `login $user.Id as $user.FullName;`; `logout;` wylogowuje; `user.id`, `user.name`, `user.isEmpty`, `user.isSet`
  czytają bieżącą osobę. Odrzucone na teraz: deklaracja w `app.slogic` z gotowym oknem logowania (sztywna, dużo
  pracy); może dojść później jako skrót zbudowany na poleceniu.
- **Nazwy `login` i `logout`** (słowa zastrzeżone). Odrzucone: `signin`/`signout`, jedno słowo `user`.
- **Ochrona okien wierszem `login [LoginWindow];` w `app.slogic`.** Bez zalogowanej osoby każde inne okno
  prowadzi do okna logowania; po `login` program otwiera okno startowe; `logout` zamyka okna i wraca do
  logowania. Odrzucone: pilnowanie w każdym skrypcie (łatwo zapomnieć o oknie) i oznaczanie każdego okna osobno.
  Powód: okno dawało się otworzyć z adresu z pominięciem logowania.

Ustalenia wykonania, do potwierdzenia [P]:

- `login` i `logout` kończą blok i nie stoją w funkcji (`type.logout`); zmiany danych bloku zapisują się przed
  nimi. Po obu program zaczyna od początku (okna tej przeglądarki się zamykają).
- Typ `user.id` to typ klucza z poleceń `login` programu (`int` albo `text`, wszędzie ten sam); `user.id`
  w programie bez `login` to `type.no-login`.
- Okno logowania nie może być oknem startowym (`program.login`).
- Osoba jest zalogowana w sesji przeglądarki (ciasteczko, identyfikator wymieniany przy logowaniu i wylogowaniu),
  nie globalnie: ta sama osoba w dwóch przeglądarkach to dwie sesje. Sesje żyją w pamięci narzędzia: 12 godzin
  bez żądań albo koniec procesu wylogowuje.
- Ustawienia użytkownika (pkt 148) idą za osobą (`user:<klucz>`); bez osoby są wspólne.
- `user.id` nie działa wewnątrz `sql( … )`, bo tam nazwa z kropką jest kolumną; podaje się go przez zmienną.
- Bez wiersza `login [Okno];` polecenie `login` działa, ale niczego nie chroni.
- Poza zakresem: role i uprawnienia, blokada po wielu nieudanych próbach, sesje trwalsze niż proces.

Stan: zrobione 2026-12-21 (parser, sprawdzanie, maszyna z interfejsem `run.Session`, wiązanie w `sformbind` na
`App.Owner`, `Guard`, `SettingsOwner`, `Window.Restart` i `Window.Owner` z sform ADR 0058; sesje w `session.go`
obu narzędzi; przykład `login`). Sprawdzone w Chrome: gość trafia do logowania także z adresu okna, po
zalogowaniu pasek pokazuje nazwę, wylogowanie wraca do logowania.

#### 151

**[U] Wcięcie w kodzie slogic to dwie spacje na poziom** (Michał, 2026-12-22), tak jak w plikach `*.sform.xml`,
żeby skrypt i formularz otwarte obok siebie w edytorze wyglądały jednakowo. Odrzucone: cztery spacje (dotychczasowy
zwyczaj przykładów). To zwyczaj, nie reguła języka: kompilator wcięć nie sprawdza. Przykłady i bloki kodu
w `docs/spec.md` i `docs/syntax.md` przepisane 2026-12-22; wyrównanie wewnątrz `sql( … )` zostało. Pliki
`schema.sql` i starsze punkty tego dokumentu zostają, jak były.

#### 152

**[U] Zwyczaj kolejności w skrypcie okna** (Michał, 2026-12-22): „rules mają być jednym blokiem przed zdarzeniami”,
a zdarzenia kontrolek stoją „według kontrolki”.

1. deklaracje: `form`, `grid`, `detail`;
2. reguły jednym blokiem: `rules { … }`, pod nim reguły wierszy siatek `rules in [Siatka] as $row { … }`;
3. zdarzenia okna w kolejności życia rekordu: `on create`, `on show`, `after new`, `before save`,
   `after save`, `before delete`, `after delete`;
4. zdarzenia kontrolek pogrupowane według kontrolki, kontrolki w kolejności z pliku formularza; zdarzenie
   kontenera (`on click in [Digits].*`) w miejscu kontenera;
5. funkcje własne.

Odrzucone: grupowanie zdarzeń kontrolek według zdarzenia (wszystkie `change`, potem wszystkie `exit`), bo kod
jednego pola byłby rozrzucony, a autor pracuje od kontrolki (panel Properties edytora); układ w całości według
kontrolek, bo reguły trzeba by ciąć. To zwyczaj, nie reguła języka: kompilator kolejności nie sprawdza i nie
ostrzega. Trzymają się go przykłady (przepisane 2026-12-22), a edytor wstawia nowe zdarzenie we właściwe miejsce.

Poprawka z 2026-12-22: lista w pkt 3 wymieniała też `after load`, którego język nie ma (`load` nie jest
czynnością); usunięte. Przechwycenia nawigacji (`before next`, `after next` itd.) stoją po `after delete`.

[P] Kolejność zdarzeń jednej kontrolki: jak w słowniku sform. Automatycznego porządkowania istniejącego kodu
nie ma: komentarz między blokami nie zawsze należy do jednego z nich.

#### 153

**[U] Czytnik skryptów SQL jest pakietem goslogicgo, obok `schema`, nie w jego wnętrzu** (Michał, 2026-12-22,
decyzja podana w sesji STUDIO i przekazana stamtąd). Pakiet `sqlimport` czyta skrypt bazy zapisany dla SQLite,
MySQL albo PostgreSQL i oddaje tabele jako schemat slogic; o wszystkim, co pominął albo zmienił, mówi
w uwagach. Powstał w gostudiogo (`internal/sqlimport`, commit `daef3d0`) i przeszedł tu bez zmian w kodzie
2026-12-22, razem z testami i skryptami Chinook i Sakila. Powód: zależy tylko od `schema` i biblioteki
standardowej, a przyda się każdemu narzędziu, nie tylko edytorowi. Osobny pakiet, bo `schema` czyta nasz własny
zapis i ma zostać mały; czytnik cudzego SQL-a rośnie swoim tempem. Kreator importu i generowanie okien,
formularzy i skryptów zostają w edytorze.

[U] (potwierdzone przez Michała 2026-12-22, także samo przeniesienie pakietu) Uwagi czytnika (`Note.Text`) to zdania po angielsku bez stałego kodu, bo nie są błędami biblioteki:
skrypt z uwagami jest przeczytany. Fuzzingu pakiet jeszcze nie ma, choć czyta cudze wejście; dojdzie
z pierwszą kampanią biblioteki.

#### 154

**[U] Nawigacja `first`, `prior`, `next`, `last` chodzi po tabeli okna w kolejności klucza głównego** (Michał,
2026-12-22: „nawigacja po tabeli w kolejności klucza, lista później”). Dotyczy okna rekordu (`form [X] for
@Tabela`). Odłożone: nawigacja po liście, z której okno otwarto (jej sortowanie i filtr); da się ją zrobić tym
samym zapytaniem opakowanym, którego używa siatka, ale lista zmienia się w czasie i nie ma jeszcze przykładu,
który by jej potrzebował.

[U] Szczegóły przyjęte przy wykonaniu, potwierdzone przez Michała 2026-12-22:
- na końcu tabeli okno zostaje na swoim rekordzie, bez komunikatu; `before` się wykonuje, `after` nie;
- `before next { fail …; }` zatrzymuje przejście, `after next` widzi już nowy rekord; siatki `detail` czytają
  wiersze nowego rekordu;
- **[U]** (Michał, 2026-12-22: „może być A”) okno z niezapisanymi zmianami odmawia przejścia komunikatem
  `run.unsaved` („zapisz albo anuluj”); to zachowanie domyślne, zapis automatyczny ma być do włączenia
  (zapis jeszcze nieustalony); zmianą jest
  pole inne niż wczytane (w nowym rekordzie: inne niż po `after new`) i zmieniony wiersz siatki `detail`;
- z nowego rekordu `prior` idzie do ostatniego, `next` nie robi nic; `first` i `last` działają;
- klucz z kilku kolumn jest porównywany kolumna po kolumnie.

Stan: zrobione 2026-12-22 (maszyna, test `TestNavigation`, przyciski w przykładzie `contacts`), sprawdzone
w Chrome na `contacts`.

#### 155

**[P] Zapytanie siatki nie sortuje dwa razy** (pytanie Michała z 2026-12-22, czy `(select … order by f1) order
by f2` nie robi podwójnej pracy; rozwiązanie moje). Zapytanie autora dalej jest opakowywane, ale jego `order by`
zostaje tylko wtedy, gdy użytkownik nie posortował siatki; do liczenia wierszy nie idzie nigdy. Wyjątek:
zapytanie z `limit`, bo tam kolejność wybiera wiersze. Gdy sortuje użytkownik, na końcu `order by` dochodzi
klucz główny tabeli (jeśli siatka czyta jedną tabelę i ma go w wyniku), żeby wiersze o tej samej wartości nie
zmieniały miejsc między stronami.

#### 156

**[U] Zapis automatyczny przy nawigacji włącza słowo `autosave` w deklaracji okna** (Michał, 2026-12-22;
pomysł opcji jego, miejsce zapisu wybrane z trzech):

```
form [ItemForm] for @Items as $record autosave;
```

Z `autosave` czynności `first`, `prior`, `next` i `last` w oknie ze zmienionym rekordem wykonują najpierw
zwykły `save` (z `before save` i `after save`), potem przechodzą. Bez tego słowa obowiązuje odmowa z pkt 154.
Odrzucone: atrybut `<form recordsave="auto">` w pliku formularza (o rekordach wie tylko slogic, plik formularza
opisuje wygląd) i ustawienie dla całego programu w `app.slogic` (okna jednego programu chcą różnych zachowań).
Siatka związana wprost z tabelą zapisuje wiersz przy zatwierdzeniu bez tego słowa (pkt 144); siatka `detail`
dalej czeka na `save` okna.

[U] (potwierdzone przez Michała 2026-12-22) `autosave` jest słowem tylko w tym miejscu (jak `matching`), nie słowem zastrzeżonym; stoi na końcu
deklaracji, po `as $rekord`. W oknie bez rekordu tabeli to błąd `name.autosave`. `fail` w `before save` zatrzymuje
także przejście, a `close` w `after save` zamyka okno zamiast przejść: okno z nawigacją pisze `after save` bez
`close`. Przykład: `examples/cards`.

#### 157

**[U] Żywe bazy: serwery zainstalowane na komputerze, bez kontenerów; celem jest MySQL, nie MariaDB** (Michał,
2026-12-22). Testy na MySQL i PostgreSQL biegną na serwerach z Homebrew na Macu właściciela (2026-12-22:
PostgreSQL 19.0, serwer MySQL 9.6.0); każdy test zakłada własną bazę i sprząta po sobie. Kontenery z przypiętymi
wersjami dojdą dopiero w CI. MariaDB jest bliska MySQL, ale to inny silnik (`RETURNING`, sekwencje, `CHECK`,
JSON); dodamy ją jako osobny przebieg, gdy będzie potrzebna.

**[U] Drugi poziom szczegółów (`detail … of [Siatka]`, master → detail1 → detail2) odłożony** (Michał,
2026-12-22: „dziś nie potrzeba… zwykle da się to inaczej zrobić”). Zapis zostaje w języku, maszyna dalej
zgłasza `run.not-supported`. Razem z nim czekają klucze obce z kilku kolumn.

#### 158

**[P] Co wyszło przy pierwszym uruchomieniu na żywym MySQL i PostgreSQL** (2026-12-22; testy przykładów
z `tools/demo` przechodzą na PostgreSQL 19.0 i MySQL 9.6.0, uruchamiane przez `SLOGIC_TEST_ENGINE`).

- **Klucz nowego wiersza na PostgreSQL.** Silnik nie podaje klucza ostatniego wiersza, więc `save` nowego
  rekordu i nowego wiersza siatki pytają o niego w samym poleceniu (`insert … returning`). Bez tego pozycje
  nowej faktury nie dostawały klucza faktury.
- **`like` na MySQL.** Domyślne porównywanie MySQL zrównuje litery ze znakami („ń” z „n”), a SQLite
  i PostgreSQL nie. Zapytanie dla MySQL podaje więc porównywanie wprost: `like … collate utf8mb4_0900_as_ci`
  (bez względu na wielkość liter, z rozróżnianiem znaków), także w filtrze siatki i w szukaniu pola wyboru.
  Wymaga połączenia utf8mb4 i MySQL 8 lub nowszego; MariaDB tego porównywania nie ma.
- **`=` na tekstach na MySQL** zależy od porównywania bazy: domyślne nie rozróżnia wielkości liter ani znaków,
  inaczej niż SQLite i PostgreSQL. Bazę, którą zakładamy sami, tworzymy z `utf8mb4_0900_as_cs`, i wtedy
  `=`, `unique` i sortowanie zachowują się jak na pozostałych silnikach. W cudzej bazie obowiązuje jej
  porównywanie; zapytania go nie nadpisują.
- **Tabele dla MySQL i PostgreSQL** pisze `sqldb.Create`: `int` to `BIGINT`, `bool` to `BOOLEAN`, daty to
  `DATE` i `DATETIME`/`TIMESTAMP`, klucz nadawany przez bazę to `AUTO_INCREMENT` albo `GENERATED BY DEFAULT AS
  IDENTITY`, klucze obce są ograniczeniami tabeli (MySQL pomija `references` przy kolumnie). Kolumna `text`
  w kluczu, `unique`, indeksie albo kluczu obcym dostaje na MySQL `VARCHAR(255)`, bo MySQL nie indeksuje `TEXT`
  bez długości.
- **Plik `seed.sql`** podaje wartości logiczne MySQL i PostgreSQL jako wartości logiczne, także zapisane jako
  `1` i `0` w kolumnie `bool`.
- Niesprawdzone: liczby dziesiętne idą do bazy jako liczby zmiennoprzecinkowe (tak jak dla SQLite); przy
  bardzo dużej precyzji może to obciąć cyfry. Narzędzia (`slogic run`, `tools/demo`) dalej uruchamiają tylko
  programy na SQLite: to, jak `app.slogic` wskazuje serwer, jest osobną decyzją.

Sterowniki tylko w module `tools/demo`: `github.com/go-sql-driver/mysql` (MPL 2.0) i `github.com/jackc/pgx/v5`
(MIT), oba w czystym Go (zgoda Michała z 2026-12-22). Biblioteka dalej nie ma zależności.

#### 159

**[U] Dane połączenia z serwerem bazy: plik obok skryptów, hasło szyfrowane kluczem maszyny, zmienna
środowiska ma pierwszeństwo** (Michał, 2026-12-22).

- Program szuka pliku połączenia w swoim katalogu. Hasło wpisuje się w nim jawnie; przy pierwszym uruchomieniu
  program zastępuje je zapisem zaszyfrowanym kluczem tej maszyny. Klucz leży poza katalogiem programu,
  w katalogu ustawień użytkownika, więc skopiowany plik nie zdradza hasła, a na innej maszynie hasło wpisuje
  się od nowa.
- Zmienna środowiska z hasłem, gdy jest ustawiona, wygrywa z plikiem. To droga dla wdrożeń serwerowych: usługa,
  kontener, katalog tylko do odczytu.
- Gdy pliku nie da się przepisać, program rusza z hasłem jawnym i ostrzega.
- Odrzucone: szyfrowanie stałym kluczem zaszytym w programie (kod jest publiczny, więc byłaby to ochrona
  pozorna) i hasło w `app.slogic` (plik programu wędruje do repozytorium).
- Plik nazywa się `connection.ini` i ma sekcję `[connection]` (Michał, 2026-12-22). INI, a nie XML: plik edytuje
  ręcznie administrator, a program zmienia w nim jeden wiersz (hasło), nie ruszając komentarzy.
- Dane połączenia nie stoją w `app.slogic`. To samo podane w dwóch miejscach jest błędem, nie nakładaniem, tak
  jak dane kontrolki podane w pliku i w formularzu (Michał, 2026-12-22).
- Nazwa bazy w wierszu `database` jest nieobowiązkowa (Michał, 2026-12-22). Program na SQLite pisze jak dotąd
  `database "shop.sqlite.db" schema "schema.sql";` i pliku połączenia nie ma. Program na serwerze pisze
  `database schema "schema.sql";` i ma `connection.ini`. Nazwa w wierszu razem z plikiem połączenia to błąd.

**[P] Szczegóły wykonania** (2026-12-22, do potwierdzenia):

- Pola pliku: `host` (domyślnie 127.0.0.1), `port` (domyślnie 3306 albo 5432), `user`, `pass`, `base`
  (obowiązkowe) i nieobowiązkowe `engine`. Silnik podaje już schemat (`schema for …;`), więc `engine` w pliku
  tylko go potwierdza; inny niż w schemacie to błąd. Nieznane pole to błąd, nie ostrzeżenie.
- Hasło zaszyfrowane ma postać `pass = sealed:1:…` (AES-256-GCM, liczba to wersja zapisu). Program zmienia
  w pliku tylko ten wiersz. Klucz maszyny to 32 losowe bajty w pliku `machine.key` w katalogu `slogic`
  w katalogu ustawień użytkownika (macOS: `~/Library/Application Support`, Linux: `~/.config`, Windows:
  `%AppData%`), zakładany przy pierwszym szyfrowaniu.
- Zmienna środowiska nazywa się `SLOGIC_DATABASE_PASSWORD`. Gdy jest ustawiona, pliku z hasłem program nie
  czyta ani nie szyfruje.
- Hasło zaszyfrowane na innej maszynie albo brak klucza zatrzymuje program z komunikatem „wpisz hasło od
  nowa albo ustaw zmienną”.
- **[U] Tabele w bazie na serwerze program zakłada sam** (Michał, 2026-12-22), tak jak w nowym pliku SQLite: gdy
  baza nie ma żadnej tabeli schematu, pierwsze uruchomienie tworzy je i czyta `seed.sql`. Flagi ani
  przedrostka nazwy bazy nie ma: kto wskazuje bazę w `connection.ini`, ten za nią odpowiada, a programu nie
  bronimy przed złą nazwą, bo nie zna intencji autora. Przymusowy przedrostek (`slogic_`) odrzucony: wykluczałby
  bazy już istniejące i nazwy nadawane przez hosting. Samej bazy (`CREATE DATABASE`) ani konta program nie
  zakłada. Gdy brakuje części tabel, jest to błąd z ich listą: dokładanie tabel do istniejącej bazy to
  zmiana schematu, i tak samo na SQLite istniejącego pliku program nie zmienia.
- **[U] Zmianę schematu istniejącej bazy rozwiąże osobna biblioteka `gosqldiffgo`** (Michał, 2026-12-23; sesja
  SQLDIFF, katalog `../gosqldiffgo`): porównuje schematy SQLite, MySQL i PostgreSQL, ocenia zmiany, pisze skrypt
  `ALTER` i raport dla innych narzędzi. Przemianowanie kolumny traktuje jak usunięcie i dodanie. goslogicgo
  skorzysta z niej po jej wydaniu (porównanie schematu programu z bazą przy starcie; docelowo także czytnik
  skryptów i pisanie `CREATE TABLE` stamtąd); do tego czasu zostaje błąd z listą brakujących tabel.
- Narzędzie musi się zgodzić na łączenie z serwerami (`Program.Servers`). `tools/demo` się zgadza; narzędzie,
  które uruchamia cudze programy (edytor w wersji hostowanej), domyślnie nie, bo program mógłby wskazać
  dowolny adres w jego sieci.
- Brak `connection.ini` w programie na serwerze nie jest błędem sprawdzenia (`slogic check`), tylko
  uruchomienia: plik nie wędruje z programem, więc na komputerze, na którym się go tylko sprawdza, może go nie
  być.
- Przykład: `examples/server` z wzorem `connection.example.ini`; `.gitignore` pomija `connection.ini`.

#### 160

**Wycofane: deklaracja `formfillfile sdata|sform;` w `app.slogic`.** Wdrożona 2026-12-23 (`5e99136`) na podstawie
ustaleń przekazanych przez sesję STUDIO i tego samego dnia usunięta, także według jej przekazu (w sesji SLOGIC
Michał punktu nie potwierdzał ani nie wycofywał osobiście).

- Powód, słowami Michała w przekazie STUDIO: „wolę w tym miejscu przewidywalność kontra wygodę; każdy format
  niesie tylko jeden typ danych”. Dwie drogi do tego samego i kolejne miejsce do decydowania to za dużo jak na
  tak mały zysk.
- Stan: `*.sform.xml` to definicja okna, `*.slogic` to logika, `*.sdata.xml` to nieobowiązkowe wartości
  w osobnym pliku. Języka ani sprawdzania to nie dotyczy: nie ma `formfillfile`, `program.formfill`,
  `Loaded.FormFill` ani `form.Form.Filled`. Element `<data>` w pliku formularza usuwa gosformgo.

#### 161

**[U] Instrukcja `log "tekst {wyrażenie}";`: wpis do dziennika debugowania** (decyzja Michała z 2026-12-23,
wariant A; propozycja przyszła od sesji STUDIO).

- Po co: podejrzeć wartość w trakcie działania bloku bez breakpointów, np. `log "cena = {$row.Price}";`.
- Wpis trafia tam, gdzie zdarzenia: do kontrolki `<debug>` i do odbiornika narzędzia (`sformbind.Debug.Sink`,
  rodzaj `DebugLog`), z plikiem i wierszem instrukcji. Bez debugowania niczego nie pokazuje, więc może zostać
  w kodzie.
- Gdzie: w blokach i funkcjach. Nie w `rules`: reguły zostają listą przypisań, a przeliczają się same, więc
  dziennik szybko by się zapełnił.
- Nazwa `log`, nie `debug`, które myli się z kontrolką `<debug>` i trybem uruchomienia. `log` jest słowem
  zastrzeżonym, więc funkcja nie może się tak nazywać.
- [P] Tekst jest liczony zawsze, także bez debugowania, i liczy się do limitu kroków jak każda instrukcja:
  program biegnie tak samo z dziennikiem i bez niego.
- [P] Komunikat musi być tekstem, jak w `fail` (`type.mismatch`).

#### 162

**[U] Dwa okna modalne o wspólnych opcjach: `message` informuje, `ask` pyta** (decyzja Michała z 2026-12-23,
wariant A „para”; odrzucony wariant B: jedno słowo w rodzaju `alert question "…" answers yesno` zamiast `ask`).

- Wzór: `ShowMessage` i `MessageDlg` z Delphi. Mechanizm jest jeden (to samo okno, te same opcje, styl
  bieżącego tematu), słowa są dwa, bo `ask` jako jedyny daje wybór.
- Wspólne opcje: rodzaj przed tekstem (`info`, `warning`, `error`, `question`; domyślnie `info` dla `message`
  i `question` dla `ask`), `title "…"` (domyślnie nazwa programu), `skip` („Nie pokazuj więcej”).
- `message "…";` ma jeden przycisk (`ok "…"` zmienia jego tekst) i nie daje wyniku.
- `ask` dostaje trzeci zestaw odpowiedzi: `answers yesnocancel` albo własny tekst `cancel "…"`. Wynik to nadal
  prawda albo fałsz, a przy trzech odpowiedziach także wartość pusta dla anulowania; typ się nie zmienia, więc
  dotychczasowe programy działają bez poprawek.
- Esc: w `message` jak OK, w `ask` z dwiema odpowiedziami odmowa, z trzema anulowanie.
- [P] `message` nie zatrzymuje bloku: okna pokazują się po zakończeniu zdarzenia i zapisaniu danych,
  w kolejności instrukcji, a po `fail` albo błędzie przepadają. Dzięki temu „Zapisano” po `save` jest
  dozwolone, choć `ask` po zmianie danych pozostaje błędem (pkt 133).
- [P] `message` nie jest słowem zastrzeżonym: instrukcję poznaje się po tekście (albo rodzaju i tekście) po
  słowie, więc funkcja i kolumna mogą się tak nazywać. `cancel "…"` z `answers yesno` albo `okcancel` jest
  błędem: drugi przycisk nazywa `no "…"`.
- Odłożone: więcej niż trzy przyciski (wymagałyby innego typu wyniku) i element niemodalny (napis albo
  postęp na ekranie), który jest osobnym tematem.
- Okno z rysunkiem i kolorem rodzaju, tytułem i jednym do trzech przycisków daje gosformgo `085bfd5`
  (`Window.Choose`); przycisk bezpieczny jest domyślny i pod Esc.

#### 163

**[U] goslogicgo korzysta z `gosqldiffgo` (v0.1.0): część mechaniczna** (decyzja Michała z 2026-12-23: „zrób
część mechaniczną, wybór zostawmy na potem”).

- Moduł główny dostaje pierwszą zależność: wydany, podpisany tag `github.com/polestorm/gosqldiffgo v0.1.0`
  (moduł rodziny bez własnych zależności). Importują go tylko pakiety `sqldb` i `sqlimport` (`TestImports`).
  Od 2026-12-24 jest to `v0.1.1` (podpisany tag): `sqlread` nie dzieli już nazwy z podwojonym cudzysłowem
  (`"a""b"`) na nazwę i typ; błąd zgłosiliśmy sami, pilnuje go `TestDoubledQuoteInColumnName`.
- `sqldb.Create` pisze tabele przez `ddl.Create`; własny kod zakładania tabel zniknął. Zapis poleceń jest inny
  niż dotąd (wiersze, `UNIQUE` i klucze obce jako osobne ograniczenia), znaczenie to samo.
- `sqldb.Compare` czyta schemat żywej bazy i porównuje go ze schematem programu: lista zmian z klasą (`safe`,
  `data`, `destructive`) i skrypt zmian. Niczego nie wykonuje. Patrzy tylko na tabele programu: cudze tabele
  w tej samej bazie zostają.
- Start programu (`tools/demo`, także edytor): baza bez żadnej tabeli programu dostaje tabele i `seed.sql`, jak
  dotąd. Baza, która ma tabele programu inne niż w schemacie, nie jest zmieniana: **program rusza na niej tak
  jak dotąd i ostrzega** listą zmian ze skryptem (decyzja Michała z 2026-12-23, po tym jak pierwsza wersja,
  która w takim razie nie ruszała, zablokowała istniejące bazy, np. `orders` sprzed dodania `check` i indeksu).
  Dotyczy to także istniejącego pliku SQLite, którego dotąd nikt nie sprawdzał.
- Otwarte, do decyzji Michała: kto i kiedy wykonuje skrypt (tylko pokazać i osobne polecenie; wykonać zmiany
  bezpieczne; wykonać wszystkie).
- `sqlimport` przeszedł na `sqlread` w pkt 168.

#### 164

**[U] Różnica bazy i schematu: jeden plik SQL z komentarzami, wykonywany osobnym poleceniem** (decyzja Michała
z 2026-12-23: „Zgoda na A”; zastępuje ostrzeżenie z pkt 163).

- **[U] Informacja i zatrzymanie.** Gdy tabele programu w bazie różnią się od schematu, program nie rusza
  i zapisuje w katalogu programu plik `migration.sql`. Autor czyta go, poprawia albo wycina zmiany i oddaje do
  wykonania poleceniem `migrate`; albo zmienia `schema.sql`.
- **[U] Plik jest odpowiedzią.** Osobnego pliku odpowiedzi nie ma: po wykonaniu program porównuje bazę ze
  schematem jeszcze raz i to porównanie mówi, co zostało. Pominięcie zmiany jest więc tylko odroczeniem;
  trwałe pominięcie to zmiana schematu.
- **[U] Przełącznik dla ufnych**: `-schema apply` wykonuje zmiany bez pytania, `-schema ignore` rusza na bazie
  takiej, jaka jest, z ostrzeżeniem. Nazwy przełącznika i wartości też przyjęte.
- [U] Plik: nagłówek z nazwą bazy, silnikiem i odciskami stanu bazy i schematu; potem każda zmiana z numerem,
  identyfikatorem (ten sam dla tej samej różnicy w każdym przebiegu), klasą, opisem, powodem i poleceniami.
  Zmiana klasy `destructive` jest komentarzem: wykona się po usunięciu dwóch kresek. Podpowiedź „wygląda na
  przemianowanie” stoi przy parze usuń i dodaj.
- [U] Wykonanie: cały plik w jednej transakcji tam, gdzie silnik je ma (SQLite, PostgreSQL); MySQL zmian tabel
  nie cofa i plik to mówi. Plik napisany dla innego stanu bazy albo schematu nie jest wykonywany
  (`migration.stale`). Po wykonaniu plik znika, gdy nic już się nie różni, albo jest pisany od nowa z tym, co
  zostało.
- [U] Program nie nadpisuje pliku napisanego dla tego samego stanu (ktoś mógł go już poprawić) i usuwa plik,
  gdy baza zgadza się ze schematem.
- [U] `-schema apply` nie wykonuje zmian gubiących dane: zostawia je, ostrzega i rusza.
- [U] Polecenie jest dziś w narzędziu ze sterownikami baz (`tools/demo`: `demo migrate KATALOG`), bo
  `cmd/slogic` nie ma sterowników (ADR 0002 pkt 2).
Pięć punktów oznaczonych wcześniej [P] oraz nazwy `-schema stop|ignore|apply` i `migration.sql` Michał
potwierdził 2026-12-23 („zgoda”).

- Program, który już działa (`-watch`, edytor), porównuje bazę ze schematem od nowa przy budowie po zmianie
  `schema.sql`: gdy się różnią, nowa budowa się nie udaje, działa dalej poprzednia, a plik zmian jest zapisany.
- Schemat pobrany z cudzej bazy: pkt 166.

#### 165

**[U] Wykonane zmiany bazy zostają w katalogu `migrations/`** (decyzja Michała z 2026-12-23: „Zgoda na A, niech
zostaną ślady, może komuś się przydadzą”).

- Po każdym wykonaniu, które zmieniło bazę (`migrate` albo `-schema apply`), plik zmian trafia do
  `migrations/` w katalogu programu pod nazwą `RRRR-MM-DD_GGMM_baza.sql` (drugi plik tej samej minuty dostaje
  numer). Jest to plik taki, jaki został wykonany, czyli z poprawkami autora, z dopisanym w nagłówku wierszem
  `-- done: data godzina, N of M changes made`.
- Przy częściowym wykonaniu `migration.sql` jest pisany od nowa z resztą, jak w pkt 164. Przebieg, który
  niczego nie zmienił (plik nieaktualny, nieudane polecenie), śladu nie zostawia.
- Katalog nie jest w `.gitignore`: to historia, o której losie decyduje autor. Plik z historii nie wykona się
  sam na innej bazie (nagłówek ma odcisk stanu); przeniesienie zmian na drugą bazę z historii to osobny temat.
- **[U] Historii nie trzymamy w tabeli bazy** (wariant C): migracja to chwila, w której baza może nie wstać,
  a wtedy do tabeli z historią nie da się dotrzeć. Plik obok programu jest dostępny zawsze.

#### 166

**[U] Baza prowadzona przez kogoś innego: odłożone** (decyzja Michała z 2026-12-23: „weź A”).

Pytanie było, jak program ma rozpoznać bazę, której nie wolno mu zmieniać (słowo `external` w pliku schematu).
Odkładamy je, bo taki przypadek dziś nie istnieje: import czyta skrypt SQL, nie żywą bazę, przemianowuje tabele
i kolumny na zapis slogic i sam mówi „change it freely”, czyli służy do założenia własnej bazy programu. Dla
niej zachowanie z pkt 164 jest właściwe. Do pracy na cudzej bazie brakuje nazw oryginalnych w schemacie,
importu z żywej bazy i ponownego importu, który nie niszczy dopisków autora; samo słowo bez tego obiecywałoby
ponowny import, którego nie ma. Wracamy przy pierwszym programie, który ma działać na bazie prowadzonej przez
kogoś innego. Do tego czasu chroni to, co jest: program domyślnie się zatrzymuje, zmiany gubiące dane są
komentarzem, a `-schema apply` trzeba wpisać świadomie.

#### 167

**[U] Napis niemodalny: przez pasek stanu, bez nowej składni; `notice` i postęp odłożone** (decyzja Michała
z 2026-12-23: „Ok” na wariant C).

- Program pokazuje napis, który nie zatrzymuje użytkownika, ustawiając pole paska stanu okna:
  `[Info].text = "Zapisano kartę {[Title]}"; [Info].tone = "success";` przy `<status><cell name="Info"
  var="text tone"/></status>` w formularzu. To zwykłe przypisanie właściwości kontrolki (pkt 50), nie nowy zapis.
  Napis zostaje, dopóki program go nie zmieni.
- Zapis działał w kompilatorze od początku, ale napis się nie pokazywał: `Window.Set` w sform zapisywał
  atrybut, a pasek rysował pole struktury wypełnione raz przy otwarciu. Naprawione w gosformgo `a7da0f9`
  (to samo dotyczyło `down` na `<tool>` i `pagesize` na `<grid>`). Przykład: `examples/cards`.
- Odłożone: instrukcja `notice "…" [rodzaj];` z napisem, który sam znika (sform nie ma takiego elementu), do
  czasu, gdy pasek stanu okaże się za mało wygodny; oraz pasek postępu (`<progress>` w sform jest gotowy, slogic
  nie ma zapisu, który by go uruchamiał), do pierwszego programu z blokiem, który trwa dłużej niż chwilę.

#### 168

**[U] Import skryptów SQL czyta przez `gosqldiffgo/sqlread`** (decyzja Michała z 2026-12-23: „Rób”).

Własny czytnik poleceń `create table`, `alter table` i `create index` zniknął z `sqlimport` (ok. 600 wierszy);
zostało odwzorowanie na pojęcia slogic: sześć typów, nazwy, wartości domyślne, proste warunki `check`, plik
schematu, `Only`, `Cascade`, `Relations`. API pakietu się nie zmieniło. Wyniki na skryptach testowych (Chinook
i Sakila w trzech smakach) różnią się w tych miejscach:

- klucz `INTEGER` w SQLite jest numerowany przez bazę także wtedy, gdy `primary key` stoi osobno pod kolumnami
  (Sakila: 14 tabel dostaje `auto`); tak robi silnik;
- `unique` na jednej kolumnie stoi przy kolumnie także wtedy, gdy skrypt zapisał je osobno;
- polecenia wewnątrz treści wyzwalaczy i procedur nie są liczone jako dane ani obiekty skryptu;
- indeks pełnotekstowy albo o innej metodzie dostępu (`fulltext`, `gist`) jest pomijany z uwagą;
- [P] kolumna `tsvector` jest pomijana z uwagą, jak kolumna binarna: wypełnia ją baza, a slogic nie ma dla niej
  typu (wcześniej wypadała przypadkiem);
- uwagi tego pakietu (typ zmieniony na tekst, pominięta wartość domyślna) nie mają numeru wiersza, bo model
  biblioteki go nie niesie; numer mają uwagi samego czytnika;
- kolejność indeksów w pliku schematu idzie tabelami, nie kolejnością skryptu.

## Kolejność prac

1. Szkice programów i wybór składni (`docs/sketches.md`), wspólnie z Michałem.
2. Specyfikacja języka i kryteria gotowości z kolumną ROADIE (uzupełnienie tego ADR).
3. Szkielet go*go i pierwszy kod.

#### 169

**[U] Pakiet dla odbiorcy buduje `slogic build`; programy u odbiorcy uruchamia jeden plik `slrun`** (decyzje
Michała z 2026-12-23: „Wariant A mi się podoba”, potem kolejno o nazwach, katalogu wyjściowym i jednym pliku
uruchamiającym).

- Plik, który dostaje odbiorca, nazywa się `slrun` (moduł `tools/slrun`, wcześniej `tools/demo`). Ma sterowniki
  trzech silników bazy, więc zostaje osobnym modułem; `slogic` dalej nie ma żadnego. Odbiorca nie potrzebuje
  klienta bazy ani edytora.
- Program jedzie do odbiorcy jako katalog plików tekstowych, jak w PHP: odbiorca może je przeczytać i zmienić.
  `slrun` nie jest przemianowywany na nazwę programu: jeden plik obsługuje wszystkie programy odbiorcy, a nowy
  program to kolejny katalog obok. Koszt: wszystkie programy odbiorcy muszą działać na tej samej wersji `slrun`.
- `slogic build KATALOG` to czynność autora: sprawdza program, kopiuje jego pliki do `KATALOG/dist/<nazwa>/`
  bez tego, co należy do maszyny autora (baza, `connection.ini`, `migration.sql`, `migrations/`, inne pliki),
  i mówi, co zostawił. `-connection PLIK` dokłada plik połączenia dla odbiorcy (hasło jawne; `slrun` szyfruje je
  przy pierwszym uruchomieniu kluczem tamtej maszyny). `-os windows|macos|linux` buduje w `dist/<system>/`
  i dokłada `slrun` dla tego systemu; `-o` wskazuje inny katalog.
- `slogic build` niczego nie kompiluje: `slrun` dla systemu docelowego bierze jako gotowy plik z katalogu
  `runners/` obok narzędzia (`slrun-windows-amd64.exe`, `slrun-macos-arm64`, `slrun-linux-amd64`; `-arch` zmienia
  procesor, `-runner PLIK` wskazuje plik wprost). Narzędzie nie korzysta z sieci; pobieranie plików to rzecz
  edytora albo autora. Dotyczy to także systemu autora.
- Tryb pracy, silnik bazy i adres nie są opcjami budowania: tryb i silnik mówi program (`runmode`, schemat),
  a `-runmode` i `-addr` podaje się przy uruchomieniu.
- Edytor (slstudio) ma być nakładką graficzną na te polecenia (okno „Deployment”), tak jak na inne możliwości
  slogic.
- Odłożone: źródła wbudowane w plik wykonywalny (`-sources builtin`; doklejone do `slrun`, co ukrywa je tylko
  przed przypadkowym czytelnikiem) i własny kod pośredni. Maszyna wykonuje drzewo składni wprost, bez kodu
  pośredniego.
- [P] Do pakietu jadą pliki `*.slogic`, `*.sform.xml` i `*.sql` (poza `migration.sql`) z katalogu programu, bez
  podkatalogów i bez przykładowych danych formularzy (`*.sdata.xml`), które czyta tylko edytor; gdy program zacznie mieć inne zasoby (obrazy), lista się wydłuży.
- [P] Gotowy pakiet jest sprawdzany jeszcze raz tak, jak przeczyta go odbiorca (np. plik połączenia przy
  programie z bazą w pliku jest błędem).
- [P] Budowanie bez `-connection` usuwa z pakietu `connection.ini` z poprzedniego budowania i to wypisuje, żeby
  pakiet nie woził starego hasła (2026-12-24; tak samo robi okno „Deploy” w slstudio).

#### 170

**[U] `slrun` bez katalogu pokazuje listę programów; program na tej samej maszynie sam bierze wolny port**
(decyzja Michała z 2026-12-23: „zgoda, slrun bez argumentów pokazuje listę programów”).

- `slrun` bez katalogu uruchamia program z własnego katalogu, a gdy go tam nie ma, szuka programów
  w podkatalogach: jedyny uruchamia od razu, kilka pokazuje jako listę (nazwy z wiersza `program "…"`).
  Wybrany program startuje we własnym procesie z tymi samymi flagami, a proces listy się kończy.
- Kilka programów naraz to kilka procesów. Bez `-addr` program w oknie albo w przeglądarce bierze pierwszy
  wolny port od 8770 (do tej pory robił to tylko tryb `window`). Ten sam program uruchomiony drugi raz w trybie
  `window` pokazuje okno pierwszego (było wcześniej).
- [P] Lista jest zwykłą stroną narzędzia, nie oknem sform: jej wygląd można później zamówić w sform.

#### 171

**[U] Serwer: jeden proces `slrun` i jeden port na program** (decyzja Michała z 2026-12-23: „wariant A
zdecydowanie teraz, i może na zawsze”).

Jeden proces obsługuje wszystkie przeglądarki jednego programu (sesja na przeglądarkę, pkt 150). Kilka
programów na jednym serwerze to kilka procesów na osobnych portach; wspólny adres i HTTPS składa serwer
pośredniczący. `slrun -runmode server` bez katalogu jest błędem. Wspólny port dla kilku programów nie jest
planowany. Przed pierwszym wdrożeniem zostają: znacznik `Secure` ciasteczka sesji, próba na Windows i opis
wdrożenia (usługa, uprawnienia, kopie bazy).


#### 172

**[U] `slrun` zostaje programem konsolowym do pierwszej próby na Windows** (decyzja Michała z 2026-12-23:
„zgoda, zostawiamy konsolę do pierwszej próby na Windows”).

`slrun` nie ma własnego okna: adres i błędy startu (baza różna od schematu, program z błędami, brak pliku
połączenia) wypisuje jako tekst. Po dwukliku Windows i macOS otwierają więc obok programu okno konsoli. Na razie
tak zostaje, bo błąd startu jest wtedy widoczny. Odłożone: uruchamianie bez konsoli na trzech systemach (flaga
budowy na Windows, paczka `.app` na macOS, skrót `.desktop` na Linuksie) razem z pokazywaniem błędów startu w
oknie zamiast w konsoli; wracamy do tego po próbie na Windows.

Dopisek z 2026-12-23 do pkt 169 i 171: logika pakietu jest w bibliotece (`deploy.Plan`: co jedzie, co zostaje,
który plik `slrun`; niczego nie zapisuje), żeby edytor mógł ją wołać bez osobnego programu; `slogic build` tylko
kopiuje pliki. Ciasteczko sesji ma znacznik `Secure`, gdy żądanie przyszło po HTTPS (wprost albo z nagłówkiem
`X-Forwarded-Proto: https` od serwera pośredniczącego). Opis wdrożenia: `docs/deployment.md`. Spakowany program
z SQLite uruchomiony jako serwer na Linuksie (P16). Znane ograniczenie: dwa programy pod jedną nazwą hosta dzielą
ciasteczko sesji (także na różnych portach), więc każdy program dostaje własną nazwę hosta.

#### 173

**[U] Ciasteczko sesji ma nazwę własną dla programu** (decyzja Michała z 2026-12-23: „C”).

Przeglądarka przypisuje ciasteczko do nazwy hosta, nie do portu, a każdy program nazywał je `slogic-session`:
dwa programy z logowaniem pod jedną nazwą hosta (także `127.0.0.1` na jednym komputerze) zastępowały sobie
sesje, czyli wylogowywały się nawzajem. Nazwa zawiera teraz skrót katalogu programu
(`slogic-session-<16 znaków>`), ten sam, pod którym leżą ustawienia użytkownika. Nic się nie ustawia. Koszt:
przeglądarka wysyła ciasteczka wszystkich programów hosta do każdego z nich; cudzych programy nie znają
i pomijają. Odrzucone na razie: opcja ścieżki programu na serwerze (`-path /faktury/`, ciasteczko ograniczone
do ścieżki); wracamy do niej, gdy próba programu za serwerem pośredniczącym pod ścieżką pokaże, że jest
potrzebna. Edytor, który woła `program.NewSessions` ze ścieżką, zachowuje dotychczasową nazwę.

Próba z 2026-12-23 (Chrome, pośrednik testowy obcinający ścieżkę, `login` pod `/login/` i `cards` pod `/cards/`
na jednym hoście): logowanie, przejście do drugiego programu i powrót działają, osoba zostaje zalogowana. Strony
adresują wszystko względnie, więc opcja ścieżki nie jest na razie potrzebna.

#### 174

**[U] Notatki markdown i diagramy mermaid w programach** (Michał, 2026-12-24: „zgoda” na wariant A). Formularz
programu może mieć `<note format="markdown">` (tekst z listami i wyróżnieniami, diagram jako blok
```` ```mermaid ````) i `<note format="mermaid">` (sam diagram; gosformgo ADR 0021 pkt 8 i 9). Rysuje je
narzędzie, które uruchamia program: `slrun` i `slogic run` podłączają gomdgo v0.2.1 i gomermaidgo v0.3.3 (wydane,
podpisane tagi; v0.1.1 gomdgo, którego używa demo sform, nie ma podpisu). Diagram powstaje po stronie serwera jako
SVG w stronie; diagram z błędem zostaje pokazany jako kod z komunikatem.

- Jeden `slrun` dla wszystkich programów, zawsze z konwerterem. Odrzucone: dwa pliki (chudy i pełny), bo wspólny
  `slrun` dla kilku programów (pkt 169 i 170) przestałby być oczywisty. Znacznik kompilacji dla budujących
  samodzielnie odłożony do czasu cięższych modułów (wydruk do PDF, gosformgo ADR 0064).
- Koszt, 2026-12-24, macOS arm64, `-trimpath -ldflags="-s -w"`: `slrun` 26,6 MB zamiast 22,0 MB (o 4,6 MB więcej).
- [P] Biblioteka nie dostaje zależności: `sformbind.Markdown` to zaczep, który ustawia narzędzie; konwerter leży
  w `tools/slrun/program/markdown.go` (kopia w `cmd/slogic`, pilnuje `TestSharedToolFiles`). Edytor, który
  uruchamia programy przez pakiet `program`, dostaje go razem z nim.
- [P] Język slogic się nie zmienia: treść notatki od programu (`[Note].text`) jest źródłem markdown albo diagramu
  tak jak w sform.
- Przykład: `examples/issues` (lista, grupa „Obieg zgłoszenia”).

#### 175

Poprawki po przeglądzie kodu z 2026-12-24 (sesja PGX; każde zgłoszenie odtworzone testem przed poprawką). Te
z nich, które zmieniają zachowanie języka albo maszyny, a nie tylko usuwają pomyłkę, zapisujemy tutaj jako [P].

- **[P] `--` w `sql( … )` jest błędem `syntax.sql-comment`.** Komentarzy SQL w zapytaniu nie ma (pkt 25), ale
  dwa minusy były dotąd czytane jako odejmowanie liczby ujemnej, więc wklejone zapytanie z komentarzem dawało
  po cichu inne zapytanie. Komunikat podaje oba wyjścia: `//` dla komentarza i `- -` z odstępem dla odejmowania
  liczby ujemnej. Reszta wiersza wypada, żeby treść komentarza nie dała następnych błędów.
- **[P] Nieczytelna liczba z bazy zatrzymuje zdarzenie** błędem `run.database`: tekst w kolumnie liczbowej, ułamek
  w kolumnie `int` albo liczba większa, niż mieści maszyna, dawały dotąd po cichu 0 (albo obcięty ułamek).
  Liczba całkowita zapisana z zerowym ułamkiem (`3.00`) czyta się dalej jako całkowita. Dat to nie dotyczy:
  nieczytelna data zostaje pustą wartością, jak dotąd.
- Usunięcie wiersza siatki przechodzi tę samą kontrolę nadpisania co zapis (pkt 142 mówił o `save` i `delete`,
  a wiersze siatki ją pomijały); okno pamięta wiersz po własnej zmianie, więc drugi zapis albo usunięcie tego
  samego wiersza nie bierze jej za cudzą.
- Pętla po siatce idzie w kolejności pokazanej strony (była kolejność napisów kluczy: 1, 10, 11, 2).
- Alias z listy `select` użyty w `having` trafia do zapytania jako swoje wyrażenie, bo PostgreSQL nie zna tam
  aliasów (SQLite i MySQL je znały, więc program działał tylko na nich).
- Sprawdzanie programu (`check`), poprawki bez zmiany języka: zmienna okna czytana w zapytaniu siatki nie daje
  już fałszywego „declared twice”; zapytanie w nawiasie to dalej wiersze (`for $r in (sql(…))`); nieznane słowo
  po siatce (`[Siatka].Kolumna`) i po zmiennej, która wskazuje kontrolkę (`on change in [X] as $s`, `$s.colour`),
  jest błędem `name.unknown-property`; `sql(delete …)` użyte jako wartość liczy się jako zapis przed oknem
  (pkt 133). Zgłoszenie o porównywaniu zapytań (`sql(…) < sql(…)`) nie potwierdziło się: zapytanie o jednej
  kolumnie jest w wyrażeniu wartością, więc takie porównanie jest poprawne.
- Parser: bajt spoza UTF-8 jest zgłaszany także w napisie i w komentarzu, raz na plik, a poprawnie zapisany
  znak U+FFFD nie jest brany za taki bajt; instrukcja w `rules`, która już dała błąd, nie dostaje drugiego
  w tym samym miejscu; zbyt długi łańcuch nazw w wartości zapytania daje `syntax.too-deep`.
- **[P] Tekst szukany przez użytkownika jest dosłowny.** Filtr „zawiera” siatki i pole wyboru składały wzorzec
  `like` wprost z wpisanego tekstu, więc `%` i `_` rozszerzały szukanie („100%” znajdowało „1000X”). Maszyna
  poprzedza je teraz znakiem ucieczki `!` i pisze `LIKE … ESCAPE '!'` na każdym silniku; funkcja `like` dla
  SQLite (pkt 139) przyjmuje trzeci argument (`sqldb.LikeEscape`). `like` w zapytaniach programu się nie zmienia:
  tam wzorzec pisze autor.
- **[P] Okno na tabeli bez klucza głównego jest błędem sprawdzania** (`name.key-count`): rekord okna czyta się,
  zapisuje i usuwa po kluczu, a bez niego maszyna pisała polecenia bez warunku.
- Narzędzie: klucz maszyny powstaje w pliku tymczasowym i dopiero cały dostaje nazwę; schemat, który zmienił
  silnik między budowami, otwiera bazę od nowa (to drugie poprawione z czytania kodu, bez odtworzenia: wymaga
  serwera bazy i trybu `-watch`).
- Schemat i import: warunek `check` przyjmuje kolumnę o nazwie w cudzysłowie (`check ("Order" > 0)`); import
  czyta podwojony cudzysłów jako część nazwy; plik zmian dla MySQL czyta znak po ukośniku w tekście dosłownie.
- Nie potwierdziło się: podwójna wymiana identyfikatora sesji przy dwóch równoległych żądaniach
  (`Session.Changed` oddaje zmianę tylko raz, pod blokadą).
- **[U] Liczba dziesiętna idzie do MySQL i PostgreSQL jako tekst** (Michał, 2026-12-24: „zgoda, liczby dziesiętne
  jako tekst”). Maszyna liczy dokładnie (pkt 113), ale liczbę z ułamkiem wysyłała do bazy jako liczbę
  zmiennoprzecinkową, która gubi cyfry po kilkunastej (`1234567890.12345678` w `decimal(20,8)`). Serwer czyta
  liczbę z tekstu dokładnie; warunki zapytań działają jak dotąd (sprawdzone na MySQL 9.6 i PostgreSQL 19).
  SQLite zostaje bez zmian, bo i tak przechowuje takie liczby binarnie.
- **[U] `div` i `mod` biorą tylko liczby całkowite** (Michał, 2026-12-24: wariant „A”). Argument dziesiętny jest
  błędem typu, w kodzie i w `sql( … )`, ze wskazówką `round(…)`. Powód: ułamek każdy silnik zamieniał inaczej
  (`div(7.9, 2)` to 3 na SQLite i MySQL, 4 na PostgreSQL; `mod(7.9, 5)` to 2 na SQLite i 2.9 na pozostałych).
  Odrzucone: obcinanie ułamka na każdym silniku tak samo (dzieje się po cichu) i sam opis różnicy. Pole liczbowe
  formularza przechodzi sprawdzanie; czy jego wartość jest całkowita, sprawdza maszyna przy liczeniu.
- **[P] `cast(x as bool)` i `cast(x as date)` znaczą to samo na każdym silniku.** Prawda to każda liczba różna
  od zera: MySQL zawijał liczby ujemne (`CAST AS UNSIGNED`), SQLite oddawał liczbę zamiast 0 albo 1, a PostgreSQL
  odmawiał kolumnie `int` (`cannot cast type bigint to boolean`). Kolumna, która już jest `bool`, przechodzi bez
  zmiany. `cast(x as date)` na SQLite ucina godzinę (`DATE(x)`), jak na pozostałych silnikach.
- **[U] Dzielenie przez zero w zapytaniu daje wszędzie pustą wartość** (Michał, 2026-12-24: „tak”). Dotyczy `/`,
  `div` i `mod` w `sql( … )`. SQLite dawał ją zawsze; PostgreSQL przerywał całe zapytanie, a MySQL w trybie
  ścisłym przerywał zapis (`update … set X = A / B`, błąd 1365). Dzielnik idzie przez `NULLIF(…, 0)`. W samym
  skrypcie dzielenie przez zero dalej zatrzymuje zdarzenie (`run.divide-by-zero`).
- **[U] `date(rok, miesiąc, dzień)` z dniem, którego nie ma, zostaje znaną różnicą** (ta sama decyzja): w zapytaniu
  SQLite i MySQL dają pustą wartość, PostgreSQL przerywa zapytanie. Wyrównanie wymagałoby długiego warunku
  w każdym zapytaniu z tą funkcją, a to rzadka pomyłka autora. W skrypcie taka data jest błędem.
- **[P] Drobne poprawki z tego samego przeglądu.** `coalesce` z trzema i więcej wartościami sprawdza typy każdej
  (dotąd tylko dla dwóch, a wynik nie miał typu). Drugi wiersz `database …;` w `app.slogic` jest błędem
  `program.database` (dotąd drugi schemat po cichu zastępował pierwszy). Gdy baza nie poda klucza nowego wiersza,
  zdarzenie się zatrzymuje (`run.database`), bo wiersz zostałby „nowy” i następny zapis dopisałby go drugi raz.
  Tekst dodany do wartości, która nie jest tekstem, zatrzymuje zdarzenie zamiast ją zgubić. Nie zmienione:
  `detail … of` bez kontroli klucza obcego (maszyna tego zapisu jeszcze nie wykonuje, pkt 157; kontrola przyjdzie
  razem z nim).
- **[U] Jedno zapytanie zwraca najwyżej 100 000 wierszy** (Michał, 2026-12-24: „zgoda na stały limit 100 000
  wierszy, komunikat ma być jak każdy inny w kodzie”). Dłuższy wynik zatrzymuje zdarzenie błędem `run.limit`,
  a czytanie kończy się na limicie (`run.MaxRows`, `run.ErrTooManyRows`; pilnuje `sqldb`). Dotyczy zapytań
  skryptu i siatki szczegółów; siatka związana z tabelą czyta stronami. Odrzucone: limit ustawiany przez
  uruchamiającego (można dodać później) i brak limitu. Słownik tłumaczeń błędów uruchomienia to osobny pomysł.
- **[P] Poprawki po drugim przeglądzie PGX (2026-12-24).** (1) Liczba dziesiętna wysłana jako tekst porównywała
  się jak tekst tam, gdzie żadna strona nie była kolumną (`where $p > $q`: `'2.5' > '10.1'` na MySQL
  i PostgreSQL). Parametr z liczbą dziesiętną, który nie trafia wprost do kolumny, dostaje więc rzutowanie:
  `CAST(? AS DECIMAL(65,10))` na MySQL i `CAST($n AS NUMERIC)` na PostgreSQL (`sqltext.RenderExact`; maszyna
  pisze zapytanie drugi raz, gdy taki parametr wystąpi). (2) `cast(x as bool)` przyjmuje liczbę albo wartość
  logiczną; tekst jest błędem typu, bo każdy silnik czytał go inaczej. (3) Reguły typów `div`, `mod` i `cast`
  sprawdzane są w każdym miejscu zapytania (`where`, `having`, `on`, podzapytania, siatki), nie tylko na liście
  `select`. (4) Rzutowania z (1) nie dostaje wartość stojąca tam, gdzie zapytanie chce tekstu:
  argument `upper`, `lower`, `trim`, `replace`, `substring`, `length`, obie strony `like` i `||`. PostgreSQL
  nie ma `upper(numeric)`, a MySQL dopisałby do liczby zera (`2.5000000000`). (5) `coalesce` i `nullif`
  w zapytaniu wymagają wartości jednego typu, jak w skrypcie (dotąd `coalesce($liczba, 'x')` przechodziło
  sprawdzanie, a na PostgreSQL kończyło się błędem bazy). Skutek uboczny zapisu liczby tekstem:
  na MySQL kolumna tekstowa z `'123.45abc'` nie jest już równa liczbie `123.45`.
- **[U] Puste pole nowego wiersza oznacza wartość domyślną, w oknie rekordu i w siatce tak samo** (Michał,
  2026-12-24: wariant „A”). Okno rekordu zapisywało w kolumnie `text not null default 'x'` pusty tekst, więc
  wartość domyślna tekstu nigdy tam nie działała; siatka zostawiała kolumnę bazie. Teraz jedno miejsce pisze
  wstawienie dla obu (`insertText`): pusta wartość zostawia kolumnę bazie, a pusty tekst w kolumnie `not null`
  bez wartości domyślnej idzie jako `''`. Zmiana istniejącego rekordu jest bez zmian.

#### 176

**[U] slogic zostaje językiem ogólnego przeznaczenia: biblioteki go*go dołącza się na poziomie Go, przy budowie
`slrun`** (Michał, 2026-12-27: „Jestem za wariantem B: slogic jest językiem ogólnego przeznaczenia, a QMS jest
jednym z zastosowań - nie rozbudowujmy języka o specyfiki”). Biblioteka zgłasza funkcje z typami slogic w rejestrze,
a zastosowanie (np. QMS.Studio) buduje własny `slrun` z wybranym zestawem. Odrzucone: funkcje jednego zastosowania
wbudowane w język; odłożone: osobny proces z własnym protokołem. Składnia, typy i zaczepy to następne decyzje.

**[U] Program zapowiada bibliotekę w `app.slogic`, a woła ją jak plik wspólny** (Michał, 2026-12-27: „A”):
`library barcode;`, potem `barcode.qr(…)`. Zapowiedź mówi, czego program wymaga; `slrun` bez takiej biblioteki
odmawia startu. Biblioteka, której program nie zapowiedział, nie jest dla niego widoczna, więc dołożenie jej do
`slrun` nie zmienia istniejących programów. Zapowiedziana biblioteka o nazwie pliku programu to błąd sprawdzania.
To odstępstwo od zasady „dołącza się przez użycie nazwy”, bo biblioteki nie ma w katalogu programu. Odrzucone:
samo użycie nazwy (literówka i brak biblioteki wyglądają tak samo, nowa biblioteka może przesłonić plik programu)
i osobny znak `barcode::qr(…)` (nowy znak, a listę bibliotek trzeba zbierać z całego kodu).

**[U] Pliki i rysunki niesie jeden nowy typ `file`: nazwa i zawartość** (Michał, 2026-12-27: „A”). Obejmuje PDF, ZIP,
SVG i pliki od użytkownika, a odpowiada mu `Attachment` w sform (`<viewer>`, `<file>`, `<files>`). Typ jest ogólny
i przyda się też programom bez bibliotek. Rysunek pokazuje się jako obraz z osobnego adresu, nie jako kod
wklejony w stronę. Odrzucone: osobne `binary` i `svg` (każdy rodzaj wyniku mógłby żądać następnego typu, a `binary`
nie ma nazwy) i zawartość jako tekst (pomyłki nikt nie wykryje, a tekst SVG w stronie to droga do wstrzyknięcia
skryptu). Zapis pliku w kolumnie bazy to osobna decyzja.

**[U] Wersje bibliotek zapisuje `slogic build` w paczce, a nie autor w skrypcie** (Michał, 2026-12-27: „A”).
W `app.slogic` zostaje samo `library barcode;`. Paczka zawiera spis dokładnych wersji, z którymi ją zbudowano,
a `slrun` z inną wersją odmawia startu i podaje obie. Po wymianie biblioteki paczkę buduje się od nowa; w programie
objętym walidacją i tak trzeba go wtedy sprawdzić ponownie. Program uruchamiany bez paczki (praca nad kodem, Studio)
nie ma spisu, więc wersji się nie sprawdza. Odrzucone: najniższa wersja w skrypcie (pilnowana ręcznie, a nowsza może
działać inaczej bez ostrzeżenia) i brak wersji.

**[U] Własny `slrun` to krótki program w Go w repozytorium aplikacji, z listą bibliotek** (Michał, 2026-12-27: „A”).
Wywołuje uruchamianie programów slogic jako pakiet i podaje mu biblioteki; wersje przypina `go.mod` aplikacji.
Zwykły `slrun` to ten sam program z pustą listą. Aplikacja zależy tylko od podpisanych tagów, więc przed użyciem w QMS
goslogicgo potrzebuje pierwszego wydania. Odrzucone: polecenie `slogic dist` z własnym plikiem listy (nowe narzędzie
i format; można dodać później, bo pisałoby taki sam program) i jeden `slrun` ze wszystkimi bibliotekami (każdy
program niesie kod, którego nie używa, a walidacja obejmuje więcej, niż trzeba). Nazwy pakietów: [P]. (Kto pisze ten program,
zmienia następna decyzja: robi to narzędzie; ręczny zostaje możliwy.)

**[U] Nieudana funkcja biblioteki sama zatrzymuje zdarzenie** (Michał, 2026-12-27: „A”). Biblioteka mówi, który to
przypadek: złe dane, które użytkownik może poprawić, działają jak `fail` (komunikat w oknie), a awaria jak błąd programu
(dziennik, stały kod, miejsce w skrypcie). W obu zmiany w bazie są cofnięte. Gdy skrypt ma zdecydować sam, biblioteka daje osobną
funkcję sprawdzającą, np. `barcode.fits(…)`. Odrzucone: wynik razem z błędem (pominięte sprawdzenie oznacza pracę
dalej bez podpisu albo kodu) i `try`/`catch` (wyjątki świadomie pominięte).

**[U] Plik uruchamiający z bibliotekami kompiluje narzędzie, a Studio z niego korzysta** (Michał, 2026-12-27: „tak”).
Zwykły `slrun` zostaje bez zmian i program bez `library` pakuje się jak dotąd, bez kompilatora Go. Dla programu
z `library …;` narzędzie (wiersz poleceń albo Studio) samo tworzy krótki program w Go z listą bibliotek, uruchamia
`go build` i daje jeden plik pod nazwą wybraną dla projektu, np. `qms.exe`. Studio pyta ten plik o biblioteki i funkcje
(podpowiedzi, sprawdzanie) i przez niego uruchamia program, więc samo nie zawiera bibliotek żadnej aplikacji. Go
potrzebuje programista, już przy pisaniu programu z bibliotekami, a nie użytkownik. Skrypty i formularze leżą dalej
w katalogu obok pliku. Odrzucone: osobne Studio dla każdej aplikacji, biblioteka jako osobny program (wiele plików do
rozdania), wtyczki Go (nie działają na Windows) i WebAssembly (duża zależność spoza rodziny). Skąd
narzędzie bierze adres i wersję biblioteki, mówi następna decyzja.

**[U] Adres i wersja biblioteki stoją w wierszu `library` w `app.slogic`** (Michał, 2026-12-27: „tak idź w wersję B. Gdy będzie
coś przeszkadzać, zmienimy składnię”): `library barcode from "example.com/go/barcode" version "v1.0.0";` albo katalog,
`library qms from "../go/qms";`. Nazwę pliku daje `binary "qms";`. Zastępuje to decyzję, że wersji nie pisze się w skrypcie:
powodem odrzucenia było ręczne pilnowanie jej obok `go.mod`, a teraz narzędzie buduje wprost z tego wiersza. Spis
`libraries.txt` w paczce zostaje. Odrzucone: osobny `libraries.ini` (do jednego `app.slogic` pasuje zawsze jeden taki plik,
a nazwy w dwóch plikach mogą się rozjechać) i ręczny `go.mod` z programem w Go. Przyjęte przy budowie (2026-12-27):

- **[P]** Słowa `from`, `version` i `binary`; wiersz bez `from` zostaje dla `slrun` budowanego ręcznie, a program nie miesza obu.
- **[P]** Pakiet Go eksportuje zmienną `Library`.
- **[P]** Sumy modułów leżą w `go.sum` obok `app.slogic` i nie jadą w paczce.
- **[P]** Kompiluje tylko `slogic` (`compile`, `check`, `build`); zwykły `slrun`, także u użytkownika, nie.
- **[P]** Do pierwszego wydania goslogicgo i gosformgo narzędzie bierze źródła slogic z katalogu (`-source` albo
  `SLOGIC_SOURCE`); potem weźmie je z tagu.
- **[P]** Studio uruchamia program poleceniem `embed` skompilowanego pliku: adres i dziennik debugowania idą standardowym
  wyjściem jako JSON, a proces kończy się z końcem standardowego wejścia (działa też na Windows i po awarii Studio).

**[U] Cienkie warstwy nad bibliotekami go*go leżą w repozytorium slogic, jako osobny moduł `libraries/`** (Michał, 2026-12-28: „tak”).
Moduł go*go zostaje niezależny i nic nie wie o slogic; warstwa (dla kodów kreskowych ok. 200 wierszy) mówi, jakie funkcje widzi
program, z jakimi typami i komunikatami. Główny moduł slogic od warstw nie zależy, a do programu trafiają tylko te, które wymienia
`app.slogic`. Wystarcza `library barcode;`, bez adresu: `from` zostaje dla bibliotek własnych i obcych, np.
`library qms from "../go/qms";`. Pakiet pisany tylko dla slogic nie potrzebuje warstwy. Zastępuje to osobne repozytoria `slogic-*`
z 2026-12-27; `slogic-barcode` przeniesiono tutaj. Odrzucone: repozytorium na każdą bibliotekę (ta sama obudowa kilkanaście razy), jedno wspólne
`slogic-libraries` (to samo, tylko poza slogic), warstwa w repozytorium go*go (zmiana w slogic to tag w każdym z nich), zależności
w głównym module slogic i wbudowanie wszystkich bibliotek w `slrun` (każdy program niesie to, czego nie używa). Przyjęte przy budowie:

- **[U]** Adresy bibliotek własnych i obcych zostają w `app.slogic`, także w paczce dla klienta (Michał, 2026-12-28: „A”): zwykle to krótka
  ścieżka do katalogu. Odrzucone: usuwanie `from` z kopii w paczce (można dodać później bez zmiany języka) i osobny `libraries.ini`.
- **[P]** Biblioteka slogic nie ma w `app.slogic` wersji: jest ta, która należy do użytego slogic. Dokładną zapisuje paczka w `libraries.txt`.
- **[P]** Wszystkie warstwy mają wspólny numer wersji modułu `libraries`, z własnymi tagami (`libraries/v0.1.0`).
- **[P]** `from` przy nazwie biblioteki slogic wskazuje inną bibliotekę o tej nazwie.
- **[P]** Ustalenia przeniesione ze `slogic-barcode`: funkcja o nazwie rodzaju daje SVG ze zwykłym rozmiarem, a `svg` i `png` przyjmują
  rodzaj i rozmiar; zły tekst to komunikat dla użytkownika, a zły rodzaj albo rozmiar błąd programu; SVG ma białe tło, bo czarny kod
  na ciemnym oknie byłby nieczytelny; w wersji biblioteki jest też wersja gobarcodego. Kolory, poziom korekcji i podpis na rysunku
  dojdą z pierwszym programem, który ich potrzebuje.

Zbudowane 2026-12-27 (pakiet `library`, przykład `examples/labels`). Przyjęte przy budowie:

- **[P]** Funkcja biblioteki dostaje tylko swoje argumenty: nie widzi bazy, okna ani zalogowanej osoby.
- **[P]** Argumenty i wynik mają typy proste i `file`; wiersze i listy dojdą z pierwszą biblioteką, która ich potrzebuje.
- **[P]** Pusta wartość tam, gdzie funkcja jej nie przyjmuje, zatrzymuje zdarzenie z komunikatem, przy polu, gdy
  wartość pochodzi wprost z pola.
- **[P]** Typy slogic wynikają z sygnatury funkcji Go (wskaźnik to wartość, która może być pusta), więc opis nie może się
  rozminąć z kodem.
- **[P]** Zwykły `slogic` nie ma bibliotek, więc program z biblioteką sprawdza i pakuje `slrun` aplikacji: dostał
  polecenia `check` i `build`.
- **[P]** Spis wersji w paczce to `libraries.txt`. Wersję podaje biblioteka; `library.ModuleVersion` bierze ją z `go.mod`
  zbudowanego programu.
- **[P]** Zmienna z plikiem ma `.name` i `.size`; plik z biblioteki ma najwyżej 64 MiB; jedno wywołanie kosztuje 100 kroków.

**[U] Liczby dziesiętne liczy wspólny moduł `godecimalgo`** (Michał, 2026-12-27: „jeżeli to pomoże w spełnieniu DRY
oraz zmniejszy podatność na błędy to tak, wprowadź”). Typ dziesiętny znajdzie się w sygnaturach bibliotek, więc
musiał powstać przed rejestrem.

- `run.Decimal` jest tym samym typem co `decimal.Decimal`. Reguły slogic zostają w `run`: 10 miejsc po dzieleniu
  i połówka od zera (pkt 113), najwyżej 200 cyfr, wyniki bez końcowych zer.
- Powód poza DRY: slogic liczy do 200 cyfr, a pole sform mieściło 18–19, więc wynik `10000000000 / 7` zatrzymywał
  zdarzenie zamiast trafić do pola. Zniknęło 2026-12-27, gdy gosformgo przeszło na ten sam typ.

#### 177

**[U] Paczka z plikiem uruchamiającym ma `LICENSES.txt`** (Michał, 2026-12-28: „A”). W `slrun` są cudze moduły (sterowniki baz, Go,
czcionki), a ich licencje wymagają przekazania tekstu razem z programem. Plik leży obok `slrun`, a autor programu nie musi
o nim pamiętać. Odrzucone: teksty w samym `slrun` (odbiorca musi wiedzieć, jak je wywołać) i nic (każdy autor zbiera je sam).

- **[P]** Teksty zbiera kompilator w chwili budowania, z tych samych modułów, z których powstaje plik; listy pisanej ręcznie nie ma.
  Jeden plik obejmuje moduły dla wszystkich trzech systemów. `slogic build` kopiuje go z katalogu gotowego pliku; gdy go tam nie ma,
  mówi o tym i buduje dalej.

#### 178

**[U] Język programu zapisuje `app.slogic`: `language en;`** (Michał, 2026-12-29: „A”). Chodzi o teksty, których program sam nie pisze
(przyciski pytań, komunikaty biblioteki formularzy i maszyny), oraz o zapis liczb i dat. Język należy do programu, więc idzie razem
z nim do edytora, na próbę i do klienta. Odrzucone: opcja przy budowaniu paczki (trzeba o niej pamiętać za każdym razem, a edytor
musi trzymać własne ustawienie) i pozostawienie wyboru tylko przy uruchamianiu (program u klienta był zawsze po polsku).

**[U] Program bez tego wiersza jest po angielsku** (Michał, 2026-12-29: „B”). Zmiana zapadła przed pierwszym wydaniem, bo później
zepsułaby cudze programy. Odrzucone: polski jak dotąd (autor spoza Polski zobaczyłby polskie teksty) i wiersz obowiązkowy
(najmniejszy program potrzebowałby `app.slogic`).

- **[P]** Słowo bez cudzysłowu, bo pochodzi z zamkniętej listy, jak przy `runmode`. Lista to `en` i `pl`: języki, w których są teksty
  maszyny i biblioteki formularzy; inne słowo to błąd sprawdzenia `program.language`.
- **[P]** Flaga `-lang` (`slogic run`, `slrun embed`) i `Program.Lang` mają pierwszeństwo przed plikiem, jak `-runmode`.

#### 179

**[U] A row by its number is rejected by the check** (Michał, 2026-12-29: „ok” to variant A). Point 16 gives `[Lines][3]` as the way to
write an index, the check let it through, and the machine had no such reading, so the program stopped with `run.not-supported` only
when a user reached that line. In v0.1.0 the check answers `type.row-number` and points to `for $row in [Lines] { … }`. The way of
writing it stays reserved, so it can be added later without breaking programs. Rejected: building it now (it needs decisions on
counting from 0 or 1, a missing row and sorting, and no example uses it) and leaving it (the user meets the mistake, not the author).

#### 180

**[U] The check also rejects a grid filled from a variable and `detail … of [Grid]`** (Michał, 2026-12-29: „ok”), for the reason of
point 179: the machine runs neither, and the user met it first. The code is `grid.not-supported` ([P]). The way of writing both stays
in the language. This replaces the sentence of point 157 that the machine answers `run.not-supported` to `detail … of [Grid]`; the
second level of details is still put off.

#### 181

**[U] `.old` and `.changed` work in v0.1.0 for the fields of the window and the columns of its record; in rows of a grid the check
rejects them for now** (Michał, 2026-12-29: „A”). Point 57 decided both words, but the machine did not have them, and the example
`invoices` could not delete an invoice because of it. The value comes from the record as it was read or last saved, which the machine
already keeps to notice changes by others (point 142). Rejected: taking the words out of v0.1.0, and rows of grids at once (they are
saved in several ways, and can be added without breaking programs).

- **[P]** An empty text and no value are the same for `.changed`, because a field gives an empty text back as no value. A field without
  a column in the table of the window has no earlier value: `name.unknown-property`.
- **[P]** The rules are counted again after a record is read or saved, because `.old` changes then and no field says so.
- **[P]** The check also rejects the rest of what stopped only in a running program: a window over a query or a variable
  (`name.no-record`), rows of a grid without a source (`name.not-a-grid`), a loop over rows or controls kept in a variable, a value put
  into `@Table(key).Name` or `[Lookup].Name`, another record put in place of the record of the window (`type.mismatch`), and `.count` or
  `.value` of a plain value (`name.unknown-property`).
- **[P]** For a check box no value and false are the same in `.changed`, because the box shows them alike. A save writes back what the
  database had in every untouched column, as point 56 says; before, `NULL` became false and an empty text became `NULL`.
- **[P]** The name of the window stands only for the container of its controls (`[W].edit`, `[W].*`) and for the target of `fill`; as a
  value, with a property or in `fail` it is `type.mismatch`. A property no control of the form has is `name.unknown-property` also in
  `[Group].*`; one that only some controls have stops the event with `run.no-property`, because the check does not know which control
  the loop has reached.
- **[P]** The test `TestCheckAgreesWithMachine` holds this point: what the check accepts never stops with `run.internal` or
  `run.not-supported`. From it: a button, a group and a grid hold no value; `.isSet` of the record of the window is always true, also for
  a new record; a function cannot end the event of a window, so `close`, `delete`, `cancel` and an action whose `before` or `after`
  block closes the window are `type.close` there, as `login` is `type.logout`; a value put into a row that was not found is
  `run.no-record`.

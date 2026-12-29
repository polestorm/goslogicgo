# Specyfikacja języka slogic

Stan na 2026-12-20, wersja robocza. Dokument opisuje język taki, jaki jest po decyzjach z
[ADR 0001](adr/0001-scope-and-language.md): bez historii i bez wariantów odrzuconych. Liczba w nawiasie to punkt
ADR, z którego reguła pochodzi; jest odnośnikiem do tego punktu. Znak **(P)** oznacza propozycję, której
właściciel jeszcze nie potwierdził.
Pytania bez odpowiedzi są w [`adr/open-questions.md`](adr/open-questions.md), przegląd zapisu
w [`syntax.md`](syntax.md), a działające na papierze programy w [`../examples/`](../examples/).

Kompilatora jeszcze nie ma. Ta specyfikacja jest tym, z czego powstanie, i tym, czym będą sprawdzane jego testy ([13](adr/0001-scope-and-language.md#13)).

## 1. Do czego służy język

slogic to mały, ściśle typowany język do oprogramowania okien opisanych w plikach sform (`*.sform.xml`)
i połączenia ich z bazą danych ([1](adr/0001-scope-and-language.md#1), [2](adr/0001-scope-and-language.md#2)). Pracują w nim dwa silniki o różnych zadaniach ([92](adr/0001-scope-and-language.md#92)):

- **slogic** działa na danych okna: pola, wiersze siatek, zmienne;
- **baza** działa na wielu wierszach naraz, a jej pracę zapisuje się wewnątrz `sql( … )`.

Nawias `sql( … )` jest granicą między nimi widoczną na piśmie.

## 2. Program i pliki

| Plik | Zawartość |
|---|---|
| `app.slogic` | nazwa programu, jego baza i okno startowe: `program "Sklep" version "1.0";` ([145](adr/0001-scope-and-language.md#145)) `database "shop.sqlite.db" schema "schema.sql";` (program na serwerze: `database schema "schema.sql";`, [159](adr/0001-scope-and-language.md#159)) `start [MainWindow];` ([125](adr/0001-scope-and-language.md#125)) `language pl;` ([178](adr/0001-scope-and-language.md#178)) `runmode window;` ([147](adr/0001-scope-and-language.md#147)) `login [LoginWindow];` ([150](adr/0001-scope-and-language.md#150)) `library label;` albo `library label from "./label";` i `binary "etykiety";` ([176](adr/0001-scope-and-language.md#176)); potrzebny tylko wtedy, gdy ma co powiedzieć ([102](adr/0001-scope-and-language.md#102)) |
| `Nazwa.sform.xml` | wygląd okna (format sform); logiki w nim nie ma |
| `Nazwa.slogic` | logika okna `Nazwa`; zaczyna się instrukcją `form [Nazwa] …;` ([35](adr/0001-scope-and-language.md#35)) |
| `Nazwa.slogic` bez okna | plik wspólny: same funkcje ([83](adr/0001-scope-and-language.md#83), [84](adr/0001-scope-and-language.md#84)) |
| `schema.sql` | schemat bazy w zapisie neutralnym (rozdział 13) |

Okno i plik wspólny dołącza się przez samo użycie nazwy: `open [ProductForm];`, `Pricing.gross(…)`.
Wyjątkiem jest biblioteka w Go, którą nazywa `app.slogic` (rozdział 14).
Słów `uses`, `import`, `include` nie ma ([78](adr/0001-scope-and-language.md#78), [83](adr/0001-scope-and-language.md#83)). Plik odszukuje się bez względu na wielkość liter; dwa pliki
różniące się tylko nią to błąd ([67](adr/0001-scope-and-language.md#67)).

Kiedy `app.slogic` jest potrzebny ([102](adr/0001-scope-and-language.md#102)):

- `start [Nazwa];` jest obowiązkowe, gdy katalog ma więcej niż jeden plik `.sform.xml`. Przy jednym oknie to ono
  jest startowe. Kompilator nigdy nie wybiera okna sam.
- `database …;` jest obowiązkowe, gdy któryś plik używa `@` albo `sql( … )`.
- Program na SQLite nazywa w tym wierszu plik bazy. Program na MySQL albo PostgreSQL bazy w nim nie nazywa
  (`database schema "schema.sql";`): serwer, konto i bazę podaje plik `connection.ini` w katalogu programu.
  Plik należy do maszyny, nie do programu: nie wędruje ze skryptami. To samo podane w obu miejscach to błąd
  `program.connection` ([159](adr/0001-scope-and-language.md#159)).

  ```
  [connection]
  host = 127.0.0.1
  user = shop
  pass = tajne
  base = shop
  ```

  Pola: `host` (domyślnie 127.0.0.1), `port` (domyślnie zwykły port silnika), `user`, `pass`, `base` oraz
  nieobowiązkowe `engine`, które musi zgadzać się ze schematem. Hasło wpisuje się jawnie; przy pierwszym
  uruchomieniu program zastępuje je zapisem zaszyfrowanym kluczem maszyny (`pass = sealed:1:…`). Zmienna
  środowiska `SLOGIC_DATABASE_PASSWORD`, gdy jest ustawiona, ma pierwszeństwo przed plikiem.
- `runmode browser;`, `runmode window;` albo `runmode server;` mówi, jak program chce być pokazany po uruchomieniu:
  w karcie domyślnej przeglądarki, w oknie aplikacji bez pasków i kart (Edge albo Chrome; gdy żadnej nie ma, jak
  `browser`) albo wcale (program tylko słucha). Bez tego wiersza jest to `browser`. Flaga `-runmode` polecenia
  uruchamiającego ma pierwszeństwo ([147](adr/0001-scope-and-language.md#147)).
- `language pl;` albo `language en;` wybiera język tekstów, których program sam nie pisze (przyciski pytań, komunikaty
  o błędach), oraz zapis liczb i dat. Bez tego wiersza jest to `en`. Flaga `-lang` polecenia uruchamiającego ma
  pierwszeństwo ([178](adr/0001-scope-and-language.md#178)).
- `program "Nazwa" version "1.0";` jest nieobowiązkowe, najwyżej raz; `version` można pominąć. Oba teksty są
  stałe (bez `{…}`) i niepuste. Pasek aplikacji pokazuje je jako „Nazwa 1.0”; bez tego wiersza nazwą jest tytuł
  okna startowego ([145](adr/0001-scope-and-language.md#145)).

Najmniejszy program to dwa pliki: `Calculator.sform.xml` i `Calculator.slogic`.

Plik okna składa się z deklaracji (wiązania, zmienne okna, funkcje) i bloków (`rules`, `on`, `before`, `after`).
Polecenia stoją tylko w blokach i w funkcjach ([72](adr/0001-scope-and-language.md#72)).

## 3. Zapis ogólny

- Instrukcję kończy średnik; odstępy i podział na wiersze nie mają znaczenia ([15](adr/0001-scope-and-language.md#15)).
- Blok stoi w klamrach `{ … }`, także gdy ma jedną instrukcję ([23](adr/0001-scope-and-language.md#23)).
- Komentarze: `// do końca wiersza` i `/* blokowy */`, także wewnątrz `sql( … )`. Komentarzy SQL (`--`, `#`)
  nie ma ([25](adr/0001-scope-and-language.md#25)).
- **Wielkość liter** ([67](adr/0001-scope-and-language.md#67)): słowa języka pisze się dowolnie (standard: małe litery). Nazwy odnajduje się bez
  względu na wielkość liter, ale pisownia inna niż w deklaracji daje ostrzeżenie. Do bazy i do sform trafia
  zawsze pisownia z deklaracji. `$total` i `$Total` to jedna zmienna.
- Gdy trzeba wybrać, zrozumiałość ma pierwszeństwo przed zwięzłością ([66](adr/0001-scope-and-language.md#66)).
- Wcięcie to dwie spacje na poziom, tak jak w plikach `*.sform.xml`. To zwyczaj przykładów i edytora, kompilator
  go nie sprawdza ([151](adr/0001-scope-and-language.md#151)).
- Kolejność w skrypcie okna ([152](adr/0001-scope-and-language.md#152)): deklaracje (`form`, `grid`, `detail`), potem reguły jednym blokiem
  (`rules`, pod nim `rules in [Siatka]`), potem zdarzenia okna w kolejności życia rekordu (`on create`, `on show`,
  `after new`, `before save`, `after save`, `before delete`, `after delete`), potem zdarzenia
  kontrolek, kontrolka po kontrolce w kolejności z formularza, na końcu funkcje. To też zwyczaj: kompilator
  kolejności nie sprawdza.

## 4. Nazwy: trzy źródła, trzy znaki

| Zapis | Skąd | Przykłady |
|---|---|---|
| `[x]` | plik sform: okno, kontrolka, siatka ([16](adr/0001-scope-and-language.md#16), [49](adr/0001-scope-and-language.md#49)) | `[Price]`, `[Lines]`, `[OrderForm]` |
| `@x` | baza: tabela ([42](adr/0001-scope-and-language.md#42)) | `@Orders`, `@Products($id)` |
| `$x` | skrypt: zmienna, parametr, nazwa nadana przez `as` ([93](adr/0001-scope-and-language.md#93), [101](adr/0001-scope-and-language.md#101)) | `$total`, `$row`, `$record` |

Gołe nazwy to kod, nie dane: słowa języka, funkcje (`today()`, `gross(…)`, `Pricing.gross(…)`) oraz, wewnątrz
`sql( … )`, tabele i kolumny.

**Nazwę nadaje `as`** ([101](adr/0001-scope-and-language.md#101)): rekordowi okna (`form [X] for @T as $record;`), wierszowi siatki albo nadawcy
zdarzenia w nagłówku bloku (`on change in [Lines] as $row { … }`), nowemu rekordowi (`new [X] as $inv { … }`).
Nawias okrągły zawiera zawsze wartości: argumenty funkcji, klucz w `open [X](…)` i w `@T(…)`.

Po kropce nazwę pisze się bez znaku: `$row.Price`, `[Lines].count`. Gdy kolumna nazywa się jak słowo języka,
słowo wygrywa, a kolumnę zapisuje się ze znakiem pochodzenia: `$row.@count` (baza), `$row.[count]`
(formularz) ([65](adr/0001-scope-and-language.md#65)).

`[` w miejscu wartości zaczyna nazwę z formularza; `[` po wartości to indeks ([16](adr/0001-scope-and-language.md#16)).
Wiersza siatki nie bierze się po numerze: `[Lines][3]` to błąd sprawdzenia `type.row-number`, a wiersze daje pętla
`for $row in [Lines] { … }` albo zdarzenie ([179](adr/0001-scope-and-language.md#179)).

## 5. Typy i wartości

Typy proste ([62](adr/0001-scope-and-language.md#62)): `text`, `int`, `decimal`, `bool`, `date`, `datetime`, `file` ([176](adr/0001-scope-and-language.md#176)). Typu zmiennoprzecinkowego nie ma;
`decimal` jest dokładny. Do tego wiersz i lista wierszy ([7](adr/0001-scope-and-language.md#7)). Typ wiersza tabeli zapisuje się jej nazwą, `$c: @Customers`, i przyjmuje
rekord okna, wiersz siatki związanej z tą tabelą oraz wiersz z bazy ([105](adr/0001-scope-and-language.md#105)); wiersz z `sql( … )` nazwy typu nie ma.
Własnych typów autor nie deklaruje.

Typy są ścisłe ([3](adr/0001-scope-and-language.md#3)): nie ma cichych zamian między tekstem a liczbą. `int` użyty obok `decimal` staje się
`decimal`; w drugą stronę trzeba napisać `round(…)` ([111](adr/0001-scope-and-language.md#111)). Wartość dziesiętna
trafiająca do pola albo kolumny jest zaokrąglana do jego liczby miejsc, połówka od zera ([114](adr/0001-scope-and-language.md#114)):
po `sql(insert into Prices (Price) values (10 / 3));` w kolumnie `decimal(12,2)` jest 3.33 na każdym silniku.
Pole
z dwoma miejscami po `[Kwota] = 10 / 3;` oddaje skryptowi i regułom 3.33, czyli to, co widzi użytkownik. Zmienna trzyma
pełną dokładność, a pole bez liczby miejsc w pliku formularza wszystkie cyfry. Typy pól i kolumn kompilator bierze z pliku formularza i ze schematu bazy ([5](adr/0001-scope-and-language.md#5)).

**Plik** (`file`) to nazwa i zawartość: dokument albo obraz. Oddaje go pole `<file>` i funkcja biblioteki, a przyjmuje
pole `<file>`, podgląd `<viewer>` i funkcja biblioteki. Zmienna z plikiem ma `$plik.name`, `$plik.size` (w bajtach),
`.isSet` i `.isEmpty`; dwa pliki są równe, gdy mają tę samą nazwę i zawartość. Plik nie wchodzi do tekstu ani do
zapytania. Po polu formularza `.name` znaczy nazwę kontrolki, więc plik trzeba najpierw wziąć do zmiennej.

### Pusta wartość

Każda wartość może być pusta; zapis: `null`. Reguła ([68](adr/0001-scope-and-language.md#68)): **puste jest równe tylko pustemu, nie jest ani
większe, ani mniejsze od niczego, a rachunek z pustym daje puste.**

- `==` i `!=` zawsze dają prawdę albo fałsz: `puste == puste` to prawda.
- `<`, `>`, `<=`, `>=` z pustą wartością dają fałsz.
- `puste + 1` to puste.
- Pusta wartość logiczna użyta jako warunek liczy się jak fałsz, więc `not puste` to prawda ([115](adr/0001-scope-and-language.md#115)).

**Tekst** ([55](adr/0001-scope-and-language.md#55)): jest jeden pusty tekst. `NULL` i `''` z bazy są tym samym, a w łączeniu pusty tekst zachowuje
się jak pusty napis.

Pustość sprawdza się kropką ([54](adr/0001-scope-and-language.md#54)): `.isEmpty` i `.isSet` (`isSet` to `not isEmpty`). Wartość zastępczą daje
`$a ?? $b`. Wewnątrz `sql( … )` obowiązują reguły SQL (rozdział 12).

## 6. Zmienne

```
let $count = 0;                  // int
let $total = 0.00;               // decimal
let $limit: decimal = null;      // pusta, z jawnym typem
```

- `let` wprowadza zmienną; jedna zmienna na `let` ([61](adr/0001-scope-and-language.md#61)).
- Wartość początkowa jest zawsze wymagana; typ wynika z niej i jest ustalany raz ([61](adr/0001-scope-and-language.md#61)).
- Zmienną można zmieniać: `$total = $total + 1;`. Drugie `let` tej samej nazwy w tym samym zasięgu to błąd.
- Zmienna w bloku żyje do końca bloku. **Zmienna okna** to `let` na górze pliku, poza blokami: żyje od otwarcia
  do zamknięcia okna, każde otwarte okno ma własną, a reguły mogą ją czytać ([80](adr/0001-scope-and-language.md#80)).

## 7. Wyrażenia

| Rodzaj | Zapis |
|---|---|
| Rachunek | `+`, `-`, `*`, `/` |
| Porównanie | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| Logika | `and`, `or`, `not` ([60](adr/0001-scope-and-language.md#60)) |
| Wartość zastępcza | `$a ?? $b` |
| Wyrażenie warunkowe | `if $a { $x } else { $y }`; `else` obowiązkowe, obie gałęzie tego samego typu ([59](adr/0001-scope-and-language.md#59)) |
| Wstawka w napisie | `"Klient ma {$used} faktur"`; w klamrach dowolne wyrażenie ([97](adr/0001-scope-and-language.md#97)) |
| Wywołanie funkcji | `today()`, `gross($net, $rate)`, `Pricing.gross($net, $rate)` |
| Wiersz o kluczu | `@Products($id).Price` (rozdział 12) |
| Zapytanie | `sql(select …)` (rozdział 12) |
| Otwarcie okna z wynikiem | `new [CustomerForm]` (rozdział 9) |

Warunek musi być wartością logiczną: liczba, data ani napis nie stoją same w `if` ([54](adr/0001-scope-and-language.md#54)). Przypisanie nie jest
wyrażeniem.

Właściwości pola i kolumny:

| Zapis | Znaczenie |
|---|---|
| `.isEmpty`, `.isSet` | pustość ([54](adr/0001-scope-and-language.md#54)) |
| `.old` | wartość ostatnio wczytana z bazy albo ostatnio w niej zapisana; w nowym rekordzie pusta; działa na polu rekordu okna i na jego kolumnie (`$rekord.Cena.old`), jeszcze nie w wierszach siatek ([57](adr/0001-scope-and-language.md#57), [181](adr/0001-scope-and-language.md#181)) |
| `.changed` | to samo co `x != x.old`; zmiana z a na b i z powrotem na a nie jest zmianą, a pusty tekst i brak wartości to to samo; działa tam, gdzie `.old` ([57](adr/0001-scope-and-language.md#57)) |
| atrybuty sform | `.visible`, `.readonly`, `.enabled`, `.caption`, `.editable` i pozostałe z pliku formularza ([50](adr/0001-scope-and-language.md#50)) |
| `[Siatka].count` | liczba wierszy siatki |

Goła nazwa po kropce równa któremuś z tych słów to zawsze słowo języka. Kolumnę, która nazywa się tak samo,
pisze się w cudzysłowie: `$row."Count"`, `[CustomerId]."Value"` ([131](adr/0001-scope-and-language.md#131)).

## 8. Instrukcje

```
[Price] = 0.00;                              // przypisanie
if $a > $b { … } else { … }                  // warunek
for $row in [Lines] { … }                    // pętla po wierszach
for $e in [Inputs].number { … }              // pętla po kontrolkach kontenera, według rodzaju ([107](adr/0001-scope-and-language.md#107))
while $a > $b { … }                          // pętla z warunkiem
return $net * 2;                             // wynik funkcji
fail "Komunikat";                            // zatrzymanie z komunikatem
fail [Price], "Komunikat przy polu";         // zatrzymanie z komunikatem przy polu
log "cena = {$row.Price}";                   // wpis do dziennika debugowania ([161](adr/0001-scope-and-language.md#161))
```

`fail` zatrzymuje bieżące uruchomienie i cofa wszystko, co zmieniło ono w bazie ([72](adr/0001-scope-and-language.md#72)). `log` zapisuje wiersz w dzienniku debugowania (kontrolka `<debug>`, karta dziennika w edytorze) razem z plikiem
i wierszem instrukcji; przy uruchomieniu bez debugowania niczego nie pokazuje, więc może zostać w kodzie. Stoi
w blokach i funkcjach, nie w `rules`. Pozostałe instrukcje
opisują rozdziały 9–12: `open`, `close`, `fill`, `sql( … )` jako polecenie oraz czynności na danych.

## 9. Okno i jego dane

### Wiązania

Wiązanie ma jeden kształt: rzecz z ekranu, `for`, dane ([48](adr/0001-scope-and-language.md#48), [69](adr/0001-scope-and-language.md#69)).

```
form   [OrderForm] for @Orders;              // okno pokazuje jeden rekord tabeli
detail [Lines]     for @OrderLines;          // siatka: wiersze należące do rekordu okna
grid   [Products]  for @Products;            // siatka: cała tabela
grid   [Products]  for sql(select … );       // siatka: wynik zapytania
form   [Calculator];                         // okno bez związku z bazą (79)
```

- Pole formularza łączy się z kolumną tylko wtedy, gdy nazywa się tak samo; inną nazwę daje `as` w zapytaniu ([73](adr/0001-scope-and-language.md#73)).
- Siatka ze zmiennej (`grid [X] for $rows;`) i `detail … of [Siatka]` jeszcze nie działają; sprawdzenie odrzuca je kodem
  `grid.not-supported` ([180](adr/0001-scope-and-language.md#180)).
- Powiązanie `detail` z rekordem okna kompilator bierze z klucza obcego w schemacie ([48](adr/0001-scope-and-language.md#48)).
- Listę pola wyboru (`<lookup>`) daje klucz obcy ze schematu. Pole bez klucza obcego podaje tabelę w pliku
  formularza: `source="Warehouses"`; sprzeczność między jednym a drugim to błąd ([117](adr/0001-scope-and-language.md#117)).
- Siatka dopisuje do zapytania sortowanie, filtry kolumn i stronę. Zapytanie wiązania przelicza się samo, gdy
  zmieni się pole, którego używa; polecenia odświeżenia nie ma ([118](adr/0001-scope-and-language.md#118)).
- Siatka z zapytaniem jest edytowalna, gdy zapytanie czyta jedną tabelę i zwraca jej klucz główny; zapytanie ze
  złączeniem daje siatkę tylko do odczytu, a `editable` na niej to błąd ([119](adr/0001-scope-and-language.md#119)).

### Nazwa rekordu

```
form [CustomerForm] for @Customers as $record;
```

`as $record` nadaje nazwę rekordowi tabeli `@Customers`, który okno pokazuje ([96](adr/0001-scope-and-language.md#96), [101](adr/0001-scope-and-language.md#101)), jak `as` nadaje nazwę
tabeli w SQL. Jest nieobowiązkowe. `$record.Name` i `[Name]` to ta sama wartość; `$record` sięga także do kolumn,
których nie ma na formularzu (`$record.Id`). Druga droga do takiej kolumny to pole niewidoczne w pliku
formularza (`<number name="Id" visible="false"/>`) i zwykłe `[Id]`.

### Otwieranie i zamykanie

```
open [ProductForm]($row.Id);                 // istniejący rekord: w nawiasie klucz
open [ProductForm]($row.Id) readonly;        // tylko do odczytu
open [CategoriesWindow];                     // okno bez wskazania rekordu
new  [ProductForm];                          // nowy rekord
new  [InvoiceForm] as $inv {                 // nowy rekord z wartościami początkowymi
  $inv.CustomerId = $record.Id;
}
open [SalesReport] as $r {                   // okno z wartościami od otwierającego
  $r.From = $start;
  $r.To   = $end;
}
open [CustomerReport]($id) as $r { $r.From = $start; }   // klucz w nawiasie, reszta w bloku
let $id = new [CustomerForm];                // okno jako wyrażenie: czeka na zamknięcie i oddaje wynik
close;                                       // zamknięcie bez wyniku
close $record.Id;                            // zamknięcie z wynikiem
```

- `open` otwiera istniejący rekord albo okno bez rekordu; nawias zawiera klucz. `new` otwiera okno na nowym
  rekordzie ([63](adr/0001-scope-and-language.md#63), [101](adr/0001-scope-and-language.md#101)).
- `new [X] as $nazwa { … }` nazywa powstający rekord na czas bloku. Blok ustawia jego kolumny po `after new`
  otwieranego okna, a przed pokazaniem okna. Do bazy zapisuje je dopiero `save` w tym oknie ([101](adr/0001-scope-and-language.md#101)).
- Kolejność przy otwieraniu, dla `open` i `new`: rekord (wczytany albo nowy z `after new`), blok otwierającego,
  `on show`, okno na ekranie ([129](adr/0001-scope-and-language.md#129)).
- Nawias po nazwie okna zawiera wyłącznie klucz rekordu; przy kluczu złożonym wartości idą w kolejności kolumn
  klucza ze schematu, tak samo jak w `@Counters("FV", 2026)` ([103](adr/0001-scope-and-language.md#103)). Okno bez bazy nie ma nawiasu.
- Parametrów okna nie ma. Wartości dla otwieranego okna podaje blok `as $nazwa { … }`, po `open` tak samo jak
  po `new`: `$nazwa.Pole` to pole tego okna, a blok wykonuje się przed jego pokazaniem. Po klamrze zamykającej
  średnik nie jest potrzebny ([104](adr/0001-scope-and-language.md#104)).
- `new;` bez nazwy okna zaczyna nowy rekord w bieżącym oknie ([36](adr/0001-scope-and-language.md#36)).
- `readonly` blokuje pola i czynności zmieniające dane, bez żadnego wiersza w skrypcie okna ([63](adr/0001-scope-and-language.md#63)).
- Zamknięcie bez wartości (krzyżyk, Anuluj, samo `close;`) daje wynik pusty ([76](adr/0001-scope-and-language.md#76)).
- Wszystkie `close wartość;` okna oddają ten sam typ; z niego wynika typ wyniku okna ([116](adr/0001-scope-and-language.md#116)).

### Pytanie i komunikat

Dwa okna modalne o wspólnym wyglądzie i wspólnych opcjach: `ask` pyta i daje odpowiedź, `message` informuje
([162](adr/0001-scope-and-language.md#162)).

```
if ask "Usunąć fakturę {[Number]}?" { delete; }           // „Tak” / „Nie”
let $ok = ask "Zamknąć miesiąc?" answers okcancel;         // „OK” / „Anuluj”
if ask "Usunąć tabelę?" yes "Usuń" no "Anuluj" skip { … }  // własne teksty i „Nie pokazuj więcej”
if ask warning "Termin minął. Zapisać?" title "Termin" { save; }   // rodzaj i tytuł okna
let $a = ask "Zapisać zmiany?" answers yesnocancel;        // trzy odpowiedzi: prawda, fałsz albo puste

message "Zapisano {$count} pozycji";                       // informacja z przyciskiem OK
message warning "Stan poniżej minimum" title "Magazyn";    // rodzaj i tytuł
message error "Nie udało się wysłać" ok "Rozumiem" skip;   // własny tekst przycisku i „Nie pokazuj więcej”
```

- Rodzaj okna stoi przed tekstem: `info`, `warning`, `error` albo `question`. Bez niego `message` to `info`,
  a `ask` to `question`. Rodzaj wybiera ikonę i kolor z bieżącego tematu.
- `title "…"` daje tytuł okna; bez niego tytułem jest nazwa programu.
- `message` jest instrukcją bez wyniku. Blok nie czeka na użytkownika: okno pokazuje się po zakończeniu
  zdarzenia, gdy dane są już zapisane, w kolejności instrukcji. Dlatego wolno je napisać po `save`, a po `fail`
  albo błędzie żaden komunikat zdarzenia się nie pokazuje. Opcje: `title`, `ok "…"` (tekst przycisku), `skip`.
- Napis, który nie zatrzymuje pracy, nie ma własnej instrukcji: program wpisuje go do pola paska stanu okna,
  `[Info].text = "Zapisano kartę {[Title]}"; [Info].tone = "success";`, gdy formularz ma `<status><cell
  name="Info" var="text tone"/></status>`. Napis zostaje, dopóki program go nie zmieni
  ([167](adr/0001-scope-and-language.md#167)).
- Pytanie z trzema odpowiedziami (`answers yesnocancel` albo własny tekst `cancel "…"`) daje wartość pustą, gdy
  użytkownik anuluje: `if $a.isEmpty { return; }`. Esc w pytaniu z dwiema odpowiedziami to odmowa, z trzema
  anulowanie, a w komunikacie to samo co OK.
- `message` nie jest słowem zastrzeżonym: instrukcję poznaje się po tekście, który po nim stoi.

- `ask` jest wyrażeniem: prawda przy zgodzie, fałsz przy odmowie. Odmowa jest przyciskiem domyślnym, więc Enter
  nie potwierdza ([146](adr/0001-scope-and-language.md#146)).
- Opcje stoją po pytaniu w dowolnej kolejności, każda najwyżej raz: `answers yesno` (domyślnie) albo
  `answers okcancel`, `yes "…"` i `no "…"` z własnym tekstem odpowiedzi, `skip`. To te same opcje, które ma
  atrybut `confirm` w pliku formularza, i to samo okno.
- Pytanie i teksty odpowiedzi są tekstami w cudzysłowie, ze wstawkami `{…}`.
- `skip` dodaje pole „Nie pokazuj więcej tego komunikatu”. Pole pamięta tylko zgodę; pytanie, na które
  użytkownik zgodził się na stałe, nie pada i daje prawdę. Zgoda dotyczy pytania w tym oknie, a nie wartości
  wstawionych w jego tekst. Pytania przywraca czynność `type="askagain"` w formularzu.
- Pytanie pada przed zmianą danych: `ask` po zmianie danych w tym samym bloku jest błędem, tak jak czekanie na
  okno ([133](adr/0001-scope-and-language.md#133)). Reguła nie pyta ([52](adr/0001-scope-and-language.md#52)).
- Samo `ask "…";` bez użycia odpowiedzi jest błędem.

### Zalogowana osoba

```
login [LoginWindow];                      // app.slogic: okno logowania

login $user.Id as $user.FullName;         // skrypt: ta osoba jest zalogowana
logout;                                   // nikt nie jest zalogowany
let $id = user.id;                        // klucz podany w login
[Hello] = "Witaj, {user.name}";
if user.isEmpty { … }                     // także user.isSet
```

- Hasło sprawdza skrypt, w swojej tabeli i po swojemu (`passwordVerify`); `login klucz as nazwa;` mówi programowi,
  kto jest zalogowany. Klucz to `int` albo `text`, zawsze tego samego typu, i ten typ ma `user.id`; nazwę widać
  na pasku aplikacji ([150](adr/0001-scope-and-language.md#150)).
- `login` i `logout` kończą blok i stoją tylko w zdarzeniu okna, nie w funkcji. Zmiany danych z bloku zapisują się
  przed nimi. Potem okna tej przeglądarki zamykają się, a program zaczyna od początku: po `login` od okna
  startowego, po `logout` od okna logowania.
- `login [Okno];` w `app.slogic` chroni program: bez zalogowanej osoby każde inne okno, także wpisane z adresu,
  prowadzi do okna logowania. Okno logowania nie jest oknem startowym. Bez tego wiersza okna są dostępne dla
  każdego, a `login` tylko nazywa osobę.
- Osoba jest zalogowana w jednej przeglądarce; ta sama osoba w drugiej loguje się osobno. Ustawienia użytkownika
  (pkt 148) idą za osobą.
- Wewnątrz `sql( … )` nazwa z kropką jest kolumną, więc klucz osoby podaje się przez zmienną: `let $id = user.id;`.

## 10. Zdarzenia i czynności

### Zdarzenia

```
on click in [Calculate] { … }                // zdarzenie kontrolki
on open in [Products] as $row { … }           // zdarzenie siatki dostaje wiersz
on change in [Lines] as $row { … }
on show { … }                                // bez „in”: zdarzenie okna
```

- Zdarzeń nie deklaruje się w pliku sform; obsługa wskazuje kontrolkę po nazwie ([38](adr/0001-scope-and-language.md#38), [64](adr/0001-scope-and-language.md#64)).
- Listę zdarzeń każdego rodzaju kontrolki daje słownik sform ([51](adr/0001-scope-and-language.md#51)). Kompilator sprawdza, że kontrolka istnieje
  i zgłasza takie zdarzenie.
- **Zdarzenia zgłasza tylko interfejs.** Przypisanie z kodu (`[CustomerId] = $id;`) nie uruchamia `on change` ([94](adr/0001-scope-and-language.md#94)).

**Kontener** ([81](adr/0001-scope-and-language.md#81), [82](adr/0001-scope-and-language.md#82)): `on click in [Digits].* as $b { … }` obsługuje wszystkie kontrolki wewnątrz `[Digits]`,
na dowolnej głębokości, które to zdarzenie zgłaszają; sam kontener do nich nie należy. `$b` to kontrolka, która
zgłosiła zdarzenie. Dostępne są właściwości wspólne wszystkim złapanym kontrolkom (`$b.caption`, `$b.name`)
i porównanie `$b == [Clear]`.

Zamiast gwiazdki może stać rodzaj kontrolki, czyli nazwa elementu sform ([100](adr/0001-scope-and-language.md#100)):
`on click in [Digits].button as $b { … }`. Wszystkie złapane kontrolki są wtedy jednego rodzaju. Jest to
potrzebne, bo `click`, `enter`, `exit` i `hover` zgłasza większość kontrolek ([99](adr/0001-scope-and-language.md#99)), więc `[Digits].*` z `click`
łapie także pola. Kontenery zgłaszają tylko `enter` i `exit`.

### Czynności na danych

Czynności są słowami języka ([36](adr/0001-scope-and-language.md#36)): `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last`. Uruchamia
je kod albo przycisk z atrybutem `type` w pliku formularza (`<button type="save"/>`) ([37](adr/0001-scope-and-language.md#37)).

```
before save { … }                            // przed czynnością; fail ją zatrzymuje
after save  { close; }                       // po udanej czynności
before delete in [Lines] as $row { … }        // czynność siatki dostaje wiersz
```

- Czynność ma `before` i `after`; zdarzenie ma tylko `on` ([41](adr/0001-scope-and-language.md#41)).
- Przechwycenie dotyczy czynności, nie przycisku: nie ma znaczenia, co ją uruchomiło ([36](adr/0001-scope-and-language.md#36)).
- `save` rusza tylko przy poprawnym formularzu, więc w `before save` pole `required` jest niepuste ([37](adr/0001-scope-and-language.md#37)).
- `save` zapisuje tylko kolumny, których wartość różni się od wczytanej ([56](adr/0001-scope-and-language.md#56)). Pole opróżnione trafia do bazy
  jako `NULL`, gdy kolumna pozwala, inaczej jako `''`.
- Wiersze siatki `detail` czekają w oknie do `save`: `save` zapisuje rekord, potem wiersze z jego kluczem, w jednej
  transakcji, a „Anuluj” je porzuca. Siatka związana wprost z tabelą (`grid … for @Tabela`) zapisuje wiersz od razu
  przy jego zatwierdzeniu ([46](adr/0001-scope-and-language.md#46), [144](adr/0001-scope-and-language.md#144)).
- `save` nie zamyka okna.
- `first`, `prior`, `next` i `last` przechodzą do innego rekordu tabeli okna w kolejności klucza głównego
  ([154](adr/0001-scope-and-language.md#154)). Na końcu tabeli okno zostaje na swoim rekordzie. Okno z niezapisanymi zmianami odmawia przejścia:
  najpierw `save` albo anulowanie. Słowo `autosave` na końcu deklaracji (`form [X] for @T as $r autosave;`)
  zmienia odmowę w zapis: przejście wykonuje najpierw zwykły `save` ([156](adr/0001-scope-and-language.md#156)). `before next { … }` może przejście zatrzymać, `after next { … }` widzi już
  nowy rekord.

## 11. Reguły

```
rules {
  [Rate].visible   = [Currency] != "PLN";
  [DueDate]        = addDays([IssueDate], [PayDays]);
  [Lines].editable = [PaidDate].isEmpty;
}

rules in [Lines] as $row {
  $row."Value" = $row.Quantity * $row.Price;
}
```

Reguła nie jest poleceniem wykonywanym raz, tylko stwierdzeniem obowiązującym zawsze ([52](adr/0001-scope-and-language.md#52)). Program przelicza ją
po otwarciu okna, po każdym zdarzeniu i czynności oraz przy odczycie.

- Reguły stoją tylko w bloku `rules`; w środku wolno tylko przypisania. Kolejność wierszy nie ma znaczenia,
  bloków może być kilka ([52](adr/0001-scope-and-language.md#52)).
- Reguła jest samym wyrażeniem: nie zapisuje, nie pyta, nie zgłasza błędu i **nie zawiera zapytania do bazy** ([52](adr/0001-scope-and-language.md#52)).
- Reguła może ustalać atrybut kontrolki albo wartość pola; pole z regułą na wartości musi być tylko do odczytu ([58](adr/0001-scope-and-language.md#58)).
- `rules in [Siatka] as $row` to reguła dla każdego wiersza; tak powstaje kolumna liczona ([77](adr/0001-scope-and-language.md#77)).
- Reguła może czytać pola okna i zmienne okna ([77](adr/0001-scope-and-language.md#77), [80](adr/0001-scope-and-language.md#80)).
- Właściwość z regułą nie przyjmuje polecenia. Dwie reguły dla jednej właściwości i reguły zależne w kółko to
  błędy kompilacji ([58](adr/0001-scope-and-language.md#58)).

**Atrybuty i `var`** ([50](adr/0001-scope-and-language.md#50), [51](adr/0001-scope-and-language.md#51)): skrypt, regułą albo poleceniem, może zmieniać tylko te atrybuty, które plik
formularza wymienia w `var` (`<number name="Rate" var="visible"/>`, `var="all"`). Reszta zapisana w pliku jest
stała. Odczyt działa zawsze.

## 12. Baza

### Zapytanie

```
let $used  = sql(select count(*) from Invoices where CustomerId = $id);   // wartość
for $r in sql(select Id, Name from Customers where City = [City]) { … }   // wiersze
sql(update Orders set Status = 'closed' where OrderDate < [Until]);       // zmiana danych
```

- Zapytanie nie jest napisem: kompilator czyta je własnym parserem, sprawdza nazwy i typy ze schematem
  i tłumaczy na zapis wybranego silnika ([19](adr/0001-scope-and-language.md#19), [24](adr/0001-scope-and-language.md#24)).
- Wartości ze skryptu stoją w zapytaniu wprost i stają się parametrami: `[Pole]`, `$zmienna`, `$row.Kolumna`.
  Goła nazwa w zapytaniu to zawsze tabela albo kolumna ([93](adr/0001-scope-and-language.md#93)). Wartości nie da się skleić z tekstem zapytania.
- `select` stoi tam, gdzie potrzebna jest wartość albo wiersze; nieużyty wynik to błąd. `insert`, `update`,
  `delete` stoją tylko jako osobna instrukcja w bloku ([70](adr/0001-scope-and-language.md#70)).
- Wewnątrz zapytania obowiązują reguły SQL, także dla pustości ([68](adr/0001-scope-and-language.md#68)).

**Zakres SQL** ([74](adr/0001-scope-and-language.md#74)). Wchodzi: `select` z listą kolumn, `as`, `distinct`; `inner join`, `left join`; `where`
z `and`, `or`, `not`, porównaniami, `like`, `in (…)`, `between`, `is null`; `group by`, `having`; `order by`,
`limit`; podzapytania w `where` i w liście kolumn; `insert … values`, `update … set … where`, `delete … where`;
`case when … then … else … end`; `||`. Nie wchodzi: `union`, `intersect`, `except`, `with`, funkcje okna,
`insert … select`, `right join`, `full join`, `replace`, polecenia zmieniające schemat. Konstrukcja spoza zakresu
to błąd kompilacji z jej nazwą.

`update` i `delete` bez `where` to błąd kompilacji; zmianę wszystkich wierszy zapisuje się wprost,
`delete from Log where true` ([109](adr/0001-scope-and-language.md#109)).

**Szczegóły zapisu** ([124](adr/0001-scope-and-language.md#124)):

- `join` bez słowa `inner` i `left outer join` są przyjmowane; tabele po `from` oddzielone przecinkiem nie.
- `!=` znaczy to samo co `<>`; `==` jest błędem z podpowiedzią.
- `select` może nie mieć `from` (`select 1`); `limit` nie ma `offset`, bo stronicowanie robi siatka.
- `insert` wstawia jeden wiersz i zawsze podaje listę kolumn: `insert into Log (Line) values ('x')`.
- `exists (select …)` i `count(distinct x)` są przyjmowane.
- `case` tylko w postaci `case when … then … end`, bez wartości po słowie `case`.
- Pierwszeństwo działań: `or`, `and`, `not`, porównania z `like`, `in`, `between`, `is`, potem `||`, `+ -`,
  `* /`, minus jednoargumentowy.
- Tekst stoi w apostrofach, a apostrof w tekście zapisuje się podwójnie. Cudzysłów zawiera nazwę: tabelę albo
  kolumnę, która nazywa się jak słowo SQL, pisze się `"Order"`, `"Group"` ([131](adr/0001-scope-and-language.md#131)).

**Dodatki własne wewnątrz zapytania:**

- `Kolumna.isEmpty` i `Kolumna.isSet` ([88](adr/0001-scope-and-language.md#88)): „puste w dowolnej postaci”. Dla tekstu w kolumnie przyjmującej
  `NULL` to `(K = '' or K is null)`, w kolumnie `not null` to `K = ''`; dla pozostałych typów `K is null`.
  Zapisy `K = ''` i `K is null` zachowują dokładne znaczenie SQL.
- Pusta zmienna tekstowa idzie do bazy jako `NULL`, a przy zapisie do kolumny `not null` jako `''`. Gdy stoi
  w porównaniu `=`, kompilator ostrzega ([88](adr/0001-scope-and-language.md#88)).
- Funkcje z rozdziału 14 działają w zapytaniu i w kodzie tak samo ([95](adr/0001-scope-and-language.md#95)).

### Wiersz o kluczu

`@Products($id)` daje wiersz tabeli o podanym kluczu głównym; kolumnę klucza zna schemat ([45](adr/0001-scope-and-language.md#45)). Jeden zapis
z nawiasem to jedno zapytanie, więc kilka pól bierze się raz: `let $p = @Products($id);`, potem `$p.Price`.

### Przepisanie po nazwach

```
fill $row from sql(select Price, VatRate from Products where Id = $row.ProductId);
fill matching [Address] from @Customers([CustomerId]);
```

Cel stoi zawsze: wiersz, grupa albo panel, okno ([71](adr/0001-scope-and-language.md#71)). Bez `matching` wymagana jest lista kolumn i każda musi
mieć pole w celu (`*` to błąd). Z `matching` wypełniane są pola o pasujących nazwach, reszta jest pomijana.
Klucz wiersza docelowego nigdy nie jest nadpisywany.

### Transakcja

**Jedno uruchomienie kodu to jedna transakcja** ([72](adr/0001-scope-and-language.md#72)). Uruchomieniem jest zdarzenie albo czynność razem z jej
przechwyceniami. Wszystko, co zmieniło w bazie, zatwierdza się po udanym zakończeniu, a po `fail` albo błędzie
jest cofane w całości. Funkcja działa w transakcji tego, kto ją wywołał. Autor nie pisze nic.

## 13. Plik ze schematem

Kompilator zna bazę z pliku w repozytorium i nie łączy się z bazą ([85](adr/0001-scope-and-language.md#85)). Program przy starcie porównuje bazę
z plikiem i odmawia pracy, gdy się różnią.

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

- Zapis jest neutralny wobec silnika: standardowy `create table` z sześcioma typami slogic ([86](adr/0001-scope-and-language.md#86)). Przyjmowane są
  też standardowe nazwy typów (`integer`, `boolean`).
- Pierwszy wiersz podaje silnik: `sqlite`, `mysql` (także MariaDB) albo `postgresql` ([22](adr/0001-scope-and-language.md#22), [87](adr/0001-scope-and-language.md#87)).
- Tabela albo kolumna nazwana jak słowo SQL stoi w cudzysłowie: `create table "Order" (…)` ([131](adr/0001-scope-and-language.md#131)).
- `auto` oznacza klucz nadawany przez bazę ([87](adr/0001-scope-and-language.md#87)).
- `native …` stoi przy kolumnie, którą baza trzyma inaczej niż w domyślnym odwzorowaniu typu ([87](adr/0001-scope-and-language.md#87)).
- **Baza własna:** plik jest źródłem prawdy, a narzędzie wypisuje z niego `create table` silnika. **Baza
  z zewnątrz:** plik powstaje z katalogu bazy, a tabel nie tworzymy ani nie zmieniamy ([86](adr/0001-scope-and-language.md#86)).
- Ograniczenia kolumny: `primary key`, `auto`, `not null`, `unique`, `default wartość`, `references Tabela (Kolumna)`
  (bez kolumny: klucz główny tamtej tabeli), także z `on delete …`. Ograniczenia tabeli: `primary key (a, b)`, `unique (a, b)`,
  `foreign key (a) references Tabela (b)`. Komentarze: `/* … */`, `//` i `--` do końca wiersza.
- Równoważne nazwy typów to `integer`, `boolean`, `numeric(p,s)`, `timestamp` i `varchar(n)` (tekst
  z limitem długości). `decimal` wymaga precyzji: `decimal(12,2)`. Wartość domyślna to liczba, tekst
  w apostrofach, `true`, `false`, `null`, `current_date` albo `current_timestamp`. `auto` stoi tylko na kolumnie
  `int`, która jest całym kluczem głównym ([126](adr/0001-scope-and-language.md#126)).
- Klucz obcy może mówić, co baza robi z wierszem, gdy znika rekord, na który wskazuje: `on delete cascade`
  (usuwa go), `on delete set null` (czyści kolumnę) albo `on delete restrict` (odmawia; tak samo działa brak
  zapisu). Usuwa baza, więc `before delete in [Siatka]` nie uruchamia się przy usuwaniu rekordu okna ([126](adr/0001-scope-and-language.md#126)).
- `check ( warunek )` stoi przy kolumnie albo w tabeli. Warunek jest prosty, żeby znaczył to samo w każdym
  silniku: porównania kolumn i wartości (`=`, `<>`, `<`, `<=`, `>`, `>=`), `and`, `or`, `not`, `in ( … )`,
  `between … and …`, `is null`, `is not null` i nawiasy. Funkcje i działania arytmetyczne to błąd. Warunku pilnuje
  baza; program dostaje jej odmowę jako błąd bazy ([149](adr/0001-scope-and-language.md#149)).
- Przed kluczem, `unique`, kluczem obcym i `check` może stać `constraint Nazwa`. Nazwę `check` plik zachowuje
  (wraca w komunikacie bazy); przy pozostałych jest czytana i niczego nie zmienia.
- Indeks: `create index Nazwa on Tabela (a, b);` albo `create unique index …`, po tabeli, której dotyczy. Sama
  lista kolumn, bez kierunku, wyrażeń i warunku.
- Plik nie przyjmuje: `on update`, klucza obcego z kilku kolumn, indeksu zapisanego wewnątrz tabeli (`index`,
  `key`) ani poleceń innych niż `create table` i `create index`. Każde daje błąd z nazwą.
- W SQLite własnej bazy `decimal` jest liczbą całkowitą w najmniejszych jednostkach; kompilator przelicza sam ([89](adr/0001-scope-and-language.md#89)).

## 14. Funkcje

### Własne

```
function gross($net: decimal, $rate: decimal): decimal {
  return round($net * (1 + $rate / 100), 2);
}
```

Typ parametru i typ wyniku stoją po dwukropku; funkcja bez wyniku typu nie ma ([75](adr/0001-scope-and-language.md#75)). Funkcję z własnego pliku
wywołuje się gołą nazwą, a z pliku wspólnego z nazwą pliku: `Pricing.gross(…)` ([83](adr/0001-scope-and-language.md#83)).

**Plik wspólny** zawiera tylko funkcje ([84](adr/0001-scope-and-language.md#84)). Mogą pytać bazę; nie ma w nim odwołań `[Kontrolka]`, bloków ani
`let` na górze pliku. Stałą wspólną zapisuje się funkcją bez parametrów: `Pricing.vatRate()`.

Funkcja w pliku okna zna kontrolki tego okna po nazwie i może zmieniać ich właściwości jak blok zdarzenia;
kontrolki nie da się przekazać jako argumentu ([106](adr/0001-scope-and-language.md#106)).

### Z biblioteki w Go

Program może korzystać z funkcji napisanych w Go ([176](adr/0001-scope-and-language.md#176)). Bibliotekę nazywa `app.slogic`, a funkcję woła się
jak funkcję pliku wspólnego:

```
library label;                             // app.slogic

on click in [Draw] {                       // skrypt okna
  [Preview] = label.draw([Number]);
}
```

- Bibliotekę ma w sobie `slrun`, z którym zbudowano aplikację; `slrun` bez niej odmawia startu (`program.library`).
  Sposób budowania opisuje [libraries.md](libraries.md).
- `library barcode;` to biblioteka należąca do slogic ([lista](../libraries/README.md)); nie podaje się, skąd ją wziąć.
- `library scale from "example.com/go/scale" version "v1.0.0";` mówi, skąd wziąć pakiet Go innej biblioteki: z modułu w podanej
  wersji albo z katalogu (`from "../go/qms"`, bez wersji). W obu wypadkach `slogic check`, `build` i `compile` same kompilują plik
  z bibliotekami programu; potrzebny jest kompilator Go, ale tylko u autora programu.
- `binary "qms";` nazywa plik, który uruchamia program w paczce (`qms.exe` na Windows). Bez tego wiersza to `slrun`.
- Argumenty i wynik mają typy proste. Pusta wartość tam, gdzie funkcja jej nie przyjmuje, zatrzymuje zdarzenie
  z komunikatem dla użytkownika, więc regułę, która woła taką funkcję, pisze się z warunkiem na puste pole.
- Nieudana funkcja zatrzymuje zdarzenie i cofa zmiany w bazie: przy danych, które użytkownik może poprawić, jak
  `fail`, a przy każdej innej przyczynie jak błąd programu. Gdy skrypt ma zdecydować sam, biblioteka daje osobną
  funkcję sprawdzającą, jak `label.fits`.

### Wbudowane

Listę z opisami i liczbą argumentów podaje narzędziom `syntax.Vocab()`. Jedna lista, ta sama w kodzie i w `sql( … )`, z tym samym wynikiem ([90](adr/0001-scope-and-language.md#90), [91](adr/0001-scope-and-language.md#91), [95](adr/0001-scope-and-language.md#95)):

| Grupa | Funkcje |
|---|---|
| Puste wartości | `coalesce(a, b)`, `nullif(a, b)` |
| Tekst | `upper(t)`, `lower(t)`, `trim(t)`, `length(t)`, `replace(t, a, b)`; w zapytaniu także `substring(t from 1 for 3)` |
| Liczby | `abs(n)`, `round(n, 2)`, `div(a, b)`, `mod(a, b)` (tylko liczby całkowite, [175](adr/0001-scope-and-language.md#175)); `/` zawsze daje liczbę dziesiętną ([112](adr/0001-scope-and-language.md#112)), z 10 miejscami po przecinku ([113](adr/0001-scope-and-language.md#113)); dzielenie przez zero zatrzymuje zdarzenie w skrypcie, a w zapytaniu daje pustą wartość ([175](adr/0001-scope-and-language.md#175)) |
| Daty | `today()`, `date(rok, miesiąc, dzień)`, `weekday(d)` (1 = poniedziałek, 7 = niedziela; [137](adr/0001-scope-and-language.md#137)), `year(d)`, `month(d)`, `day(d)`, `addDays(d, n)`, `addMonths(d, n)`, `addYears(d, n)`, `daysBetween(a, b)`; dzień, którego nie ma, jest błędem w skrypcie, a w zapytaniu daje pustą wartość na SQLite i MySQL i błąd na PostgreSQL ([175](adr/0001-scope-and-language.md#175)) |
| Tylko w kodzie | `passwordHash(hasło)`: zapis hasła do kolumny; `passwordVerify(hasło, zapis)`: tak albo nie ([143](adr/0001-scope-and-language.md#143)); `sha256(t)`: skrót SHA-256 tekstu w UTF-8, 64 małe cyfry szesnastkowe, do sum kontrolnych i starych baz; `md5(t)`: skrót MD5, 32 cyfry, wyłącznie do czytania starych baz |
| Tylko w zapytaniu | `current_date`, `current_timestamp`, `extract(year from d)`, `cast(x as typ)`, `count`, `sum`, `min`, `max`, `avg` |

Gdy dnia nie ma w docelowym miesiącu, `addMonths` i `addYears` dają jego ostatni dzień: 31 stycznia plus miesiąc
to 28 albo 29 lutego. Dla `datetime` funkcje zmieniają tylko datę, a `daysBetween` liczy różnicę dat
kalendarzowych ([120](adr/0001-scope-and-language.md#120)).

## 15. Co sprawdza kompilator

**Błędy:**

- nazwa kontrolki, tabeli, kolumny, zmiennej albo funkcji, której nie ma;
- niezgodność typów; warunek, który nie jest wartością logiczną;
- zdarzenie, którego kontrolka nie zgłasza;
- przypisanie do atrybutu spoza `var`; polecenie dla właściwości, która ma regułę;
- dwie reguły dla jednej właściwości; reguły zależne w kółko; zapytanie w regule;
- reguła na wartości pola, które nie jest tylko do odczytu;
- zapytanie zmieniające dane w miejscu, gdzie oczekiwana jest wartość; `select` bez użycia wyniku;
- konstrukcja SQL spoza zakresu;
- `fill` bez `matching` z `*` albo z kolumną bez pola;
- właściwość nadawcy, której nie ma któraś ze złapanych kontrolek;
- zmiana danych przed otwarciem okna: `open` i `new` zawsze czekają na jego zamknięcie ([133](adr/0001-scope-and-language.md#133), [134](adr/0001-scope-and-language.md#134));
- `let` bez wartości początkowej; druga deklaracja tej samej nazwy.

Kompilator zgłasza najwyżej 20 błędów na plik (limit można zmienić przy kompilacji), po jednym na instrukcję.
Plik, który nie zaczyna się jak slogic, odrzuca jednym komunikatem ([ADR 0002](adr/0002-readiness-criteria.md)).

**Ostrzeżenia:**

- pisownia nazwy inna niż w deklaracji ([67](adr/0001-scope-and-language.md#67));
- wartość, która może być pusta, w warunku `if` ([68](adr/0001-scope-and-language.md#68));
- pusta zmienna tekstowa w porównaniu `=` wewnątrz zapytania ([88](adr/0001-scope-and-language.md#88));
- nazwany przycisk bez obsługi (także zbiorczej), bez `type` i bez `result` ([121](adr/0001-scope-and-language.md#121)).

Pole wymagane, które jest ukryte, wyłączone albo tylko do odczytu, nie wstrzymuje zapisu: formularz sprawdza
tylko to, co użytkownik może teraz zmienić ([122](adr/0001-scope-and-language.md#122)).

## 16. Czego w języku nie ma

Klas, wskaźników, własnych typów i rekordów, liczb zmiennoprzecinkowych, parametrów przez referencję, plików,
konsoli, dynamicznego wykonywania kodu, tablic i słowników, wyjątków (`try` / `catch`; jest tylko `fail`) ani
zmiennych wspólnych dla kilku okien ([123](adr/0001-scope-and-language.md#123)). Bazy obsługiwane to SQLite, MariaDB/MySQL i PostgreSQL ([22](adr/0001-scope-and-language.md#22), [98](adr/0001-scope-and-language.md#98)).

**Odłożone**, z wpisem w pytaniach otwartych albo w ADR: jawny blok transakcji; lista par pole i kolumna
w wiązaniu; liczba wierszy zmienionych przez zapytanie; podpowiedź, którą użytkownik może nadpisać; słowo na stałą wspólną; listowanie tabel z katalogu; czytanie plików
SQL w dialektach; limity kroków i pamięci na jedno uruchomienie ([12](adr/0001-scope-and-language.md#12)).

## Rozstrzygnięcia z 2026-12-20 po działających przykładach

- Polecenie `open [X](…);` czeka na zamknięcie okna; kod po nim biegnie po powrocie ([134](adr/0001-scope-and-language.md#134)).
- Puste pole tekstowe wpisane w zapytaniu wprost jest pustym tekstem, puste pole zaznaczenia fałszem; wartość
  zapisywana wprost w kolumnie trafia do bazy jak przy `save` (`NULL`, a w tekście `not null` pusty tekst) ([135](adr/0001-scope-and-language.md#135)).
- Reguła może czytać bazę; nie może jej zmieniać ani otwierać okna ([136](adr/0001-scope-and-language.md#136)).
- Kolumna wyliczana w zapytaniu ma typ wyprowadzony ze schematu i zapytania ([138](adr/0001-scope-and-language.md#138)).
- `like` nie patrzy na wielkość liter w żadnym alfabecie ([139](adr/0001-scope-and-language.md#139)).
- Słowo języka nie może być nazwą funkcji ([140](adr/0001-scope-and-language.md#140)).
- Reguła liczy się od nowa tylko wtedy, gdy mogło zmienić się to, co czyta ([141](adr/0001-scope-and-language.md#141)).
- `save` i `delete` odmawiają, gdy rekord zmienił ktoś inny od jego wczytania ([142](adr/0001-scope-and-language.md#142)).

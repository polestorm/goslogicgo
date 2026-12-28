# goslogicgo (slogic)

Język skryptowy logiki formularzy sform. Projekt rodziny go*go, przeznaczony do publikacji: obowiązują reguły
wspólne z `~/.claude/CLAUDE.md` (nie powtarzamy ich tutaj).

- Stan: język zaprojektowany, jest parser skryptu razem z zapytaniami (pakiet `syntax`), parser pliku schematu
  (pakiet `schema`), sprawdzenie katalogu programu ze schematem (pakiet `check`: tabele, kolumny, klucze, okna,
  funkcje; z czytnikiem formularzy także kontrolki, zdarzenia i właściwości; typy, zmienne, reguły) i polecenie
  `slogic check` (błędy i ostrzeżenia `warn.*`); maszyna (pakiet `run`) wykonuje programy z bazą
  (zapytania, rekord okna, `save`/`delete`, siatki z edycją wierszy, pole wyboru, otwieranie okien); `sqltext` pisze zapytania dla
  trzech silników (uruchomiony tylko SQLite), `sqldb` łączy maszynę z `database/sql`. Przykłady `hello`, `calculator`,
  `contacts`, `holidays`, `issues`, `products`, `login`, `shop`, `orders`, `invoices` działają w przeglądarce przez `tools/slrun` (osobny moduł ze sterownikiem
  SQLite; opis: `examples/README.md`). Edycję wierszy siatki opisuje ADR 0001 pkt 144. Wiązanie z sform (`sformbind`) jest za znacznikiem `sform`
  i wymaga `.work/go.work` (opis: `docs/testing.md`); pełne testy: `GOWORK=$PWD/.work/go.work go test -tags sform ./...`. Plan: `docs/roadmap.md`. Język opisuje `docs/spec.md` (z odnośnikami
  do decyzji w `docs/adr/0001`), kryteria gotowości `docs/adr/0002`, przegląd zapisu `docs/syntax.md`. Przykłady:
  `examples/` (największy to `invoices/`); składnię oceniamy na nich i poprawiamy je po każdej decyzji, a
  `TestExamples` pilnuje, żeby się czytały. `docs/sketches.md` to starsze szkice sprzed tych decyzji.
- Edytor projektu od 2026-12-21 ma własne repozytorium `../gostudiogo` (sesja STUDIO; wcześniej `tools/studio`
  i ADR 0003). Uruchamia programy przez nasz pakiet `tools/slrun/program` i czyta nasze `examples/` w testach,
  więc przed commitem zmiany API albo przykładów uruchamiamy też jego testy:
  `cd ../gostudiogo && GOWORK=$PWD/.work/go.work GOPROXY=off go test -tags sform ./...`. Jego kodu nie zmieniamy:
  zgłaszamy sesji STUDIO.
- Nowy kod błędu dopisujemy w `syntax/errors.go`, `schema/schema.go` albo `check/check.go` i w `docs/errors.md` (pilnuje tego test).
- Biblioteki w Go (ADR 0001 pkt 176, `docs/libraries.md`): zestaw i sygnatury w `library`, program `slrun` to pakiet
  `tools/slrun/runner`, własny `slrun` przykładu `labels` buduje `tools/slrun/labels`; `check` i `build` wspólne dla `slogic`
  i `slrun` leżą w `cmd/slogic/command`, a kompilowanie bibliotek z wierszy `library … from` w `cmd/slogic/compile` (do pierwszego
  wydania ze źródeł wskazanych przez `SLOGIC_SOURCE`). Cienkie warstwy nad modułami go*go leżą w `libraries/<nazwa>` (osobny moduł;
  testy: `cd libraries && GOWORK=$PWD/../.work/go.work go test ./...`); nowa dostaje wpis w `check.IncludedLibraries`, rozdział w
  `libraries/README.md`, wymagania i kody w `docs/errors.md`. Moduły go*go nic o slogic nie wiedzą.
- Sesja: „SLOGIC” (wcześniej „XFORM”).
- Przykłady gromadzimy w `examples/` (decyzja właściciela z 2026-12-18): posłużą do nauki języka. Każdy przykład
  to osobny katalog z wpisem w `examples/README.md`; nowy zapis składni pokazujemy na przykładzie.
- Sąsiedzi: `../gostudiogo` (sesja STUDIO; edytor zależy od slogic, slogic o nim nie wie), `../gosformgo` (sesja SFORM, dawniej GUI; slogic od niego zależy, sform o slogic nie wie), `../gopasgo` (sesja
  PASCAL; niezależny, źródło doświadczeń, nie zależność).
- Commit, push i przebudowa aplikacji testowych („c+p+d”) po każdej skończonej pracy, bez pytania (decyzja
  właściciela z 2026-12-21). Przed commitem jak zawsze `gofmt`, `go vet` i testy, także `tools/slrun` i gostudiogo.

## Odstępstwa od reguł wspólnych

- Bez tabeli porównania z konkurencją (ADR 0002 pkt 1).
- Commit i push bez pytania po każdej skończonej pracy (decyzja właściciela z 2026-12-21).

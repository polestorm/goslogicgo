# goslogicgo (slogic)

Język skryptowy logiki formularzy sform. Projekt rodziny go*go, przeznaczony do publikacji: obowiązują reguły
wspólne z `~/.claude/CLAUDE.md` (nie powtarzamy ich tutaj).

- Stan: etap projektu języka, bez kodu. Język opisuje `docs/spec.md` (z odnośnikami do decyzji w `docs/adr/0001`),
  kryteria gotowości `docs/adr/0002`, przegląd zapisu `docs/syntax.md`. Przykłady: `examples/` (największy to
  `invoices/`); składnię oceniamy na nich i poprawiamy je po każdej decyzji. `docs/sketches.md` to starsze szkice
  sprzed tych decyzji.
- Sesja: „SLOGIC” (wcześniej „XFORM”).
- Przykłady gromadzimy w `examples/` (decyzja właściciela z 2026-12-18): posłużą do nauki języka. Każdy przykład
  to osobny katalog z wpisem w `examples/README.md`; nowy zapis składni pokazujemy na przykładzie.
- Sąsiedzi: `../gosformgo` (sesja SFORM, dawniej GUI; slogic od niego zależy, sform o slogic nie wie), `../gopasgo` (sesja
  PASCAL; niezależny, źródło doświadczeń, nie zależność).
- Commit i push tylko na prośbę właściciela.

## Odstępstwa od reguł wspólnych

- Bez tabeli porównania z konkurencją (ADR 0002 pkt 1).
 Szkielet go*go (requirements, roadmap, test-log, CI) powstanie razem z pierwszym kodem.

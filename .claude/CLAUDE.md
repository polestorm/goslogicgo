# goslogicgo (slogic)

Język skryptowy logiki formularzy sform. Projekt rodziny go*go, przeznaczony do publikacji: obowiązują reguły
wspólne z `~/.claude/CLAUDE.md` (nie powtarzamy ich tutaj).

- Stan: etap projektu języka, bez kodu. Decyzje: `docs/adr/`, przykład odniesienia: `examples/shop/` (składnię oceniamy
  na nim i poprawiamy go po każdej decyzji); `docs/sketches.md` to starsze szkice sprzed tych decyzji.
- Sesja: „SLOGIC” (wcześniej „XFORM”).
- Przykłady gromadzimy w `examples/` (decyzja właściciela z 2026-12-18): posłużą do nauki języka. Każdy przykład
  to osobny katalog z wpisem w `examples/README.md`; nowy zapis składni pokazujemy na przykładzie.
- Sąsiedzi: `../gosformgo` (sesja SFORM, dawniej GUI; slogic od niego zależy, sform o slogic nie wie), `../gopasgo` (sesja
  PASCAL; niezależny, źródło doświadczeń, nie zależność).
- Commit i push tylko na prośbę właściciela.

## Odstępstwa od reguł wspólnych

Na razie brak. Szkielet go*go (requirements, roadmap, test-log, CI) powstanie razem z pierwszym kodem.

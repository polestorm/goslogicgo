package run

import (
	"fmt"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sqltext"
	"github.com/polestorm/goslogicgo/syntax"
)

// record to wartość „rekord okna”: $record z wiersza form.
type record struct{}

// windowRef to inne okno, nazwane blokiem „as $w { … }”.
type windowRef struct {
	host Window
}

// keyOf zamienia argument otwarcia okna na wartości klucza.
func keyOf(arg any) []any {
	switch a := arg.(type) {
	case nil:
		return nil
	case []any:
		out := make([]any, len(a))
		for i, v := range a {
			out[i] = fromHost(v)
		}
		return out
	}
	return []any{fromHost(arg)}
}

// field: kontrolka z wartością o nazwie kolumny albo nil.
func (in *Instance) field(column string) *form.Control {
	ctl := in.unit.Form.Control(column)
	if ctl == nil {
		return nil
	}
	if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value {
		return nil
	}
	return ctl
}

// load ustawia rekord okna przy otwarciu: wczytany po kluczu albo nowy (pkt 129).
func (x *exec) load(key []any) flow {
	in := x.in
	if in.table == nil {
		return flowNext
	}
	if key == nil {
		return x.blank()
	}
	r := x.byKey(in.table, key)
	if r == nil {
		panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
	}
	in.rec, in.isNew = r, false
	in.remember()
	x.show()
	return flowNext
}

// remember zapamiętuje rekord taki, jaki przyszedł z bazy, do porównania przy zapisie (pkt 142).
func (in *Instance) remember() {
	in.loaded = make(map[string]any, len(in.rec.vals))
	for name, v := range in.rec.vals {
		in.loaded[name] = v
	}
}

// unchanged sprawdza przed zapisem albo usunięciem, że rekordu nikt nie zmienił od wczytania: czyta go
// ponownie w transakcji zdarzenia i porównuje kolumna po kolumnie (pkt 142). Oddaje fałsz, gdy rekordu już
// nie ma; gdy się różni, zatrzymuje zdarzenie komunikatem z nazwami zmienionych pól.
func (x *exec) unchanged() bool {
	in := x.in
	return x.unchangedSince(in.table, x.key(),
		func(name string) (any, bool) { return in.loaded[strings.ToLower(name)], true },
		func(name string) string {
			if ctl := in.field(name); ctl != nil && ctl.Set["caption"] != "" {
				return ctl.Set["caption"]
			}
			return name
		})
}

// reading kończy czytanie danych dla okna (strona siatki, podpowiedzi pola wyboru); wołane przez defer. Zamyka
// transakcję bez zapisu, a zatrzymanie maszyny zamienia na błąd: clear zeruje wtedy wyniki.
func (in *Instance) reading(err *error, clear func()) {
	in.end(false)
	if r := recover(); r != nil {
		stop, ok := r.(stopped)
		if !ok {
			panic(r)
		}
		clear()
		*err = stop.err
	}
}

// unchangedSince czyta wiersz ponownie po kluczu, z blokadą, i porównuje z tym, co okno o nim wie: read daje
// wartość kolumny i znak, czy okno ją zna, label nazwę kolumny dla użytkownika. Różnica zatrzymuje zdarzenie
// konfliktem z nazwami kolumn; false znaczy, że wiersza już nie ma.
func (x *exec) unchangedSince(t *schema.Table, key []any, read func(name string) (any, bool), label func(name string) string) bool {
	now := x.byKeyLocked(t, key, true)
	if now == nil {
		return false
	}
	var changed []string
	for _, c := range t.Columns {
		old, known := read(c.Name.Text)
		if b, _ := now.get(c.Name.Text); known && !same(old, b) {
			changed = append(changed, label(c.Name.Text))
		}
	}
	if len(changed) > 0 {
		panic(stopped{&UserError{Code: ErrConflict, Detail: changed,
			Text: "someone else changed the record since it was read: " + strings.Join(changed, ", ")}})
	}
	return true
}

// blank zaczyna nowy rekord i woła „after new”.
func (x *exec) blank() flow {
	in := x.in
	in.rec, in.isNew = &row{vals: map[string]any{}}, true
	for _, c := range in.table.Columns {
		in.rec.names = append(in.rec.names, c.Name.Text)
	}
	x.show()
	f := x.handlers("after", "new", "", nil)
	// stan po „after new” to punkt odniesienia dla pytania, czy okno ma niezapisane zmiany
	in.loaded = map[string]any{}
	for _, c := range in.table.Columns {
		in.loaded[strings.ToLower(c.Name.Text)] = x.recordGet(c.Name.Text)
	}
	return f
}

// show wpisuje wartości rekordu w pola okna.
func (x *exec) show() {
	in := x.in
	for _, c := range in.table.Columns {
		if ctl := in.field(c.Name.Text); ctl != nil {
			x.set(control{ctl.Name}, "value", in.rec.vals[strings.ToLower(c.Name.Text)])
		}
	}
}

// recordGet czyta kolumnę rekordu okna: z pola, gdy kolumna je ma, inaczej z wartości rekordu (pkt 130).
func (x *exec) recordGet(name string) any {
	in := x.in
	c := in.table.Column(name)
	if c == nil {
		x.fail(ErrInternal, "table %s has no column %s", in.table.Name.Text, name)
	}
	if ctl := in.field(c.Name.Text); ctl != nil {
		return toColumn(x.get(control{ctl.Name}, "value"), c)
	}
	return in.rec.vals[strings.ToLower(c.Name.Text)]
}

func (x *exec) recordSet(name string, v any) {
	in := x.in
	c := in.table.Column(name)
	if c == nil {
		x.fail(ErrInternal, "table %s has no column %s", in.table.Name.Text, name)
	}
	if ctl := in.field(c.Name.Text); ctl != nil {
		x.set(control{ctl.Name}, "value", v)
		return
	}
	in.rec.vals[strings.ToLower(c.Name.Text)] = v
}

// toColumn dopasowuje wartość z pola do typu kolumny: pole liczbowe oddaje liczbę dziesiętną także dla
// kolumny całkowitej.
func toColumn(v any, c *schema.Column) any {
	if d, ok := v.(Decimal); ok && c.Type.Kind == schema.Int {
		if n, whole := d.Int64(); whole {
			return n
		}
	}
	if n, ok := v.(int64); ok && c.Type.Kind == schema.Decimal {
		return NewDecimal(n, 0)
	}
	return v
}

// key: wartości klucza głównego rekordu okna.
func (x *exec) key() []any {
	in := x.in
	out := make([]any, len(in.table.PrimaryKey))
	for i, c := range in.table.PrimaryKey {
		out[i] = in.rec.vals[strings.ToLower(c.Name.Text)]
	}
	return out
}

// action wykonuje czynność standardową z blokami before i after.
func (x *exec) action(name string) flow {
	in := x.in
	if name == "cancel" {
		x.result = nil
		return flowClose
	}
	if in.table == nil {
		x.fail(ErrInternal, "%s in a window without a record", name)
	}
	m := in.m
	switch name {
	case "save":
		if f := x.handlers("before", "save", "", nil); f != flowNext {
			return f
		}
		if !in.isNew && !x.unchanged() {
			panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
		}
		var cols []*schema.Column
		var args []any
		for _, c := range in.table.Columns {
			v := x.recordGet(c.Name.Text)
			if in.isNew && c.Auto && v == nil {
				continue
			}
			if v == nil && c.NotNull && c.Type.Kind == schema.Text {
				v = "" // pusty tekst w kolumnie not null idzie do bazy jako '' (spec, rozdz. 12)
			}
			if v == nil && in.isNew && c.Default != nil {
				continue // baza wstawi wartość domyślną
			}
			cols = append(cols, c)
			args = append(args, m.toDB(v))
		}
		var b strings.Builder
		if in.isNew {
			b.WriteString("INSERT INTO " + m.quote(in.table.Name.Text) + " (")
			for i, c := range cols {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(m.quote(c.Name.Text))
			}
			b.WriteString(") VALUES (")
			for i := range cols {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(m.hole(i + 1))
			}
			b.WriteString(")")
		} else {
			b.WriteString("UPDATE " + m.quote(in.table.Name.Text) + " SET ")
			for i, c := range cols {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(m.quote(c.Name.Text) + " = " + m.hole(i+1))
			}
			where, key := m.keyWhere(in.table, in.rec.key(in.table), len(cols))
			b.WriteString(" WHERE " + where)
			args = append(args, key...)
		}
		var id int64
		if in.isNew {
			id = x.insert(in.table, b.String(), args)
		} else if _, err := x.tx().Exec(b.String(), args); err != nil {
			x.fail(ErrDatabase, "%v", err)
		}
		in.wrote = true
		// rekord po zapisie czytamy z bazy: klucz nadany przez bazę i wartości domyślne
		key := make([]any, len(in.table.PrimaryKey))
		for i, c := range in.table.PrimaryKey {
			key[i] = x.recordGet(c.Name.Text)
			if key[i] == nil && c.Auto {
				key[i] = x.newKey(id)
			}
		}
		if r := x.byKey(in.table, key); r != nil {
			in.rec, in.isNew = r, false
			in.remember()
			x.show()
		}
		x.saveDetails()
		return x.handlers("after", "save", "", nil)
	case "delete":
		if f := x.handlers("before", "delete", "", nil); f != flowNext {
			return f
		}
		// rekord, który ktoś już usunął, nie ma czego usuwać; zmieniony przez kogoś innego zatrzymuje
		if !in.isNew && x.unchanged() {
			where, args := m.keyWhere(in.table, in.rec.key(in.table), 0)
			if _, err := x.tx().Exec("DELETE FROM "+m.quote(in.table.Name.Text)+" WHERE "+where, args); err != nil {
				x.fail(ErrDatabase, "%v", err)
			}
			in.wrote = true
		}
		if f := x.handlers("after", "delete", "", nil); f != flowNext {
			return f
		}
		x.result = nil
		return flowClose // rekordu już nie ma, więc okno nie ma czego pokazywać
	case "new":
		return x.blank()
	case "first", "prior", "next", "last":
		return x.move(name)
	}
	x.fail(ErrInternal, "%s is not an action", name)
	return flowNext
}

// move przechodzi do innego rekordu tabeli okna w kolejności klucza głównego (pkt 154). Na końcu tabeli
// okno zostaje na swoim rekordzie; z niezapisanymi zmianami czynność jest odmawiana.
func (x *exec) move(name string) flow {
	in, m := x.in, x.in.m
	if f := x.handlers("before", name, "", nil); f != flowNext {
		return f
	}
	if x.changed() && in.autosave {
		// zwykły save, z before i after: odmowa albo close z after save kończy także przejście
		if f := x.action("save"); f != flowNext {
			return f
		}
	}
	if x.changed() {
		panic(stopped{&UserError{Code: ErrUnsaved, Text: "the window has changes that were not saved; save or cancel them first"}})
	}
	// nowy rekord nie ma miejsca w tabeli: „prior” idzie od końca, „next” nie ma dokąd
	if in.isNew {
		switch name {
		case "next":
			return flowNext
		case "prior":
			name = "last"
		}
	}
	var b strings.Builder
	var args []any
	b.WriteString("SELECT * FROM " + m.quote(in.table.Name.Text))
	down := name == "prior" || name == "last"
	if name == "prior" || name == "next" {
		// klucz z kilku kolumn porównujemy kolumna po kolumnie: (a > ?) or (a = ? and b > ?) …
		op, key := " > ", x.key()
		if down {
			op = " < "
		}
		b.WriteString(" WHERE ")
		for i, c := range in.table.PrimaryKey {
			if i > 0 {
				b.WriteString(" OR ")
			}
			b.WriteString("(")
			for j := 0; j < i; j++ {
				args = append(args, m.toDB(key[j]))
				b.WriteString(m.quote(in.table.PrimaryKey[j].Name.Text) + " = " + m.hole(len(args)) + " AND ")
			}
			args = append(args, m.toDB(key[i]))
			b.WriteString(m.quote(c.Name.Text) + op + m.hole(len(args)) + ")")
		}
	}
	for i, c := range in.table.PrimaryKey {
		if i == 0 {
			b.WriteString(" ORDER BY ")
		} else {
			b.WriteString(", ")
		}
		b.WriteString(m.quote(c.Name.Text))
		if down {
			b.WriteString(" DESC")
		}
	}
	b.WriteString(" LIMIT 1")
	rows := x.queryRows(b.String(), args, tableKinds(in.table))
	if len(rows) == 0 {
		return flowNext
	}
	in.rec, in.isNew = rows[0], false
	in.remember()
	x.show()
	// siatki detail czytają wiersze nowego rekordu
	for _, d := range in.unit.Tree.Decls {
		if bind, ok := d.(*syntax.BindDecl); ok && bind.Detail {
			delete(in.details, strings.ToLower(bind.Name.Text))
			if err := in.host.Refresh(bind.Name.Text); err != nil {
				panic(stopped{x.host(x.pos, err)})
			}
		}
	}
	return x.handlers("after", name, "", nil)
}

// changed mówi, czy okno ma niezapisane zmiany: pole rekordu inne niż wczytane albo zmienione wiersze siatki
// detail. Nowy rekord liczy się jako zmieniony, gdy ma wiersze albo pole inne niż po „after new”.
func (x *exec) changed() bool {
	in := x.in
	for _, c := range in.table.Columns {
		v := x.recordGet(c.Name.Text)
		if v == nil && c.NotNull && c.Type.Kind == schema.Text && in.loaded[strings.ToLower(c.Name.Text)] == "" && !in.isNew {
			continue // pusty tekst z kolumny not null wraca z pola jako wartość pusta
		}
		if !same(in.loaded[strings.ToLower(c.Name.Text)], v) {
			return true
		}
	}
	for _, d := range in.details {
		if !d.loaded {
			continue
		}
		if len(d.removed) > 0 {
			return true
		}
		for _, g := range d.rows {
			if g.orig == nil {
				return true
			}
			for name, v := range g.orig.vals {
				if !same(v, g.r.vals[name]) {
					return true
				}
			}
		}
	}
	return false
}

// open otwiera inne okno programu; z wait czeka na jego wynik.
func (x *exec) open(window syntax.Name, key []syntax.Expr, isNew bool, as *syntax.Name, body *syntax.Block, wait bool) any {
	in := x.in
	unit := in.m.window(window.Text)
	if unit == nil {
		x.fail(ErrInternal, "the program has no window %s", window.Text)
	}
	var arg []any
	if !isNew && len(key) > 0 {
		arg = make([]any, len(key))
		for i, k := range key {
			arg[i] = x.eval(k)
		}
	}
	x.pos = window.Pos
	// drugie okno ma własną transakcję, więc ta kończy się przed jego otwarciem; sprawdzanie nie pozwala
	// zmienić danych przed oknem, na które blok czeka (pkt 133)
	if err := in.end(true); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	prepare := func(child Window) error {
		if body == nil || as == nil {
			return nil
		}
		x.scopes = append(x.scopes, map[string]*variable{strings.ToLower(as.Text): {windowRef{child}}})
		f := x.block(body)
		x.scopes = x.scopes[:len(x.scopes)-1]
		if f != flowNext {
			return fmt.Errorf("the block of %s ended with return or close", window.Text)
		}
		return in.end(true)
	}
	result, err := in.host.Open(unit.Form.Name, arg, prepare, wait)
	// okno, na które blok czekał, mogło zmienić dane: reguły czytające bazę policzą się od nowa
	in.dbDirty = true
	if err != nil {
		if _, user := err.(*UserError); user {
			panic(stopped{err})
		}
		panic(stopped{x.host(window.Pos, err)})
	}
	return fromHost(result)
}

// ask zadaje pytanie i czeka na odpowiedź (pkt 146). Transakcja kończy się przed pytaniem, tak jak przed oknem,
// na które blok czeka: sprawdzanie nie pozwala zmienić danych przed pytaniem.
func (x *exec) ask(e *syntax.AskExpr) any {
	in := x.in
	q := Question{Kind: e.Kind.Text, Text: text(x.eval(e.Text)), Answers: e.Answers.Text}
	if q.Kind == "" {
		q.Kind = "question"
	}
	if q.Answers == "" {
		q.Answers = "yesno"
	}
	if e.Three() {
		q.Answers = "yesnocancel"
	}
	if e.Title != nil {
		q.Title = text(x.eval(e.Title))
	}
	if e.Cancel != nil {
		q.Cancel = text(x.eval(e.Cancel))
	}
	if e.Yes != nil {
		q.Yes = text(x.eval(e.Yes))
	}
	if e.No != nil {
		q.No = text(x.eval(e.No))
	}
	if e.Skip {
		q.Skip = in.unit.Form.Name + ": " + askKey(e.Text)
	}
	x.pos = e.Pos
	if err := in.end(true); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	answer, err := in.host.Ask(q)
	if err != nil {
		panic(stopped{x.host(e.Pos, err)})
	}
	if answer == Cancel && e.Three() {
		return nil // pytanie z trzema odpowiedziami: anulowanie to wartość pusta (pkt 162)
	}
	return answer == Yes
}

// askKey: tekst pytania tak, jak stoi w skrypcie, z {} w miejscu wstawek. Zgoda „nie pytaj więcej” dotyczy
// pytania, a nie wartości, które akurat w nim stały.
func askKey(s *syntax.StringLit) string {
	var b strings.Builder
	for _, p := range s.Parts {
		if p.Expr == nil {
			b.WriteString(p.Text)
		} else {
			b.WriteString("{}")
		}
	}
	return b.String()
}

// tableRow czyta @Tabela(klucz).
func (x *exec) tableRow(e *syntax.TableRef) any {
	x.pos = e.Name.Pos
	s := x.in.m.prog.Schema
	if s == nil {
		x.fail(ErrNoDatabase, "the program has no schema")
	}
	t := s.Table(e.Name.Text)
	if t == nil || e.Key == nil {
		x.fail(ErrInternal, "@%s without a key", e.Name.Text)
	}
	key := make([]any, len(e.Key))
	for i, k := range e.Key {
		key[i] = x.eval(k)
	}
	if r := x.byKey(t, key); r != nil {
		return r
	}
	return nil
}

// gridRow: wiersz siatki, którego dotyczy zdarzenie.
func (x *exec) gridRow(grid string, args map[string]any) any {
	key, _ := args["row"].(string)
	if r := x.in.shown[strings.ToLower(grid)][key]; r != nil {
		return r
	}
	r := &row{vals: map[string]any{}}
	if values, ok := args["values"].(map[string]any); ok {
		for name, v := range values {
			r.names = append(r.names, name)
			r.vals[strings.ToLower(name)] = fromHost(v)
		}
	}
	return r
}

// Sort is one key of the order a grid asks for.
type Sort struct {
	Column string
	Desc   bool
}

// Filter is one condition a grid asks for: Op is "contains" or "equals".
type Filter struct {
	Column string
	Op     string
	Value  any
}

// RowsQuery is the page of rows a grid asks for. Limit 0 means all rows.
type RowsQuery struct {
	Offset, Limit int
	Sort          []Sort
	Filters       []Filter
}

// GridRow is one row of a grid: an opaque key and the values by column.
type GridRow struct {
	Key    string
	Values map[string]any
}

// Rows returns one page of the rows of a grid the script binds to a table or to a query, and the number of
// all rows.
func (in *Instance) Rows(grid string, q RowsQuery) (rows []GridRow, total int, err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	defer in.reading(&err, func() { rows, total = nil, 0 })
	b := in.grids[strings.ToLower(grid)]
	if b == nil || in.closed {
		return nil, 0, nil
	}
	x.pos = b.Pos
	if buf := x.buffer(grid); buf != nil {
		rows, total = x.detailPage(grid, buf, q)
		return rows, total, nil
	}
	m := in.m
	var inner, unordered string // unordered: zapytanie autora bez jego order by; puste, gdy takiego nie ma
	var args, unorderedArgs []any
	var kinds map[string]schema.Kind
	var table *schema.Table
	switch {
	case b.Source.Table != nil:
		if m.prog.Schema != nil {
			table = m.prog.Schema.Table(b.Source.Table.Text)
		}
		if table == nil {
			x.fail(ErrNoDatabase, "the program has no table %s", b.Source.Table.Text)
		}
		kinds = tableKinds(table)
		inner = "SELECT * FROM " + m.quote(table.Name.Text)
		if b.Detail {
			link := x.link(table, b)
			if in.isNew || in.rec == nil {
				return nil, 0, nil
			}
			inner += " WHERE " + m.quote(link.Name.Text) + " = " + m.hole(1)
			args = append(args, m.toDB(x.key()[0]))
		}
	case b.Source.SQL != nil:
		sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery)
		if !ok {
			x.fail(ErrInternal, "a grid needs a select")
		}
		x.scopes = []map[string]*variable{{}}
		var rerr error
		if inner, args, rerr = x.render(sel); rerr != nil {
			x.fail(ErrDatabase, "%v", rerr)
		}
		kinds = m.kinds(sel)
		// Kolejność autora liczy się tylko wtedy, gdy użytkownik nie posortował siatki; do liczenia wierszy
		// nie jest potrzebna nigdy. Zapytanie z limit zostaje całe, bo tam kolejność wybiera wiersze.
		if len(sel.OrderBy) > 0 && sel.Limit == nil {
			plain := *sel
			plain.OrderBy = nil
			if bare, bareArgs, berr := x.render(&plain); berr == nil {
				unordered, unorderedArgs = bare, bareArgs
			}
		}
		if sel.From != nil && len(sel.Joins) == 0 && m.prog.Schema != nil {
			table = m.prog.Schema.Table(sel.From.Table.Text)
		}
	default:
		x.fail(ErrNotSupported, "this machine does not fill a grid from a variable yet")
	}
	// filtry siatki: warunek zewnętrzny; numery parametrów zależą od tego, ile ma ich zapytanie w środku
	var filterArgs []any
	var filters []func(n int) string
	for _, f := range q.Filters {
		v := m.toDB(fromHost(f.Value))
		if v == nil {
			continue
		}
		column := m.quote(f.Column)
		if f.Op == "contains" {
			v = contains(text(fromHost(f.Value)))
			cast := "CAST(" + column + " AS " + map[sqltext.Dialect]string{sqltext.SQLite: "TEXT", sqltext.MySQL: "CHAR", sqltext.PostgreSQL: "TEXT"}[m.dialect] + ")"
			filters = append(filters, func(n int) string { return m.like(cast, m.hole(n)) })
		} else {
			filters = append(filters, func(n int) string { return column + " = " + m.hole(n) })
		}
		filterArgs = append(filterArgs, v)
	}
	wrap := func(query string, queryArgs []any) (string, []any) {
		where := ""
		for i, f := range filters {
			if i == 0 {
				where = " WHERE "
			} else {
				where += " AND "
			}
			where += f(len(queryArgs) + i + 1)
		}
		return " FROM (" + query + ") AS " + m.quote("q") + where, append(append([]any{}, queryArgs...), filterArgs...)
	}
	from, fromArgs := wrap(inner, args)
	bare, bareArgs := from, fromArgs
	if unordered != "" {
		bare, bareArgs = wrap(unordered, unorderedArgs)
	}
	_, count, cerr := x.tx().Query("SELECT COUNT(*)"+bare, bareArgs)
	if cerr != nil {
		x.fail(ErrDatabase, "%v", cerr)
	}
	if len(count) == 1 && len(count[0]) == 1 {
		if n, ok := fromDB(count[0][0], schema.Int, true).(int64); ok {
			total = int(n)
		}
	}
	order := ""
	sorted := map[string]bool{}
	for i, s := range q.Sort {
		if i == 0 {
			order = " ORDER BY "
		} else {
			order += ", "
		}
		order += m.quote(s.Column)
		if s.Desc {
			order += " DESC"
		}
		sorted[strings.ToLower(s.Column)] = true
	}
	if order != "" {
		// sortuje użytkownik: kolejność autora nie ma już znaczenia, a klucz główny rozstrzyga remisy, żeby
		// wiersz nie trafił na dwie strony ani na żadną
		from, fromArgs = bare, bareArgs
		if table != nil {
			for _, c := range table.PrimaryKey {
				if _, shown := kinds[strings.ToLower(c.Name.Text)]; shown && !sorted[strings.ToLower(c.Name.Text)] {
					order += ", " + m.quote(c.Name.Text)
				}
			}
		}
	}
	page := ""
	if q.Limit > 0 {
		page = fmt.Sprintf(" LIMIT %d OFFSET %d", q.Limit, max(q.Offset, 0))
	}
	found := x.queryRows("SELECT *"+from+order+page, fromArgs, kinds)
	shown := map[string]*row{}
	keys := make([]string, 0, len(found))
	for i, r := range found {
		key := fmt.Sprintf("#%d", q.Offset+i)
		if k := pkKey(table, r); k != "" {
			key = k
		}
		x.rowRules(grid, r)
		shown[key] = r
		keys = append(keys, key)
		rows = append(rows, GridRow{Key: key, Values: x.cells(grid, copyRow(r))})
	}
	in.shown[strings.ToLower(grid)] = shown
	if in.pageKeys == nil {
		in.pageKeys = map[string][]string{}
	}
	in.pageKeys[strings.ToLower(grid)] = keys
	return rows, total, nil
}

// link: kolumna tabeli siatki detail, która wskazuje rekord okna.
func (x *exec) link(table *schema.Table, b *syntax.BindDecl) *schema.Column {
	if b.Of != nil {
		// trzeci poziom (pkt 48) jest w języku, ale maszyna zna tylko wiersze należące do rekordu okna
		x.fail(ErrNotSupported, "this machine does not run detail [%s] of [%s] yet: rows that belong to a row of another grid", b.Name.Text, b.Of.Text)
	}
	if b.By != nil {
		if c := table.Column(b.By.Text); c != nil {
			return c
		}
	}
	if x.in.table != nil {
		for _, c := range table.Columns {
			if c.References != nil && strings.EqualFold(c.References.Table.Text, x.in.table.Name.Text) {
				return c
			}
		}
	}
	x.fail(ErrInternal, "detail [%s] has no link to the record of the window", b.Name.Text)
	return nil
}

// GridKinds gives the types of the columns of a grid the schema knows, by name in lower case.
func (m *Machine) GridKinds(window, grid string) map[string]schema.Kind {
	u := m.window(window)
	if u == nil {
		return nil
	}
	for _, d := range u.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok || !strings.EqualFold(b.Name.Text, grid) {
			continue
		}
		switch {
		case b.Source.Table != nil && m.prog.Schema != nil:
			if t := m.prog.Schema.Table(b.Source.Table.Text); t != nil {
				return tableKinds(t)
			}
		case b.Source.SQL != nil:
			if sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery); ok {
				return m.kinds(sel)
			}
		}
	}
	return nil
}

// GridColumns lists the columns the form gives a grid, as the form spells them.
func (m *Machine) GridColumns(window, grid string) []string {
	u := m.window(window)
	if u == nil || u.Form == nil {
		return nil
	}
	ctl := u.Form.Control(grid)
	if ctl == nil {
		return nil
	}
	var out []string
	for _, c := range ctl.Columns {
		out = append(out, c.Name)
	}
	return out
}

// GridEditors gives the element of each column of a grid by the name the form spells: "column" for a plain
// column, the element of its editor otherwise.
func (m *Machine) GridEditors(window, grid string) map[string]string {
	out := map[string]string{}
	if u := m.window(window); u != nil && u.Form != nil {
		if ctl := u.Form.Control(grid); ctl != nil {
			for _, c := range ctl.Columns {
				out[c.Name] = c.Kind
			}
		}
	}
	return out
}

// Window returns the name of the window of the instance, as its form spells it.
func (in *Instance) Window() string { return in.unit.Form.Name }

// Lookup is the value of a lookup field as it passes between the machine and the window: the key of the
// chosen record as text and the values the list shows. Inside a script the field is just the key.
type Lookup struct {
	Key    string
	Values map[string]any
}

// lookupTable: tabela, z której pole wyboru bierze listę: klucz obcy kolumny o nazwie pola albo atrybut
// source w pliku formularza (pkt 117); nil, gdy kontrolka nie jest polem wyboru.
func (in *Instance) lookupTable(name string) *schema.Table {
	s := in.m.prog.Schema
	ctl := in.unit.Form.Control(name)
	if s == nil || ctl == nil {
		return nil
	}
	if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value || !k.Rows {
		return nil
	}
	if in.table != nil {
		if c := in.table.Column(ctl.Name); c != nil && c.References != nil {
			return s.Table(c.References.Table.Text)
		}
	}
	if source := ctl.Set["source"]; source != "" {
		return s.Table(source)
	}
	return nil
}

// lookupValue zamienia klucz na wartość pola wyboru z wartościami wskazanego rekordu.
func (x *exec) lookupValue(t *schema.Table, key any) any {
	if key == nil || len(t.PrimaryKey) != 1 {
		return nil
	}
	r := x.byKey(t, []any{key})
	if r == nil {
		return nil
	}
	return lookupOf(t, r)
}

func lookupOf(t *schema.Table, r *row) Lookup {
	out := Lookup{Values: map[string]any{}}
	for _, c := range t.Columns {
		v, _ := r.get(c.Name.Text)
		out.Values[c.Name.Text] = v
	}
	if len(t.PrimaryKey) == 1 {
		v, _ := r.get(t.PrimaryKey[0].Name.Text)
		out.Key = text(v)
	}
	return out
}

// Find returns the records a lookup offers for the text the user typed; the empty text asks for the first
// ones. The finder is the name of the lookup field, or the table its source names.
func (in *Instance) Find(finder, typed string) (found []Lookup, err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	x := &exec{in: in, unit: in.unit, left: in.m.opts.MaxSteps}
	defer in.reading(&err, func() { found = nil })
	t, shown := in.m.finder(in.unit, in, finder)
	if t == nil || in.closed {
		return nil, nil
	}
	m := in.m
	var conds []string
	var args []any
	for _, name := range shown {
		if c := t.Column(name); c != nil && c.Type.Kind == schema.Text {
			args = append(args, contains(typed))
			conds = append(conds, m.like(m.quote(c.Name.Text), m.hole(len(args))))
		}
	}
	query := "SELECT * FROM " + m.quote(t.Name.Text)
	if typed != "" && len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " OR ")
	} else {
		args = nil
	}
	if len(shown) > 0 {
		if c := t.Column(shown[0]); c != nil {
			query += " ORDER BY " + m.quote(c.Name.Text)
		}
	}
	query += " LIMIT 50"
	for _, r := range x.queryRows(query, args, tableKinds(t)) {
		found = append(found, lookupOf(t, r))
	}
	return found, nil
}

// finder: tabela i pokazywane kolumny pola wyboru albo źródła o tej nazwie.
func (m *Machine) finder(u *check.Unit, in *Instance, name string) (*schema.Table, []string) {
	if m.prog.Schema == nil || u == nil || u.Form == nil {
		return nil, nil
	}
	columns := func(ctl *form.Control) []string {
		var out []string
		for _, c := range ctl.Columns {
			out = append(out, c.Name)
		}
		return out
	}
	if in == nil {
		in, _ = m.Open(u.Form.Name, nil)
	}
	if in == nil {
		return nil, nil
	}
	if ctl := u.Form.Control(name); ctl != nil {
		return in.lookupTable(ctl.Name), columns(ctl)
	}
	if grid, column, ok := strings.Cut(name, "."); ok {
		if ctl := u.Form.Control(grid); ctl != nil {
			for i := range ctl.Columns {
				if strings.EqualFold(ctl.Columns[i].Name, column) {
					return m.columnLookup(u, grid, column), columns(&ctl.Columns[i])
				}
			}
		}
	}
	for i := range u.Form.Controls {
		if ctl := &u.Form.Controls[i]; strings.EqualFold(ctl.Set["source"], name) {
			return in.lookupTable(ctl.Name), columns(ctl)
		}
	}
	return nil, nil
}

// FinderKinds gives the types of the fields a lookup shows, by name as the form spells them.
func (m *Machine) FinderKinds(window, finder string) map[string]schema.Kind {
	u := m.window(window)
	t, shown := m.finder(u, nil, finder)
	out := map[string]schema.Kind{}
	if t == nil {
		return out
	}
	for _, name := range shown {
		if c := t.Column(name); c != nil {
			out[name] = c.Type.Kind
		}
	}
	return out
}

// like pisze porównanie ze wzorcem bez względu na wielkość liter, tak jak sqltext dla zapytań skryptu. Wzorzec
// składa maszyna z tekstu wpisanego przez użytkownika (contains), więc znaki % i _ tego tekstu są w nim
// poprzedzone znakiem ucieczki "!" i znaczą same siebie.
func (m *Machine) like(left, pattern string) string {
	switch m.dialect {
	case sqltext.PostgreSQL:
		return left + " ILIKE " + pattern + " ESCAPE '!'"
	case sqltext.MySQL:
		return left + " LIKE " + pattern + " COLLATE " + sqltext.MySQLLikeCollation + " ESCAPE '!'"
	}
	return left + " LIKE " + pattern + " ESCAPE '!'"
}

// contains: wzorzec „zawiera ten tekst” dla like; znaki wzorca w tekście stają się dosłowne.
func contains(typed string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(typed) + "%"
}

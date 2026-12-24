package run

import (
	"fmt"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Edycja wierszy siatki (ADR 0001 pkt 46, 77, 144).
//
// Siatka detail trzyma wiersze w oknie: bufor wczytany przy pierwszym pytaniu o stronę, zmieniany zdarzeniami
// wiersza (post, delete) i zapisywany przez save okna razem z rekordem, w tej samej transakcji. Siatka
// związana wprost z tabelą (grid … for @Tabela albo zapytanie z jednej tabeli) nie ma save, więc post
// i delete idą do bazy od razu.

// gridRow to wiersz bufora: klucz znany oknu, wartości i to, co wczytano z bazy (nil dla nowego wiersza).
type gridRow struct {
	key  string
	r    *row
	orig *row
}

type detail struct {
	loaded  bool
	rows    []*gridRow
	removed []*gridRow
}

// RowHost is what the window of a grid with editable rows also gives the machine.
type RowHost interface {
	// SetRow replaces the row with the given key, its key included; the empty key means the row of the event.
	SetRow(grid, key, newKey string, values map[string]any) error
	// SetCell changes one cell of the row with the given key.
	SetCell(grid, key, column string, value any) error
}

// bindTable: tabela, której wiersze siatka może zapisać: tabela wiązania albo jedyna tabela zapytania.
func (m *Machine) bindTable(b *syntax.BindDecl) *schema.Table {
	if m.prog.Schema == nil || b == nil {
		return nil
	}
	if b.Source.Table != nil {
		return m.prog.Schema.Table(b.Source.Table.Text)
	}
	if b.Source.SQL != nil {
		if sel, ok := b.Source.SQL.Query.(*syntax.SelectQuery); ok && sel.From != nil && len(sel.Joins) == 0 {
			return m.prog.Schema.Table(sel.From.Table.Text)
		}
	}
	return nil
}

// pkKey: klucz wiersza dla okna, z klucza głównego tabeli; pusty, gdy wiersz go nie ma.
func pkKey(t *schema.Table, r *row) string {
	if t == nil || len(t.PrimaryKey) == 0 {
		return ""
	}
	var parts []string
	for _, c := range t.PrimaryKey {
		v, ok := r.get(c.Name.Text)
		if !ok || v == nil {
			return ""
		}
		parts = append(parts, text(v))
	}
	return strings.Join(parts, "\x1f")
}

// columnLookup: tabela, z której kolumna wyboru siatki bierze listę (klucz obcy kolumny), albo nil.
func (m *Machine) columnLookup(u *check.Unit, grid, column string) *schema.Table {
	if m.prog.Schema == nil || u.Form == nil {
		return nil
	}
	ctl := u.Form.Control(grid)
	if ctl == nil {
		return nil
	}
	for _, col := range ctl.Columns {
		if !strings.EqualFold(col.Name, column) {
			continue
		}
		if k, _ := u.Form.Kind(col.Kind); !k.Value || !k.Rows {
			return nil
		}
		if source := col.Set["source"]; source != "" {
			return m.prog.Schema.Table(source)
		}
		for _, d := range u.Tree.Decls {
			if b, ok := d.(*syntax.BindDecl); ok && strings.EqualFold(b.Name.Text, grid) {
				if t := m.bindTable(b); t != nil {
					if c := t.Column(col.Name); c != nil && c.References != nil {
						return m.prog.Schema.Table(c.References.Table.Text)
					}
				}
			}
		}
	}
	return nil
}

// buffer zwraca bufor siatki detail, wczytany z bazy przy pierwszym użyciu; nil dla innej siatki.
func (x *exec) buffer(grid string) *detail {
	in := x.in
	name := strings.ToLower(grid)
	b := in.grids[name]
	if b == nil || !b.Detail {
		return nil
	}
	t := in.m.bindTable(b)
	if t == nil {
		x.fail(ErrNotSupported, "this machine edits only a detail grid bound to one table")
	}
	d := in.details[name]
	if d == nil {
		d = &detail{}
		in.details[name] = d
	}
	if d.loaded {
		return d
	}
	d.loaded, d.rows, d.removed = true, nil, nil
	if in.isNew || in.rec == nil {
		return d
	}
	m := in.m
	link := x.link(t, b)
	query := "SELECT * FROM " + m.quote(t.Name.Text) + " WHERE " + m.quote(link.Name.Text) + " = " + m.hole(1)
	for i, c := range t.PrimaryKey {
		if i == 0 {
			query += " ORDER BY "
		} else {
			query += ", "
		}
		query += m.quote(c.Name.Text)
	}
	for i, r := range x.queryRows(query, []any{m.toDB(x.key()[0])}, tableKinds(t)) {
		key := pkKey(t, r)
		if key == "" {
			key = fmt.Sprintf("#%d", i)
		}
		d.rows = append(d.rows, &gridRow{key: key, r: r, orig: copyRow(r)})
	}
	return d
}

func copyRow(r *row) *row {
	out := &row{names: append([]string(nil), r.names...), vals: make(map[string]any, len(r.vals))}
	for k, v := range r.vals {
		out.vals[k] = v
	}
	return out
}

func (r *row) set(name string, v any) {
	key := strings.ToLower(name)
	if _, known := r.vals[key]; !known {
		r.names = append(r.names, name)
	}
	r.vals[key] = v
}

// rowRules liczy reguły wiersza siatki (rules in [Siatka] as $row). Kolejność reguł nie ma znaczenia, więc
// liczymy do skutku; sprawdzanie odrzuca zależności w kółko, więc przebiegów jest najwyżej tyle, ile reguł.
func (x *exec) rowRules(grid string, r *row) {
	var decls []*syntax.RulesDecl
	n := 0
	for _, d := range x.in.unit.Tree.Decls {
		if decl, ok := d.(*syntax.RulesDecl); ok && decl.In != nil && strings.EqualFold(decl.In.Text, grid) {
			decls = append(decls, decl)
			n += len(decl.Rules)
		}
	}
	if n == 0 {
		return
	}
	saved, pos := x.scopes, x.pos
	for pass := 0; pass <= n; pass++ {
		changed := false
		for _, decl := range decls {
			x.in.note("rules in ["+decl.In.Text+"]", decl.Pos)
			x.scopes = []map[string]*variable{{}}
			if decl.Row != nil {
				x.scopes[0][strings.ToLower(decl.Row.Text)] = &variable{r}
			}
			for _, stmt := range decl.Rules {
				x.pos = stmt.Pos
				target, ok := stmt.Target.(*syntax.MemberExpr)
				if !ok {
					continue
				}
				v := x.eval(stmt.Value)
				if old, known := r.get(target.Name.Text); !known || !same(old, v) {
					r.set(target.Name.Text, v)
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	x.scopes, x.pos = saved, pos
}

// cells: wartości wiersza dla okna; kolumna wyboru dostaje zapis wskazanego rekordu zamiast klucza.
func (x *exec) cells(grid string, r *row) map[string]any {
	out := make(map[string]any, len(r.names))
	for _, name := range r.names {
		v := r.vals[strings.ToLower(name)]
		if t := x.in.m.columnLookup(x.in.unit, grid, name); t != nil {
			v = x.lookupValue(t, v)
		}
		out[name] = v
	}
	return out
}

// rowOf składa wiersz zdarzenia z tego, co przysłało okno; kolumna wyboru staje się kluczem.
func (x *exec) rowOf(grid string, args map[string]any) (string, *row) {
	key, _ := args["row"].(string)
	r := &row{vals: map[string]any{}}
	values, _ := args["values"].(map[string]any)
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	t := x.in.m.bindTable(x.in.grids[strings.ToLower(grid)])
	for _, name := range names {
		v := fromHost(values[name])
		if chosen, ok := v.(Lookup); ok {
			v = nil
			if lt := x.in.m.columnLookup(x.in.unit, grid, name); lt != nil && len(lt.PrimaryKey) == 1 && chosen.Key != "" {
				v = fromDB(chosen.Key, lt.PrimaryKey[0].Type.Kind, true)
			}
		}
		if t != nil {
			if c := t.Column(name); c != nil {
				v = toColumn(v, c)
			}
		}
		r.set(name, v)
	}
	return key, r
}

func (x *exec) rowHost() RowHost {
	h, ok := x.in.host.(RowHost)
	if !ok {
		x.fail(ErrHost, "the window does not let the program change the rows of a grid")
	}
	return h
}

// push wysyła do okna komórki, które skrypt albo reguły zmieniły względem tego, co okno przysłało.
func (x *exec) push(grid, key string, before, after *row) {
	var h RowHost
	for _, name := range after.names {
		old, known := before.get(name)
		v := after.vals[strings.ToLower(name)]
		if known && same(old, v) {
			continue
		}
		if ctl := x.in.unit.Form.Control(grid); ctl != nil {
			shown := false
			for _, col := range ctl.Columns {
				shown = shown || strings.EqualFold(col.Name, name)
			}
			if !shown {
				continue
			}
		}
		if t := x.in.m.columnLookup(x.in.unit, grid, name); t != nil {
			v = x.lookupValue(t, v)
		}
		if h == nil {
			h = x.rowHost()
		}
		if err := h.SetCell(grid, key, name, v); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
	}
}

// rowEvent obsługuje zdarzenie wiersza siatki związanej z danymi.
func (x *exec) rowEvent(grid, event string, args map[string]any) flow {
	in := x.in
	name := strings.ToLower(grid)
	b := in.grids[name]
	if event != "newrow" && event != "change" && event != "post" && event != "delete" {
		return x.handlers("on", event, grid, x.gridRow(grid, args))
	}
	key, r := x.rowOf(grid, args)
	sent := copyRow(r)
	buf := x.buffer(grid)
	t := in.m.bindTable(b)
	// wiersz, który już znamy, niesie także kolumny, których siatka nie pokazuje (klucz, powiązanie)
	var known *gridRow
	if buf != nil {
		for _, g := range buf.rows {
			if g.key == key {
				known = g
			}
		}
	} else if old := in.shown[name][key]; old != nil {
		known = &gridRow{key: key, r: old, orig: old}
	}
	if known != nil {
		for _, column := range known.r.names {
			if _, has := r.get(column); !has {
				r.set(column, known.r.vals[strings.ToLower(column)])
			}
		}
	}
	switch event {
	case "newrow":
		in.nextRow++
		key = fmt.Sprintf("new/%d", in.nextRow)
		// Wartość domyślną ze schematu, która jest stałą, wiersz dostaje od razu, żeby użytkownik ją widział.
		ctl := in.unit.Form.Control(grid)
		if ctl == nil {
			x.fail(ErrInternal, "the form has no grid %s", grid)
		}
		for _, col := range ctl.Columns {
			var v any
			if t != nil {
				if c := t.Column(col.Name); c != nil && c.Default != nil {
					switch c.Default.Kind {
					case "bool":
						v = strings.EqualFold(c.Default.Text, "true")
					case "text":
						v = c.Default.Text
					case "number":
						if d, ok := ParseDecimal(c.Default.Text); ok {
							v = toColumn(d, c)
						}
					}
				}
			}
			r.set(col.Name, v)
		}
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		if err := x.rowHost().SetRow(grid, "", key, x.shownCells(grid, r)); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
		return flowNext
	case "change":
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		x.push(grid, key, sent, r)
		return flowNext
	case "post":
		if f := x.handlers("on", event, grid, r); f != flowNext {
			return f
		}
		x.rowRules(grid, r)
		x.push(grid, key, sent, r)
		if buf != nil {
			if known != nil {
				known.r = r
			} else {
				buf.rows = append(buf.rows, &gridRow{key: key, r: r})
			}
			return flowNext
		}
		if t == nil {
			x.fail(ErrNotSupported, "the rows of the grid [%s] cannot be saved: its query reads more than one table", grid)
		}
		if known != nil {
			x.updateRow(t, known.orig, r)
			// okno zna odtąd wiersz po własnej zmianie: następny zapis albo usunięcie nie bierze jej za cudzą
			if in.shown[name][key] != nil {
				in.shown[name][key] = r
			}
			return flowNext
		}
		stored := x.insertRow(t, r, nil, nil)
		if newKey := pkKey(t, stored); newKey != "" {
			if in.shown[name] == nil {
				in.shown[name] = map[string]*row{}
			}
			if _, known := in.shown[name][newKey]; !known {
				if in.pageKeys == nil {
					in.pageKeys = map[string][]string{}
				}
				in.pageKeys[name] = append(in.pageKeys[name], newKey) // nowy wiersz stoi na końcu strony
			}
			in.shown[name][newKey] = stored
			x.rowRules(grid, stored)
			if err := x.rowHost().SetRow(grid, key, newKey, x.shownCells(grid, stored)); err != nil {
				panic(stopped{x.host(x.pos, err)})
			}
		}
		return flowNext
	}
	// delete
	if f := x.handlers("before", "delete", grid, r); f != flowNext {
		return f
	}
	switch {
	case buf != nil:
		for i, g := range buf.rows {
			if g.key == key {
				buf.rows = append(buf.rows[:i:i], buf.rows[i+1:]...)
				if g.orig != nil {
					buf.removed = append(buf.removed, g)
				}
				break
			}
		}
	case known != nil && t != nil:
		x.deleteRow(t, known.orig)
	case known == nil:
		// wiersz, którego nie ma jeszcze w bazie, znika tylko z okna
	default:
		x.fail(ErrNotSupported, "the rows of the grid [%s] cannot be deleted: its query reads more than one table", grid)
	}
	return x.handlers("after", "delete", grid, r)
}

// shownCells: komórki wiersza ograniczone do kolumn, które siatka pokazuje.
func (x *exec) shownCells(grid string, r *row) map[string]any {
	all := x.cells(grid, r)
	out := map[string]any{}
	if ctl := x.in.unit.Form.Control(grid); ctl != nil {
		for _, col := range ctl.Columns {
			for name, v := range all {
				if strings.EqualFold(name, col.Name) {
					out[col.Name] = v
				}
			}
		}
	}
	return out
}

func (x *exec) pkWhere(t *schema.Table, r *row, from int) (string, []any) {
	m := x.in.m
	if len(t.PrimaryKey) == 0 {
		x.fail(ErrNotSupported, "the table %s has no primary key, so its rows cannot be changed in a grid", t.Name.Text)
	}
	var b strings.Builder
	var args []any
	for i, c := range t.PrimaryKey {
		if i > 0 {
			b.WriteString(" AND ")
		}
		b.WriteString(m.quote(c.Name.Text) + " = " + m.hole(from+i+1))
		args = append(args, m.toDB(r.vals[strings.ToLower(c.Name.Text)]))
	}
	return b.String(), args
}

// stale sprawdza przed zapisem wiersza, czy nikt go w międzyczasie nie zmienił ani nie usunął (pkt 142).
func (x *exec) stale(t *schema.Table, orig *row) {
	if !x.unchangedRow(t, orig) {
		panic(stopped{&UserError{Code: ErrRecordGone, Text: "the record is no longer there"}})
	}
}

// unchangedRow czyta wiersz ponownie po kluczu i porównuje z tym, co pokazano: różnica zatrzymuje zdarzenie
// konfliktem z nazwami kolumn; false znaczy, że wiersza już nie ma.
func (x *exec) unchangedRow(t *schema.Table, orig *row) bool {
	key := make([]any, len(t.PrimaryKey))
	for i, c := range t.PrimaryKey {
		key[i] = orig.vals[strings.ToLower(c.Name.Text)]
	}
	now := x.byKeyLocked(t, key, true)
	if now == nil {
		return false
	}
	var changed []string
	for _, c := range t.Columns {
		a, known := orig.get(c.Name.Text)
		b, _ := now.get(c.Name.Text)
		if known && !same(a, b) {
			changed = append(changed, c.Name.Text)
		}
	}
	if len(changed) > 0 {
		panic(stopped{&UserError{Code: ErrConflict, Detail: changed, Text: "someone else has changed the record: " + strings.Join(changed, ", ")}})
	}
	return true
}

// insertRow wstawia wiersz i oddaje go tak, jak zapisała go baza; link i parent nadają kolumnę powiązania.
func (x *exec) insertRow(t *schema.Table, r *row, link *schema.Column, parent any) *row {
	m := x.in.m
	var cols []string
	var args []any
	for _, c := range t.Columns {
		v, _ := r.get(c.Name.Text)
		if link != nil && c == link {
			v = parent
		}
		if v == nil && c.Auto {
			continue
		}
		if v == nil && c.NotNull && c.Type.Kind == schema.Text && c.Default == nil {
			v = ""
		}
		if v == nil {
			continue // baza wstawi wartość domyślną albo NULL
		}
		cols = append(cols, m.quote(c.Name.Text))
		args = append(args, m.toDB(toColumn(v, c)))
	}
	holes := make([]string, len(cols))
	for i := range cols {
		holes[i] = m.hole(i + 1)
	}
	id := x.insert(t, "INSERT INTO "+m.quote(t.Name.Text)+" ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(holes, ", ")+")", args)
	x.in.wrote = true
	key := make([]any, len(t.PrimaryKey))
	for i, c := range t.PrimaryKey {
		key[i], _ = r.get(c.Name.Text)
		if key[i] == nil && c.Auto {
			key[i] = x.newKey(id)
		}
	}
	if stored := x.byKey(t, key); stored != nil {
		return stored
	}
	return r
}

// updateRow zapisuje kolumny wiersza, które różnią się od wczytanych.
func (x *exec) updateRow(t *schema.Table, orig, r *row) {
	m := x.in.m
	var sets []string
	var args []any
	for _, c := range t.Columns {
		v, has := r.get(c.Name.Text)
		old, _ := orig.get(c.Name.Text)
		if !has || same(v, old) {
			continue
		}
		if v == nil && c.NotNull && c.Type.Kind == schema.Text {
			v = ""
		}
		args = append(args, m.toDB(toColumn(v, c)))
		sets = append(sets, m.quote(c.Name.Text)+" = "+m.hole(len(args)))
	}
	if len(sets) == 0 {
		return
	}
	x.stale(t, orig)
	where, key := x.pkWhere(t, orig, len(args))
	if _, err := x.tx().Exec("UPDATE "+m.quote(t.Name.Text)+" SET "+strings.Join(sets, ", ")+" WHERE "+where, append(args, key...)); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.wrote = true
}

func (x *exec) deleteRow(t *schema.Table, orig *row) {
	where, key := x.pkWhere(t, orig, 0)
	// wiersz zmieniony przez kogoś innego nie znika po cichu; wiersz, którego już nie ma, to usunięcie udane (pkt 142)
	if !x.unchangedRow(t, orig) {
		return
	}
	if _, err := x.tx().Exec("DELETE FROM "+x.in.m.quote(t.Name.Text)+" WHERE "+where, key); err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.wrote = true
}

// saveDetails zapisuje wiersze siatek detail po zapisie rekordu okna, w tej samej transakcji: usunięte,
// potem zmienione i nowe z kluczem rekordu.
func (x *exec) saveDetails() {
	in := x.in
	for _, d := range in.unit.Tree.Decls {
		b, ok := d.(*syntax.BindDecl)
		if !ok || !b.Detail {
			continue
		}
		name := strings.ToLower(b.Name.Text)
		buf := in.details[name]
		if buf == nil || !buf.loaded {
			continue
		}
		t := in.m.bindTable(b)
		link := x.link(t, b)
		parent := x.key()[0]
		for _, g := range buf.removed {
			x.deleteRow(t, g.orig)
		}
		for _, g := range buf.rows {
			if g.orig == nil {
				x.insertRow(t, g.r, link, parent)
			} else {
				x.updateRow(t, g.orig, g.r)
			}
		}
		buf.loaded = false // następne pytanie o stronę czyta wiersze z kluczami nadanymi przez bazę
		if err := in.host.Refresh(b.Name.Text); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
	}
}

// detailPage oddaje stronę wierszy z bufora siatki detail, w porządku, o który prosi siatka.
func (x *exec) detailPage(grid string, buf *detail, q RowsQuery) ([]GridRow, int) {
	rows := append([]*gridRow(nil), buf.rows...)
	for _, g := range rows {
		x.rowRules(grid, g.r)
	}
	for i := len(q.Sort) - 1; i >= 0; i-- {
		s := q.Sort[i]
		sort.SliceStable(rows, func(a, b int) bool {
			va, _ := rows[a].r.get(s.Column)
			vb, _ := rows[b].r.get(s.Column)
			c := order(va, vb)
			if s.Desc {
				return c > 0
			}
			return c < 0
		})
	}
	total := len(rows)
	if q.Limit > 0 {
		from := min(max(q.Offset, 0), total)
		rows = rows[from:min(from+q.Limit, total)]
	}
	out := make([]GridRow, len(rows))
	for i, g := range rows {
		out[i] = GridRow{Key: g.key, Values: x.cells(grid, g.r)}
	}
	return out, total
}

// order porównuje wartości do sortowania: pusta przed każdą inną, nieporównywalne jako równe.
func order(a, b any) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	if sa, ok := a.(string); ok {
		if sb, ok := b.(string); ok {
			return strings.Compare(strings.ToLower(sa), strings.ToLower(sb))
		}
	}
	c, _ := compare(a, b)
	return c
}

// gridRows: wiersze siatki dla skryptu ([Siatka].count, pętla for): bufor siatki detail albo ostatnio
// pokazana strona innej siatki. Zmiana wiersza w pętli zostaje w buforze i idzie do bazy przy save.
func (x *exec) gridRows(grid string) ([]*row, bool) {
	name := strings.ToLower(grid)
	if _, bound := x.in.grids[name]; !bound {
		return nil, false
	}
	var out []*row
	if buf := x.buffer(grid); buf != nil {
		for _, g := range buf.rows {
			x.rowRules(grid, g.r)
			out = append(out, g.r)
		}
		if err := x.in.host.Refresh(grid); err != nil {
			panic(stopped{x.host(x.pos, err)})
		}
		return out, true
	}
	// kolejność strony, a nie napisów kluczy: "10" stoi po "9"
	for _, key := range x.in.pageKeys[name] {
		if r := x.in.shown[name][key]; r != nil {
			out = append(out, r)
		}
	}
	return out, true
}

// fill przepisuje kolumny wiersza źródłowego do celu po nazwach (spec, rozdz. 12): do wiersza siatki albo do
// pól pojemnika czy okna. Klucza celu nie nadpisuje.
func (x *exec) fill(s *syntax.FillStmt) {
	if box, isRef := s.Target.(*syntax.FormRef); isRef {
		source := x.fillSource(s.Source)
		if source == nil {
			return // zapytanie nie znalazło wiersza: nie ma czego przepisać
		}
		in := x.in
		for _, ctl := range inside(in.unit.Form, box.Name.Text, "") {
			if k, _ := in.unit.Form.Kind(ctl.Kind); !k.Value {
				continue
			}
			v, has := source.get(ctl.Name)
			if !has || in.table != nil && isKey(in.table, ctl.Name) {
				continue
			}
			x.set(control{ctl.Name}, "value", v)
		}
		return
	}
	target, ok := x.eval(s.Target).(*row)
	if !ok {
		x.fail(ErrInternal, "fill needs a row, a group or the window")
	}
	source := x.fillSource(s.Source)
	if source == nil {
		return
	}
	table := x.rowTable(target)
	for _, name := range source.names {
		if table != nil && isKey(table, name) {
			continue
		}
		if _, has := target.get(name); has || !s.Matching {
			target.set(name, source.vals[strings.ToLower(name)])
		}
	}
}

// fillSource: wiersz źródłowy fill. Zapytanie z jedną kolumną też daje tu wiersz, nie samą wartość.
func (x *exec) fillSource(e syntax.Expr) *row {
	for {
		p, ok := e.(*syntax.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	if q, ok := e.(*syntax.SQLExpr); ok {
		if sel, isSelect := q.Query.(*syntax.SelectQuery); isSelect {
			x.pos = q.Pos
			if rows := x.selectRows(sel); len(rows) > 0 {
				return rows[0]
			}
			return nil
		}
	}
	r, _ := x.eval(e).(*row)
	return r
}

func isKey(t *schema.Table, column string) bool {
	for _, c := range t.PrimaryKey {
		if strings.EqualFold(c.Name.Text, column) {
			return true
		}
	}
	return false
}

// rowTable: tabela siatki, w której buforze stoi wiersz; nil, gdy wiersz nie należy do siatki okna.
func (x *exec) rowTable(r *row) *schema.Table {
	for name, d := range x.in.details {
		for _, g := range d.rows {
			if g.r == r {
				return x.in.m.bindTable(x.in.grids[name])
			}
		}
	}
	return nil
}

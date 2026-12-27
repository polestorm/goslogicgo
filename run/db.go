package run

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sqltext"
	"github.com/polestorm/goslogicgo/syntax"
)

// Codes of the errors that come from the database.
const (
	ErrNoDatabase = "run.no-database" // the program asks the database and the machine was given none
	ErrDatabase   = "run.database"    // the database refused a query
	ErrConflict   = "run.conflict"    // someone else changed the record since the window read it
	ErrRecordGone = "run.record-gone" // the record the window was to show or save is no longer there
	ErrUnsaved    = "run.unsaved"     // first, prior, next or last in a window with changes that were not saved
)

// Database is the database of a program. The machine opens one transaction for an event that asks the
// database and ends it when the event ends: Commit after success, Rollback after an error.
type Database interface {
	Begin() (Tx, error)
}

// MaxRows is the number of rows one query may return; a longer result stops the event with run.limit.
const MaxRows = 100_000

// ErrTooManyRows is what Query returns when a result has more than MaxRows rows.
var ErrTooManyRows = errors.New("the query returned more than 100000 rows")

// Tx is one transaction. Values pass as nil, int64, float64, string, []byte, bool and time.Time, as with
// database/sql.
type Tx interface {
	// Query returns the names of the columns and all rows. It reads no further than MaxRows rows: for a longer
	// result it returns ErrTooManyRows, so that one query cannot take all the memory.
	Query(sql string, args []any) (columns []string, rows [][]any, err error)
	// Exec runs a statement and returns the key the database gave an inserted row, or 0.
	Exec(sql string, args []any) (insertID int64, err error)
	Commit() error
	Rollback() error
}

// row to wiersz z bazy: wynik zapytania, rekord z @Tabela(…) albo wiersz siatki.
type row struct {
	names []string       // kolumny w kolejności wyniku
	vals  map[string]any // nazwa małymi literami → wartość
}

func (r *row) get(name string) (any, bool) {
	v, ok := r.vals[strings.ToLower(name)]
	return v, ok
}

// tx zwraca transakcję zdarzenia, otwierając ją przy pierwszym użyciu.
func (x *exec) tx() Tx {
	if x.in.tx != nil {
		return x.in.tx
	}
	db := x.in.m.opts.Database
	if db == nil {
		x.fail(ErrNoDatabase, "the program asks the database, and the machine was given none")
	}
	tx, err := db.Begin()
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	x.in.tx = tx
	return tx
}

// end kończy transakcję zdarzenia.
func (in *Instance) end(commit bool) error {
	if in.tx == nil {
		return nil
	}
	tx := in.tx
	in.tx = nil
	if commit {
		return tx.Commit()
	}
	return tx.Rollback()
}

// toDB zamienia wartość maszyny na wartość dla sterownika.
func (m *Machine) toDB(v any) any {
	switch v := v.(type) {
	case Decimal:
		if n, ok := v.Int64(); ok {
			return n
		}
		if m.dialect != sqltext.SQLite {
			// serwer czyta liczbę z tekstu dokładnie; liczba zmiennoprzecinkowa gubi cyfry po kilkunastej
			// (pkt 113, 175). SQLite i tak przechowuje takie liczby binarnie.
			return v.String()
		}
		f, _ := strconv.ParseFloat(v.String(), 64)
		return f
	case time.Time:
		return formatTime(v)
	case bool:
		if m.dialect == sqltext.SQLite {
			if v {
				return int64(1)
			}
			return int64(0)
		}
	case control:
		return v.name
	case library.File:
		// sprawdzanie tego nie przepuszcza; tu trafia tylko wartość o typie nieznanym przed uruchomieniem
		panic(stopped{&Error{Code: ErrNotSupported, Msg: "a file cannot go into a query"}})
	}
	return v
}

// badValue zatrzymuje zdarzenie: baza oddała wartość, której nie da się przeczytać jako typ kolumny. Bez tego
// program liczyłby dalej z zerem zamiast z tym, co jest w bazie.
func badValue(v any, want string) {
	panic(stopped{&Error{Code: ErrDatabase, Msg: fmt.Sprintf("the database returned %q, which is not %s", fmt.Sprint(v), want)}})
}

// fromDB zamienia wartość sterownika na wartość maszyny; kind to typ kolumny, gdy jest znany. Wartość, która
// nie jest liczbą w kolumnie liczbowej, zatrzymuje zdarzenie (badValue).
func fromDB(v any, kind schema.Kind, known bool) any {
	if b, ok := v.([]byte); ok {
		v = string(b)
	}
	if v == nil {
		return nil
	}
	if !known {
		switch v := v.(type) {
		case float64:
			d, _ := ParseDecimal(strconv.FormatFloat(v, 'f', -1, 64))
			return d
		case int:
			return int64(v)
		}
		return v
	}
	switch kind {
	case schema.Int:
		switch v := v.(type) {
		case int64:
			return v
		case float64:
			if v != math.Trunc(v) || math.Abs(v) >= 1<<63 {
				badValue(v, "an integer")
			}
			return int64(v)
		case string:
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				// liczba całkowita zapisana z ułamkiem zerowym ("3.00") jest dalej liczbą całkowitą
				d, parsed := ParseDecimal(strings.TrimSpace(v))
				whole, ok := d.Int64()
				if !parsed || !ok {
					badValue(v, "an integer")
				}
				return whole
			}
			return n
		case bool:
			if v {
				return int64(1)
			}
			return int64(0)
		}
	case schema.Decimal:
		switch v := v.(type) {
		case int64:
			return NewDecimal(v, 0)
		case float64:
			d, ok := ParseDecimal(strconv.FormatFloat(v, 'f', -1, 64))
			if !ok {
				badValue(v, "a number the program can hold")
			}
			return d
		case string:
			d, ok := ParseDecimal(strings.TrimSpace(v))
			if !ok {
				badValue(v, "a number")
			}
			return d
		}
	case schema.Bool:
		switch v := v.(type) {
		case bool:
			return v
		case int64:
			return v != 0
		case string:
			return v == "1" || strings.EqualFold(v, "true")
		}
	case schema.Date, schema.DateTime:
		switch v := v.(type) {
		case time.Time:
			return v
		case string:
			for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05", time.RFC3339} {
				if t, err := time.Parse(layout, v); err == nil {
					return t
				}
			}
			return nil
		}
	case schema.Text:
		if s, ok := v.(string); ok && s == "" {
			return nil
		}
	}
	return v
}

// params liczy wartości parametrów zapytania.
// render pisze zapytanie dla bazy i liczy jego parametry. Liczba dziesiętna z ułamkiem idzie do MySQL
// i PostgreSQL jako tekst (pkt 175); gdzie nie trafia wprost do kolumny, zapytanie dostaje przy niej rzutowanie
// na liczbę, bo dwa takie parametry porównane ze sobą porównałyby się jak teksty.
func (x *exec) render(q syntax.Query) (string, []any, error) {
	m := x.in.m
	text, err := sqltext.Render(q, m.dialect, m.prog.Schema)
	if err != nil {
		return "", nil, err
	}
	args, decimal := x.params(text)
	if m.dialect == sqltext.SQLite {
		return text.SQL, args, nil
	}
	var exact []int
	for i, p := range text.Params {
		if _, isText := args[i].(string); isText && p.Kind == sqltext.ParamExpr && !p.Stored && decimal[i] {
			exact = append(exact, i)
		}
	}
	if len(exact) > 0 {
		if text, err = sqltext.RenderExact(q, m.dialect, m.prog.Schema, exact); err != nil {
			return "", nil, err
		}
	}
	return text.SQL, args, nil
}

// params liczy parametry zapytania; decimal mówi, które z nich niosą liczbę dziesiętną.
func (x *exec) params(text sqltext.Text) (args []any, decimal []bool) {
	args, decimal = make([]any, len(text.Params)), make([]bool, len(text.Params))
	for i, p := range text.Params {
		switch p.Kind {
		case sqltext.ParamExpr:
			v := x.eval(p.Expr)
			switch {
			case v == nil && p.EmptyText:
				v = "" // pusty tekst w kolumnie not null idzie do bazy jako '', tak jak przy save (pkt 135)
			case v == nil && !p.Stored:
				v = x.emptyField(p.Expr)
			}
			if p.Column != nil {
				v = toColumn(v, p.Column)
			}
			if _, ok := v.(Decimal); ok {
				decimal[i] = true
			}
			args[i] = x.in.m.toDB(v)
		case sqltext.ParamText:
			args[i] = p.Text
		case sqltext.ParamToday, sqltext.ParamNow:
			if x.in.m.opts.Today == nil {
				x.fail(ErrHost, "the machine was given no date for today()")
			}
			now := x.in.m.opts.Today()
			if p.Kind == sqltext.ParamToday {
				args[i] = now.Format("2006-01-02")
			} else {
				args[i] = now.Format("2006-01-02 15:04:05")
			}
		}
	}
	return args, decimal
}

// emptyField: puste pole tekstowe wchodzi do zapytania jako pusty tekst, a puste pole zaznaczenia jako fałsz
// (pkt 135); każda inna pusta wartość zostaje pusta.
func (x *exec) emptyField(e syntax.Expr) any {
	for {
		p, ok := e.(*syntax.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	ref, ok := e.(*syntax.FormRef)
	if !ok || x.in.unit.Form == nil {
		return nil
	}
	ctl := x.in.unit.Form.Control(ref.Name.Text)
	if ctl == nil || x.in.lookupTable(ctl.Name) != nil {
		return nil
	}
	k, _ := x.in.unit.Form.Kind(ctl.Kind)
	switch kind := k.Types["value"]; {
	case kind == "text" || kind == "" && strings.EqualFold(ctl.Kind, "edit"):
		return ""
	case kind == "bool" || kind == "" && strings.EqualFold(ctl.Kind, "check"):
		return false
	}
	return nil
}

// kinds: typy kolumn wyniku select, tam gdzie wynikają ze schematu.
func (m *Machine) kinds(q *syntax.SelectQuery) map[string]schema.Kind {
	out := map[string]schema.Kind{}
	s := m.prog.Schema
	if s == nil || q == nil {
		return out
	}
	type source struct {
		name  string
		table *schema.Table
	}
	var sources []source
	add := func(src syntax.TableSource) {
		name := src.Table.Text
		if src.Alias != nil {
			name = src.Alias.Text
		}
		sources = append(sources, source{name, s.Table(src.Table.Text)})
	}
	if q.From != nil {
		add(*q.From)
	}
	for _, j := range q.Joins {
		add(j.Source)
	}
	find := func(c *syntax.SQLColumn) (schema.Kind, bool) {
		for _, src := range sources {
			if src.table == nil || c.Table != nil && !strings.EqualFold(c.Table.Text, src.name) {
				continue
			}
			if col := src.table.Column(c.Name.Text); col != nil {
				return col.Type.Kind, true
			}
		}
		return 0, false
	}
	for _, item := range q.Items {
		switch {
		case item.Star:
			for _, src := range sources {
				if src.table == nil || item.Table != nil && !strings.EqualFold(item.Table.Text, src.name) {
					continue
				}
				for _, col := range src.table.Columns {
					out[strings.ToLower(col.Name.Text)] = col.Type.Kind
				}
			}
		default:
			c, ok := item.Expr.(*syntax.SQLColumn)
			if !ok {
				if call, isCall := item.Expr.(*syntax.SQLCall); isCall && len(call.Args) == 1 && (call.Func == "sum" || call.Func == "min" || call.Func == "max") {
					c, ok = call.Args[0].(*syntax.SQLColumn)
				}
			}
			if !ok {
				// wartość wyliczona: typ mówi cast, round daje liczbę dziesiętną, count całkowitą
				if item.Alias == nil {
					continue
				}
				name := strings.ToLower(item.Alias.Text)
				switch e := item.Expr.(type) {
				case *syntax.SQLCast:
					if kind, known := castKinds[strings.ToLower(e.Type.Text)]; known {
						out[name] = kind
					}
				case *syntax.SQLCall:
					switch strings.ToLower(e.Func) {
					case "round":
						out[name] = schema.Decimal
					case "count":
						out[name] = schema.Int
					}
				}
				continue
			}
			if kind, found := find(c); found {
				name := c.Name.Text
				if item.Alias != nil {
					name = item.Alias.Text
				}
				out[strings.ToLower(name)] = kind
			}
		}
	}
	// typy policzone przez sprawdzenie programu mają pierwszeństwo: znają także kolumny wyliczane (pkt 138)
	for _, c := range m.prog.Columns[q] {
		if c.Known && c.Name != "" {
			out[strings.ToLower(c.Name)] = c.Kind
		}
	}
	return out
}

var castKinds = map[string]schema.Kind{"text": schema.Text, "int": schema.Int, "decimal": schema.Decimal,
	"bool": schema.Bool, "date": schema.Date, "datetime": schema.DateTime}

// selectRows wykonuje select i oddaje wiersze z wartościami maszyny.
func (x *exec) selectRows(q *syntax.SelectQuery) []*row {
	query, args, err := x.render(q)
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	return x.queryRows(query, args, x.in.m.kinds(q))
}

func (x *exec) queryRows(sql string, args []any, kinds map[string]schema.Kind) []*row {
	names, raw, err := x.tx().Query(sql, args)
	if errors.Is(err, ErrTooManyRows) || len(raw) > MaxRows {
		x.fail(ErrLimit, "the query returned more than %d rows; narrow it with where or limit", MaxRows)
	}
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	out := make([]*row, 0, len(raw))
	for _, values := range raw {
		x.step()
		r := &row{names: names, vals: make(map[string]any, len(names))}
		for i, name := range names {
			if i >= len(values) {
				break
			}
			key := strings.ToLower(name)
			kind, known := kinds[key]
			r.vals[key] = fromDB(values[i], kind, known)
		}
		out = append(out, r)
	}
	return out
}

// sql liczy wyrażenie sql( … ) użyte jako wartość: jedna kolumna daje wartość, kilka daje wiersz; zapytanie
// zmieniające dane nie daje nic.
func (x *exec) sql(e *syntax.SQLExpr) any {
	x.pos = e.Pos
	switch q := e.Query.(type) {
	case *syntax.SelectQuery:
		rows := x.selectRows(q)
		if len(rows) == 0 {
			return nil
		}
		if len(rows[0].names) == 1 {
			v := rows[0].vals[strings.ToLower(rows[0].names[0])]
			// wartość wyliczona bez nazwy: typ zna sprawdzenie programu (pkt 138)
			if cols := x.in.m.prog.Columns[q]; len(cols) == 1 && cols[0].Known && cols[0].Name == "" {
				if d, isDecimal := v.(Decimal); isDecimal {
					v = d.String()
				}
				return fromDB(v, cols[0].Kind, true)
			}
			if len(q.Items) == 1 {
				if cast, ok := q.Items[0].Expr.(*syntax.SQLCast); ok {
					if kind, known := castKinds[strings.ToLower(cast.Type.Text)]; known {
						if d, isDecimal := v.(Decimal); isDecimal {
							v = d.String()
						}
						v = fromDB(v, kind, true)
					}
				}
			}
			return v
		}
		return rows[0]
	case nil:
		x.fail(ErrInternal, "a query that was not parsed")
	default:
		query, args, err := x.render(q)
		if err != nil {
			x.fail(ErrDatabase, "%v", err)
		}
		if _, err := x.tx().Exec(query, args); err != nil {
			x.fail(ErrDatabase, "%v", err)
		}
		x.in.wrote = true
	}
	return nil
}

// quote zapisuje nazwę w cudzysłowie silnika.
func (m *Machine) quote(name string) string {
	if m.dialect == sqltext.MySQL {
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// hole: znak parametru o numerze n (od 1).
func (m *Machine) hole(n int) string {
	if m.dialect == sqltext.PostgreSQL {
		return "$" + strconv.Itoa(n)
	}
	return "?"
}

// tableKinds: typy kolumn tabeli.
func tableKinds(t *schema.Table) map[string]schema.Kind {
	out := map[string]schema.Kind{}
	for _, c := range t.Columns {
		out[strings.ToLower(c.Name.Text)] = c.Type.Kind
	}
	return out
}

// byKey czyta jeden wiersz tabeli po kluczu głównym; nil, gdy go nie ma.
// insertText pisze polecenie wstawiające nowy wiersz, dla rekordu okna i dla wiersza siatki tak samo (pkt 175):
// pusta wartość zostawia kolumnę bazie, która wstawi wartość domyślną, numer albo NULL; pusty tekst w kolumnie
// not null bez wartości domyślnej idzie jako ” (spec, rozdz. 12).
func (m *Machine) insertText(t *schema.Table, get func(c *schema.Column) any) (string, []any) {
	var cols, holes []string
	var args []any
	for _, c := range t.Columns {
		v := get(c)
		if v == nil && !c.Auto && c.NotNull && c.Type.Kind == schema.Text && c.Default == nil {
			v = ""
		}
		if v == nil {
			continue
		}
		args = append(args, m.toDB(toColumn(v, c)))
		cols = append(cols, m.quote(c.Name.Text))
		holes = append(holes, m.hole(len(args)))
	}
	if len(cols) == 0 && m.dialect != sqltext.MySQL {
		return "INSERT INTO " + m.quote(t.Name.Text) + " DEFAULT VALUES", nil
	}
	return "INSERT INTO " + m.quote(t.Name.Text) + " (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(holes, ", ") + ")", args
}

// formatTime zapisuje datę; godzinę dopisuje tylko wtedy, gdy nie jest północą.
func formatTime(v time.Time) string {
	if h, m, s := v.Clock(); h == 0 && m == 0 && s == 0 {
		return v.Format("2006-01-02")
	}
	return v.Format("2006-01-02 15:04:05")
}

// keyWhere pisze warunek „klucz główny równy key” i jego parametry; from to liczba parametrów, które
// polecenie ma już przed nim.
func (m *Machine) keyWhere(t *schema.Table, key []any, from int) (string, []any) {
	var b strings.Builder
	args := make([]any, 0, len(t.PrimaryKey))
	for i, c := range t.PrimaryKey {
		if i > 0 {
			b.WriteString(" AND ")
		}
		b.WriteString(m.quote(c.Name.Text) + " = " + m.hole(from+i+1))
		var v any
		if i < len(key) {
			v = key[i]
		}
		args = append(args, m.toDB(v))
	}
	return b.String(), args
}

// key: wartości klucza głównego tabeli t w tym wierszu.
func (r *row) key(t *schema.Table) []any {
	key := make([]any, len(t.PrimaryKey))
	for i, c := range t.PrimaryKey {
		key[i] = r.vals[strings.ToLower(c.Name.Text)]
	}
	return key
}

func (x *exec) byKey(t *schema.Table, key []any) *row { return x.byKeyLocked(t, key, false) }

// byKeyLocked czyta wiersz po kluczu; z lock wiersz zostaje zablokowany do końca transakcji tam, gdzie silnik
// to umie (SQLite i tak puszcza zapisy po kolei).
func (x *exec) byKeyLocked(t *schema.Table, key []any, lock bool) *row {
	if len(key) != len(t.PrimaryKey) {
		x.fail(ErrInternal, "table %s has a key of %d columns, and %d values were given", t.Name.Text, len(t.PrimaryKey), len(key))
	}
	m := x.in.m
	where, args := m.keyWhere(t, key, 0)
	query := "SELECT * FROM " + m.quote(t.Name.Text) + " WHERE " + where
	if lock && m.dialect != sqltext.SQLite {
		query += " FOR UPDATE"
	}
	rows := x.queryRows(query, args, tableKinds(t))
	if len(rows) == 0 {
		return nil
	}
	return rows[0]
}

// insert wstawia wiersz i oddaje klucz nadany przez bazę albo 0. PostgreSQL nie podaje klucza ostatniego
// wiersza, więc tam pytamy o niego w samym poleceniu (returning).
// newKey: klucz, który baza nadała nowemu wierszowi. Zero znaczy, że baza go nie podała; taki wiersz zostałby
// w oknie „nowym” i następny zapis dopisałby go drugi raz, więc zdarzenie się zatrzymuje.
func (x *exec) newKey(id int64) int64 {
	if id == 0 {
		x.fail(ErrDatabase, "the database gave no key for the new row")
	}
	return id
}

func (x *exec) insert(t *schema.Table, query string, args []any) int64 {
	m := x.in.m
	if m.dialect == sqltext.PostgreSQL && len(t.PrimaryKey) == 1 && t.PrimaryKey[0].Auto {
		_, rows, err := x.tx().Query(query+" RETURNING "+m.quote(t.PrimaryKey[0].Name.Text), args)
		if err != nil {
			x.fail(ErrDatabase, "%v", err)
		}
		if len(rows) == 1 && len(rows[0]) == 1 {
			if id, ok := fromDB(rows[0][0], schema.Int, true).(int64); ok {
				return id
			}
		}
		return 0
	}
	id, err := x.tx().Exec(query, args)
	if err != nil {
		x.fail(ErrDatabase, "%v", err)
	}
	return id
}

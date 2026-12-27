// Package sqltext turns the query of a sql( … ) expression into the text one database engine takes.
//
// Nothing a script computes ever becomes part of that text: every value, and every text literal of the
// query, is a parameter (ADR 0002, K7). The text depends only on the query, the schema and the engine, so the
// same program gives the same text on every run (K9).
package sqltext

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Dialect is a database engine.
type Dialect int

// The engines of ADR 0001.
const (
	SQLite Dialect = iota
	MySQL
	PostgreSQL
)

// DialectOf returns the engine a schema file names ("sqlite", "mysql", "postgresql").
// MySQLLikeCollation is the collation a like written for MySQL names: letters of different case are equal and
// letters with and without a mark are not, as with ILIKE on PostgreSQL. It needs a utf8mb4 connection.
const MySQLLikeCollation = "utf8mb4_0900_as_ci"

func DialectOf(name string) (Dialect, bool) {
	switch name {
	case "sqlite":
		return SQLite, true
	case "mysql":
		return MySQL, true
	case "postgresql":
		return PostgreSQL, true
	}
	return 0, false
}

// ParamKind says where the value of a parameter comes from.
type ParamKind int

const (
	// ParamExpr is a value of the script: Param.Expr is evaluated when the query runs.
	ParamExpr ParamKind = iota
	// ParamText is a text literal of the query: Param.Text.
	ParamText
	// ParamToday is the date of today(), which the machine gets from outside.
	ParamToday
	// ParamNow is the date and time of current_timestamp, which the machine gets from outside.
	ParamNow
)

// Param is one parameter of a query, in the order of its placeholders.
type Param struct {
	Kind ParamKind
	Expr syntax.Expr
	Text string
	// Stored is set for a value an insert or an update writes into a column as it is. Such a value stays
	// empty when it is empty; anywhere else an empty text field counts as '' and an empty check as false
	// (ADR 0001, decision 135).
	Stored bool
	// EmptyText is set for a stored value whose column is a text that cannot be null: an empty value is
	// written there as '' and not as null, the same way save writes a record.
	EmptyText bool
	// Column is the column a stored value goes to, when the schema knows it: a decimal number is rounded to
	// its places (ADR 0001, decision 114).
	Column *schema.Column
}

// Text is a query ready for database/sql.
type Text struct {
	SQL    string
	Params []Param
}

// Stable codes of the errors of Render.
const (
	ErrNoQuery     = "sqltext.no-query"    // the expression has no parsed query
	ErrUnsupported = "sqltext.unsupported" // a part of a query this package cannot write for the engine
)

// Error is an error of Render.
type Error struct {
	Code string
	Msg  string
}

func (e *Error) Error() string { return e.Code + ": " + e.Msg }

// Render writes query for the engine. The schema gives names their declared spelling; it may be nil.
func Render(query syntax.Query, d Dialect, s *schema.Schema) (text Text, err error) {
	return RenderExact(query, d, s, nil)
}

// RenderExact is Render for a run in which the parameters with the given indexes (in Text.Params) carry a
// decimal number as a text. MySQL and PostgreSQL get such a parameter in a cast to a number, so that it
// compares as a number also where no column gives it a type; a stored parameter and SQLite need no cast. The
// parameters and their order are those of Render.
func RenderExact(query syntax.Query, d Dialect, s *schema.Schema, exact []int) (text Text, err error) {
	if query == nil {
		return Text{}, &Error{ErrNoQuery, "the query was not parsed"}
	}
	r := &renderer{d: d, schema: s}
	for _, i := range exact {
		if r.exact == nil {
			r.exact = map[int]bool{}
		}
		r.exact[i] = true
	}
	defer func() {
		if p := recover(); p != nil {
			e, ok := p.(*Error)
			if !ok {
				panic(p)
			}
			text, err = Text{}, e
		}
	}()
	switch q := query.(type) {
	case *syntax.SelectQuery:
		r.sel(q)
	case *syntax.InsertQuery:
		t := r.push(syntax.TableSource{Table: q.Table})
		r.w("INSERT INTO ", r.table(q.Table), " (")
		for i, c := range q.Columns {
			r.sep(i)
			r.w(r.ident(columnName(t, c.Text)))
		}
		r.w(") VALUES (")
		for i, v := range q.Values {
			r.sep(i)
			var name string
			if i < len(q.Columns) {
				name = q.Columns[i].Text
			}
			r.stored(v, t, name)
		}
		r.w(")")
	case *syntax.UpdateQuery:
		t := r.push(syntax.TableSource{Table: q.Table})
		r.w("UPDATE ", r.table(q.Table), " SET ")
		for i, set := range q.Set {
			r.sep(i)
			r.w(r.ident(columnName(t, set.Column.Text)), " = ")
			r.stored(set.Value, t, set.Column.Text)
		}
		r.w(" WHERE ")
		r.node(q.Where)
	case *syntax.DeleteQuery:
		r.push(syntax.TableSource{Table: q.Table})
		r.w("DELETE FROM ", r.table(q.Table), " WHERE ")
		r.node(q.Where)
	default:
		return Text{}, &Error{ErrUnsupported, "an unknown kind of query"}
	}
	return Text{SQL: r.b.String(), Params: r.params}, nil
}

// stored pisze wartość, którą insert albo update zapisuje w kolumnie: sama wartość skryptu zostaje pusta,
// gdy jest pusta; w wyrażeniu obowiązuje już reguła z pkt 135. Liczba dziesiętna ma w kolumnie najwyżej tyle
// miejsc, ile kolumna (pkt 114): wartość skryptu zaokrągla maszyna, a wyrażenie baza; SQLite nie robi tego sam,
// bo decimal(12,2) jest dla niego tylko nazwą.
func (r *renderer) stored(n syntax.SQLNode, t *schema.Table, column string) {
	_, r.storing = n.(*syntax.SQLValue)
	r.emptyText, r.into = false, nil
	if t != nil {
		if c := t.Column(column); c != nil {
			r.emptyText, r.into = c.NotNull && c.Type.Kind == schema.Text, c
		}
	}
	if !r.storing && r.d == SQLite && r.into != nil && r.into.Type.Kind == schema.Decimal {
		r.w("ROUND(")
		r.node(n)
		r.w(", ", strconv.Itoa(r.into.Type.Scale), ")")
	} else {
		r.node(n)
	}
	r.storing, r.emptyText, r.into = false, false, nil
}

// source to tabela widoczna w zapytaniu pod nazwą albo aliasem.
type source struct {
	name  string // nazwa, pod którą zapytanie ją widzi, w pisowni z deklaracji
	table *schema.Table
}

type renderer struct {
	storing   bool           // pisana jest wartość zapisywana wprost w kolumnie
	emptyText bool           // jej kolumna to tekst not null
	into      *schema.Column // kolumna, do której trafia zapisywana wartość
	d         Dialect
	schema    *schema.Schema
	b         strings.Builder
	params    []Param
	sources   []source // tabele bieżącego zapytania i zapytań zewnętrznych
	aliases   []string // aliasy kolumn w pisowni z deklaracji
	// Wyrażenia aliasów (równolegle do aliases) i znak, że renderer pisze HAVING: tam alias z listy select
	// zastępuje jego wyrażenie, bo PostgreSQL nie zna aliasów w HAVING.
	aliasExprs []syntax.SQLNode
	having     bool
	exact      map[int]bool // parametry niosące liczbę dziesiętną jako tekst (RenderExact)
	// asText: wartości stojące tam, gdzie zapytanie chce tekstu (argument funkcji tekstowej, like, ||); takiej
	// rzutowanie na liczbę by szkodziło: upper(numeric) nie istnieje w PostgreSQL, a MySQL dopisałby zera
	asText    map[*syntax.SQLValue]bool
	plainText bool // pisany właśnie parametr jest taką wartością
}

func (r *renderer) fail(format string, args ...any) {
	panic(&Error{ErrUnsupported, fmt.Sprintf(format, args...)})
}

func (r *renderer) w(parts ...string) {
	for _, p := range parts {
		r.b.WriteString(p)
	}
}

func (r *renderer) sep(i int) {
	if i > 0 {
		r.w(", ")
	}
}

// ident zapisuje nazwę w cudzysłowie silnika; znak cudzysłowu w nazwie jest podwajany.
func (r *renderer) ident(name string) string {
	if r.d == MySQL {
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// table: nazwa tabeli w pisowni ze schematu.
func (r *renderer) table(name syntax.Name) string {
	if r.schema != nil {
		if t := r.schema.Table(name.Text); t != nil {
			return r.ident(t.Name.Text)
		}
	}
	return r.ident(name.Text)
}

func columnName(t *schema.Table, name string) string {
	if t != nil {
		if c := t.Column(name); c != nil {
			return c.Name.Text
		}
	}
	return name
}

// push dodaje tabelę do widocznych i zwraca jej opis ze schematu.
func (r *renderer) push(src syntax.TableSource) *schema.Table {
	var t *schema.Table
	if r.schema != nil {
		t = r.schema.Table(src.Table.Text)
	}
	name := src.Table.Text
	if t != nil {
		name = t.Name.Text
	}
	if src.Alias != nil {
		name = src.Alias.Text
	}
	r.sources = append(r.sources, source{name, t})
	return t
}

// text zaznacza wartości ze skryptu, które stoją wprost (także w nawiasie) w miejscu na tekst.
func (r *renderer) text(nodes ...syntax.SQLNode) {
	for _, n := range nodes {
		for {
			p, ok := n.(*syntax.SQLParen)
			if !ok {
				break
			}
			n = p.X
		}
		if v, ok := n.(*syntax.SQLValue); ok {
			if r.asText == nil {
				r.asText = map[*syntax.SQLValue]bool{}
			}
			r.asText[v] = true
		}
	}
}

func (r *renderer) param(p Param) {
	r.params = append(r.params, p)
	cast := r.exact[len(r.params)-1] && !p.Stored && !r.plainText && r.d != SQLite
	if cast {
		r.w("CAST(")
	}
	if r.d == PostgreSQL {
		r.w("$", strconv.Itoa(len(r.params)))
	} else {
		r.w("?")
	}
	if cast {
		// skala jak w dzieleniu (pkt 113)
		r.w(map[Dialect]string{MySQL: " AS DECIMAL(65,10))", PostgreSQL: " AS NUMERIC)"}[r.d])
	}
}

func (r *renderer) from(src syntax.TableSource) {
	r.w(r.table(src.Table))
	if src.Alias != nil {
		r.w(" AS ", r.ident(src.Alias.Text))
	}
}

func (r *renderer) sel(q *syntax.SelectQuery) {
	outer, outerAliases := len(r.sources), len(r.aliases)
	if q.From != nil {
		r.push(*q.From)
	}
	for _, j := range q.Joins {
		r.push(j.Source)
	}
	for _, item := range q.Items {
		if item.Alias != nil {
			r.aliases = append(r.aliases, item.Alias.Text)
			r.aliasExprs = append(r.aliasExprs, item.Expr)
		}
	}
	r.w("SELECT ")
	if q.Distinct {
		r.w("DISTINCT ")
	}
	for i, item := range q.Items {
		r.sep(i)
		switch {
		case item.Star && item.Table != nil:
			r.w(r.ident(r.sourceName(item.Table.Text)), ".*")
		case item.Star:
			r.w("*")
		default:
			r.node(item.Expr)
			if item.Alias != nil {
				r.w(" AS ", r.ident(item.Alias.Text))
			}
		}
	}
	if q.From != nil {
		r.w(" FROM ")
		r.from(*q.From)
	}
	for _, j := range q.Joins {
		if j.Left {
			r.w(" LEFT JOIN ")
		} else {
			r.w(" JOIN ")
		}
		r.from(j.Source)
		r.w(" ON ")
		r.node(j.On)
	}
	if q.Where != nil {
		r.w(" WHERE ")
		r.node(q.Where)
	}
	for i, g := range q.GroupBy {
		if i == 0 {
			r.w(" GROUP BY ")
		}
		r.sep(i)
		r.node(g)
	}
	if q.Having != nil {
		r.w(" HAVING ")
		r.having = true
		r.node(q.Having)
		r.having = false
	}
	for i, o := range q.OrderBy {
		if i == 0 {
			r.w(" ORDER BY ")
		}
		r.sep(i)
		r.node(o.Expr)
		if o.Desc {
			r.w(" DESC")
		}
	}
	if q.Limit != nil {
		r.w(" LIMIT ")
		r.node(q.Limit)
	}
	r.sources, r.aliases, r.aliasExprs = r.sources[:outer], r.aliases[:outerAliases], r.aliasExprs[:outerAliases]
}

// aliased zwraca wyrażenie aliasu z listy select, gdy nazwa bez tabeli nie jest kolumną żadnego źródła.
func (r *renderer) aliased(c *syntax.SQLColumn) syntax.SQLNode {
	if c.Table != nil {
		return nil
	}
	if _, col := r.column(c); col != nil {
		return nil
	}
	for i := len(r.aliases) - 1; i >= 0; i-- {
		if strings.EqualFold(r.aliases[i], c.Name.Text) {
			return r.aliasExprs[i]
		}
	}
	return nil
}

// sourceName: nazwa tabeli albo aliasu w pisowni z deklaracji.
func (r *renderer) sourceName(name string) string {
	for i := len(r.sources) - 1; i >= 0; i-- {
		if strings.EqualFold(r.sources[i].name, name) {
			return r.sources[i].name
		}
	}
	return name
}

// column: kolumna w pisowni ze schematu i jej typ, gdy jest znany.
func (r *renderer) column(c *syntax.SQLColumn) (string, *schema.Column) {
	for i := len(r.sources) - 1; i >= 0; i-- {
		s := r.sources[i]
		if c.Table != nil && !strings.EqualFold(c.Table.Text, s.name) || s.table == nil {
			continue
		}
		if col := s.table.Column(c.Name.Text); col != nil {
			return col.Name.Text, col
		}
	}
	if c.Table == nil {
		for i := len(r.aliases) - 1; i >= 0; i-- {
			if strings.EqualFold(r.aliases[i], c.Name.Text) {
				return r.aliases[i], nil
			}
		}
	}
	return c.Name.Text, nil
}

func (r *renderer) node(n syntax.SQLNode) {
	switch n := n.(type) {
	case *syntax.SQLColumn:
		if r.having {
			if x := r.aliased(n); x != nil {
				r.having = false // wyrażenie aliasu czyta już tylko kolumny źródeł
				r.w("(")
				r.node(x)
				r.w(")")
				r.having = true
				return
			}
		}
		name, _ := r.column(n)
		if n.Table != nil {
			r.w(r.ident(r.sourceName(n.Table.Text)), ".")
		}
		r.w(r.ident(name))
	case *syntax.SQLValue:
		r.plainText = r.asText[n]
		p := Param{Kind: ParamExpr, Expr: n.Expr, Stored: r.storing, EmptyText: r.storing && r.emptyText}
		if r.storing {
			p.Column = r.into
		}
		r.param(p)
		r.plainText = false
	case *syntax.SQLLiteral:
		r.literal(n)
	case *syntax.SQLParen:
		r.w("(")
		r.node(n.X)
		r.w(")")
	case *syntax.SQLUnary:
		if n.Op == "not" {
			r.w("NOT (")
		} else {
			r.w("-(")
		}
		r.node(n.X)
		r.w(")")
	case *syntax.SQLBinary:
		r.binary(n)
	case *syntax.SQLIsNull:
		r.w("(")
		r.node(n.X)
		if n.Not {
			r.w(" IS NOT NULL)")
		} else {
			r.w(" IS NULL)")
		}
	case *syntax.SQLEmpty:
		r.empty(n)
	case *syntax.SQLIn:
		r.w("(")
		r.node(n.X)
		if n.Not {
			r.w(" NOT")
		}
		r.w(" IN (")
		if n.Sub != nil {
			r.sel(n.Sub)
		}
		for i, v := range n.List {
			r.sep(i)
			r.node(v)
		}
		r.w("))")
	case *syntax.SQLBetween:
		r.w("(")
		r.node(n.X)
		if n.Not {
			r.w(" NOT")
		}
		r.w(" BETWEEN ")
		r.node(n.Low)
		r.w(" AND ")
		r.node(n.High)
		r.w(")")
	case *syntax.SQLLike:
		r.text(n.X, n.Pattern)
		r.w("(")
		r.node(n.X)
		if n.Not {
			r.w(" NOT")
		}
		// like nie patrzy na wielkość liter, ale rozróżnia litery ze znakami (pkt 139, 158): PostgreSQL ma na
		// to ILIKE, SQLite potrzebuje funkcji like od programu (sqldb.Like), a MySQL dostaje porównywanie
		// wprost, bo domyślne zrównuje „ń” z „n” albo, w bazie rozróżniającej wielkość liter, „A” z „a” nie
		if r.d == PostgreSQL {
			r.w(" ILIKE ")
		} else {
			r.w(" LIKE ")
		}
		r.node(n.Pattern)
		if r.d == MySQL {
			r.w(" COLLATE " + MySQLLikeCollation)
		}
		r.w(")")
	case *syntax.SQLCase:
		r.w("CASE")
		for _, when := range n.Whens {
			r.w(" WHEN ")
			r.node(when.Cond)
			r.w(" THEN ")
			r.node(when.Then)
		}
		if n.Else != nil {
			r.w(" ELSE ")
			r.node(n.Else)
		}
		r.w(" END")
	case *syntax.SQLCall:
		r.call(n)
	case *syntax.SQLCast:
		r.cast(n)
	case *syntax.SQLSubquery:
		r.w("(")
		r.sel(n.Query)
		r.w(")")
	case *syntax.SQLExists:
		r.w("EXISTS (")
		r.sel(n.Query)
		r.w(")")
	default:
		r.fail("an expression of a kind this package does not know")
	}
}

func (r *renderer) literal(n *syntax.SQLLiteral) {
	switch n.Kind {
	case "number":
		// tylko cyfry i jedna kropka: nic innego nie trafia do tekstu zapytania
		dots := 0
		for _, c := range n.Text {
			if c == '.' {
				dots++
			} else if c < '0' || c > '9' {
				r.fail("the number %q", n.Text)
			}
		}
		if n.Text == "" || dots > 1 || strings.HasPrefix(n.Text, ".") || strings.HasSuffix(n.Text, ".") {
			r.fail("the number %q", n.Text)
		}
		r.w(n.Text)
	case "text":
		r.param(Param{Kind: ParamText, Text: n.Text})
	case "bool":
		on := strings.EqualFold(n.Text, "true")
		switch {
		case r.d == SQLite && on:
			r.w("1")
		case r.d == SQLite:
			r.w("0")
		case on:
			r.w("TRUE")
		default:
			r.w("FALSE")
		}
	case "null":
		r.w("NULL")
	default:
		r.fail("a literal of the kind %q", n.Kind)
	}
}

var operators = map[string]string{
	"and": "AND", "or": "OR", "=": "=", "<>": "<>", "!=": "<>", "<": "<", "<=": "<=", ">": ">", ">=": ">=",
	"+": "+", "-": "-", "*": "*",
}

func (r *renderer) binary(n *syntax.SQLBinary) {
	switch n.Op {
	case "||":
		r.text(n.X, n.Y)
		if r.d == MySQL {
			r.w("CONCAT(")
			r.node(n.X)
			r.w(", ")
			r.node(n.Y)
			r.w(")")
			return
		}
		r.w("(")
		r.node(n.X)
		r.w(" || ")
		r.node(n.Y)
		r.w(")")
		return
	case "/":
		// dzielenie zawsze dziesiętne, 10 miejsc po przecinku (pkt 112 i 113)
		r.w("ROUND(CAST(")
		r.node(n.X)
		r.w(map[Dialect]string{SQLite: " AS REAL) / ", MySQL: " AS DECIMAL(38,10)) / ", PostgreSQL: " AS NUMERIC) / "}[r.d])
		// dzielenie przez zero daje wszędzie pustą wartość (pkt 175), jak w SQLite: PostgreSQL przerywał
		// zapytanie zawsze, a MySQL w trybie ścisłym przy zapisie
		switch r.d {
		case MySQL:
			r.w("NULLIF(")
			r.node(n.Y)
			r.w(", 0), 10)")
		case PostgreSQL:
			r.w("NULLIF(CAST(")
			r.node(n.Y)
			r.w(" AS NUMERIC), 0), 10)")
		default:
			r.w("(")
			r.node(n.Y)
			r.w("), 10)")
		}
		return
	}
	op, ok := operators[n.Op]
	if !ok {
		r.fail("the operator %s", n.Op)
	}
	r.w("(")
	r.node(n.X)
	r.w(" ", op, " ")
	r.node(n.Y)
	r.w(")")
}

// empty: „puste w dowolnej postaci” (pkt 88): NULL, a dla kolumny tekstowej także pusty tekst.
func (r *renderer) empty(n *syntax.SQLEmpty) {
	name, col := r.column(n.Column)
	ref := r.ident(name)
	if n.Column.Table != nil {
		ref = r.ident(r.sourceName(n.Column.Table.Text)) + "." + ref
	}
	isText := col != nil && col.Type.Kind == schema.Text
	switch {
	case isText && n.Set:
		r.w("(", ref, " IS NOT NULL AND ", ref, " <> '')")
	case isText:
		r.w("(", ref, " IS NULL OR ", ref, " = '')")
	case n.Set:
		r.w("(", ref, " IS NOT NULL)")
	default:
		r.w("(", ref, " IS NULL)")
	}
}

func (r *renderer) cast(n *syntax.SQLCast) {
	size := ""
	if len(n.Size) > 0 {
		for _, s := range n.Size {
			if _, err := strconv.Atoi(s); err != nil {
				r.fail("the size %q of a type", s)
			}
		}
		size = "(" + strings.Join(n.Size, ",") + ")"
	}
	types := map[string][3]string{
		"text":     {"TEXT", "CHAR", "TEXT"},
		"int":      {"INTEGER", "SIGNED", "BIGINT"},
		"decimal":  {"NUMERIC", "DECIMAL", "NUMERIC"},
		"bool":     {"INTEGER", "UNSIGNED", "BOOLEAN"},
		"date":     {"TEXT", "DATE", "DATE"},
		"datetime": {"TEXT", "DATETIME", "TIMESTAMP"},
	}
	t, ok := types[strings.ToLower(n.Type.Text)]
	if !ok {
		r.fail("cast to %s", n.Type.Text)
	}
	if strings.ToLower(n.Type.Text) != "decimal" {
		size = ""
	}
	switch kind := strings.ToLower(n.Type.Text); {
	case kind == "bool":
		// prawda to każda liczba różna od zera. CAST AS UNSIGNED w MySQL zawijał liczby ujemne, CAST AS INTEGER
		// w SQLite zostawiał liczbę, a nie 0 albo 1, a CAST AS BOOLEAN w PostgreSQL nie przyjmuje bigint.
		if c, ok := n.X.(*syntax.SQLColumn); ok {
			if _, col := r.column(c); col != nil && col.Type.Kind == schema.Bool {
				r.node(n.X) // kolumna jest już wartością logiczną
				return
			}
		}
		if r.d == PostgreSQL {
			r.w("(CAST(")
			r.node(n.X)
			r.w(" AS NUMERIC) <> 0)")
			return
		}
		r.w("((")
		r.node(n.X)
		r.w(") <> 0)")
		return
	case kind == "date" && r.d == SQLite:
		// CAST AS TEXT zostawiłby godzinę; DATE ucina ją tak jak CAST AS DATE w pozostałych silnikach
		r.w("DATE(")
		r.node(n.X)
		r.w(")")
		return
	}
	r.w("CAST(")
	r.node(n.X)
	r.w(" AS ", t[r.d], size, ")")
}

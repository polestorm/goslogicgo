package check

import (
	"strings"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// binding to tabela widoczna w zapytaniu pod nazwą: aliasem, a bez niego własną nazwą.
type binding struct {
	name  string
	table *schema.Table // nil, gdy tabeli nie ma w schemacie (błąd już zgłoszony)
}

// scope to tabele jednego select; podzapytanie widzi też tabele zapytania, w którym stoi.
type scope struct {
	tables  []binding
	aliases map[string]bool // nazwy nadane kolumnom przez as, widoczne w group by, having i order by
	parent  *scope
}

type queryCheck struct{ c *fileCheck }

func (q *queryCheck) bind(src syntax.TableSource) binding {
	b := binding{name: src.Table.Text, table: q.c.table(src.Table)}
	if src.Alias != nil {
		b.name = src.Alias.Text
	}
	return b
}

func (q *queryCheck) query(query syntax.Query, parent *scope) {
	switch query := query.(type) {
	case *syntax.SelectQuery:
		q.sel(query, parent)
	case *syntax.InsertQuery:
		t := q.c.table(query.Table)
		for _, col := range query.Columns {
			q.own(t, col)
		}
		if len(query.Values) != len(query.Columns) {
			q.c.report(query.Table.Pos, ErrUnknownColumn, "%d columns are named, but %d values are given",
				len(query.Columns), len(query.Values))
		}
		for _, v := range query.Values {
			q.node(v, &scope{}, false)
		}
	case *syntax.UpdateQuery:
		t := q.c.table(query.Table)
		s := &scope{tables: []binding{{name: query.Table.Text, table: t}}}
		for _, a := range query.Set {
			q.own(t, a.Column)
			q.node(a.Value, s, false)
		}
		q.node(query.Where, s, false)
	case *syntax.DeleteQuery:
		s := &scope{tables: []binding{{name: query.Table.Text, table: q.c.table(query.Table)}}}
		q.node(query.Where, s, false)
	}
}

// own sprawdza kolumnę, która musi należeć do podanej tabeli (insert, update … set).
func (q *queryCheck) own(t *schema.Table, col syntax.Name) {
	if t != nil && t.Column(col.Text) == nil {
		q.c.report(col.Pos, ErrUnknownColumn, "table %s has no column %s", t.Name.Text, col.Text)
	}
}

func (q *queryCheck) sel(query *syntax.SelectQuery, parent *scope) {
	s := &scope{parent: parent, aliases: map[string]bool{}}
	if query.From != nil {
		s.tables = append(s.tables, q.bind(*query.From))
	}
	for _, j := range query.Joins {
		s.tables = append(s.tables, q.bind(j.Source))
	}
	for _, j := range query.Joins {
		q.node(j.On, s, false)
	}
	for _, item := range query.Items {
		if item.Star && item.Table != nil {
			q.find(s, *item.Table)
		}
		q.node(item.Expr, s, false)
		if item.Alias != nil {
			s.aliases[strings.ToLower(item.Alias.Text)] = true
		}
	}
	q.node(query.Where, s, false)
	for _, g := range query.GroupBy {
		q.node(g, s, true)
	}
	q.node(query.Having, s, true)
	for _, o := range query.OrderBy {
		q.node(o.Expr, s, true)
	}
	q.node(query.Limit, s, false)
}

// find szuka tabeli albo aliasu o podanej nazwie, także w zapytaniach wyżej.
func (q *queryCheck) find(s *scope, name syntax.Name) (binding, bool) {
	for at := s; at != nil; at = at.parent {
		for _, b := range at.tables {
			if strings.EqualFold(b.name, name.Text) {
				return b, true
			}
		}
	}
	q.c.report(name.Pos, ErrUnknownTable, "the query has no table or alias %s", name.Text)
	return binding{}, false
}

func (q *queryCheck) column(col *syntax.SQLColumn, s *scope, aliases bool) {
	if col.Table != nil {
		if b, ok := q.find(s, *col.Table); ok && b.table != nil {
			if c := b.table.Column(col.Name.Text); c == nil {
				q.c.report(col.Name.Pos, ErrUnknownColumn, "table %s has no column %s", b.table.Name.Text, col.Name.Text)
			} else {
				q.c.p.spelling(q.c.f.name, col.Name, c.Name.Text, "")
			}
		}
		return
	}
	unknownTable := false
	for at := s; at != nil; at = at.parent {
		var owners []string
		declared := ""
		for _, b := range at.tables {
			if b.table == nil {
				unknownTable = true
			} else if c := b.table.Column(col.Name.Text); c != nil {
				owners = append(owners, b.name)
				declared = c.Name.Text
			}
		}
		if len(owners) > 1 {
			q.c.report(col.Name.Pos, ErrAmbiguousColumn, "column %s is in %s; write the table before it: %s.%s",
				col.Name.Text, strings.Join(owners, " and "), owners[0], col.Name.Text)
			return
		}
		if len(owners) == 1 {
			q.c.p.spelling(q.c.f.name, col.Name, declared, "")
			return
		}
		if aliases && at == s && at.aliases[strings.ToLower(col.Name.Text)] {
			return
		}
	}
	if unknownTable {
		return // kolumna może należeć do tabeli, której brak już zgłoszono
	}
	var names []string
	for _, b := range s.tables {
		names = append(names, b.name)
	}
	if len(names) == 0 {
		q.c.report(col.Name.Pos, ErrUnknownColumn, "there is no column %s: the query names no table", col.Name.Text)
		return
	}
	hint := ""
	if col.Name.Quoted {
		hint = "; double quotes hold a name, a text is written in single quotes"
	}
	q.c.report(col.Name.Pos, ErrUnknownColumn, "no table of the query (%s) has a column %s%s", strings.Join(names, ", "), col.Name.Text, hint)
}

func (q *queryCheck) nodes(list []syntax.SQLNode, s *scope, aliases bool) {
	for _, n := range list {
		q.node(n, s, aliases)
	}
}

func (q *queryCheck) node(n syntax.SQLNode, s *scope, aliases bool) {
	switch n := n.(type) {
	case *syntax.SQLColumn:
		q.column(n, s, aliases)
	case *syntax.SQLEmpty:
		q.column(n.Column, s, aliases)
	case *syntax.SQLUnary:
		q.node(n.X, s, aliases)
	case *syntax.SQLBinary:
		q.node(n.X, s, aliases)
		q.node(n.Y, s, aliases)
	case *syntax.SQLIsNull:
		q.node(n.X, s, aliases)
	case *syntax.SQLIn:
		q.node(n.X, s, aliases)
		q.nodes(n.List, s, aliases)
		if n.Sub != nil {
			q.sel(n.Sub, s)
		}
	case *syntax.SQLBetween:
		q.node(n.X, s, aliases)
		q.node(n.Low, s, aliases)
		q.node(n.High, s, aliases)
	case *syntax.SQLLike:
		q.node(n.X, s, aliases)
		q.node(n.Pattern, s, aliases)
	case *syntax.SQLCase:
		for _, w := range n.Whens {
			q.node(w.Cond, s, aliases)
			q.node(w.Then, s, aliases)
		}
		q.node(n.Else, s, aliases)
	case *syntax.SQLCall:
		q.nodes(n.Args, s, aliases)
	case *syntax.SQLCast:
		q.node(n.X, s, aliases)
	case *syntax.SQLSubquery:
		q.sel(n.Query, s)
	case *syntax.SQLExists:
		q.sel(n.Query, s)
	case *syntax.SQLParen:
		q.node(n.X, s, aliases)
	}
}

// sqlValues zbiera wartości wzięte ze skryptu, żeby sprawdzić je jak każde inne wyrażenie.
func sqlValues(query syntax.Query) []syntax.Expr {
	var out []syntax.Expr
	var node func(n syntax.SQLNode)
	var sel func(q *syntax.SelectQuery)
	list := func(l []syntax.SQLNode) {
		for _, n := range l {
			node(n)
		}
	}
	node = func(n syntax.SQLNode) {
		switch n := n.(type) {
		case *syntax.SQLValue:
			out = append(out, n.Expr)
		case *syntax.SQLUnary:
			node(n.X)
		case *syntax.SQLBinary:
			node(n.X)
			node(n.Y)
		case *syntax.SQLIsNull:
			node(n.X)
		case *syntax.SQLIn:
			node(n.X)
			list(n.List)
			if n.Sub != nil {
				sel(n.Sub)
			}
		case *syntax.SQLBetween:
			node(n.X)
			node(n.Low)
			node(n.High)
		case *syntax.SQLLike:
			node(n.X)
			node(n.Pattern)
		case *syntax.SQLCase:
			for _, w := range n.Whens {
				node(w.Cond)
				node(w.Then)
			}
			node(n.Else)
		case *syntax.SQLCall:
			list(n.Args)
		case *syntax.SQLCast:
			node(n.X)
		case *syntax.SQLSubquery:
			sel(n.Query)
		case *syntax.SQLExists:
			sel(n.Query)
		case *syntax.SQLParen:
			node(n.X)
		}
	}
	sel = func(q *syntax.SelectQuery) {
		for _, item := range q.Items {
			node(item.Expr)
		}
		for _, j := range q.Joins {
			node(j.On)
		}
		node(q.Where)
		list(q.GroupBy)
		node(q.Having)
		for _, o := range q.OrderBy {
			node(o.Expr)
		}
		node(q.Limit)
	}
	switch q := query.(type) {
	case *syntax.SelectQuery:
		sel(q)
	case *syntax.InsertQuery:
		list(q.Values)
	case *syntax.UpdateQuery:
		for _, a := range q.Set {
			node(a.Value)
		}
		node(q.Where)
	case *syntax.DeleteQuery:
		node(q.Where)
	}
	return out
}

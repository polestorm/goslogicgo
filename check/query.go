package check

import (
	"strings"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// binding is a table visible in the query under a name: the alias, or its own name without one.
type binding struct {
	name  string
	table *schema.Table // nil when the table is not in the schema (the error is already reported)
}

// scope is the tables of one select; a subquery also sees the tables of the query it stands in.
type scope struct {
	tables  []binding
	aliases map[string]bool // names given to columns by as, visible in group by, having and order by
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

// own checks a column that must belong to the given table (insert, update … set).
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

// find looks for a table or an alias with the given name, also in the queries above.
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
		return // the column may belong to a table already reported as missing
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
	default:
		nodes, subs := sqlParts(n)
		q.nodes(nodes, s, aliases)
		for _, sub := range subs {
			q.sel(sub, s)
		}
	}
}

// sqlParts: what stands directly inside a notation of a query: its parts and subqueries. Every pass over a query takes
// them from here, so that none leaves out one of the notations.
func sqlParts(n syntax.SQLNode) (nodes []syntax.SQLNode, subs []*syntax.SelectQuery) {
	add := func(list ...syntax.SQLNode) {
		for _, e := range list {
			if e != nil {
				nodes = append(nodes, e)
			}
		}
	}
	sub := func(q *syntax.SelectQuery) {
		if q != nil {
			subs = append(subs, q)
		}
	}
	switch n := n.(type) {
	case *syntax.SQLUnary:
		add(n.X)
	case *syntax.SQLBinary:
		add(n.X, n.Y)
	case *syntax.SQLIsNull:
		add(n.X)
	case *syntax.SQLIn:
		add(n.X)
		add(n.List...)
		sub(n.Sub)
	case *syntax.SQLBetween:
		add(n.X, n.Low, n.High)
	case *syntax.SQLLike:
		add(n.X, n.Pattern)
	case *syntax.SQLCase:
		for _, w := range n.Whens {
			add(w.Cond, w.Then)
		}
		add(n.Else)
	case *syntax.SQLCall:
		add(n.Args...)
	case *syntax.SQLCast:
		add(n.X)
	case *syntax.SQLSubquery:
		sub(n.Query)
	case *syntax.SQLExists:
		sub(n.Query)
	case *syntax.SQLParen:
		add(n.X)
	}
	return nodes, subs
}

// sqlValues collects the values taken from the script, to check them like any other expression.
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
		default:
			nodes, subs := sqlParts(n)
			list(nodes)
			for _, sub := range subs {
				sel(sub)
			}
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

package syntax

import (
	"slices"
	"strconv"
	"strings"
)

// Query is the parsed contents of sql( … ): *SelectQuery, *InsertQuery, *UpdateQuery or *DeleteQuery.
type Query interface{ queryNode() }

// SQLNode is an expression inside a query.
type SQLNode interface{ sqlNode() }

// SelectQuery is a select, as the whole query or as a subquery.
type SelectQuery struct {
	Pos      Pos
	Distinct bool
	Items    []SelectItem
	From     *TableSource // nil for a select without tables
	Joins    []Join
	Where    SQLNode
	GroupBy  []SQLNode
	Having   SQLNode
	OrderBy  []OrderItem
	Limit    SQLNode
}

// SelectItem is one entry of the select list: an expression, * or table.*.
type SelectItem struct {
	Star  bool
	Table *Name // the table or alias of table.*
	Expr  SQLNode
	Alias *Name
}

// TableSource is a table in from or join, with its optional alias.
type TableSource struct {
	Table Name
	Alias *Name
}

// Join is an inner join or a left join.
type Join struct {
	Left   bool
	Source TableSource
	On     SQLNode
}

// OrderItem is one entry of order by.
type OrderItem struct {
	Expr SQLNode
	Desc bool
}

// InsertQuery is insert into Table (columns) values (values).
type InsertQuery struct {
	Pos     Pos
	Table   Name
	Columns []Name
	Values  []SQLNode
}

// SQLAssignment is one column = value of update … set.
type SQLAssignment struct {
	Column Name
	Value  SQLNode
}

// UpdateQuery is update Table set … where …. Where is always set.
type UpdateQuery struct {
	Pos   Pos
	Table Name
	Set   []SQLAssignment
	Where SQLNode
}

// DeleteQuery is delete from Table where …. Where is always set.
type DeleteQuery struct {
	Pos   Pos
	Table Name
	Where SQLNode
}

func (*SelectQuery) queryNode() {}
func (*InsertQuery) queryNode() {}
func (*UpdateQuery) queryNode() {}
func (*DeleteQuery) queryNode() {}

// SQLColumn is a column, optionally with its table or alias: Price, p.Price.
type SQLColumn struct {
	Table *Name
	Name  Name
}

// SQLValue is a value taken from the script: $id, $row.ProductId, [Search]. It becomes a parameter of the query.
type SQLValue struct{ Expr Expr }

// SQLLiteral is a number, a text in single quotes, null, true or false. Kind is "number", "text", "null" or
// "bool"; Text is the number as written, the text without its quotes, or the word.
type SQLLiteral struct {
	Pos  Pos
	Kind string
	Text string
}

// SQLUnary is -x or not x.
type SQLUnary struct {
	Pos Pos
	Op  string
	X   SQLNode
}

// SQLBinary is x op y. Op is one of or, and, =, <>, <, <=, >, >=, ||, +, -, *, /.
type SQLBinary struct {
	Pos Pos
	Op  string
	X   SQLNode
	Y   SQLNode
}

// SQLIsNull is x is null or x is not null.
type SQLIsNull struct {
	X   SQLNode
	Not bool
}

// SQLEmpty is Column.isEmpty or Column.isSet: empty in any form, null or an empty text.
type SQLEmpty struct {
	Column *SQLColumn
	Set    bool
}

// SQLIn is x in (a, b) or x in (select …). Exactly one of List and Sub is set.
type SQLIn struct {
	X    SQLNode
	Not  bool
	List []SQLNode
	Sub  *SelectQuery
}

// SQLBetween is x between low and high.
type SQLBetween struct {
	X    SQLNode
	Not  bool
	Low  SQLNode
	High SQLNode
}

// SQLLike is x like pattern.
type SQLLike struct {
	X       SQLNode
	Not     bool
	Pattern SQLNode
}

// SQLWhen is one when … then … of a case.
type SQLWhen struct {
	Cond SQLNode
	Then SQLNode
}

// SQLCase is case when … then … else … end.
type SQLCase struct {
	Pos   Pos
	Whens []SQLWhen
	Else  SQLNode
}

// SQLCall is a function call. Func is the name in lower case; extract(year from d) is stored as year(d) and
// substring(t from a for b) as substring(t, a, b).
type SQLCall struct {
	Name     Name
	Func     string
	Args     []SQLNode
	Star     bool // count(*)
	Distinct bool // count(distinct x)
}

// SQLCast is cast(x as type). Size holds the numbers in parentheses after the type, as in decimal(12,2).
type SQLCast struct {
	Pos  Pos
	X    SQLNode
	Type Name
	Size []string
}

// SQLSubquery is a select in parentheses used as a value.
type SQLSubquery struct{ Query *SelectQuery }

// SQLExists is exists (select …).
type SQLExists struct {
	Pos   Pos
	Query *SelectQuery
}

// SQLParen is an expression in parentheses.
type SQLParen struct {
	Pos Pos
	X   SQLNode
}

func (*SQLColumn) sqlNode()   {}
func (*SQLValue) sqlNode()    {}
func (*SQLLiteral) sqlNode()  {}
func (*SQLUnary) sqlNode()    {}
func (*SQLBinary) sqlNode()   {}
func (*SQLIsNull) sqlNode()   {}
func (*SQLEmpty) sqlNode()    {}
func (*SQLIn) sqlNode()       {}
func (*SQLBetween) sqlNode()  {}
func (*SQLLike) sqlNode()     {}
func (*SQLCase) sqlNode()     {}
func (*SQLCall) sqlNode()     {}
func (*SQLCast) sqlNode()     {}
func (*SQLSubquery) sqlNode() {}
func (*SQLExists) sqlNode()   {}
func (*SQLParen) sqlNode()    {}

// SQLFunction describes a function that may be called inside sql( … ).
type SQLFunction struct {
	MinArgs, MaxArgs int  // MaxArgs < 0 means no upper limit
	Aggregate        bool // count, sum, min, max, avg
}

// SQLFunctions lists the functions of a query by their lower-case name (ADR 0001, decisions 74, 90, 91, 95).
// extract(… from …) and cast(… as …) have their own notation and are not in the list.
var SQLFunctions = map[string]SQLFunction{
	"coalesce": {2, -1, false}, "nullif": {2, 2, false},
	"upper": {1, 1, false}, "lower": {1, 1, false}, "trim": {1, 1, false}, "length": {1, 1, false},
	"substring": {2, 3, false}, "position": {2, 2, false}, "replace": {3, 3, false},
	"abs": {1, 1, false}, "round": {1, 2, false}, "div": {2, 2, false}, "mod": {2, 2, false},
	"today": {0, 0, false}, "current_date": {0, 0, false}, "current_timestamp": {0, 0, false},
	"year": {1, 1, false}, "month": {1, 1, false}, "day": {1, 1, false},
	"adddays": {2, 2, false}, "addmonths": {2, 2, false}, "addyears": {2, 2, false},
	"daysbetween": {2, 2, false}, "date": {3, 3, false}, "weekday": {1, 1, false},
	"count": {1, 1, true}, "sum": {1, 1, true}, "min": {1, 1, true}, "max": {1, 1, true}, "avg": {1, 1, true},
}

// sqlReserved are the words that cannot be the name of a table, a column or an alias in a query.
var sqlReserved = map[string]bool{}

// sqlOutOfScope are the words of SQL constructs outside the scope of the first version, with a name for the message.
var sqlOutOfScope = map[string]string{
	"union": "union", "intersect": "intersect", "except": "except", "with": "with",
	"over": "window functions", "window": "window functions",
	"right": "right join", "full": "full join", "cross": "cross join", "natural": "natural join",
	"using": "join … using", "offset": "offset", "escape": "like … escape",
	"all": "all", "any": "any", "some": "some", "returning": "returning", "nulls": "nulls first/last",
	"create": "statements that change the schema", "drop": "statements that change the schema",
	"alter": "statements that change the schema", "truncate": "statements that change the schema",
}

func init() {
	for _, w := range strings.Fields(`select from where and or not as join inner left outer on group by having
		order asc desc limit insert into values update set delete case when then else end like in between is
		null true false distinct exists`) {
		sqlReserved[w] = true
	}
	for w := range sqlOutOfScope {
		sqlReserved[w] = true
	}
}

// parseQuery reads the collected tokens of a query with a separate parser. An error drops the whole statement of the
// script, like every other syntax error, so one query gives at most one error.
func (p *parser) parseQuery(x *SQLExpr, kw Pos) {
	end := p.toks[p.i-1] // the closing parenthesis of sql( … )
	toks := append(append([]Token{}, x.Tokens...), Token{Kind: EOF, Pos: end.Pos, End: end.Pos.Offset})
	q := &parser{toks: toks, errs: p.errs, full: p.full, depth: p.depth, code: ErrSQLUnexpected, end: "the end of the query"}

	first := q.tok()
	switch {
	case q.w("select"):
		x.Verb, x.Query = "select", q.parseSelect()
	case q.w("insert"):
		x.Verb, x.Query = "insert", q.parseInsert()
	case q.w("update"):
		x.Verb, x.Query = "update", q.parseUpdate()
	case q.w("delete"):
		x.Verb, x.Query = "delete", q.parseDelete()
	case first.Kind != EOF && (sqlOutOfScope[first.Word] != "" || first.Word == "replace"):
		name := sqlOutOfScope[first.Word]
		if name == "" {
			name = first.Word
		}
		q.fail(first.Pos, ErrSQLOutOfScope, "not supported in sql( … ): %s", name)
	default:
		pos := kw
		if first.Kind != EOF {
			pos = first.Pos
		}
		q.fail(pos, ErrSQLVerb, "sql( … ) starts with select, insert, update or delete")
	}
	if !q.at(EOF) {
		q.sqlUnexpected("the end of the query")
	}
}

// w: the current token is the given SQL word. SQL words are sometimes slogic words too (in, not, for), so the text
// counts, not the kind of the token.
func (p *parser) w(word string) bool {
	t := p.tok()
	return (t.Kind == Ident || t.Kind == Keyword) && t.Word == word
}

func (p *parser) wAt(n int, word string) bool {
	t := p.peekTok(n)
	return (t.Kind == Ident || t.Kind == Keyword) && t.Word == word
}

func (p *parser) expectW(word string) Token {
	if !p.w(word) {
		p.sqlUnexpected("\"" + word + "\"")
	}
	return p.advance()
}

// sqlUnexpected reports an unexpected token; for a construct out of scope it gives its name (point 74).
func (p *parser) sqlUnexpected(want string) {
	t := p.tok()
	switch {
	case (t.Kind == Ident || t.Kind == Keyword) && sqlOutOfScope[t.Word] != "":
		p.fail(t.Pos, ErrSQLOutOfScope, "not supported in sql( … ): %s", sqlOutOfScope[t.Word])
	case t.Kind == String:
		p.fail(t.Pos, ErrSQLUnexpected, "inside sql( … ) a text is written in single quotes; double quotes hold one name")
	case t.Kind == Table:
		p.fail(t.Pos, ErrSQLUnexpected, "inside sql( … ) a table is written without @: %s", t.Text)
	case t.Kind == Eq:
		p.fail(t.Pos, ErrSQLUnexpected, "inside sql( … ) equality is written =")
	}
	p.unexpected(want)
}

// sqlName reads the name of a table or a column, or an alias.
func (p *parser) sqlName(what string) Name {
	t := p.tok()
	if QuotedName(t) {
		// a name in quotes may be an SQL word (ADR 0001 point 131)
		p.advance()
		return Name{Text: t.Text, Pos: t.Pos, Quoted: true}
	}
	if (t.Kind != Ident && t.Kind != Keyword) || sqlReserved[t.Word] {
		p.sqlUnexpected(what)
	}
	p.advance()
	return Name{Text: t.Text, Pos: t.Pos}
}

func (p *parser) atSQLName() bool {
	t := p.tok()
	return QuotedName(t) || (t.Kind == Ident || t.Kind == Keyword) && !sqlReserved[t.Word]
}

func (p *parser) parseTableSource() TableSource {
	src := TableSource{Table: p.sqlName("a table name")}
	if p.w("as") {
		p.advance()
		alias := p.sqlName("an alias")
		src.Alias = &alias
	} else if p.atSQLName() {
		alias := p.sqlName("an alias")
		src.Alias = &alias
	}
	return src
}

func (p *parser) parseSelect() *SelectQuery {
	p.enter()
	defer p.leave()
	q := &SelectQuery{Pos: p.expectW("select").Pos}
	if p.w("distinct") {
		p.advance()
		q.Distinct = true
	}
	for {
		q.Items = append(q.Items, p.parseSelectItem())
		if !p.at(Comma) {
			break
		}
		p.advance()
	}
	if p.w("from") {
		p.advance()
		src := p.parseTableSource()
		q.From = &src
		for {
			if p.at(Comma) {
				p.fail(p.tok().Pos, ErrSQLOutOfScope,
					"not supported in sql( … ): a list of tables after from; write join … on …")
			}
			join := Join{}
			switch {
			case p.w("inner") && p.wAt(1, "join"):
				p.advance()
			case p.w("left"):
				p.advance()
				if p.w("outer") {
					p.advance()
				}
				if !p.w("join") {
					p.sqlUnexpected("\"join\"")
				}
				join.Left = true
			}
			if !p.w("join") {
				break
			}
			p.advance()
			join.Source = p.parseTableSource()
			p.expectW("on")
			join.On = p.parseSQLExpr()
			q.Joins = append(q.Joins, join)
		}
	}
	if p.w("where") {
		p.advance()
		q.Where = p.parseSQLExpr()
	}
	if p.w("group") {
		p.advance()
		p.expectW("by")
		q.GroupBy = p.parseSQLList()
	}
	if p.w("having") {
		p.advance()
		q.Having = p.parseSQLExpr()
	}
	if p.w("order") {
		p.advance()
		p.expectW("by")
		for {
			item := OrderItem{Expr: p.parseSQLExpr()}
			if p.w("asc") {
				p.advance()
			} else if p.w("desc") {
				p.advance()
				item.Desc = true
			}
			q.OrderBy = append(q.OrderBy, item)
			if !p.at(Comma) {
				break
			}
			p.advance()
		}
	}
	if p.w("limit") {
		p.advance()
		q.Limit = p.parseSQLExpr()
		if p.at(Comma) {
			p.fail(p.tok().Pos, ErrSQLOutOfScope, "not supported in sql( … ): offset")
		}
	}
	return q
}

func (p *parser) parseSelectItem() SelectItem {
	if p.at(Star) {
		p.advance()
		return SelectItem{Star: true}
	}
	if p.atSQLName() && p.peekTok(1).Kind == Dot && p.peekTok(2).Kind == Star {
		table := p.sqlName("a table name")
		p.advance()
		p.advance()
		return SelectItem{Star: true, Table: &table}
	}
	item := SelectItem{Expr: p.parseSQLExpr()}
	if p.w("as") {
		p.advance()
		alias := p.sqlName("a column name")
		item.Alias = &alias
	} else if p.atSQLName() {
		alias := p.sqlName("a column name")
		item.Alias = &alias
	}
	return item
}

func (p *parser) parseInsert() *InsertQuery {
	q := &InsertQuery{Pos: p.expectW("insert").Pos}
	p.expectW("into")
	q.Table = p.sqlName("a table name")
	if !p.at(LParen) {
		// without the list the values would depend on the order of columns in the schema (ADR 0001 point 124)
		p.fail(p.tok().Pos, ErrSQLColumnsRequired, "insert needs its columns: insert into %s (Column, …) values (…)", q.Table.Text)
	}
	p.advance()
	for {
		q.Columns = append(q.Columns, p.sqlName("a column name"))
		if !p.at(Comma) {
			break
		}
		p.advance()
	}
	p.expect(RParen)
	if p.w("select") {
		p.fail(p.tok().Pos, ErrSQLOutOfScope, "not supported in sql( … ): insert … select")
	}
	p.expectW("values")
	p.expect(LParen)
	q.Values = p.parseSQLList()
	p.expect(RParen)
	if p.at(Comma) {
		p.fail(p.tok().Pos, ErrSQLOutOfScope,
			"not supported in sql( … ): insert with several rows; write one sql( … ) for each row")
	}
	return q
}

func (p *parser) parseUpdate() *UpdateQuery {
	q := &UpdateQuery{Pos: p.expectW("update").Pos}
	q.Table = p.sqlName("a table name")
	p.expectW("set")
	for {
		a := SQLAssignment{Column: p.sqlName("a column name")}
		if !p.at(Assign) {
			p.sqlUnexpected("\"=\"")
		}
		p.advance()
		a.Value = p.parseSQLExpr()
		q.Set = append(q.Set, a)
		if !p.at(Comma) {
			break
		}
		p.advance()
	}
	q.Where = p.parseRequiredWhere("update")
	return q
}

// parseRequiredWhere: update and delete without where are an error, so that a lost condition does not change the whole
// table (ADR 0001 point 109). All rows are written explicitly: where true.
func (p *parser) parseRequiredWhere(verb string) SQLNode {
	if !p.w("where") {
		if !p.at(EOF) {
			p.sqlUnexpected("\"where\"")
		}
		p.fail(p.tok().Pos, ErrSQLWhereRequired,
			"%s needs where; to change every row write it out: where true", verb)
	}
	p.advance()
	return p.parseSQLExpr()
}

func (p *parser) parseDelete() *DeleteQuery {
	q := &DeleteQuery{Pos: p.expectW("delete").Pos}
	p.expectW("from")
	q.Table = p.sqlName("a table name")
	q.Where = p.parseRequiredWhere("delete")
	return q
}

func (p *parser) parseSQLList() []SQLNode {
	var list []SQLNode
	for {
		list = append(list, p.parseSQLExpr())
		if !p.at(Comma) {
			return list
		}
		p.advance()
	}
}

// Precedence in a query, from the weakest: or, and, not, comparisons and like/in/between/is, ||, + -, * /, unary minus.

func (p *parser) parseSQLExpr() SQLNode { return p.parseSQLLogic("or") }

func (p *parser) parseSQLLogic(op string) SQLNode {
	next := func() SQLNode {
		if op == "or" {
			return p.parseSQLLogic("and")
		}
		return p.parseSQLNot()
	}
	x := next()
	for n := 0; p.w(op); n++ {
		if n > maxChain {
			p.report(p.tok().Pos, ErrTooDeep, "more than %d operations in one expression", maxChain)
			panic(stopParsing{})
		}
		t := p.advance()
		x = &SQLBinary{Pos: t.Pos, Op: op, X: x, Y: next()}
	}
	return x
}

func (p *parser) parseSQLNot() SQLNode {
	if p.w("not") {
		p.enter()
		defer p.leave()
		t := p.advance()
		return &SQLUnary{Pos: t.Pos, Op: "not", X: p.parseSQLNot()}
	}
	return p.parseSQLPredicate()
}

func (p *parser) parseSQLPredicate() SQLNode {
	x := p.parseSQLArith(0)
	t := p.tok()
	switch t.Kind {
	case Assign, SQLNotEq, NotEq, Less, LessEq, Greater, GreaterEq:
		p.advance()
		op := t.Kind.String()
		if t.Kind == NotEq {
			op = "<>"
		}
		return &SQLBinary{Pos: t.Pos, Op: op, X: x, Y: p.parseSQLArith(0)}
	case Eq:
		p.sqlUnexpected("\"=\"")
	}
	if p.w("is") {
		p.advance()
		n := &SQLIsNull{X: x}
		if p.w("not") {
			p.advance()
			n.Not = true
		}
		p.expectW("null")
		return n
	}
	not := false
	if p.w("not") && (p.wAt(1, "like") || p.wAt(1, "in") || p.wAt(1, "between")) {
		p.advance()
		not = true
	}
	switch {
	case p.w("like"):
		p.advance()
		return &SQLLike{X: x, Not: not, Pattern: p.parseSQLArith(0)}
	case p.w("between"):
		p.advance()
		n := &SQLBetween{X: x, Not: not, Low: p.parseSQLArith(0)}
		p.expectW("and")
		n.High = p.parseSQLArith(0)
		return n
	case p.w("in"):
		p.advance()
		p.expect(LParen)
		n := &SQLIn{X: x, Not: not}
		if p.w("select") {
			n.Sub = p.parseSelect()
		} else {
			n.List = p.parseSQLList()
		}
		p.expect(RParen)
		return n
	}
	return x
}

var sqlArith = [][]Kind{{Concat}, {Plus, Minus}, {Star, Slash}}

func (p *parser) parseSQLArith(level int) SQLNode {
	if level == len(sqlArith) {
		if p.at(Minus) {
			p.enter()
			defer p.leave()
			t := p.advance()
			return &SQLUnary{Pos: t.Pos, Op: "-", X: p.parseSQLArith(level)}
		}
		return p.parseSQLPrimary()
	}
	x := p.parseSQLArith(level + 1)
	for n := 0; ; n++ {
		t := p.tok()
		found := false
		for _, k := range sqlArith[level] {
			found = found || t.Kind == k
		}
		if !found {
			return x
		}
		if n > maxChain {
			p.report(t.Pos, ErrTooDeep, "more than %d operations in one expression", maxChain)
			panic(stopParsing{})
		}
		p.advance()
		x = &SQLBinary{Pos: t.Pos, Op: t.Kind.String(), X: x, Y: p.parseSQLArith(level + 1)}
	}
}

func (p *parser) parseSQLPrimary() SQLNode {
	t := p.tok()
	switch t.Kind {
	case Int, Decimal:
		p.advance()
		return &SQLLiteral{Pos: t.Pos, Kind: "number", Text: t.Text}
	case SQLString:
		p.advance()
		return &SQLLiteral{Pos: t.Pos, Kind: "text", Text: strings.ReplaceAll(t.Text, "''", "'")}
	case Var:
		p.advance()
		return &SQLValue{Expr: p.parseScriptMembers(&VarRef{Name: Name{Text: t.Text, Pos: t.Pos}})}
	case LBracket:
		return &SQLValue{Expr: p.parseScriptMembers(&FormRef{Name: p.parseFormName()})}
	case LParen:
		p.enter()
		defer p.leave()
		p.advance()
		if p.w("select") {
			sub := &SQLSubquery{Query: p.parseSelect()}
			p.expect(RParen)
			return sub
		}
		x := &SQLParen{Pos: t.Pos, X: p.parseSQLExpr()}
		p.expect(RParen)
		return x
	case String:
		if QuotedName(t) {
			return p.parseSQLColumn()
		}
	case Ident, Keyword:
		switch t.Word {
		case "null":
			p.advance()
			return &SQLLiteral{Pos: t.Pos, Kind: "null", Text: "null"}
		case "true", "false":
			p.advance()
			return &SQLLiteral{Pos: t.Pos, Kind: "bool", Text: t.Word}
		case "case":
			return p.parseSQLCase()
		case "exists":
			p.enter()
			defer p.leave()
			p.advance()
			p.expect(LParen)
			if !p.w("select") {
				p.sqlUnexpected("\"select\"")
			}
			x := &SQLExists{Pos: t.Pos, Query: p.parseSelect()}
			p.expect(RParen)
			return x
		case "cast":
			if p.peekTok(1).Kind == LParen {
				return p.parseSQLCast()
			}
		case "extract":
			if p.peekTok(1).Kind == LParen {
				return p.parseSQLExtract()
			}
		case "current_date", "current_timestamp":
			p.advance()
			return &SQLCall{Name: Name{Text: t.Text, Pos: t.Pos}, Func: t.Word}
		}
		if !sqlReserved[t.Word] {
			if p.peekTok(1).Kind == LParen {
				return p.parseSQLCall()
			}
			return p.parseSQLColumn()
		}
	}
	p.sqlUnexpected("a value")
	return nil
}

// parseScriptMembers reads the dots after a value from the script: $row.ProductId, [Search].isEmpty.
func (p *parser) parseScriptMembers(x Expr) Expr {
	for n := 0; p.at(Dot); n++ {
		t := p.peekTok(1)
		quoted := QuotedName(t)
		if n > maxChain {
			p.report(t.Pos, ErrTooDeep, "more than %d names in one chain", maxChain)
			panic(stopParsing{})
		}
		if t.Kind != Ident && t.Kind != Keyword && !quoted {
			p.advance()
			p.sqlUnexpected("a name after \".\"")
		}
		p.advance()
		p.advance()
		x = &MemberExpr{X: x, Name: Name{Text: t.Text, Pos: t.Pos, Quoted: quoted}}
	}
	return x
}

func (p *parser) parseSQLColumn() SQLNode {
	col := &SQLColumn{Name: p.sqlName("a column name")}
	for i := 0; p.at(Dot); i++ {
		p.advance()
		t := p.tok()
		if t.Kind != Ident && t.Kind != Keyword && !QuotedName(t) {
			p.sqlUnexpected("a name after \".\"")
		}
		if t.Kind != String && (t.Word == "isempty" || t.Word == "isset") {
			p.advance()
			return &SQLEmpty{Column: col, Set: t.Word == "isset"}
		}
		if i > 0 {
			p.sqlUnexpected("an operator")
		}
		table := col.Name
		col = &SQLColumn{Table: &table, Name: p.sqlName("a column name")}
	}
	return col
}

func (p *parser) parseSQLCall() SQLNode {
	t := p.advance()
	call := &SQLCall{Name: Name{Text: t.Text, Pos: t.Pos}, Func: t.Word}
	fn, ok := SQLFunctions[t.Word]
	if !ok {
		p.fail(t.Pos, ErrSQLUnknownFunction, "%q is not a function that sql( … ) knows", t.Text)
	}
	p.enter()
	defer p.leave()
	p.expect(LParen)
	switch {
	case t.Word == "count" && p.at(Star):
		p.advance()
		call.Star = true
	case t.Word == "substring":
		call.Args = append(call.Args, p.parseSQLExpr())
		if p.w("from") {
			p.advance()
			call.Args = append(call.Args, p.parseSQLExpr())
			if p.w("for") {
				p.advance()
				call.Args = append(call.Args, p.parseSQLExpr())
			}
		} else if p.at(Comma) {
			// the notation of code: substring(text, 1, 3) (ADR 0001 point 182)
			p.advance()
			call.Args = append(call.Args, p.parseSQLList()...)
		} else {
			p.sqlUnexpected("\"from\" or a comma: substring(text from 1 for 3)")
		}
	case !p.at(RParen):
		if fn.Aggregate && p.w("distinct") {
			p.advance()
			call.Distinct = true
		}
		call.Args = p.parseSQLList()
	}
	end := p.expect(RParen)
	if n := len(call.Args); !call.Star && (n < fn.MinArgs || fn.MaxArgs >= 0 && n > fn.MaxArgs) {
		p.fail(end.Pos, ErrSQLUnexpected, "%s takes %s, found %d", t.Text, argCount(fn), n)
	}
	if p.w("over") {
		p.sqlUnexpected("an operator")
	}
	return call
}

func argCount(fn SQLFunction) string {
	plural := func(n int) string {
		if n == 1 {
			return "1 value"
		}
		return strconv.Itoa(n) + " values"
	}
	switch {
	case fn.MaxArgs < 0:
		return "at least " + plural(fn.MinArgs)
	case fn.MinArgs == fn.MaxArgs:
		return plural(fn.MinArgs)
	}
	return strconv.Itoa(fn.MinArgs) + " to " + plural(fn.MaxArgs)
}

func (p *parser) parseSQLCase() SQLNode {
	p.enter()
	defer p.leave()
	c := &SQLCase{Pos: p.advance().Pos}
	if !p.w("when") {
		p.fail(p.tok().Pos, ErrSQLOutOfScope,
			"not supported in sql( … ): case with a value after it; write case when … then … end")
	}
	for p.w("when") {
		p.advance()
		when := SQLWhen{Cond: p.parseSQLExpr()}
		p.expectW("then")
		when.Then = p.parseSQLExpr()
		c.Whens = append(c.Whens, when)
	}
	if p.w("else") {
		p.advance()
		c.Else = p.parseSQLExpr()
	}
	p.expectW("end")
	return c
}

func (p *parser) parseSQLCast() SQLNode {
	p.enter()
	defer p.leave()
	c := &SQLCast{Pos: p.advance().Pos}
	p.expect(LParen)
	c.X = p.parseSQLExpr()
	p.expectW("as")
	t := p.tok()
	if t.Kind != Ident || !slices.Contains(castTypes, t.Word) {
		p.fail(t.Pos, ErrUnknownType, "cast needs one of the types %s", strings.Join(castTypes, ", "))
	}
	p.advance()
	c.Type = Name{Text: t.Word, Pos: t.Pos}
	if p.at(LParen) {
		p.advance()
		for {
			c.Size = append(c.Size, p.expect(Int).Text)
			if !p.at(Comma) {
				break
			}
			p.advance()
		}
		p.expect(RParen)
	}
	p.expect(RParen)
	return c
}

// parseSQLExtract reads extract(year from d) and gives it as year(d): it is an equivalent notation (point 95).
func (p *parser) parseSQLExtract() SQLNode {
	p.enter()
	defer p.leave()
	kw := p.advance()
	p.expect(LParen)
	part := p.tok()
	if !p.w("year") && !p.w("month") && !p.w("day") {
		p.sqlUnexpected("year, month or day")
	}
	p.advance()
	p.expectW("from")
	call := &SQLCall{Name: Name{Text: part.Text, Pos: kw.Pos}, Func: part.Word, Args: []SQLNode{p.parseSQLExpr()}}
	p.expect(RParen)
	return call
}

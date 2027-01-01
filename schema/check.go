package schema

import (
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// Check is a check constraint: a condition that every row of the table keeps.
type Check struct {
	Name syntax.Name // the name after constraint; empty Text when the check has none
	Pos  syntax.Pos  // where the word check stands
	Cond *Cond
}

// Cond is a node of the condition of a check. Op tells what it is:
//
//	"and", "or"                     two conditions
//	"not"                           one condition
//	"=", "<>", "<", "<=", ">", ">=" two values
//	"in", "not in"                  a value and the values of the list
//	"between", "not between"        a value and its two limits
//	"is null", "is not null"        one value
//	"column"                        a column of the table, in Column
//	"value"                         a number, a text, true or false, in Value
type Cond struct {
	Op     string
	Args   []*Cond
	Column syntax.Name
	Value  *Default
}

// Index is an index written with create index.
type Index struct {
	Name    syntax.Name
	Table   *Table
	Columns []*Column
	Unique  bool
}

// maxCondDepth: a condition nested deeper is an error, not a stack overflow.
const maxCondDepth = 100

const condHelp = "a check takes comparisons of columns and values, and, or, not, in, between and is null"

// parseCheck reads check ( condition ); the word check is the current token.
func (p *parser) parseCheck(name syntax.Name) *Check {
	c := &Check{Name: name, Pos: p.advance().Pos}
	p.expect(syntax.LParen)
	start := p.i
	defer func() {
		// after an error in the condition it stops behind the parenthesis that closes it: the other columns of the
		// table are still read
		if r := recover(); r != nil {
			depth := 0
			for p.i = start; !p.at(syntax.EOF) && !p.at(syntax.Semicolon); p.i++ {
				if p.at(syntax.LParen) {
					depth++
				} else if p.at(syntax.RParen) {
					if depth == 0 {
						p.i++
						break
					}
					depth--
				}
			}
			panic(r)
		}
	}()
	c.Cond = p.condOr(0)
	p.expect(syntax.RParen)
	return c
}

func (p *parser) condOr(depth int) *Cond {
	left := p.condAnd(depth)
	for p.w("or") {
		p.advance()
		left = &Cond{Op: "or", Args: []*Cond{left, p.condAnd(depth)}}
	}
	return left
}

func (p *parser) condAnd(depth int) *Cond {
	left := p.condNot(depth)
	for p.w("and") {
		p.advance()
		left = &Cond{Op: "and", Args: []*Cond{left, p.condNot(depth)}}
	}
	return left
}

func (p *parser) condNot(depth int) *Cond {
	if depth > maxCondDepth {
		p.fail(p.tok().Pos, ErrUnsupported, "the condition of a check is nested too deep")
	}
	if p.w("not") {
		p.advance()
		return &Cond{Op: "not", Args: []*Cond{p.condNot(depth + 1)}}
	}
	if p.at(syntax.LParen) {
		p.advance()
		c := p.condOr(depth + 1)
		p.expect(syntax.RParen)
		return c
	}
	return p.condTest()
}

var compareOps = map[syntax.Kind]string{
	syntax.Assign: "=", syntax.Eq: "=", syntax.SQLNotEq: "<>", syntax.NotEq: "<>",
	syntax.Less: "<", syntax.LessEq: "<=", syntax.Greater: ">", syntax.GreaterEq: ">=",
}

// condTest: a value and what is said about it.
func (p *parser) condTest() *Cond {
	left := p.condValue()
	if op, ok := compareOps[p.tok().Kind]; ok {
		p.advance()
		return &Cond{Op: op, Args: []*Cond{left, p.condValue()}}
	}
	not := ""
	if p.w("is") {
		p.advance()
		if p.w("not") {
			p.advance()
			not = "not "
		}
		p.expectW("null")
		return &Cond{Op: "is " + not + "null", Args: []*Cond{left}}
	}
	if p.w("not") {
		p.advance()
		not = "not "
	}
	switch {
	case p.w("in"):
		p.advance()
		p.expect(syntax.LParen)
		c := &Cond{Op: not + "in", Args: []*Cond{left}}
		for {
			c.Args = append(c.Args, p.condValue())
			if !p.at(syntax.Comma) {
				break
			}
			p.advance()
		}
		p.expect(syntax.RParen)
		return c
	case p.w("between"):
		p.advance()
		low := p.condValue()
		p.expectW("and")
		return &Cond{Op: not + "between", Args: []*Cond{left, low, p.condValue()}}
	}
	t := p.tok()
	p.fail(t.Pos, ErrUnsupported, "%s; found %s", condHelp, describe(t))
	return nil
}

// condValue: a column or a value written directly.
func (p *parser) condValue() *Cond {
	t := p.tok()
	switch {
	case t.Kind == syntax.Minus, t.Kind == syntax.Int, t.Kind == syntax.Decimal, t.Kind == syntax.SQLString,
		p.w("true"), p.w("false"):
		return &Cond{Op: "value", Value: p.parseDefault()}
	case p.w("not"): // A = not B; a column of that name stands in double quotes
		p.fail(t.Pos, ErrUnsupported, "%s; found %s", condHelp, describe(t))
	case p.w("null"):
		p.fail(t.Pos, ErrUnsupported, "an empty value is tested with is null and is not null")
	case syntax.QuotedName(t):
		// a column with a name in quotes, for example "Order"
		p.advance()
		return &Cond{Op: "column", Column: syntax.Name{Pos: t.Pos, Text: t.Text, Quoted: true}}
	case t.Kind == syntax.Ident || t.Kind == syntax.Keyword:
		if p.toks[p.i+1].Kind == syntax.LParen {
			p.fail(t.Pos, ErrUnsupported, "%s; %s( … ) is a function", condHelp, t.Text)
		}
		p.advance()
		return &Cond{Op: "column", Column: syntax.Name{Pos: t.Pos, Text: t.Text}}
	}
	p.fail(t.Pos, ErrUnsupported, "%s; found %s", condHelp, describe(t))
	return nil
}

// checkColumns reports the columns of the condition that the table does not have.
func (p *parser) checkColumns(t *Table, c *Cond) {
	if c == nil {
		return
	}
	if c.Op == "column" && t.Column(c.Column.Text) == nil {
		p.report(c.Column.Pos, ErrCheck, "table %s has no column %s", t.Name.Text, c.Column.Text)
	}
	for _, a := range c.Args {
		p.checkColumns(t, a)
	}
}

// parseIndex reads create [unique] index Name on Table (columns); the word index is the current token.
func (p *parser) parseIndex(unique bool) {
	p.advance()
	x := &Index{Name: p.name("the name of an index"), Unique: unique}
	p.expectW("on")
	table := p.name("a table name")
	names := p.nameList()
	if !p.at(syntax.Semicolon) {
		t := p.tok()
		p.fail(t.Pos, ErrUnsupported, "an index is a list of columns; found %s", describe(t))
	}
	for _, old := range p.schema.Indexes {
		if strings.EqualFold(old.Name.Text, x.Name.Text) {
			p.report(x.Name.Pos, ErrDuplicate, "index %s is already declared in line %d", x.Name.Text, old.Name.Pos.Line)
			return
		}
	}
	if x.Table = p.schema.Table(table.Text); x.Table == nil {
		p.report(table.Pos, ErrUnknownReference, "index %s is on table %s, which is not declared above it", x.Name.Text, table.Text)
		return
	}
	for _, n := range names {
		c := x.Table.Column(n.Text)
		if c == nil {
			p.report(n.Pos, ErrUnknownReference, "table %s has no column %s", x.Table.Name.Text, n.Text)
			return
		}
		x.Columns = append(x.Columns, c)
	}
	p.schema.Indexes = append(p.schema.Indexes, x)
}

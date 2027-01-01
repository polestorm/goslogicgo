package schema

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// Options changes how a schema file is read.
type Options struct {
	// MaxErrors is the number of errors after which reading stops; zero means syntax.DefaultMaxErrors.
	MaxErrors int
}

// Parse reads a schema file. It returns the schema and the problems found, in the order of their place in
// the file. The schema is never nil; after errors it holds what could be read.
func Parse(src []byte, opts Options) (*Schema, []*syntax.Error) {
	max := opts.MaxErrors
	if max <= 0 {
		max = syntax.DefaultMaxErrors
	}
	toks, errs := syntax.Tokens(src, true, max)
	p := &parser{toks: toks, errs: errs, max: max, schema: &Schema{}}
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(stop); !ok {
					panic(r)
				}
			}
		}()
		p.parseFile()
		p.checkReferences()
	}()
	sort.SliceStable(p.errs, func(i, j int) bool { return p.errs[i].Pos.Offset < p.errs[j].Pos.Offset })
	if p.overflow {
		p.errs = append(p.errs, &syntax.Error{
			Code: syntax.ErrTooManyErrors,
			Msg:  fmt.Sprintf("too many errors; the first %d are shown", max),
			Pos:  p.errs[len(p.errs)-1].Pos,
		})
	}
	return p.schema, p.errs
}

// skip drops the current column or statement; stop ends reading the file after the limit of errors.
type (
	skip struct{}
	stop struct{}
)

type parser struct {
	toks     []syntax.Token
	i        int
	errs     []*syntax.Error
	max      int
	overflow bool
	schema   *Schema
	checks   []*Check // check conditions of the table the parser is reading now
}

func (p *parser) tok() syntax.Token { return p.toks[p.i] }

func (p *parser) advance() syntax.Token {
	t := p.toks[p.i]
	if t.Kind != syntax.EOF {
		p.i++
	}
	return t
}

func (p *parser) at(k syntax.Kind) bool { return p.tok().Kind == k }

// w: the current token is the given word. Words of the schema are sometimes slogic words (for, null, not), so the text
// counts, not the kind of the token.
func (p *parser) w(word string) bool {
	t := p.tok()
	return (t.Kind == syntax.Ident || t.Kind == syntax.Keyword) && t.Word == word
}

func (p *parser) report(pos syntax.Pos, code, format string, args ...any) {
	if len(p.errs) >= p.max {
		p.overflow = true
		panic(stop{})
	}
	p.errs = append(p.errs, &syntax.Error{Code: code, Msg: fmt.Sprintf(format, args...), Pos: pos})
}

func (p *parser) fail(pos syntax.Pos, code, format string, args ...any) {
	p.report(pos, code, format, args...)
	panic(skip{})
}

func describe(t syntax.Token) string {
	switch t.Kind {
	case syntax.EOF:
		return "the end of the file"
	case syntax.Ident, syntax.Keyword, syntax.Int, syntax.Decimal:
		return "\"" + t.Text + "\""
	case syntax.String, syntax.SQLString:
		return "a text"
	case syntax.Var:
		return "\"$" + t.Text + "\""
	case syntax.Table:
		return "\"@" + t.Text + "\""
	}
	return "\"" + t.Kind.String() + "\""
}

func (p *parser) unexpected(want string) {
	t := p.tok()
	p.fail(t.Pos, ErrUnexpected, "expected %s, found %s", want, describe(t))
}

func (p *parser) expect(k syntax.Kind) syntax.Token {
	if !p.at(k) {
		p.unexpected("\"" + k.String() + "\"")
	}
	return p.advance()
}

func (p *parser) expectW(word string) {
	if !p.w(word) {
		p.unexpected("\"" + word + "\"")
	}
	p.advance()
}

func (p *parser) name(what string) syntax.Name {
	t := p.tok()
	if syntax.QuotedName(t) {
		p.advance()
		return syntax.Name{Text: t.Text, Pos: t.Pos, Quoted: true}
	}
	if t.Kind != syntax.Ident && t.Kind != syntax.Keyword {
		p.unexpected(what)
	}
	p.advance()
	return syntax.Name{Text: t.Text, Pos: t.Pos}
}

// number reads a size. One that is too large is reported and the reading goes on, because the notation is right.
func (p *parser) number() int {
	t := p.expect(syntax.Int)
	n, err := strconv.Atoi(t.Text)
	if err != nil || n > 1000000 {
		p.report(t.Pos, ErrUnexpected, "the number %s is too large", t.Text)
	}
	return n
}

// guarded runs f; after an error it skips tokens to the end of what f was reading. until says where to stop: after a
// semicolon (a statement), or before the comma or the parenthesis that closes the list of columns (a column).
func (p *parser) guarded(statement bool, f func()) (failed bool) {
	start := p.i
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(skip); !ok {
				panic(r)
			}
			failed = true
			depth := 0
			for !p.at(syntax.EOF) {
				switch p.tok().Kind {
				case syntax.Semicolon:
					if statement {
						p.i++
					}
					return
				case syntax.LParen:
					depth++
				case syntax.RParen:
					if depth == 0 && !statement {
						return
					}
					depth--
				case syntax.Comma:
					if depth == 0 && !statement {
						return
					}
				}
				p.i++
			}
		}
		if p.i == start && !p.at(syntax.EOF) && statement {
			p.i++
		}
	}()
	f()
	return false
}

func (p *parser) parseFile() {
	first := true
	for !p.at(syntax.EOF) {
		isFirst := first
		first = false
		p.guarded(true, func() {
			switch {
			case p.w("schema"):
				pos := p.advance().Pos
				if !isFirst {
					p.fail(pos, ErrUnexpected, "schema for … stands once, at the start of the file")
				}
				p.expectW("for")
				if p.at(syntax.String) { // an engine is a word of the notation, not a name from the database
					p.unexpected("the name of a database engine without quotes")
				}
				d := p.name("the name of a database engine")
				p.schema.Dialect = strings.ToLower(d.Text)
				known := false
				for _, k := range Dialects {
					known = known || k == p.schema.Dialect
				}
				if !known {
					p.schema.Dialect = ""
					p.report(d.Pos, ErrUnknownDialect, "unknown engine %q; the engines are %s", d.Text,
						strings.Join(Dialects, ", "))
				}
				p.expect(syntax.Semicolon)
			case isFirst:
				p.fail(p.tok().Pos, ErrNoDialect,
					"a schema file starts with the engine: schema for %s;", strings.Join(Dialects, " | "))
			case p.w("create"):
				p.advance()
				unique := p.w("unique")
				if unique {
					p.advance()
				}
				switch {
				case p.w("index"):
					p.parseIndex(unique)
				case p.w("table") && !unique:
					p.advance()
					p.parseTable()
				default:
					t := p.tok()
					p.fail(t.Pos, ErrUnsupported, "the schema file holds tables and indexes only, found create %s", t.Text)
				}
				p.expect(syntax.Semicolon)
			default:
				t := p.tok()
				p.fail(t.Pos, ErrUnsupported, "the schema file holds create table and create index statements only, found %s", describe(t))
			}
		})
	}
	if first {
		p.report(syntax.Pos{Line: 1, Col: 1}, ErrNoDialect,
			"a schema file starts with the engine: schema for %s;", strings.Join(Dialects, " | "))
	}
}

func (p *parser) parseTable() {
	t := &Table{Name: p.name("a table name")}
	if old := p.schema.Table(t.Name.Text); old != nil {
		p.report(t.Name.Pos, ErrDuplicate, "table %s is already declared in line %d", t.Name.Text, old.Name.Pos.Line)
	} else {
		p.schema.Tables = append(p.schema.Tables, t)
	}
	p.expect(syntax.LParen)
	p.checks = nil
	var keyPos syntax.Pos // the place of the first primary key
	setKey := func(pos syntax.Pos, cols []*Column) {
		if t.PrimaryKey != nil {
			p.report(pos, ErrPrimaryKey, "table %s already has a primary key, in line %d", t.Name.Text, keyPos.Line)
			return
		}
		keyPos = pos
		t.PrimaryKey = cols
		for _, c := range cols {
			c.PrimaryKey, c.NotNull = true, true
		}
	}
	type deferred struct {
		pos   syntax.Pos
		names []syntax.Name
		kind  string
		ref   *Reference
	}
	var later []deferred
	for {
		failed := p.guarded(false, func() {
			// only check keeps the name after constraint; at keys it changes nothing in the program
			var named syntax.Name
			if p.w("constraint") {
				p.advance()
				named = p.name("the name of a constraint")
				keys := p.w("unique") && p.toks[min(p.i+1, len(p.toks)-1)].Kind == syntax.LParen // and not a column named unique
				if !p.w("primary") && !keys && !p.w("foreign") && !p.w("check") {
					p.unexpected("primary key, unique, foreign key or check")
				}
			}
			switch {
			case p.w("check"):
				p.checks = append(p.checks, p.parseCheck(named))
			case p.w("primary"):
				pos := p.advance().Pos
				p.expectW("key")
				later = append(later, deferred{pos: pos, names: p.nameList(), kind: "primary"})
			case p.w("unique") && p.toks[p.i+1].Kind == syntax.LParen:
				pos := p.advance().Pos
				later = append(later, deferred{pos: pos, names: p.nameList(), kind: "unique"})
			case p.w("foreign"):
				pos := p.advance().Pos
				p.expectW("key")
				names := p.nameList()
				if len(names) != 1 {
					p.fail(pos, ErrUnsupported, "a foreign key of several columns is not supported")
				}
				p.expectW("references")
				later = append(later, deferred{pos: pos, names: names, kind: "foreign", ref: p.reference()})
			case p.w("index"), p.w("key"):
				t := p.tok()
				p.fail(t.Pos, ErrUnsupported, "%s is not supported in the schema file", t.Word)
			default:
				c := p.parseColumn()
				if old := t.Column(c.Name.Text); old != nil {
					p.report(c.Name.Pos, ErrDuplicate, "column %s is already declared in line %d", c.Name.Text, old.Name.Pos.Line)
					return
				}
				t.Columns = append(t.Columns, c)
				if c.PrimaryKey {
					c.PrimaryKey = false
					setKey(c.Name.Pos, []*Column{c})
				}
			}
		})
		if failed && !p.at(syntax.Comma) && !p.at(syntax.RParen) {
			panic(skip{}) // the list of columns broke off; the error is already reported, the rest of the statement is lost
		}
		if !p.at(syntax.Comma) {
			break
		}
		p.advance()
	}
	p.expect(syntax.RParen)
	t.Checks, p.checks = p.checks, nil
	for _, c := range t.Checks {
		p.checkColumns(t, c.Cond)
	}

	for _, d := range later {
		var cols []*Column
		for _, n := range d.names {
			c := t.Column(n.Text)
			if c == nil {
				p.report(n.Pos, ErrPrimaryKey, "table %s has no column %s", t.Name.Text, n.Text)
				cols = nil
				break
			}
			cols = append(cols, c)
		}
		if cols == nil {
			continue
		}
		switch d.kind {
		case "primary":
			setKey(d.pos, cols)
		case "unique":
			t.Unique = append(t.Unique, cols)
		case "foreign":
			cols[0].References = d.ref
		}
	}
	for _, c := range t.Columns {
		if c.Auto && (!c.PrimaryKey || len(t.PrimaryKey) != 1 || c.Type.Kind != Int) {
			p.report(c.Name.Pos, ErrAuto, "auto stands only on an int column that is the whole primary key")
		}
	}
}

func (p *parser) nameList() []syntax.Name {
	p.expect(syntax.LParen)
	var names []syntax.Name
	for {
		names = append(names, p.name("a column name"))
		if !p.at(syntax.Comma) {
			break
		}
		p.advance()
	}
	p.expect(syntax.RParen)
	return names
}

func (p *parser) reference() *Reference {
	ref := &Reference{Table: p.name("a table name")}
	if p.at(syntax.LParen) {
		p.advance()
		ref.Column = p.name("a column name")
		p.expect(syntax.RParen)
	}
	if p.w("on") {
		t := p.advance()
		if !p.w("delete") {
			p.fail(t.Pos, ErrUnsupported, "on update is not supported in the schema file; only on delete is")
		}
		p.advance()
		switch {
		case p.w("cascade"):
			ref.OnDelete = "cascade"
		case p.w("restrict"):
			ref.OnDelete = "restrict"
		case p.w("set"):
			p.advance()
			if !p.w("null") {
				p.fail(p.tok().Pos, ErrUnexpected, "expected \"null\" after on delete set, found %s", describe(p.tok()))
			}
			ref.OnDelete = "set null"
		default:
			p.fail(p.tok().Pos, ErrUnexpected, "expected cascade, set null or restrict after on delete, found %s", describe(p.tok()))
		}
		p.advance()
	}
	return ref
}

func (p *parser) parseColumn() *Column {
	c := &Column{Name: p.name("a column name")}
	t := p.tok()
	kind, ok := typeWords[t.Word]
	if (t.Kind != syntax.Ident && t.Kind != syntax.Keyword) || !ok {
		if t.Kind != syntax.Ident && t.Kind != syntax.Keyword {
			p.unexpected("a type")
		}
		p.fail(t.Pos, ErrUnknownType, "unknown type %q; the types are %s", t.Text, strings.Join(kindNames[:], ", "))
	}
	p.advance()
	c.Type.Kind = kind
	var size []int
	before := len(p.errs)
	if p.at(syntax.LParen) {
		p.advance()
		for {
			size = append(size, p.number())
			if !p.at(syntax.Comma) {
				break
			}
			p.advance()
		}
		p.expect(syntax.RParen)
	}
	switch {
	case kind == Decimal && (len(size) == 0 || len(size) > 2):
		p.fail(t.Pos, ErrDecimal, "decimal needs its precision and scale: decimal(12,2)")
	case kind == Decimal:
		c.Type.Precision = size[0]
		if len(size) == 2 {
			c.Type.Scale = size[1]
		}
		if len(p.errs) == before && (c.Type.Precision < 1 || c.Type.Scale > c.Type.Precision) {
			p.fail(t.Pos, ErrDecimal, "decimal(%d,%d) is not a valid precision and scale", c.Type.Precision, c.Type.Scale)
		}
	case t.Word == "varchar" && len(size) == 1:
		c.Type.MaxLength = size[0]
	case len(size) > 0:
		p.fail(t.Pos, ErrUnexpected, "the type %s takes no numbers in parentheses", t.Text)
	}

	var named syntax.Name
	for !p.at(syntax.Comma) && !p.at(syntax.RParen) {
		w := p.tok()
		switch {
		case p.w("primary"):
			p.advance()
			p.expectW("key")
			c.PrimaryKey = true
		case p.w("auto"):
			p.advance()
			c.Auto = true
		case p.w("not"):
			p.advance()
			p.expectW("null")
			c.NotNull = true
		case p.w("null"):
			p.advance()
		case p.w("unique"):
			p.advance()
			c.Unique = true
		case p.w("default"):
			p.advance()
			c.Default = p.parseDefault()
		case p.w("references"):
			p.advance()
			c.References = p.reference()
		case p.w("native"):
			p.advance()
			c.Native = p.parseNative()
		case p.w("constraint"):
			// the name of a column constraint: what stands after it counts
			p.advance()
			named = p.name("the name of a constraint")
			continue
		case p.w("check"):
			p.checks = append(p.checks, p.parseCheck(named))
		case p.w("collate"), p.w("generated"), p.w("auto_increment"), p.w("autoincrement"),
			p.w("identity"), p.w("comment"):
			hint := ""
			if w.Word == "auto_increment" || w.Word == "autoincrement" || w.Word == "identity" || w.Word == "generated" {
				hint = "; a key given by the database is written auto"
			}
			p.fail(w.Pos, ErrUnsupported, "%s is not supported in the schema file%s", w.Word, hint)
		default:
			p.unexpected("\",\" or \")\"")
		}
		named = syntax.Name{}
	}
	return c
}

func (p *parser) parseDefault() *Default {
	t := p.tok()
	neg := ""
	if t.Kind == syntax.Minus {
		p.advance()
		neg = "-"
		t = p.tok()
		if t.Kind != syntax.Int && t.Kind != syntax.Decimal {
			p.unexpected("a number")
		}
	}
	switch {
	case t.Kind == syntax.Int, t.Kind == syntax.Decimal:
		p.advance()
		return &Default{Kind: "number", Text: neg + t.Text}
	case t.Kind == syntax.SQLString:
		p.advance()
		return &Default{Kind: "text", Text: strings.ReplaceAll(t.Text, "''", "'")}
	case p.w("true"), p.w("false"):
		p.advance()
		return &Default{Kind: "bool", Text: t.Word}
	case p.w("null"):
		p.advance()
		return &Default{Kind: "null", Text: "null"}
	case p.w("current_date"), p.w("current_timestamp"):
		p.advance()
		return &Default{Kind: "function", Text: t.Word}
	case t.Kind == syntax.String:
		p.fail(t.Pos, ErrUnexpected, "a text in the schema file is written in single quotes")
	}
	p.unexpected("a default value: a number, a text, true, false, null, current_date or current_timestamp")
	return nil
}

// parseNative collects the native type of the engine as text: words and numbers in parentheses, up to a comma, the
// parenthesis that closes the columns, or the next word of the column.
func (p *parser) parseNative() string {
	var b strings.Builder
	t := p.tok()
	if t.Kind != syntax.Ident && t.Kind != syntax.Keyword {
		p.unexpected("the engine's own type after native")
	}
	b.WriteString(p.advance().Text)
	if p.at(syntax.LParen) {
		p.advance()
		b.WriteString("(")
		for i := 0; ; i++ {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(p.expect(syntax.Int).Text)
			if !p.at(syntax.Comma) {
				break
			}
			p.advance()
		}
		p.expect(syntax.RParen)
		b.WriteString(")")
	}
	return b.String()
}

// checkReferences checks the foreign keys after the whole file is read, so a table may point to a later one.
func (p *parser) checkReferences() {
	for _, t := range p.schema.Tables {
		for _, c := range t.Columns {
			ref := c.References
			if ref == nil {
				continue
			}
			if ref.OnDelete == "set null" && (c.NotNull || c.PrimaryKey) {
				p.report(ref.Table.Pos, ErrOnDelete, "%s.%s has on delete set null, but the column cannot be empty",
					t.Name.Text, c.Name.Text)
			}
			target := p.schema.Table(ref.Table.Text)
			switch {
			case target == nil:
				p.report(ref.Table.Pos, ErrUnknownReference, "%s.%s references table %s, which the file does not have",
					t.Name.Text, c.Name.Text, ref.Table.Text)
			case ref.Column.Text == "" && len(target.PrimaryKey) != 1:
				p.report(ref.Table.Pos, ErrUnknownReference,
					"%s.%s references %s without a column, but %s has no primary key of one column",
					t.Name.Text, c.Name.Text, ref.Table.Text, ref.Table.Text)
			case ref.Column.Text != "" && target.Column(ref.Column.Text) == nil:
				p.report(ref.Column.Pos, ErrUnknownReference, "%s.%s references %s.%s, which the file does not have",
					t.Name.Text, c.Name.Text, ref.Table.Text, ref.Column.Text)
			}
		}
	}
}

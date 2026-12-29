package syntax

import (
	"strings"
	"unicode/utf8"
)

// Options changes how a file is read.
type Options struct {
	// MaxErrors is the number of errors after which reading stops; zero means DefaultMaxErrors.
	MaxErrors int
}

// Parse reads one source file. It returns the syntax tree and the problems found, in the order of their
// place in the file. The tree is never nil; after errors it holds what could be read.
func Parse(src []byte, opts Options) (*File, []*Error) {
	max := opts.MaxErrors
	if max <= 0 {
		max = DefaultMaxErrors
	}
	errs := &errorList{max: max}
	full := string(src)
	toks := newLexer(full, Pos{Line: 1, Col: 1}, errs).all()

	// Plik, który nie zaczyna się jak slogic, dostaje jeden błąd i nie jest czytany dalej (ADR 0002 pkt 4).
	first := toks[0]
	file := &File{}
	// Wiersze library na początku pliku programu nie rozstrzygają: tak samo zaczyna się biblioteka w Pascalu.
	lead := toks
	for {
		n := libraryLine(lead)
		if n == 0 {
			break
		}
		if n > 3 {
			file.Kind = AppFile // from "…" nie ma w Pascalu
		}
		lead = lead[n:]
	}
	switch {
	case file.Kind == AppFile:
	case first.Kind == Keyword && first.Word == "form":
		file.Kind = WindowFile
	case first.Kind == Keyword && first.Word == "function":
		file.Kind = SharedFile
	case appStart(toks), len(lead) < len(toks) && (lead[0].Kind == EOF || appStart(lead)):
		file.Kind = AppFile
	default:
		return file, []*Error{{
			Code: ErrNotSlogic,
			Msg:  "this does not look like a slogic file: it must start with form, function, database or start",
			Pos:  Pos{Line: 1, Col: 1},
		}}
	}

	p := &parser{toks: toks, errs: errs, full: full, code: ErrUnexpected}
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(stopParsing); !ok {
					panic(r)
				}
			}
		}()
		p.parseFile(file)
	}()
	return file, errs.finish()
}

// libraryLine: liczba tokenów wiersza library …; na początku toks albo 0.
func libraryLine(toks []Token) int {
	if toks[0].Kind != Ident || toks[0].Word != "library" || toks[1].Kind != Ident {
		return 0
	}
	n := 2
	for _, word := range []string{"from", "version"} {
		if toks[n].Kind == Ident && toks[n].Word == word && toks[n+1].Kind == String {
			n += 2
		}
	}
	if toks[n].Kind != Semicolon {
		return 0
	}
	return n + 1
}

// appStart: tokeny zaczynają się jak plik programu.
func appStart(toks []Token) bool {
	first := toks[0]
	next := func(k Kind) bool { return len(toks) > 1 && toks[1].Kind == k }
	switch {
	case first.Kind == Ident && first.Word == "program":
		return next(String) // "program P;" zaczyna też plik Pascala: nasz wiersz ma po słowie tekst w cudzysłowie
	case first.Kind == Ident && first.Word == "binary":
		return next(String)
	case first.Kind == Keyword && first.Word == "login":
		return next(LBracket)
	}
	return first.Kind == Ident && (first.Word == "database" || first.Word == "start" || first.Word == "runmode") ||
		first.Kind == Ident && first.Word == "language" && (next(Ident) || next(Keyword))
}

// bailout przerywa czytanie bieżącej instrukcji albo deklaracji; stopParsing przerywa czytanie pliku.
type (
	bailout     struct{}
	stopParsing struct{}
)

const (
	maxDepth = 100  // zagnieżdżenie bloków, nawiasów i wstawek
	maxChain = 5000 // długość jednego ciągu działań albo kropek
)

type parser struct {
	toks  []Token
	i     int
	errs  *errorList
	full  string // cały plik; z niego wycina się tekst zapytań
	depth int

	eofReported bool

	code string // kod błędu „nie ten token”: inny w zapytaniu niż w kodzie
	end  string // czym jest koniec tokenów, gdy parser czyta wycinek (zapytanie)
}

func (p *parser) tok() Token { return p.toks[p.i] }

func (p *parser) peekTok(n int) Token {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n]
	}
	return p.toks[len(p.toks)-1]
}

func (p *parser) advance() Token {
	t := p.toks[p.i]
	if t.Kind != EOF {
		p.i++
	}
	return t
}

func (p *parser) at(k Kind) bool        { return p.tok().Kind == k }
func (p *parser) atKw(word string) bool { t := p.tok(); return t.Kind == Keyword && t.Word == word }

// atWord rozpoznaje słowo znaczące tylko w tym miejscu (from, matching, readonly, by, of, schema).
func (p *parser) atWord(word string) bool { t := p.tok(); return t.Kind == Ident && t.Word == word }

// report zgłasza błąd i czyta dalej.
func (p *parser) report(pos Pos, code, format string, args ...any) {
	if p.errs.full() {
		p.errs.overflow = true
		panic(stopParsing{})
	}
	p.errs.add(pos, code, format, args...)
}

// fail zgłasza błąd i porzuca bieżącą instrukcję.
func (p *parser) fail(pos Pos, code, format string, args ...any) {
	p.report(pos, code, format, args...)
	panic(bailout{})
}

func (p *parser) unexpected(want string) {
	t := p.tok()
	if t.Kind == EOF && p.end != "" {
		p.fail(t.Pos, p.code, "expected %s, found %s", want, p.end)
	}
	if t.Kind == EOF {
		// urwany plik daje jeden błąd, nie po jednym na każdą niezamkniętą klamrę
		if p.eofReported {
			panic(bailout{})
		}
		p.eofReported = true
	}
	p.fail(t.Pos, p.code, "expected %s, found %s", want, t.describe())
}

func (p *parser) expect(k Kind) Token {
	if !p.at(k) {
		p.unexpected("\"" + k.String() + "\"")
	}
	return p.advance()
}

func (p *parser) expectKw(word string) Token {
	if !p.atKw(word) {
		p.unexpected("\"" + word + "\"")
	}
	return p.advance()
}

func (p *parser) enter() {
	p.depth++
	if p.depth > maxDepth {
		p.report(p.tok().Pos, ErrTooDeep, "nesting is deeper than %d levels", maxDepth)
		panic(stopParsing{})
	}
}

func (p *parser) leave() { p.depth-- }

// guarded wykonuje f; po błędzie pomija resztę instrukcji, żeby jeden błąd nie dawał następnych.
// inBlock mówi, czy klamra zamykająca należy do bloku wyżej (wtedy zostaje nietknięta).
func (p *parser) guarded(inBlock bool, f func()) {
	start := p.i
	depth := p.depth
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(bailout); !ok {
				panic(r)
			}
			p.depth = depth
			p.sync(inBlock)
		}
		if p.i == start && !p.at(EOF) && !(inBlock && p.at(RBrace)) {
			p.i++ // zawsze naprzód, żeby pętla wyżej się skończyła
		}
	}()
	f()
}

// sync pomija tokeny do końca instrukcji: do średnika albo do końca bloku w klamrach, który zaczął się
// w pomijanej części.
func (p *parser) sync(inBlock bool) {
	depth := 0
	for {
		switch p.tok().Kind {
		case EOF:
			return
		case Semicolon:
			p.i++
			if depth == 0 {
				return
			}
		case LBrace:
			depth++
			p.i++
		case RBrace:
			if depth == 0 {
				if !inBlock {
					p.i++
				}
				return
			}
			depth--
			p.i++
			if depth == 0 {
				return
			}
		default:
			p.i++
		}
	}
}

// ---------------------------------------------------------------- plik i deklaracje

func (p *parser) parseFile(file *File) {
	hasForm := false
	for !p.at(EOF) {
		pos := p.tok().Pos
		var decl Decl
		p.guarded(false, func() { decl = p.parseDecl() })
		if decl == nil {
			continue
		}
		file.Decls = append(file.Decls, decl)
		_, isForm := decl.(*FormDecl)
		_, isFunc := decl.(*FuncDecl)
		_, isDatabase := decl.(*DatabaseDecl)
		_, isStart := decl.(*StartDecl)
		switch decl.(type) {
		case *ProgramDecl, *RunModeDecl, *LanguageDecl, *LoginDecl, *LibraryDecl, *BinaryDecl:
			isStart = true // ta sama reguła miejsca: tylko plik programu
		}
		switch {
		case file.Kind == SharedFile && !isFunc:
			p.report(pos, ErrMisplaced, "a file of shared functions holds functions only")
		case file.Kind == AppFile && !isDatabase && !isStart:
			p.report(pos, ErrMisplaced, "the program file holds only program, language, database, library, binary, runmode, start and login")
		case file.Kind == WindowFile && (isDatabase || isStart):
			p.report(pos, ErrMisplaced, "program, language, database, library, binary, runmode, start and login [Window] belong in the program file, not in a window file")
		case isForm && hasForm:
			p.report(pos, ErrMisplaced, "a window file has one form line, at its start")
		}
		hasForm = hasForm || isForm
	}
}

func (p *parser) parseDecl() Decl {
	t := p.tok()
	if t.Kind == Keyword {
		switch t.Word {
		case "form":
			return p.parseForm()
		case "detail", "grid":
			return p.parseBind()
		case "let":
			return p.parseLet()
		case "function":
			return p.parseFunc()
		case "rules":
			return p.parseRules()
		case "on", "before", "after":
			return p.parseHandler()
		}
	}
	if next := p.peekTok(1); t.Kind == Ident && t.Word == "database" && (next.Kind == String || next.Kind == Ident && next.Word == "schema") {
		p.advance()
		d := &DatabaseDecl{Pos: t.Pos}
		if next.Kind == String { // bez nazwy: bazę wskazuje plik połączenia (ADR 0001 pkt 159)
			d.Path = p.parseStringLit(p.advance())
		}
		if !p.atWord("schema") {
			p.unexpected("\"schema\"")
		}
		p.advance()
		d.Schema = p.parseStringLit(p.expect(String))
		p.expect(Semicolon)
		return d
	}
	if t.Kind == Ident && t.Word == "program" && p.peekTok(1).Kind == String {
		p.advance()
		d := &ProgramDecl{Pos: t.Pos, Name: p.parseStringLit(p.advance())}
		if p.atWord("version") {
			p.advance()
			d.Version = p.parseStringLit(p.expect(String))
		}
		p.expect(Semicolon)
		return d
	}
	if next := p.peekTok(1); t.Kind == Ident && t.Word == "runmode" && (next.Kind == Ident || next.Kind == Keyword) {
		p.advance()
		mode := p.advance()
		d := &RunModeDecl{Pos: t.Pos, Mode: Name{Pos: mode.Pos, Text: mode.Word}}
		p.expect(Semicolon)
		return d
	}
	if next := p.peekTok(1); t.Kind == Ident && t.Word == "language" && (next.Kind == Ident || next.Kind == Keyword) {
		p.advance()
		lang := p.advance()
		d := &LanguageDecl{Pos: t.Pos, Lang: Name{Pos: lang.Pos, Text: lang.Word}}
		p.expect(Semicolon)
		return d
	}
	if next := p.peekTok(1); t.Kind == Ident && t.Word == "library" && (next.Kind == Ident || next.Kind == Keyword) {
		p.advance()
		name := p.expect(Ident)
		d := &LibraryDecl{Pos: t.Pos, Name: Name{Pos: name.Pos, Text: name.Text}}
		if p.atWord("from") {
			p.advance()
			d.From = p.parseStringLit(p.expect(String))
		}
		if p.atWord("version") {
			p.advance()
			d.Version = p.parseStringLit(p.expect(String))
		}
		p.expect(Semicolon)
		return d
	}
	if t.Kind == Ident && t.Word == "binary" && p.peekTok(1).Kind == String {
		p.advance()
		d := &BinaryDecl{Pos: t.Pos, Name: p.parseStringLit(p.advance())}
		p.expect(Semicolon)
		return d
	}
	if t.Kind == Keyword && t.Word == "login" && p.peekTok(1).Kind == LBracket {
		p.advance()
		d := &LoginDecl{Pos: t.Pos, Window: p.parseFormName()}
		p.expect(Semicolon)
		return d
	}
	if t.Kind == Ident && t.Word == "start" && p.peekTok(1).Kind == LBracket {
		p.advance()
		d := &StartDecl{Pos: t.Pos, Window: p.parseFormName()}
		p.expect(Semicolon)
		return d
	}
	switch t.Kind {
	case Var, LBracket, Table, Keyword, Ident:
		p.fail(t.Pos, ErrOutsideBlock,
			"a command must stand inside a block (rules, on, before, after) or a function, found %s", t.describe())
	}
	p.unexpected("a declaration")
	return nil
}

// parseFormName czyta nazwę z pliku formularza: [Nazwa]. Nazwą może być też słowo języka ([New], [Save]).
func (p *parser) parseFormName() Name {
	p.expect(LBracket)
	t := p.tok()
	if t.Kind != Ident && t.Kind != Keyword {
		p.unexpected("a name from the form file")
	}
	p.advance()
	p.expect(RBracket)
	return Name{Text: t.Text, Pos: t.Pos}
}

// parseVarName czyta nazwę zmiennej; goła nazwa w tym miejscu to częsta pomyłka i ma własny komunikat.
func (p *parser) parseVarName() Name {
	t := p.tok()
	if t.Kind == Ident {
		p.fail(t.Pos, ErrDollar, "a variable name starts with $: write $%s", t.Text)
	}
	if t.Kind != Var {
		p.unexpected("a variable ($name)")
	}
	p.advance()
	return Name{Text: t.Text, Pos: t.Pos}
}

func (p *parser) parseType() Name {
	t := p.tok()
	if t.Kind == Table { // wiersz tabeli: $c: @Customers (ADR 0001 pkt 105)
		p.advance()
		return Name{Text: "@" + t.Text, Pos: t.Pos}
	}
	if t.Kind != Ident {
		p.unexpected("a type")
	}
	p.advance()
	if !isType(t.Word) {
		p.report(t.Pos, ErrUnknownType, "unknown type %q; the types are %s", t.Text, strings.Join(Types, ", "))
	}
	return Name{Text: t.Word, Pos: t.Pos}
}

func (p *parser) parseParams() []Param {
	p.expect(LParen)
	var params []Param
	for !p.at(RParen) {
		param := Param{Name: p.parseVarName()}
		p.expect(Colon)
		param.Type = p.parseType()
		if p.at(Assign) {
			p.advance()
			param.Default = p.parseExpr()
		}
		params = append(params, param)
		if !p.at(Comma) {
			break
		}
		p.advance()
	}
	p.expect(RParen)
	return params
}

func (p *parser) parseSource() Source {
	t := p.tok()
	switch {
	case t.Kind == Table:
		p.advance()
		return Source{Table: &Name{Text: t.Text, Pos: t.Pos}}
	case t.Kind == Var:
		p.advance()
		return Source{Var: &Name{Text: t.Text, Pos: t.Pos}}
	case p.atKw("sql"):
		return Source{SQL: p.parseSQL()}
	}
	p.unexpected("a table (@Name) or sql( … )")
	return Source{}
}

func (p *parser) parseAs() *Name {
	if !p.atKw("as") {
		return nil
	}
	p.advance()
	name := p.parseVarName()
	return &name
}

func (p *parser) parseForm() Decl {
	d := &FormDecl{Pos: p.advance().Pos}
	d.Name = p.parseFormName()
	if p.atKw("for") {
		p.advance()
		src := p.parseSource()
		d.Source = &src
		d.Record = p.parseAs()
		if p.atWord("autosave") {
			p.advance()
			d.Autosave = true
		}
	}
	p.expect(Semicolon)
	return d
}

func (p *parser) parseBind() Decl {
	kw := p.advance()
	d := &BindDecl{Pos: kw.Pos, Detail: kw.Word == "detail"}
	d.Name = p.parseFormName()
	p.expectKw("for")
	d.Source = p.parseSource()
	if p.atWord("by") {
		p.advance()
		t := p.expect(Ident)
		d.By = &Name{Text: t.Text, Pos: t.Pos}
	}
	if p.atWord("of") {
		p.advance()
		of := p.parseFormName()
		d.Of = &of
	}
	p.expect(Semicolon)
	return d
}

func (p *parser) parseLet() *LetStmt {
	s := &LetStmt{Pos: p.advance().Pos}
	s.Name = p.parseVarName()
	if p.at(Colon) {
		p.advance()
		typ := p.parseType()
		s.Type = &typ
	}
	if p.at(Semicolon) {
		p.fail(p.tok().Pos, ErrLetNeedsValue,
			"let needs an initial value: write let $%s = …; (an empty one is = null with a type)", s.Name.Text)
	}
	p.expect(Assign)
	s.Value = p.parseExpr()
	p.expect(Semicolon)
	return s
}

func (p *parser) parseFunc() Decl {
	d := &FuncDecl{Pos: p.advance().Pos}
	t := p.tok()
	if t.Kind != Ident {
		// słowo języka jako nazwa funkcji: komunikat mówi wprost, co jest nie tak (pkt 140)
		if keywords[strings.ToLower(t.Text)] {
			p.fail(t.Pos, p.code, "%q is a word of the language and cannot be the name of a function; give the function another name", t.Text)
		}
		p.unexpected("a function name")
	}
	p.advance()
	d.Name = Name{Text: t.Text, Pos: t.Pos}
	d.Params = p.parseParams()
	if p.at(Colon) {
		p.advance()
		typ := p.parseType()
		d.Result = &typ
	}
	d.Body = p.parseBlock()
	return d
}

func (p *parser) parseRules() Decl {
	d := &RulesDecl{Pos: p.advance().Pos}
	if p.atKw("in") {
		p.advance()
		in := p.parseFormName()
		d.In = &in
		if !p.atKw("as") {
			p.unexpected("\"as\" and the name of the row (as $row)")
		}
		d.Row = p.parseAs()
	}
	p.expect(LBrace)
	for !p.at(RBrace) && !p.at(EOF) {
		pos := p.tok().Pos
		p.guarded(true, func() {
			before := len(p.errs.errs)
			if assign, ok := p.parseStmt().(*AssignStmt); ok {
				d.Rules = append(d.Rules, assign)
			} else if len(p.errs.errs) == before {
				// instrukcja, która już dała błąd, nie dostaje drugiego w tym samym miejscu
				p.report(pos, ErrRuleNotAssignment, "a rules block holds assignments only")
			}
		})
	}
	p.expect(RBrace)
	return d
}

func (p *parser) parseHandler() Decl {
	kw := p.advance()
	d := &HandlerDecl{Pos: kw.Pos, When: kw.Word}
	t := p.tok()
	if t.Kind != Ident && t.Kind != Keyword {
		if kw.Word == "on" {
			p.unexpected("an event name")
		}
		p.unexpected("an action")
	}
	p.advance()
	d.Event = Name{Text: t.Word, Pos: t.Pos}
	if kw.Word != "on" && !isAction(t.Word) {
		p.report(t.Pos, ErrUnknownAction, "%q is not an action; the actions are %s", t.Text,
			strings.Join(Actions, ", "))
	}
	if p.atKw("in") {
		p.advance()
		target := &Target{Name: p.parseFormName()}
		if p.at(Dot) {
			p.advance()
			k := p.tok()
			switch k.Kind {
			case Star:
				target.All = true
			case Ident, Keyword:
				target.Kind = &Name{Text: k.Word, Pos: k.Pos}
			default:
				p.unexpected("\"*\" or a kind of control")
			}
			p.advance()
		}
		d.In = target
	}
	d.Arg = p.parseAs()
	d.Body = p.parseBlock()
	return d
}

// ---------------------------------------------------------------- instrukcje

func (p *parser) parseBlock() *Block {
	p.enter()
	defer p.leave()
	b := &Block{Pos: p.expect(LBrace).Pos}
	for !p.at(RBrace) && !p.at(EOF) {
		p.guarded(true, func() {
			if s := p.parseStmt(); s != nil {
				b.Stmts = append(b.Stmts, s)
			}
		})
	}
	p.expect(RBrace)
	return b
}

func (p *parser) parseStmt() Stmt {
	t := p.tok()
	if t.Kind == Keyword {
		switch t.Word {
		case "let":
			return p.parseLet()
		case "if":
			return p.parseIf()
		case "for":
			p.advance()
			s := &ForStmt{Pos: t.Pos, Var: p.parseVarName()}
			p.expectKw("in")
			s.In = p.parseExpr()
			// for $e in [Box].*: każda kontrolka kontenera (ADR 0001 pkt 107); gwiazdka tylko tutaj
			if _, ok := s.In.(*FormRef); ok && p.at(Dot) && p.peekTok(1).Kind == Star {
				p.advance()
				star := p.advance()
				s.In = &MemberExpr{X: s.In, Name: Name{Text: "*", Pos: star.Pos}}
			}
			s.Body = p.parseBlock()
			return s
		case "while":
			p.advance()
			s := &WhileStmt{Pos: t.Pos, Cond: p.parseCond()}
			s.Body = p.parseBlock()
			return s
		case "return":
			p.advance()
			s := &ReturnStmt{Pos: t.Pos}
			if !p.at(Semicolon) && !p.at(RBrace) {
				s.Value = p.parseExpr()
			}
			p.expect(Semicolon)
			return s
		case "fail":
			p.advance()
			s := &FailStmt{Pos: t.Pos, Message: p.parseExpr()}
			if p.at(Comma) {
				p.advance()
				s.Field = s.Message
				s.Message = p.parseExpr()
			}
			p.expect(Semicolon)
			return s
		case "log":
			p.advance()
			s := &LogStmt{Pos: t.Pos, Message: p.parseExpr()}
			p.expect(Semicolon)
			return s
		case "login":
			p.advance()
			s := &LoginStmt{Pos: t.Pos, Key: p.parseExpr()}
			if t := p.tok(); t.Kind != Keyword || t.Word != "as" {
				p.unexpected("\"as\" and the name of the person: login $user.Id as $user.Name;")
			}
			p.advance()
			s.Name = p.parseExpr()
			p.expect(Semicolon)
			return s
		case "logout":
			p.advance()
			p.expect(Semicolon)
			return &LogoutStmt{Pos: t.Pos}
		case "close":
			p.advance()
			s := &CloseStmt{Pos: t.Pos}
			if !p.at(Semicolon) && !p.at(RBrace) {
				s.Value = p.parseExpr()
			}
			p.expect(Semicolon)
			return s
		case "fill":
			p.advance()
			s := &FillStmt{Pos: t.Pos}
			if p.atWord("matching") {
				p.advance()
				s.Matching = true
			}
			s.Target = p.parseExpr()
			if !p.atWord("from") {
				p.unexpected("\"from\"")
			}
			p.advance()
			s.Source = p.parseExpr()
			p.expect(Semicolon)
			return s
		case "new":
			if p.peekTok(1).Kind != Semicolon {
				break
			}
			fallthrough
		case "save", "delete", "cancel", "first", "prior", "next", "last":
			p.advance()
			p.expect(Semicolon)
			return &ActionStmt{Pos: t.Pos, Action: t.Word}
		}
	}

	if p.atMessage() {
		return p.parseMessage()
	}

	x := p.parseExpr()
	if p.at(Assign) {
		p.advance()
		s := &AssignStmt{Pos: t.Pos, Target: x, Value: p.parseExpr()}
		switch x.(type) {
		case *VarRef, *FormRef, *MemberExpr, *IndexExpr:
		default:
			p.report(t.Pos, ErrBadTarget, "only a variable, a field or a property can be given a value")
		}
		p.expect(Semicolon)
		return s
	}
	switch n := x.(type) {
	case *NewExpr:
		if n.Body != nil && !p.at(Semicolon) {
			return &ExprStmt{Pos: t.Pos, X: x} // po bloku średnik jest zbędny
		}
	case *OpenExpr:
		if n.Body != nil && !p.at(Semicolon) {
			return &ExprStmt{Pos: t.Pos, X: x}
		}
	case *CallExpr, *SQLExpr:
	default:
		p.report(t.Pos, ErrNotStatement, "this value is not used; a command is an assignment, a call, open, new or sql( … )")
	}
	p.expect(Semicolon)
	return &ExprStmt{Pos: t.Pos, X: x}
}

// parseCond czyta warunek przed klamrą. Samo = w tym miejscu to zwykle pomylone ==.
func (p *parser) parseCond() Expr {
	x := p.parseExpr()
	if p.at(Assign) {
		p.fail(p.tok().Pos, ErrUnexpected, "expected \"{\", found \"=\"; a comparison is written ==")
	}
	return x
}

func (p *parser) parseIf() Stmt {
	p.enter()
	defer p.leave()
	s := &IfStmt{Pos: p.advance().Pos}
	s.Cond = p.parseCond()
	s.Then = p.parseBlock()
	if p.atKw("else") {
		p.advance()
		if p.atKw("if") {
			s.Else = p.parseIf()
		} else {
			s.Else = p.parseBlock()
		}
	}
	return s
}

// ---------------------------------------------------------------- wyrażenia

// Pierwszeństwo, od najsłabszego: or, and, not, porównania, ??, + -, * /, minus jednoargumentowy.

func (p *parser) parseExpr() Expr { return p.parseBinary(0) }

var levels = [][]Kind{
	{}, // or
	{}, // and
	{Eq, NotEq, Less, LessEq, Greater, GreaterEq}, // porównania
	{Coalesce},
	{Plus, Minus},
	{Star, Slash},
}

func (p *parser) parseBinary(level int) Expr {
	if level == 2 && p.atKw("not") {
		p.enter()
		defer p.leave()
		t := p.advance()
		return &UnaryExpr{Pos: t.Pos, Op: "not", X: p.parseBinary(2)}
	}
	if level == len(levels) {
		return p.parseUnary()
	}
	x := p.parseBinary(level + 1)
	for n := 0; ; n++ {
		t := p.tok()
		op := ""
		switch {
		case level == 0 && p.atKw("or"), level == 1 && p.atKw("and"):
			op = t.Word
		default:
			for _, k := range levels[level] {
				if t.Kind == k {
					op = k.String()
				}
			}
		}
		if op == "" {
			return x
		}
		if n > maxChain {
			p.report(t.Pos, ErrTooDeep, "more than %d operations in one expression", maxChain)
			panic(stopParsing{})
		}
		p.advance()
		x = &BinaryExpr{Pos: t.Pos, Op: op, X: x, Y: p.parseBinary(level + 1)}
	}
}

func (p *parser) parseUnary() Expr {
	if p.at(Minus) {
		p.enter()
		defer p.leave()
		t := p.advance()
		return &UnaryExpr{Pos: t.Pos, Op: "-", X: p.parseUnary()}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() Expr {
	x := p.parsePrimary()
	for n := 0; ; n++ {
		if n > maxChain {
			p.report(p.tok().Pos, ErrTooDeep, "more than %d names in one chain", maxChain)
			panic(stopParsing{})
		}
		switch {
		case p.at(Dot) && p.peekTok(1).Kind == Star:
			return x // „.*” rozumie tylko pętla for; gdzie indziej kropka da błąd
		case p.at(Dot):
			p.advance()
			t := p.tok()
			m := &MemberExpr{X: x}
			switch t.Kind {
			case Ident, Keyword:
				p.advance()
				m.Name = Name{Text: t.Text, Pos: t.Pos}
			case String:
				// $row."Count": nazwa w cudzysłowie to zawsze kolumna (ADR 0001 pkt 131)
				if !QuotedName(t) {
					p.unexpected("a name after \".\"")
				}
				p.advance()
				m.Name = Name{Text: t.Text, Pos: t.Pos, Quoted: true}
			case Table:
				p.advance()
				m.Name, m.Origin = Name{Text: t.Text, Pos: t.Pos}, "@"
			case LBracket:
				m.Name, m.Origin = p.parseFormName(), "["
			default:
				p.unexpected("a name after \".\"")
			}
			x = m
		case p.at(LBracket) && !isLiteral(x):
			p.advance()
			x = &IndexExpr{X: x, Index: p.parseExpr()}
			p.expect(RBracket)
		default:
			return x
		}
	}
}

// isLiteral: liczby, napisu ani true/false/null nie da się indeksować, więc [ po nich zaczyna następną
// instrukcję (zwykle po zgubionym średniku).
func isLiteral(x Expr) bool {
	switch x.(type) {
	case *NumberLit, *StringLit, *BoolLit, *NullLit:
		return true
	}
	return false
}

func (p *parser) parseArgs() []Expr {
	p.expect(LParen)
	args := []Expr{}
	for !p.at(RParen) {
		args = append(args, p.parseExpr())
		if !p.at(Comma) {
			break
		}
		p.advance()
	}
	p.expect(RParen)
	return args
}

func (p *parser) parsePrimary() Expr {
	t := p.tok()
	switch t.Kind {
	case Int, Decimal:
		p.advance()
		return &NumberLit{Pos: t.Pos, Text: t.Text, Decimal: t.Kind == Decimal}
	case String:
		p.advance()
		return p.parseStringLit(t)
	case SQLString:
		p.fail(t.Pos, ErrSingleQuote, "outside sql( … ) a text is written in double quotes")
	case Var:
		p.advance()
		return &VarRef{Name: Name{Text: t.Text, Pos: t.Pos}}
	case LBracket:
		return &FormRef{Name: p.parseFormName()}
	case Table:
		p.advance()
		ref := &TableRef{Name: Name{Text: t.Text, Pos: t.Pos}}
		if p.at(LParen) {
			ref.Key = p.parseArgs()
		}
		return ref
	case LParen:
		p.enter()
		defer p.leave()
		p.advance()
		x := &ParenExpr{Pos: t.Pos, X: p.parseExpr()}
		p.expect(RParen)
		return x
	case Ident:
		if p.peekTok(1).Kind == LParen {
			p.advance()
			return &CallExpr{Name: Name{Text: t.Text, Pos: t.Pos}, Args: p.parseArgs()}
		}
		if p.peekTok(1).Kind == Dot && p.peekTok(2).Kind == Ident && p.peekTok(3).Kind == LParen {
			p.advance()
			p.advance()
			fn := p.advance()
			return &CallExpr{
				File: &Name{Text: t.Text, Pos: t.Pos},
				Name: Name{Text: fn.Text, Pos: fn.Pos},
				Args: p.parseArgs(),
			}
		}
		if t.Word == "user" && p.peekTok(1).Kind == Dot {
			// zalogowana osoba (pkt 150): user.id, user.name, user.isEmpty, user.isSet
			p.advance()
			p.advance()
			f := p.tok()
			switch {
			case f.Kind == Ident && (f.Word == "id" || f.Word == "name" || f.Word == "isempty" || f.Word == "isset"):
				p.advance()
				return &UserExpr{Pos: t.Pos, Field: Name{Text: f.Word, Pos: f.Pos}}
			}
			p.unexpected("id, name, isEmpty or isSet after user.")
		}
		p.fail(t.Pos, ErrBareName,
			"%q is not a value: a variable is $%s, a form control is [%s], a table is @%s", t.Text, t.Text, t.Text, t.Text)
	case Keyword:
		switch t.Word {
		case "true", "false":
			p.advance()
			return &BoolLit{Pos: t.Pos, Value: t.Word == "true"}
		case "null":
			p.advance()
			return &NullLit{Pos: t.Pos}
		case "sql":
			return p.parseSQL()
		case "open":
			p.advance()
			x := &OpenExpr{Pos: t.Pos, Window: p.parseFormName()}
			if p.at(LParen) {
				x.Args = p.parseArgs()
			}
			if p.atWord("readonly") {
				p.advance()
				x.Readonly = true
			}
			x.As, x.Body = p.parseWindowBlock("open", x.Window)
			return x
		case "new":
			p.advance()
			x := &NewExpr{Pos: t.Pos, Window: p.parseFormName()}
			x.As, x.Body = p.parseWindowBlock("new", x.Window)
			return x
		case "if":
			return p.parseCondExpr()
		case "ask":
			return p.parseAsk()
		}
	}
	p.unexpected("a value")
	return nil
}

// parseWindowBlock czyta „as $nazwa { … }” po open albo new: nazwę otwieranego okna i blok, który ustawia jego
// pola przed pokazaniem (ADR 0001 pkt 101 i 104). Nazwa bez bloku nie ma sensu, bo działa tylko w klamrach.
func (p *parser) parseWindowBlock(verb string, window Name) (*Name, *Block) {
	name := p.parseAs()
	if name == nil {
		return nil, nil
	}
	if !p.at(LBrace) {
		p.fail(p.tok().Pos, ErrAsNeedsBlock, "as $%s needs a block that sets the first values: %s [%s] as $%s { … }",
			name.Text, verb, window.Text, name.Text)
	}
	return name, p.parseBlock()
}

// parseAsk czyta pytanie: ask "…" i opcje w dowolnej kolejności, każda najwyżej raz (ADR 0001 pkt 146).
// Pytanie i teksty odpowiedzi są tekstami w cudzysłowie, bo stały tekst pytania jest kluczem zgody przy skip.
func (p *parser) parseAsk() Expr {
	x := &AskExpr{Pos: p.advance().Pos}
	text := p.quoted
	x.Kind = p.messageKind()
	x.Text = text("the question in double quotes")
	for {
		switch {
		case p.atWord("title") && x.Title == nil:
			p.advance()
			x.Title = text("the title in double quotes")
		case p.atKw("cancel") && p.peekTok(1).Kind == String && x.Cancel == nil:
			p.advance()
			x.Cancel = text("the text of the answer in double quotes")
		case p.atWord("answers") && x.Answers.Text == "":
			p.advance()
			if !p.atWord("yesno") && !p.atWord("okcancel") && !p.atWord("yesnocancel") {
				p.unexpected("yesno, okcancel or yesnocancel")
			}
			t := p.advance()
			x.Answers = Name{Text: t.Word, Pos: t.Pos}
		case p.atWord("yes") && x.Yes == nil:
			p.advance()
			x.Yes = text("the text of the answer in double quotes")
		case p.atWord("no") && x.No == nil:
			p.advance()
			x.No = text("the text of the answer in double quotes")
		case p.atWord("skip") && !x.Skip:
			p.advance()
			x.Skip = true
		default:
			if x.Cancel != nil && x.Answers.Text != "" && x.Answers.Text != "yesnocancel" {
				p.report(x.Answers.Pos, ErrUnexpected,
					"answers %s has two buttons, and cancel \"…\" names the third; write answers yesnocancel, or name the second button with no \"…\"", x.Answers.Text)
			}
			return x
		}
	}
}

// quoted czyta tekst w cudzysłowie, którego wymaga pytanie albo komunikat.
func (p *parser) quoted(want string) *StringLit {
	if !p.at(String) {
		p.unexpected(want)
	}
	return p.parseStringLit(p.advance())
}

// messageKind czyta rodzaj okna, jeśli stoi przed tekstem: info, warning, error albo question.
func (p *parser) messageKind() Name {
	t := p.tok()
	if t.Kind != Ident || p.peekTok(1).Kind != String {
		return Name{}
	}
	for _, k := range MessageKinds {
		if t.Word == k {
			p.advance()
			return Name{Text: k, Pos: t.Pos}
		}
	}
	return Name{}
}

// atMessage: słowo message zaczyna instrukcję tylko wtedy, gdy po nim stoi tekst albo rodzaj i tekst; poza
// tym jest zwykłą nazwą, więc funkcja może się tak nazywać.
func (p *parser) atMessage() bool {
	if !p.atWord("message") {
		return false
	}
	next := p.peekTok(1)
	return next.Kind == String || next.Kind == Ident && p.peekTok(2).Kind == String
}

// parseMessage czyta komunikat: message "…" i opcje w dowolnej kolejności, każda najwyżej raz (pkt 162).
func (p *parser) parseMessage() Stmt {
	s := &MessageStmt{Pos: p.advance().Pos}
	s.Kind = p.messageKind()
	s.Text = p.quoted("the message in double quotes, or info, warning, error or question before it")
	for {
		switch {
		case p.atWord("title") && s.Title == nil:
			p.advance()
			s.Title = p.quoted("the title in double quotes")
		case p.atWord("ok") && s.OK == nil:
			p.advance()
			s.OK = p.quoted("the text of the button in double quotes")
		case p.atWord("skip") && !s.Skip:
			p.advance()
			s.Skip = true
		default:
			p.expect(Semicolon)
			return s
		}
	}
}

func (p *parser) parseCondExpr() Expr {
	p.enter()
	defer p.leave()
	x := &CondExpr{Pos: p.advance().Pos}
	x.Cond = p.parseCond()
	p.expect(LBrace)
	x.Then = p.parseExpr()
	p.expect(RBrace)
	if !p.atKw("else") {
		p.fail(p.tok().Pos, ErrElseRequired, "a conditional expression needs else: if … { … } else { … }")
	}
	p.advance()
	if p.atKw("if") {
		x.Else = p.parseCondExpr()
		return x
	}
	p.expect(LBrace)
	x.Else = p.parseExpr()
	p.expect(RBrace)
	return x
}

// parseSQL zbiera zawartość sql( … ) bez jej rozumienia: tekst, tokeny i wartości ze skryptu. Sprawdza tylko
// nawiasy i pierwsze słowo; resztę czyta osobny etap.
func (p *parser) parseSQL() *SQLExpr {
	kw := p.advance()
	x := &SQLExpr{Pos: kw.Pos}
	open := p.expect(LParen)
	depth := 1
	for depth > 0 {
		t := p.tok()
		switch t.Kind {
		case EOF, Semicolon, LBrace, RBrace:
			p.fail(kw.Pos, ErrUnterminated, "the sql( … ) that starts here has no closing parenthesis")
		case LParen:
			depth++
		case RParen:
			depth--
			if depth == 0 {
				x.Text = strings.TrimSpace(p.full[open.End:t.Pos.Offset])
				p.advance()
				continue
			}
		case Var:
			x.Refs = append(x.Refs, SQLRef{Name: Name{Text: t.Text, Pos: t.Pos}})
		case LBracket:
			name, end := p.peekTok(1), p.peekTok(2)
			if (name.Kind == Ident || name.Kind == Keyword) && end.Kind == RBracket {
				x.Refs = append(x.Refs, SQLRef{Name: Name{Text: name.Text, Pos: name.Pos}, Form: true})
			}
		}
		x.Tokens = append(x.Tokens, t)
		p.advance()
	}
	p.parseQuery(x, kw.Pos)
	return x
}

// parseStringLit rozkłada napis na znaki dosłowne i wstawki { … }. Wstawkę czyta osobny parser na wycinku
// tekstu, z miejscem przeliczonym na miejsce w pliku.
func (p *parser) parseStringLit(t Token) *StringLit {
	lit := &StringLit{Pos: t.Pos}
	raw := t.Text
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			lit.Parts = append(lit.Parts, StringPart{Text: text.String()})
			text.Reset()
		}
	}
	for i := 0; i < len(raw); {
		c := raw[i]
		switch {
		case c == '\\' && i+1 < len(raw):
			switch raw[i+1] {
			case 'n':
				text.WriteByte('\n')
			case 't':
				text.WriteByte('\t')
			default:
				_, size := utf8.DecodeRuneInString(raw[i+1:])
				text.WriteString(raw[i+1 : i+1+size])
				i += size - 1
			}
			i += 2
		case c == '{':
			end := interpolationEnd(raw, i+1)
			if end < 0 {
				text.WriteString(raw[i:])
				i = len(raw)
				break
			}
			flush()
			inner := raw[i+1 : end]
			start := Pos{
				Line:   t.Pos.Line,
				Col:    t.Pos.Col + 1 + utf8.RuneCountInString(raw[:i+1]),
				Offset: t.Pos.Offset + 1 + i + 1,
			}
			lit.Parts = append(lit.Parts, StringPart{Expr: p.parseInterpolation(inner, start)})
			i = end + 1
		default:
			text.WriteByte(c)
			i++
		}
	}
	flush()
	return lit
}

// interpolationEnd zwraca miejsce klamry zamykającej wstawkę, która zaczyna się w raw[from:], albo -1.
func interpolationEnd(raw string, from int) int {
	depth := 1
	inString := false
	for i := from; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == '\\' && inString:
			i++
		case c == '"':
			inString = !inString
		case inString:
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func (p *parser) parseInterpolation(src string, start Pos) Expr {
	p.enter()
	defer p.leave()
	sub := &parser{toks: newLexer(src, start, p.errs).all(), errs: p.errs, full: p.full, depth: p.depth, code: ErrUnexpected}
	if sub.at(EOF) {
		p.fail(start, ErrUnexpected, "expected a value between { and }")
	}
	x := sub.parseExpr()
	if !sub.at(EOF) {
		sub.unexpected("\"}\"")
	}
	return x
}

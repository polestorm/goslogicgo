package syntax

import (
	"unicode"
	"unicode/utf8"
)

// lexer splits a text into tokens. It works on a whole file or on a part of it (an insertion in a text); base then
// gives the place of the part in the file, so that errors point to the right line and column.
type lexer struct {
	src  string
	off  int // the current offset in src
	line int
	col  int
	base int // the offset of the part in the file
	errs *errorList

	sqlComments bool // "-- to the end of the line" is a comment (a schema file)
	// In sql( … ) "--" is reported as an error (point 25): sqlDepth is the depth of parentheses of the query (0 outside
	// it), sqlWord says that the previous token is the word sql.
	sqlDepth int
	sqlWord  bool
	badUTF8  bool // a byte outside UTF-8 has already been reported
}

func newLexer(src string, start Pos, errs *errorList) *lexer {
	return &lexer{src: src, line: start.Line, col: start.Col, base: start.Offset, errs: errs}
}

func (l *lexer) pos() Pos { return Pos{Line: l.line, Col: l.col, Offset: l.base + l.off} }

// peek returns the character at the current place, or -1 at the end.
func (l *lexer) peek() rune {
	if l.off >= len(l.src) {
		return -1
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.off:])
	return r
}

func (l *lexer) peekAt(n int) byte {
	if l.off+n >= len(l.src) {
		return 0
	}
	return l.src[l.off+n]
}

// next moves by one character and keeps the numbers of the line and the column.
func (l *lexer) next() rune {
	if l.off >= len(l.src) {
		return -1
	}
	r, size := utf8.DecodeRuneInString(l.src[l.off:])
	if r == utf8.RuneError && size == 1 && !l.badUTF8 {
		// a byte that is not a UTF-8 character, also in a text and in a comment; one report for a file. A correctly
		// written character U+FFFD has three bytes and does not get here.
		l.badUTF8 = true
		l.errs.add(l.pos(), ErrBadChar, "the file is not valid UTF-8 here")
	}
	l.off += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func isIdentStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }
func isIdentPart(r rune) bool  { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
func isDigit(r rune) bool      { return r >= '0' && r <= '9' }

// all returns all tokens of the part, ending with an EOF token. Characters that start no token are not in the result:
// the error is reported once, and the parser reads on as if they were not there.
func (l *lexer) all() []Token {
	var toks []Token
	for {
		t, ok := l.scan()
		if ok {
			toks = append(toks, t)
			l.track(t)
		}
		if t.Kind == EOF && ok {
			return toks
		}
	}
}

// track keeps whether the lexer is in sql( … ). A semicolon and a brace end the query also without the parenthesis, as
// in the parser, so that an unclosed query does not change how the rest of the file is read.
func (l *lexer) track(t Token) {
	word := l.sqlWord
	l.sqlWord = l.sqlDepth == 0 && t.Kind == Keyword && t.Word == "sql"
	switch t.Kind {
	case LParen:
		if l.sqlDepth > 0 || word {
			l.sqlDepth++
		}
	case RParen:
		if l.sqlDepth > 0 {
			l.sqlDepth--
		}
	case Semicolon, LBrace, RBrace:
		l.sqlDepth = 0
	}
}

// skipSpace skips spaces and comments. A BOM at the start of the file is a space too.
func (l *lexer) skipSpace() {
	for {
		r := l.peek()
		switch {
		case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\uFEFF':
			l.next()
		case l.sqlDepth > 0 && !l.sqlComments && r == '-' && l.peekAt(1) == '-':
			// an SQL comment in a query is a mistake (point 25); without the report it would subtract a negative
			// number. The rest of the line is dropped, so that the text of the comment does not give more errors.
			l.errs.add(l.pos(), ErrSQLComment, "-- does not start a comment in sql( … ): write // for a comment, or - - with a space to subtract a negative number")
			for r := l.peek(); r != '\n' && r != -1; r = l.peek() {
				l.next()
			}
		case r == '/' && l.peekAt(1) == '/', l.sqlComments && r == '-' && l.peekAt(1) == '-':
			for r := l.peek(); r != '\n' && r != -1; r = l.peek() {
				l.next()
			}
		case r == '/' && l.peekAt(1) == '*':
			start := l.pos()
			l.next()
			l.next()
			closed := false
			for l.peek() != -1 {
				if l.peek() == '*' && l.peekAt(1) == '/' {
					l.next()
					l.next()
					closed = true
					break
				}
				l.next()
			}
			if !closed {
				l.errs.add(start, ErrUnterminated, "the comment that starts here has no closing */")
			}
		default:
			return
		}
	}
}

// scan reads one token. The second result is false when the character at this place gave no token.
func (l *lexer) scan() (Token, bool) {
	l.skipSpace()
	start := l.pos()
	begin := l.off
	tok := func(k Kind) (Token, bool) {
		return Token{Kind: k, Text: l.src[begin:l.off], Pos: start, End: l.base + l.off}, true
	}
	r := l.peek()
	switch {
	case r == -1:
		return tok(EOF)
	case isIdentStart(r):
		for isIdentPart(l.peek()) {
			l.next()
		}
		t, _ := tok(Ident)
		t.Word = lower(t.Text)
		if keywords[t.Word] {
			t.Kind = Keyword
		}
		return t, true
	case isDigit(r):
		for isDigit(l.peek()) {
			l.next()
		}
		kind := Int
		if l.peek() == '.' && isDigit(rune(l.peekAt(1))) {
			kind = Decimal
			l.next()
			for isDigit(l.peek()) {
				l.next()
			}
		}
		return tok(kind)
	case r == '$' || r == '@':
		l.next()
		if !isIdentStart(l.peek()) {
			l.errs.add(start, ErrBadChar, "%q must be followed by a name", string(r))
			return Token{}, false
		}
		for isIdentPart(l.peek()) {
			l.next()
		}
		kind := Var
		if r == '@' {
			kind = Table
		}
		return Token{Kind: kind, Text: l.src[begin+1 : l.off], Pos: start, End: l.base + l.off}, true
	case r == '"':
		return l.scanString(start)
	case r == '\'':
		return l.scanSQLString(start)
	}
	l.next()
	two := func(second byte, long, short Kind) (Token, bool) {
		if l.off < len(l.src) && l.src[l.off] == second {
			l.next()
			return tok(long)
		}
		return tok(short)
	}
	switch r {
	case '(':
		return tok(LParen)
	case ')':
		return tok(RParen)
	case '{':
		return tok(LBrace)
	case '}':
		return tok(RBrace)
	case '[':
		return tok(LBracket)
	case ']':
		return tok(RBracket)
	case ',':
		return tok(Comma)
	case ';':
		return tok(Semicolon)
	case ':':
		return tok(Colon)
	case '.':
		return tok(Dot)
	case '+':
		return tok(Plus)
	case '-':
		return tok(Minus)
	case '*':
		return tok(Star)
	case '/':
		return tok(Slash)
	case '=':
		return two('=', Eq, Assign)
	case '>':
		return two('=', GreaterEq, Greater)
	case '<':
		if l.off < len(l.src) && l.src[l.off] == '>' {
			l.next()
			return tok(SQLNotEq)
		}
		return two('=', LessEq, Less)
	case '!':
		if l.off < len(l.src) && l.src[l.off] == '=' {
			l.next()
			return tok(NotEq)
		}
	case '?':
		if l.off < len(l.src) && l.src[l.off] == '?' {
			l.next()
			return tok(Coalesce)
		}
	case '|':
		if l.off < len(l.src) && l.src[l.off] == '|' {
			l.next()
			return tok(Concat)
		}
	}
	if size := len(l.src[begin:l.off]); r == utf8.RuneError && size == 1 {
		return Token{}, false // next has already reported it
	}
	l.errs.add(start, ErrBadChar, "unexpected character %q", string(r))
	return Token{}, false
}

// scanString reads a text in double quotes. A text ends on the same line. An insertion { … } may hold its own texts and
// braces, so they are taken into account when the end of the text is looked for.
func (l *lexer) scanString(start Pos) (Token, bool) {
	l.next() // the opening quote
	begin := l.off
	ok := l.skipStringBody()
	text := l.src[begin:l.off]
	if ok {
		l.next() // the closing quote
	} else {
		l.errs.add(start, ErrUnterminated, "the text that starts here has no closing quote in this line")
	}
	return Token{Kind: String, Text: text, Pos: start, End: l.base + l.off}, true
}

// skipStringBody stops at the closing quote and returns true, or at the end of the line and returns false.
func (l *lexer) skipStringBody() bool {
	for {
		switch l.peek() {
		case -1, '\n':
			return false
		case '"':
			return true
		case '\\':
			l.next()
			if r := l.peek(); r != -1 && r != '\n' {
				l.next()
			}
		case '{':
			l.next()
			if !l.skipInterpolation() {
				return false
			}
		default:
			l.next()
		}
	}
}

// skipInterpolation skips an insertion after its opening brace, together with the closing brace.
func (l *lexer) skipInterpolation() bool {
	depth := 1
	for {
		switch l.peek() {
		case -1, '\n':
			return false
		case '{':
			depth++
			l.next()
		case '}':
			depth--
			l.next()
			if depth == 0 {
				return true
			}
		case '"':
			l.next()
			if !l.skipStringBody() {
				return false
			}
			l.next()
		default:
			l.next()
		}
	}
}

// scanSQLString reads an SQL text in single quotes; a single quote inside is written twice.
func (l *lexer) scanSQLString(start Pos) (Token, bool) {
	l.next()
	begin := l.off
	for {
		switch l.peek() {
		case -1, '\n':
			l.errs.add(start, ErrUnterminated, "the text that starts here has no closing quote in this line")
			return Token{Kind: SQLString, Text: l.src[begin:l.off], Pos: start, End: l.base + l.off}, true
		case '\'':
			if l.peekAt(1) == '\'' {
				l.next()
				l.next()
				continue
			}
			text := l.src[begin:l.off]
			l.next()
			return Token{Kind: SQLString, Text: text, Pos: start, End: l.base + l.off}, true
		default:
			l.next()
		}
	}
}

// Tokens splits a text into tokens, ending with an EOF token. It is the reader the schema file shares with
// slogic source files. With sqlComments, "--" starts a comment that runs to the end of the line.
func Tokens(src []byte, sqlComments bool, maxErrors int) ([]Token, []*Error) {
	if maxErrors <= 0 {
		maxErrors = DefaultMaxErrors
	}
	errs := &errorList{max: maxErrors}
	l := newLexer(string(src), Pos{Line: 1, Col: 1}, errs)
	l.sqlComments = sqlComments
	toks := l.all()
	return toks, errs.errs
}

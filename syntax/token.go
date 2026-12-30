package syntax

import "slices"

import "strings"

// Kind is the kind of a token.
type Kind int

// Token kinds.
const (
	EOF       Kind = iota
	Ident          // gross, Products, select
	Keyword        // let, if, form …; the word is in Token.Text, lower-cased in Token.Word
	Var            // $total; Token.Text is the name without $
	Table          // @Orders; Token.Text is the name without @
	Int            // 12
	Decimal        // 0.50
	String         // "text {$x}"; Token.Text is the raw text between the quotes
	SQLString      // 'text'; Token.Text is the raw text between the quotes
	LParen         // (
	RParen         // )
	LBrace         // {
	RBrace         // }
	LBracket       // [
	RBracket       // ]
	Comma          // ,
	Semicolon      // ;
	Colon          // :
	Dot            // .
	Assign         // =
	Eq             // ==
	NotEq          // !=
	Less           // <
	LessEq         // <=
	Greater        // >
	GreaterEq      // >=
	SQLNotEq       // <>
	Plus           // +
	Minus          // -
	Star           // *
	Slash          // /
	Coalesce       // ??
	Concat         // ||
)

var kindNames = [...]string{
	EOF: "end of file", Ident: "name", Keyword: "keyword", Var: "variable", Table: "table name", Int: "number",
	Decimal: "number", String: "text", SQLString: "text in single quotes", LParen: "(", RParen: ")", LBrace: "{",
	RBrace: "}", LBracket: "[", RBracket: "]", Comma: ",", Semicolon: ";", Colon: ":", Dot: ".", Assign: "=",
	Eq: "==", NotEq: "!=", Less: "<", LessEq: "<=", Greater: ">", GreaterEq: ">=", SQLNotEq: "<>", Plus: "+",
	Minus: "-", Star: "*", Slash: "/", Coalesce: "??", Concat: "||",
}

// String returns a short English name of the kind, as used in messages.
func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "token"
}

// Token is one token of a source file.
type Token struct {
	Kind Kind
	Text string // the text of the token; for Var, Table, String and SQLString without the marks around it
	Word string // for Ident and Keyword: Text in lower case
	Pos  Pos
	End  int // byte offset just after the token
}

// keywords are the reserved words: they cannot be the name of a function. The case of letters does not matter (ADR 0001
// point 67). Words that have a meaning in one place only (from, matching, readonly, database, schema, start, by, of)
// are ordinary names, and the parser recognises them by their text.
var keywords = map[string]bool{
	"let": true, "if": true, "else": true, "for": true, "in": true, "while": true, "return": true, "fail": true,
	"function": true, "form": true, "detail": true, "grid": true, "rules": true, "on": true, "before": true,
	"after": true, "open": true, "close": true, "fill": true, "and": true, "or": true, "not": true, "null": true,
	"true": true, "false": true, "sql": true, "as": true, "ask": true, "login": true, "logout": true, "log": true,
	// actions on data (ADR 0001 point 36)
	"save": true, "delete": true, "new": true, "cancel": true, "first": true, "prior": true, "next": true,
	"last": true,
}

// Keywords returns the reserved words of the language in alphabetical order. Tools that colour or complete
// source code read the list from here and keep no copy of their own.
func Keywords() []string {
	out := make([]string, 0, len(keywords))
	for word := range keywords {
		out = append(out, word)
	}
	slices.Sort(out)
	return out
}

// Actions lists the data actions of the language in their fixed order.
var Actions = []string{"save", "delete", "new", "cancel", "first", "prior", "next", "last"}

// Types lists the type names of the language.
var Types = []string{"text", "int", "decimal", "bool", "date", "datetime", "file"}

// castTypes are the types that cast converts a value to in a query: the database does not know file.
var castTypes = Types[:len(Types)-1]

func isAction(word string) bool {
	for _, a := range Actions {
		if a == word {
			return true
		}
	}
	return false
}

func isType(word string) bool { return slices.Contains(Types, word) }

// describe returns the description of a token for a message.
func (t Token) describe() string {
	switch t.Kind {
	case EOF:
		return "the end of the file"
	case Ident, Keyword:
		return "\"" + t.Text + "\""
	case Var:
		return "\"$" + t.Text + "\""
	case Table:
		return "\"@" + t.Text + "\""
	case Int, Decimal:
		return t.Text
	case String:
		return "a text"
	case SQLString:
		return "a text in single quotes"
	}
	return "\"" + t.Kind.String() + "\""
}

func lower(s string) string { return strings.ToLower(s) }

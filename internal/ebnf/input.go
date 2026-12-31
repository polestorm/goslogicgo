package ebnf

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token is a token of the text as the grammar sees it.
type Token struct {
	Lit     string   // the text a literal of the grammar is compared with: a word in lower case or a sign
	Classes []string // the rules of the chapter "Tokens" that describe it: Word, Name, Integer …
}

// ClassNames are the rules that stand for one token.
var ClassNames = []string{"Word", "Name", "Variable", "TableName", "QuotedName", "Integer", "Decimal", "Text", "QueryText"}

func isClass(rule string) bool {
	for _, c := range ClassNames {
		if c == rule {
			return true
		}
	}
	return false
}

type tokenInput struct {
	toks    []Token
	fitting func(rule string, from, to int) bool
}

func (in *tokenInput) lit(text string, at int) int {
	if at < len(in.toks) && in.toks[at].Lit != "" && in.toks[at].Lit == strings.ToLower(text) {
		return at + 1
	}
	return -1
}

func (in *tokenInput) special(string, int) int { return -1 }

func (in *tokenInput) ref(rule string, at int) (int, bool) {
	if !isClass(rule) {
		return -1, false
	}
	if at < len(in.toks) {
		for _, c := range in.toks[at].Classes {
			if c == rule {
				return at + 1, true
			}
		}
	}
	return -1, true
}

func (in *tokenInput) allowed(rule string, from, to int) bool {
	return in.fitting == nil || in.fitting(rule, from, to)
}

// Accepts: the rule describes all the tokens. What the notation cannot say about a rule, fitting says; it may be nil.
func (g *Grammar) Accepts(rule string, toks []Token, fitting func(rule string, from, to int) bool) bool {
	return newMatcher(g, &tokenInput{toks, fitting}).whole(rule, len(toks))
}

// charInput gives the recogniser the characters of one token.
type charInput struct {
	src        string
	expression func(string) bool
}

func (in *charInput) lit(text string, at int) int {
	end := at + len(text)
	if end <= len(in.src) && strings.EqualFold(in.src[at:end], text) {
		return end
	}
	return -1
}

const beforeClosing = "any characters before the closing mark"

func (in *charInput) special(text string, at int) int {
	if text == beforeClosing {
		if n := strings.Index(in.src[at:], "*/"); n >= 0 {
			return at + n
		}
		return -1
	}
	r, size := utf8.DecodeRuneInString(in.src[at:])
	if size > 0 && specials[text](r) {
		return at + size
	}
	return -1
}

var specials = map[string]func(rune) bool{
	"any Unicode letter":                          unicode.IsLetter,
	"any other Unicode decimal digit":             func(r rune) bool { return unicode.IsDigit(r) && r > '9' },
	"any character except a line break":           func(r rune) bool { return r != '\n' },
	`any character except " \ { and a line break`: func(r rune) bool { return !strings.ContainsRune("\"\\{\n", r) },
	`any character except ' and a line break`:     func(r rune) bool { return r != '\'' && r != '\n' },
}

// KnowsSpecial: the package can recognise the special sequence.
func KnowsSpecial(text string) bool { return text == beforeClosing || specials[text] != nil }

// ref: an insertion in a text holds tokens again. It ends at the first brace before which there is a whole expression.
func (in *charInput) ref(rule string, at int) (int, bool) {
	if rule != "Expression" {
		return -1, false
	}
	for end := at; end < len(in.src); end++ {
		if in.src[end] == '}' && in.expression != nil && in.expression(in.src[at:end]) {
			return end, true
		}
	}
	return -1, true
}

func (in *charInput) allowed(string, int, int) bool { return true }

// AcceptsChars: the rule describes the characters of src, which is one token. expression says whether an insertion holds a value.
func (g *Grammar) AcceptsChars(rule, src string, expression func(string) bool) bool {
	return newMatcher(g, &charInput{src, expression}).whole(rule, len(src))
}

// StringsIn returns the strings of a Go file. In the tests of slogic many of them are pieces of programs, right and wrong.
func StringsIn(src []byte) []string {
	file, err := parser.ParseFile(token.NewFileSet(), "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	var out []string
	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if text, err := strconv.Unquote(lit.Value); err == nil && len(text) > 3 && len(text) < 20000 {
				out = append(out, text)
			}
		}
		return true
	})
	return out
}

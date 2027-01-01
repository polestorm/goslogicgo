package syntax

import (
	"flag"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/internal/ebnf"
)

const grammarFile = "../docs/grammar.ebnf"

// grammarOf compares slogic files with the grammar.
type grammarOf struct {
	*ebnf.Grammar
	// insertions remembers which pieces of the text are an expression. Without it texts inside insertions inside texts are read again for
	// every brace, and the time doubles with every level.
	insertions map[string]bool
}

// tokenRules are the rules of the grammar that stand for a kind of token.
var tokenRules = map[Kind]string{Var: "Variable", Table: "TableName", Int: "Integer", Decimal: "Decimal", SQLString: "QueryText"}

// tokens turns the tokens of the lexer into those of the grammar; ok is false after an error of the lexer.
func (g grammarOf) tokens(src string) (out []ebnf.Token, ok bool) {
	toks, errs := Tokens([]byte(src), false, 1)
	if len(errs) > 0 {
		return nil, false
	}
	for _, t := range toks[:len(toks)-1] {
		var e ebnf.Token
		switch {
		case t.Kind == Ident:
			e = ebnf.Token{Lit: t.Word, Classes: []string{"Word", "Name"}}
		case t.Kind == Keyword:
			e = ebnf.Token{Lit: t.Word, Classes: []string{"Word"}}
		case t.Kind == String:
			for _, rule := range []string{"Text", "QuotedName"} {
				if g.token(rule, src[t.Pos.Offset:t.End]) {
					e.Classes = append(e.Classes, rule)
				}
			}
		case tokenRules[t.Kind] != "":
			e.Classes = []string{tokenRules[t.Kind]}
		default:
			e.Lit = t.Kind.String()
		}
		out = append(out, e)
	}
	return out, true
}

func (g grammarOf) lex(src string) []ebnf.Token { toks, _ := g.tokens(src); return toks }

// token: the characters are one token of the given rule.
func (g grammarOf) token(rule, src string) bool {
	return g.AcceptsChars(rule, src, func(inner string) bool {
		ok, known := g.insertions[inner]
		if !known {
			ok = g.accepts("Expression", inner)
			g.insertions[inner] = ok
		}
		return ok
	})
}

// accepts: the rule describes the whole text, read as tokens.
func (g grammarOf) accepts(rule, src string) bool {
	toks, ok := g.tokens(src)
	return ok && g.Accepts(rule, toks, func(rule string, from, to int) bool { return fitting(toks, rule, from, to) })
}

// fitting says what the notation cannot. The options of a message and of a question stand once each; the grammar could say it only by
// writing out every order. And "as" after open or new without a block belongs to the window: login open [W] as $x wants a block.
func fitting(toks []ebnf.Token, rule string, from, to int) bool {
	switch rule {
	case "Operand":
		first := toks[from].Lit
		return first != "open" && first != "new" || to == len(toks) || toks[to].Lit != "as"
	case "MessageOptions", "AskOptions":
		seen := map[string]bool{}
		for _, t := range toks[from:to] {
			if t.Lit != "" && seen[t.Lit] {
				return false
			}
			seen[t.Lit] = true
		}
		return !seen["cancel"] || !seen["yesno"] && !seen["okcancel"]
	}
	return true
}

// beyondGrammar are the errors of the parser about texts that the grammar describes; the chapters of the grammar name each of them.
var beyondGrammar = map[string]string{
	ErrOutsideLoop: "break and continue outside a loop",
	ErrBadTarget:   "an assignment to a value that is not a place",
	ErrTooDeep:     "the limit of nesting",
}

// compare checks that the grammar and the parser give the same answer about a file, and returns that answer.
func compare(t *testing.T, g grammarOf, src string) bool {
	t.Helper()
	_, errs := Parse([]byte(src), Options{MaxErrors: 1000})
	clear(g.insertions)
	accepted := g.accepts("File", src)
	for _, e := range errs {
		if (e.Code == ErrBadTarget || e.Code == ErrTooDeep) && !accepted {
			return false // the grammar sees some of the wrong targets too, and past the limit the parser does not see what is wrong in the rest
		}
		if beyondGrammar[e.Code] != "" {
			continue
		}
		if accepted {
			t.Errorf("the grammar describes this text, and the parser refuses it: %v\n%s", e, src)
		}
		return false
	}
	if !accepted {
		t.Errorf("the parser reads the notation of this text, and the grammar does not describe it: %v\n%s", errs, src)
	}
	return accepted
}

func mustGrammar(t testing.TB) grammarOf {
	t.Helper()
	src, err := os.ReadFile(grammarFile)
	if err != nil {
		t.Fatal(err)
	}
	g, err := ebnf.Parse(string(src))
	if err != nil {
		t.Fatalf("%s: %v", grammarFile, err)
	}
	return grammarOf{g, map[string]bool{}}
}

func exampleSources(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../examples/*/*.slogic")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	var out []string
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(src))
	}
	return out
}

// textsInTests returns every string of the tests of slogic and every block of code of the specification. Most of the right ones and
// many of the wrong ones are pieces of programs, also of notations that no example uses.
func textsInTests(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, dir := range []string{".", "../check", "../run", "../sformbind"} {
		files, err := filepath.Glob(dir + "/*_test.go")
		if err != nil || len(files) == 0 {
			t.Fatalf("no tests found in %s: %v", dir, err)
		}
		for _, name := range files {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, ebnf.StringsIn(src)...)
		}
	}
	spec, err := os.ReadFile("../docs/spec.md")
	if err != nil {
		t.Fatal(err)
	}
	for i, part := range strings.Split(string(spec), "```") {
		if _, code, ok := strings.Cut(part, "\n"); ok && i%2 == 1 {
			out = append(out, code)
		}
	}
	return out
}

// around puts a piece of a program where it may belong.
func around(piece string) []string {
	return []string{piece, "form [W];\n" + piece, "form [W];\non click in [B] {\n" + piece + "\n}",
		"form [W];\non click in [B] {\n$x = " + piece + ";\n}", "function f() { sql(" + piece + "); }"}
}

// TestGrammarTexts: the grammar and the parser give the same answer about every text of the other tests.
// REQ: SYN-013
func TestGrammarTexts(t *testing.T) {
	g := mustGrammar(t)
	texts, good := textsInTests(t), 0
	for _, piece := range texts {
		for _, src := range around(piece) {
			if compare(t, g, src) {
				good++
			}
		}
	}
	t.Logf("%d texts, %d good programs", len(texts), good)
	if good < 500 {
		t.Error("too few good programs to check anything")
	}
}

// TestGrammarLists: every rule is defined and used, and the lists of words are the lists of the parser.
// REQ: SYN-013
func TestGrammarLists(t *testing.T) {
	g := mustGrammar(t)
	used := map[string]bool{"File": true, "SchemaFile": true, "SchemaComment": true}
	for name, rule := range g.Rules {
		rule.Walk(func(n *ebnf.Node) {
			switch {
			case n.Kind == ebnf.Ref && g.Rules[n.Text] == nil:
				t.Errorf("%s uses %s, which is not defined", name, n.Text)
			case n.Kind == ebnf.Ref:
				used[n.Text] = true
			case n.Kind == ebnf.Special && !ebnf.KnowsSpecial(n.Text):
				t.Errorf("%s: the test does not know ? %s ?", name, n.Text)
			}
		})
	}
	for name := range g.Rules {
		if !used[name] {
			t.Errorf("no rule uses %s", name)
		}
	}
	var reserved, functions, inGrammar []string
	for w := range sqlReserved {
		reserved = append(reserved, w)
	}
	for f := range SQLFunctions {
		functions = append(functions, f)
	}
	for _, rule := range []string{"Now", "Aggregate", "OneValue", "Round", "TwoValues", "ThreeValues", "Coalesce", "Substring"} {
		for _, w := range g.Literals(rule) {
			if w = strings.ToLower(w); isIdentStart(rune(w[0])) && !sqlReserved[w] && w != "for" {
				inGrammar = append(inGrammar, w)
			}
		}
	}
	for _, c := range []struct {
		what      string
		got, want []string
	}{
		{"Keyword", g.Literals("Keyword"), Keywords()},
		{"SQLReserved", g.Literals("SQLReserved"), reserved},
		{"Action", g.Literals("Action"), Actions},
		{"SimpleType", g.Literals("SimpleType"), Types},
		{"CastType", g.Literals("CastType"), castTypes},
		{"MessageKind", g.Literals("MessageKind"), MessageKinds},
		{"the functions in a query", inGrammar, functions},
	} {
		got, want := slices.Clone(c.got), slices.Clone(c.want)
		slices.Sort(got)
		slices.Sort(want)
		if got = slices.Compact(got); !slices.Equal(got, want) {
			t.Errorf("%s: the grammar has %v, the parser %v", c.what, got, want)
		}
	}
}

// TestGrammarExamples: the grammar describes every example, and its rules of characters describe every token of them.
// REQ: SYN-013
func TestGrammarExamples(t *testing.T) {
	g := mustGrammar(t)
	names := map[Kind]string{Ident: "Name", Keyword: "Keyword", String: "Text"}
	maps.Copy(names, tokenRules)
	for _, src := range exampleSources(t) {
		if !compare(t, g, src) {
			t.Errorf("not accepted:\n%s", src)
		}
		toks, _ := Tokens([]byte(src), false, 0)
		for _, tok := range toks {
			if rule := names[tok.Kind]; rule != "" && !g.token(rule, src[tok.Pos.Offset:tok.End]) {
				t.Errorf("%s does not describe %s", rule, src[tok.Pos.Offset:tok.End])
			}
		}
	}
}

var (
	grammarRounds = flag.Int("grammar.rounds", 600, "how many programs TestGrammarAgreesWithParser makes up")
	grammarSeed   = flag.Uint64("grammar.seed", 1, "the seed of these programs")
)

// TestGrammarAgreesWithParser: the parser reads the programs made up from the grammar, and after one token is removed, added,
// replaced or moved, in such a program or in an example, the grammar and the parser still say the same.
// REQ: SYN-013
func TestGrammarAgreesWithParser(t *testing.T) {
	g := mustGrammar(t)
	w := ebnf.NewWriter(g.Grammar, *grammarSeed, g.lex)
	examples := exampleSources(t)
	for _, piece := range textsInTests(t) {
		for _, src := range around(piece) {
			if _, errs := Parse([]byte(src), Options{}); len(errs) == 0 {
				examples = append(examples, src)
			}
		}
	}
	words := g.Words()
	for _, word := range Vocab().Words {
		words = append(words, word.Name) // also those the grammar may have forgotten
	}
	slices.Sort(words)
	written, accepted, changed, stillGood := 0, 0, 0, 0
	for i := range *grammarRounds {
		if t.Failed() {
			break
		}
		var src string
		switch i % 4 {
		case 0:
			src = w.Text("File")
		case 1:
			src = "form [W]; on click in [B] { " + w.Text("Statement") + " " + w.Text("Statement") + " }"
		case 2:
			src = "function f() { sql(" + w.Text("Query") + "); }"
		case 3:
			src = examples[w.Intn(len(examples))]
		}
		if i%4 != 3 {
			written++
			if compare(t, g, src) {
				accepted++
			}
		}
		toks, _ := Tokens([]byte(src), false, 0)
		if len(toks) < 2 || len(toks) > 1500 {
			continue
		}
		var texts []string
		for _, tok := range toks[:len(toks)-1] {
			texts = append(texts, src[tok.Pos.Offset:tok.End])
		}
		for range 3 {
			changed++
			if compare(t, g, w.Change(texts, words)) {
				stillGood++
			}
		}
	}
	t.Logf("%d programs written, %d read; %d changed, %d still good", written, accepted, changed, stillGood)
	if accepted < written*8/10 || stillGood < changed/20 || changed-stillGood < changed/20 {
		t.Error("the programs are too much alike to check anything")
	}
	if *grammarRounds < 5000 {
		return
	}
	if missing := w.NotWritten("File"); len(missing) > 0 { // a long run shows every word of the grammar
		t.Errorf("no program was written with %s", strings.Join(missing, ", "))
	}
}

// FuzzGrammar: the grammar and the parser give the same answer about any text.
// REQ: SYN-013
func FuzzGrammar(f *testing.F) {
	g := mustGrammar(f)
	files, _ := filepath.Glob("../examples/*/*.slogic")
	for _, name := range files {
		if src, err := os.ReadFile(name); err == nil && len(src) < 3000 {
			f.Add(string(src))
		}
	}
	for seed := range uint64(40) {
		w := ebnf.NewWriter(g.Grammar, seed, g.lex)
		f.Add(w.Text("File"))
		f.Add("function f() { sql(" + w.Text("Query") + "); }")
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) <= 4000 {
			compare(t, g, src)
		}
	})
}

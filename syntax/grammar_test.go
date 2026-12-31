package syntax

import (
	"flag"
	goast "go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// tokenInput gives the recogniser the tokens of a text; the rules of the chapters "Tokens" and "Characters" are its words.
type tokenInput struct {
	g    *ebnfGrammar
	src  string
	toks []Token // with EOF at the end
}

// tokenRules are the rules that stand for one token of the lexer.
var tokenRules = map[string]Kind{"Variable": Var, "TableName": Table, "Integer": Int, "Decimal": Decimal, "QueryText": SQLString}

func (in *tokenInput) lit(text string, at int) int {
	t := in.toks[at]
	word := (t.Kind == Ident || t.Kind == Keyword) && t.Word == strings.ToLower(text)
	if word || t.Kind >= LParen && t.Kind.String() == text {
		return at + 1
	}
	return -1
}

func (in *tokenInput) special(string, int) int { return -1 }

func (in *tokenInput) ref(rule string, at int) (int, bool) {
	t := in.toks[at]
	var ok bool
	switch kind, plain := tokenRules[rule]; {
	case plain:
		ok = t.Kind == kind
	case rule == "Word":
		ok = t.Kind == Ident || t.Kind == Keyword
	case rule == "Name":
		ok = t.Kind == Ident
	case rule == "Text", rule == "QuotedName":
		ok = t.Kind == String && in.g.token(rule, in.src[t.Pos.Offset:t.End])
	default:
		return -1, false
	}
	if ok {
		return at + 1, true
	}
	return -1, true
}

// allowed: the options of a message and of a question stand once each. The notation could say it only by writing out every order.
// And "as" after open or new without a block belongs to the window: login open [W] as $x wants a block.
func (in *tokenInput) allowed(rule string, from, to int) bool {
	if first := in.toks[from]; rule == "Operand" && first.Kind == Keyword && (first.Word == "open" || first.Word == "new") {
		return in.lit("as", to) < 0
	}
	if rule != "MessageOptions" && rule != "AskOptions" {
		return true
	}
	seen := map[string]bool{}
	for _, t := range in.toks[from:to] {
		if t.Kind == String {
			continue
		}
		if seen[t.Word] {
			return false
		}
		seen[t.Word] = true
	}
	return !seen["cancel"] || !seen["yesno"] && !seen["okcancel"]
}

// charInput gives the recogniser the characters of one token.
type charInput struct {
	g   *ebnfGrammar
	src string
}

func (in *charInput) lit(text string, at int) int {
	end := at + len(text)
	if end <= len(in.src) && strings.EqualFold(in.src[at:end], text) {
		return end
	}
	return -1
}

func (in *charInput) special(text string, at int) int {
	if text == "any characters before the closing mark" {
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

// ref: an insertion in a text holds tokens again.
func (in *charInput) ref(rule string, at int) (int, bool) {
	if rule != "Expression" {
		return -1, false
	}
	end := interpolationEnd(in.src, at)
	if end < 0 || !in.g.accepts("Expression", in.src[at:end]) {
		return -1, true
	}
	return end, true
}

func (in *charInput) allowed(string, int, int) bool { return true }

// token: the characters are one token of the given rule.
func (g *ebnfGrammar) token(rule, src string) bool {
	return newMatcher(g, &charInput{g: g, src: src}).whole(rule, len(src))
}

// accepts: the rule describes the whole text, read as tokens.
func (g *ebnfGrammar) accepts(rule, src string) bool {
	errs := &errorList{max: 1}
	toks := newLexer(src, Pos{Line: 1, Col: 1}, errs).all()
	return len(errs.errs) == 0 && newMatcher(g, &tokenInput{g: g, src: src, toks: toks}).whole(rule, len(toks)-1)
}

// beyondGrammar are the errors of the parser about texts that the grammar describes; the chapters of the grammar name each of them.
var beyondGrammar = map[string]string{
	ErrOutsideLoop: "break and continue outside a loop",
	ErrBadTarget:   "an assignment to a value that is not a place",
	ErrTooDeep:     "the limit of nesting",
}

// compare checks that the grammar and the parser give the same answer about a file, and returns that answer.
func compare(t *testing.T, g *ebnfGrammar, src string) bool {
	t.Helper()
	_, errs := Parse([]byte(src), Options{MaxErrors: 1000})
	accepted := g.accepts("File", src)
	for _, e := range errs {
		if beyondGrammar[e.Code] != "" {
			continue
		}
		if accepted {
			t.Errorf("the grammar describes this text, and the parser refuses it: %v\n%s", e, src)
		}
		return false
	}
	if !accepted && len(errs) == 0 {
		t.Errorf("the parser reads this text, and the grammar does not describe it:\n%s", src)
	}
	return accepted
}

func mustGrammar(t *testing.T) *ebnfGrammar {
	t.Helper()
	g, err := readGrammar()
	if err != nil {
		t.Fatalf("%s: %v", grammarFile, err)
	}
	return g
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
			file, err := goparser.ParseFile(gotoken.NewFileSet(), name, nil, goparser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			goast.Inspect(file, func(n goast.Node) bool {
				if lit, ok := n.(*goast.BasicLit); ok && lit.Kind == gotoken.STRING {
					if text, err := strconv.Unquote(lit.Value); err == nil && len(text) > 3 && len(text) < 20000 {
						out = append(out, text)
					}
				}
				return true
			})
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
	used := map[string]bool{"File": true, "Comment": true}
	for name, rule := range g.rules {
		rule.walk(func(n *ebnfNode) {
			switch {
			case n.kind == ebnfRef && g.rules[n.text] == nil:
				t.Errorf("%s uses %s, which is not defined", name, n.text)
			case n.kind == ebnfRef:
				used[n.text] = true
			case n.kind == ebnfSpecial && specials[n.text] == nil && n.text != "any characters before the closing mark":
				t.Errorf("%s: the test does not know ? %s ?", name, n.text)
			}
		})
	}
	for name := range g.rules {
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
		for _, w := range g.literals(rule) {
			if w = strings.ToLower(w); isIdentStart(rune(w[0])) && !sqlReserved[w] && w != "for" {
				inGrammar = append(inGrammar, w)
			}
		}
	}
	for _, c := range []struct {
		what      string
		got, want []string
	}{
		{"Keyword", g.literals("Keyword"), Keywords()},
		{"SQLReserved", g.literals("SQLReserved"), reserved},
		{"Action", g.literals("Action"), Actions},
		{"SimpleType", g.literals("SimpleType"), Types},
		{"CastType", g.literals("CastType"), castTypes},
		{"MessageKind", g.literals("MessageKind"), MessageKinds},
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
	for rule, kind := range tokenRules {
		names[kind] = rule
	}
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

// writer makes up texts from the grammar.
type writer struct {
	g     *ebnfGrammar
	rnd   *rand.Rand
	cost  map[*ebnfNode]int // the least number of rules inside each other that the node needs
	depth int
	used  map[*ebnfNode]bool // the nodes that have been written at least once
}

const noEnd = 1 << 20

func newWriter(g *ebnfGrammar, seed uint64) *writer {
	w := &writer{g: g, rnd: rand.New(rand.NewPCG(seed, 1)), cost: map[*ebnfNode]int{}, used: map[*ebnfNode]bool{}}
	for changed := true; changed; {
		changed = false
		for _, rule := range g.rules {
			rule.walk(func(n *ebnfNode) {
				if c := w.count(n); c != w.known(n) {
					w.cost[n], changed = c, true
				}
			})
		}
	}
	return w
}

func (w *writer) known(n *ebnfNode) int {
	if c, ok := w.cost[n]; ok {
		return c
	}
	return noEnd
}

func (w *writer) count(n *ebnfNode) int {
	switch n.kind {
	case ebnfRef:
		return min(noEnd, 1+w.known(w.g.rules[n.text]))
	case ebnfSeq:
		c := 0
		for _, s := range n.subs {
			c = max(c, w.known(s))
		}
		return c
	case ebnfAlt:
		c := noEnd
		for _, s := range n.subs {
			c = min(c, w.known(s))
		}
		return c
	case ebnfExcept:
		return w.known(n.subs[0])
	}
	return 0
}

// names for the generated texts: ordinary ones and words that mean something in one place only.
var someWords = []string{"Alpha", "Beta", "x1", "łąka", "_id", "Alpha", "Beta", "to", "from", "add", "message", "matching", "step", "user", "by", "of",
	"schema", "library", "start", "break", "text", "title", "skip", "yes", "isEmpty", "date", "year", "cast", "extract", "count", "today",
	"save", "in", "as", "new", "if", "select", "end"}

const maxWritten = 14 // the depth at which the writer begins to look for the shortest way out

func (w *writer) write(n *ebnfNode, chars bool, out *strings.Builder) {
	w.used[n] = true
	put := func(s string) {
		if !chars && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(s)
	}
	switch n.kind {
	case ebnfLit:
		put(n.text)
	case ebnfSpecial:
		pool := []rune("a Ż9٣}'\"\\/*{$[1")
		for {
			if r := pool[w.rnd.IntN(len(pool))]; specials[n.text] != nil && specials[n.text](r) {
				put(string(r))
				return
			}
		}
	case ebnfRef:
		w.depth++
		defer func() { w.depth-- }()
		w.used[w.g.rules[n.text]] = true
		pick := func(ok func(string) bool) {
			for {
				if s := someWords[w.rnd.IntN(len(someWords))]; ok(strings.ToLower(s)) {
					put(s)
					return
				}
			}
		}
		_, token := tokenRules[n.text]
		switch {
		case chars && n.text == "Expression":
			var inner strings.Builder
			w.write(n, false, &inner)
			out.WriteString(inner.String())
		case n.text == "Word":
			pick(func(string) bool { return true })
		case n.text == "Name":
			pick(func(s string) bool { return !keywords[s] })
		case !chars && (token || n.text == "Text" || n.text == "QuotedName"):
			var inner strings.Builder
			w.write(w.g.rules[n.text], true, &inner)
			put(inner.String())
		default:
			w.write(w.g.rules[n.text], chars, out)
		}
	case ebnfSeq:
		for _, s := range n.subs {
			w.write(s, chars, out)
		}
	case ebnfAlt:
		subs := n.subs
		if w.depth > maxWritten {
			subs = nil
			for _, s := range n.subs {
				if w.known(s) == w.known(n) {
					subs = append(subs, s)
				}
			}
		}
		pick := subs[w.rnd.IntN(len(subs))]
		for _, s := range subs { // often a way not taken yet, so that few programs show the whole grammar
			if !w.used[s] && w.rnd.IntN(2) == 0 {
				pick = s
			}
		}
		w.write(pick, chars, out)
	case ebnfOpt, ebnfRep:
		for i := 0; i < 3 && w.depth <= maxWritten && w.rnd.IntN(5) < 2; i++ {
			w.write(n.subs[0], chars, out)
			if n.kind == ebnfOpt {
				return
			}
		}
	case ebnfExcept:
		for {
			var try strings.Builder
			w.write(n.subs[0], chars, &try)
			errs := &errorList{max: 1}
			toks := newLexer(try.String(), Pos{Line: 1, Col: 1}, errs).all()
			if len(newMatcher(w.g, &tokenInput{g: w.g, src: try.String(), toks: toks}).match(n.subs[1], 0)) == 0 {
				put(try.String())
				return
			}
		}
	}
}

func (w *writer) text(rule string) string {
	w.depth = -w.rnd.IntN(4)
	var out strings.Builder
	w.write(&ebnfNode{kind: ebnfRef, text: rule}, false, &out)
	return out.String()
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
	w := newWriter(g, *grammarSeed)
	examples := exampleSources(t)
	for _, piece := range textsInTests(t) {
		for _, src := range around(piece) {
			if _, errs := Parse([]byte(src), Options{}); len(errs) == 0 {
				examples = append(examples, src)
			}
		}
	}
	var words []string // every word and sign of the grammar, for the changes
	for name, rule := range g.rules {
		if name != "Keyword" && name != "SQLReserved" {
			rule.walk(func(n *ebnfNode) {
				if n.kind == ebnfLit && !strings.ContainsAny(n.text, "\"'\\0123456789") && !strings.HasPrefix(n.text, "/") && n.text != "$" && n.text != "@" {
					words = append(words, n.text)
				}
			})
		}
	}
	words = append(words, "/", "$a", "@T", "1", "2.5", `"b"`, `"b c"`, "'d'", "Alpha")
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
			src = w.text("File")
		case 1:
			src = "form [W]; on click in [B] { " + w.text("Statement") + " " + w.text("Statement") + " }"
		case 2:
			src = "function f() { sql(" + w.text("Query") + "); }"
		case 3:
			src = examples[w.rnd.IntN(len(examples))]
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
			c := slices.Clone(texts)
			at := w.rnd.IntN(len(c))
			word := words[w.rnd.IntN(len(words))]
			switch w.rnd.IntN(4) {
			case 0:
				c = slices.Delete(c, at, at+1)
			case 1:
				c = slices.Insert(c, at, word)
			case 2:
				c[at] = word
			case 3:
				other := w.rnd.IntN(len(c))
				c[at], c[other] = c[other], c[at]
			}
			changed++
			if compare(t, g, strings.Join(c, " ")) {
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
	for name, rule := range g.rules { // a long run shows every word of the grammar
		if name == "Keyword" || name == "SQLReserved" || name == "Comment" || name == "Name" || name == "Letter" {
			continue
		}
		excluded := map[*ebnfNode]bool{} // what stands after "-" is never written
		rule.walk(func(n *ebnfNode) {
			if n.kind == ebnfExcept {
				n.subs[1].walk(func(n *ebnfNode) { excluded[n] = true })
			}
		})
		rule.walk(func(n *ebnfNode) {
			if !w.used[n] && n.kind == ebnfLit && !excluded[n] {
				t.Errorf("%s: no program with %q was written", name, n.text)
			}
		})
	}
}

// FuzzGrammar: the grammar and the parser give the same answer about any text.
// REQ: SYN-013
func FuzzGrammar(f *testing.F) {
	g, err := readGrammar()
	if err != nil {
		f.Fatal(err)
	}
	files, _ := filepath.Glob("../examples/*/*.slogic")
	for _, name := range files {
		if src, err := os.ReadFile(name); err == nil && len(src) < 3000 {
			f.Add(string(src))
		}
	}
	for seed := range uint64(40) {
		w := newWriter(g, seed)
		f.Add(w.text("File"))
		f.Add("function f() { sql(" + w.text("Query") + "); }")
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) <= 4000 {
			compare(t, g, src)
		}
	})
}

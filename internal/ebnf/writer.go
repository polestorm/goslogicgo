package ebnf

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// Writer makes up texts from the grammar.
type Writer struct {
	g     *Grammar
	rnd   *rand.Rand
	cost  map[*Node]int // the least number of rules inside each other that the node needs
	depth int
	used  map[*Node]bool // the nodes that have been written at least once
	lex   func(string) []Token
	words []string // the names: someWords and the words of the grammar
}

const noEnd = 1 << 20

// NewWriter returns a writer; the same seed gives the same texts. lex is the reader of tokens of the language.
func NewWriter(g *Grammar, seed uint64, lex func(string) []Token) *Writer {
	w := &Writer{g: g, rnd: rand.New(rand.NewPCG(seed, 1)), cost: map[*Node]int{}, used: map[*Node]bool{}, lex: lex}
	w.words = slices.Concat(someWords, someWords, someWords)
	for _, word := range g.Words() {
		if r := word[0]; r >= 'a' && r <= 'z' {
			w.words = append(w.words, word)
		}
	}
	for changed := true; changed; {
		changed = false
		for _, rule := range g.Rules {
			rule.Walk(func(n *Node) {
				if c := w.count(n); c != w.known(n) {
					w.cost[n], changed = c, true
				}
			})
		}
	}
	return w
}

func (w *Writer) known(n *Node) int {
	if c, ok := w.cost[n]; ok {
		return c
	}
	return noEnd
}

func (w *Writer) count(n *Node) int {
	switch n.Kind {
	case Ref:
		return min(noEnd, 1+w.known(w.g.Rules[n.Text]))
	case Seq:
		c := 0
		for _, s := range n.Subs {
			c = max(c, w.known(s))
		}
		return c
	case Alt:
		c := noEnd
		for _, s := range n.Subs {
			c = min(c, w.known(s))
		}
		return c
	case Except:
		return w.known(n.Subs[0])
	}
	return 0
}

// names for the generated texts: ordinary ones and words that mean something in one place only.
var someWords = []string{"Alpha", "Beta", "x1", "łąka", "_id", "Alpha", "Beta", "to", "from", "add", "message", "matching", "step", "user", "by", "of",
	"schema", "library", "start", "break", "text", "title", "skip", "yes", "isEmpty", "date", "year", "cast", "extract", "count", "today",
	"save", "in", "as", "new", "if", "select", "end"}

const maxWritten = 14 // the depth at which the Writer begins to look for the shortest way out

func (w *Writer) write(n *Node, chars bool, out *strings.Builder) {
	w.used[n] = true
	put := func(s string) {
		if !chars && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(s)
	}
	switch n.Kind {
	case Lit:
		put(n.Text)
	case Special:
		pool := []rune("a Ż9٣}'\"\\/*{$[1")
		for {
			if r := pool[w.rnd.IntN(len(pool))]; specials[n.Text] != nil && specials[n.Text](r) {
				put(string(r))
				return
			}
		}
	case Ref:
		w.depth++
		defer func() { w.depth-- }()
		w.used[w.g.Rules[n.Text]] = true
		pick := func(ok func(string) bool) {
			for {
				if s := w.words[w.rnd.IntN(len(w.words))]; ok(strings.ToLower(s)) {
					put(s)
					return
				}
			}
		}
		switch {
		case chars && n.Text == "Expression":
			var inner strings.Builder
			w.write(n, false, &inner)
			out.WriteString(inner.String())
		case n.Text == "Word":
			pick(func(string) bool { return true })
		case n.Text == "Name":
			pick(func(s string) bool { return !slices.Contains(w.g.Literals("Keyword"), s) })
		case !chars && isClass(n.Text):
			var inner strings.Builder
			w.write(w.g.Rules[n.Text], true, &inner)
			put(inner.String())
		default:
			w.write(w.g.Rules[n.Text], chars, out)
		}
	case Seq:
		for _, s := range n.Subs {
			w.write(s, chars, out)
		}
	case Alt:
		subs := n.Subs
		if w.depth > maxWritten {
			subs = nil
			for _, s := range n.Subs {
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
	case Opt, Rep:
		for i := 0; i < 3 && w.depth <= maxWritten && w.rnd.IntN(5) < 2; i++ {
			w.write(n.Subs[0], chars, out)
			if n.Kind == Opt {
				return
			}
		}
	case Except:
		for {
			var try strings.Builder
			w.write(n.Subs[0], chars, &try)
			if m := newMatcher(w.g, &tokenInput{w.lex(try.String()), nil}); len(m.match(n.Subs[1], 0)) == 0 {
				put(try.String())
				return
			}
		}
	}
}

// Text makes up a text the rule describes.
func (w *Writer) Text(rule string) string {
	w.depth = -w.rnd.IntN(4)
	var out strings.Builder
	w.write(&Node{Kind: Ref, Text: rule}, false, &out)
	return out.String()
}

// Intn gives the test numbers from the same source as the texts.
func (w *Writer) Intn(n int) int { return w.rnd.IntN(n) }

// Change removes, adds, replaces, moves or puts in quotes one token or copies a few, sometimes twice.
func (w *Writer) Change(tokens, words []string) string {
	c := slices.Clone(tokens)
	for range 1 + w.rnd.IntN(4)/3 {
		if len(c) == 0 {
			break
		}
		at, word := w.rnd.IntN(len(c)), words[w.rnd.IntN(len(words))]
		switch w.rnd.IntN(6) {
		case 0:
			c = slices.Delete(c, at, at+1)
		case 1:
			c = slices.Insert(c, at, word)
		case 2:
			c[at] = word
		case 3:
			other := w.rnd.IntN(len(c))
			c[at], c[other] = c[other], c[at]
		case 4:
			c[at] = `"` + strings.Trim(c[at], `"`) + `"`
		case 5:
			from := w.rnd.IntN(len(c))
			c = slices.Insert(c, at, slices.Clone(c[from:min(len(c), from+1+w.rnd.IntN(3))])...)
		}
	}
	return strings.Join(c, " ")
}

// Words returns every word and sign of the grammar and a few values, for Change.
func (g *Grammar) Words() []string {
	words := []string{"/", "$a", "@T", "1", "2.5", `"b"`, `"b c"`, "'d'", "Alpha"}
	for name, rule := range g.Rules {
		if name == "Keyword" || name == "SQLReserved" {
			continue
		}
		rule.Walk(func(n *Node) {
			if n.Kind == Lit && !strings.ContainsAny(n.Text, "\"'\\0123456789$@") && !strings.HasPrefix(n.Text, "/") {
				words = append(words, n.Text)
			}
		})
	}
	slices.Sort(words)
	return words
}

// NotWritten returns the literals of the rules used by the start rule that the writer has not written yet.
func (w *Writer) NotWritten(start string) []string {
	var out []string
	seen := map[string]bool{"Keyword": true, "SQLReserved": true, "Comment": true, "Letter": true}
	var visit func(rule string)
	visit = func(rule string) {
		if seen[rule] {
			return
		}
		seen[rule] = true
		excluded := map[*Node]bool{} // what stands after "-" is never written
		w.g.Rules[rule].Walk(func(n *Node) {
			if n.Kind == Except {
				n.Subs[1].Walk(func(n *Node) { excluded[n] = true })
			}
			switch {
			case excluded[n]:
			case n.Kind == Ref:
				visit(n.Text)
			case n.Kind == Lit && !w.used[n]:
				out = append(out, rule+": "+n.Text)
			}
		})
	}
	visit(start)
	return out
}

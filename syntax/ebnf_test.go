package syntax

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

// The grammar of docs/grammar.ebnf as the tests see it: a reader of the notation and a recogniser that works on any input,
// tokens of a file or characters of a token. The recogniser follows every way through the grammar, so it knows nothing of the
// decisions the parser makes.

// ebnfKind is the kind of a node of the grammar.
type ebnfKind int

const (
	ebnfLit     ebnfKind = iota // "let"
	ebnfRef                     // Expression
	ebnfSpecial                 // ? any Unicode letter ?
	ebnfSeq                     // A B
	ebnfAlt                     // A | B
	ebnfOpt                     // [ A ]
	ebnfRep                     // { A }
	ebnfExcept                  // A - B
)

type ebnfNode struct {
	kind ebnfKind
	text string // of a literal, a reference and a special sequence
	subs []*ebnfNode
}

type ebnfSection struct {
	title, prose string
	source       string // the rules as written
	rules        []string
}

type ebnfGrammar struct {
	rules    map[string]*ebnfNode
	sections []*ebnfSection
}

const grammarFile = "../docs/grammar.ebnf"

func readGrammar() (*ebnfGrammar, error) {
	src, err := os.ReadFile(grammarFile)
	if err != nil {
		return nil, err
	}
	return parseGrammar(string(src))
}

type ebnfReader struct {
	src string
	off int
}

func (r *ebnfReader) space() {
	for r.off < len(r.src) && strings.IndexByte(" \t\n", r.src[r.off]) >= 0 {
		r.off++
	}
}

func (r *ebnfReader) at(s string) bool {
	r.space()
	return strings.HasPrefix(r.src[r.off:], s)
}

// until reads to the mark and past it.
func (r *ebnfReader) until(mark string) string {
	n := strings.Index(r.src[r.off:], mark)
	if n < 0 {
		panic(fmt.Errorf("offset %d: no closing %s", r.off, mark))
	}
	text := r.src[r.off : r.off+n]
	r.off += n + len(mark)
	return text
}

func (r *ebnfReader) expect(s string) {
	if !r.at(s) {
		panic(fmt.Errorf("line %d: expected %s", 1+strings.Count(r.src[:r.off], "\n"), s))
	}
	r.off += len(s)
}

func (r *ebnfReader) name() string {
	r.space()
	start := r.off
	for r.off < len(r.src) && (unicode.IsLetter(rune(r.src[r.off])) || unicode.IsDigit(rune(r.src[r.off]))) {
		r.off++
	}
	return r.src[start:r.off]
}

func parseGrammar(src string) (g *ebnfGrammar, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	g = &ebnfGrammar{rules: map[string]*ebnfNode{}}
	r := &ebnfReader{src: src}
	for r.space(); r.off < len(src); r.space() {
		if r.at("(*") {
			r.off += 2
			text := strings.TrimSpace(r.until("*)"))
			if title, ok := strings.CutPrefix(text, "== "); ok {
				g.sections = append(g.sections, &ebnfSection{title: title})
			} else {
				g.sections[len(g.sections)-1].prose = strings.Join(strings.Fields(text), " ")
			}
			continue
		}
		start := r.off
		name := r.name()
		r.expect("=")
		if name == "" || g.rules[name] != nil {
			return nil, fmt.Errorf("rule %q has no name or is written twice", name)
		}
		g.rules[name] = r.alternatives()
		r.expect(";")
		s := g.sections[len(g.sections)-1]
		s.source += src[start:r.off] + "\n"
		s.rules = append(s.rules, name)
	}
	return g, nil
}

func (r *ebnfReader) alternatives() *ebnfNode {
	n := &ebnfNode{kind: ebnfAlt, subs: []*ebnfNode{r.sequence()}}
	for r.at("|") {
		r.off++
		n.subs = append(n.subs, r.sequence())
	}
	if len(n.subs) == 1 {
		return n.subs[0]
	}
	return n
}

func (r *ebnfReader) sequence() *ebnfNode {
	n := &ebnfNode{kind: ebnfSeq}
	for !r.at("|") && !r.at(";") && !r.at(")") && !r.at("]") && !r.at("}") {
		x := r.primary()
		if r.at("-") {
			r.off++
			x = &ebnfNode{kind: ebnfExcept, subs: []*ebnfNode{x, r.primary()}}
		}
		n.subs = append(n.subs, x)
	}
	if len(n.subs) == 1 {
		return n.subs[0]
	}
	return n
}

func (r *ebnfReader) primary() *ebnfNode {
	r.space()
	c := r.src[r.off]
	r.off++
	group := func(kind ebnfKind, end string) *ebnfNode {
		x := r.alternatives()
		r.expect(end)
		return &ebnfNode{kind: kind, subs: []*ebnfNode{x}}
	}
	switch c {
	case '"', '\'':
		return &ebnfNode{kind: ebnfLit, text: r.until(string(c))}
	case '?':
		return &ebnfNode{kind: ebnfSpecial, text: strings.TrimSpace(r.until("?"))}
	case '(':
		return group(ebnfSeq, ")")
	case '[':
		return group(ebnfOpt, "]")
	case '{':
		return group(ebnfRep, "}")
	}
	r.off--
	name := r.name()
	if name == "" {
		panic(fmt.Errorf("line %d: unexpected %q", 1+strings.Count(r.src[:r.off], "\n"), c))
	}
	return &ebnfNode{kind: ebnfRef, text: name}
}

// walk calls f for the node and everything under it.
func (n *ebnfNode) walk(f func(*ebnfNode)) {
	f(n)
	for _, s := range n.subs {
		s.walk(f)
	}
}

// literals returns the texts of the literals under the rule, without going into other rules.
func (g *ebnfGrammar) literals(rule string) []string {
	var out []string
	g.rules[rule].walk(func(n *ebnfNode) {
		if n.kind == ebnfLit {
			out = append(out, n.text)
		}
	})
	return out
}

// ebnfInput is what the recogniser reads. Every function returns the place after the match, or -1.
type ebnfInput interface {
	lit(text string, at int) int
	special(text string, at int) int
	// ref matches a rule the input knows itself; known is false for a rule that is to be followed in the grammar.
	ref(rule string, at int) (end int, known bool)
	// allowed is the place for what the notation cannot say about a rule.
	allowed(rule string, from, to int) bool
}

type ebnfPlace struct {
	n  *ebnfNode
	at int
}

type ebnfMatcher struct {
	g    *ebnfGrammar
	in   ebnfInput
	memo map[ebnfPlace][]int
}

func newMatcher(g *ebnfGrammar, in ebnfInput) *ebnfMatcher {
	return &ebnfMatcher{g: g, in: in, memo: map[ebnfPlace][]int{}}
}

// whole: the rule describes the input from the start to size.
func (m *ebnfMatcher) whole(rule string, size int) bool {
	return slices.Contains(m.match(&ebnfNode{kind: ebnfRef, text: rule}, 0), size)
}

// match returns every place where the node may end when it begins at the given place.
func (m *ebnfMatcher) match(n *ebnfNode, at int) []int {
	if n.kind == ebnfLit {
		if end := m.in.lit(n.text, at); end >= 0 {
			return []int{end}
		}
		return nil
	}
	key := ebnfPlace{n, at}
	if ends, ok := m.memo[key]; ok {
		return ends
	}
	var ends []int
	add := func(end int) {
		if end >= 0 && !slices.Contains(ends, end) {
			ends = append(ends, end)
		}
	}
	switch n.kind {
	case ebnfSpecial:
		add(m.in.special(n.text, at))
	case ebnfRef:
		if end, known := m.in.ref(n.text, at); known {
			add(end)
			break
		}
		rule := m.g.rules[n.text]
		if rule == nil {
			panic("the grammar has no rule " + n.text)
		}
		for _, end := range m.match(rule, at) {
			if m.in.allowed(n.text, at, end) {
				add(end)
			}
		}
	case ebnfSeq:
		places := []int{at}
		for _, s := range n.subs {
			var next []int
			for _, p := range places {
				for _, end := range m.match(s, p) {
					if !slices.Contains(next, end) {
						next = append(next, end)
					}
				}
			}
			places = next
		}
		for _, p := range places {
			add(p)
		}
	case ebnfAlt:
		for _, s := range n.subs {
			for _, end := range m.match(s, at) {
				add(end)
			}
		}
	case ebnfOpt:
		add(at)
		for _, end := range m.match(n.subs[0], at) {
			add(end)
		}
	case ebnfRep:
		add(at)
		for i := 0; i < len(ends); i++ {
			for _, end := range m.match(n.subs[0], ends[i]) {
				add(end)
			}
		}
	case ebnfExcept:
		not := m.match(n.subs[1], at)
		for _, end := range m.match(n.subs[0], at) {
			if !slices.Contains(not, end) {
				add(end)
			}
		}
	}
	m.memo[key] = ends
	return ends
}

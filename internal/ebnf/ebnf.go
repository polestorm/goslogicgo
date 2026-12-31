// Package ebnf reads docs/grammar.ebnf and says whether it describes a text. Only the tests use it: they compare the grammar with the
// parsers of slogic files and of the schema file. It follows every way through the grammar, so it knows nothing of the
// decisions a parser makes, and it knows the tokens only as the test gives them.
package ebnf

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Kind is the kind of a node of the grammar.
type Kind int

const (
	// the kinds of a node
	Lit     Kind = iota // "let"
	Ref                 // Expression
	Special             // ? any Unicode letter ?
	Seq                 // A B
	Alt                 // A | B
	Opt                 // [ A ]
	Rep                 // { A }
	Except              // A - B
)

// Node is a rule or a part of it.
type Node struct {
	Kind Kind
	Text string // of a literal, a reference and a special sequence
	Subs []*Node
}

// Section is a chapter of the file: a comment that begins with ==, the comment after it and the rules.
type Section struct {
	Title, Prose string
	Source       string // the rules as written
	Rules        []string
}

// Grammar is what the file holds.
type Grammar struct {
	Rules    map[string]*Node
	Sections []*Section
}

type reader struct {
	src string
	off int
}

func (r *reader) space() {
	for r.off < len(r.src) && strings.IndexByte(" \t\n", r.src[r.off]) >= 0 {
		r.off++
	}
}

func (r *reader) at(s string) bool {
	r.space()
	return strings.HasPrefix(r.src[r.off:], s)
}

// until reads to the mark and past it.
func (r *reader) until(mark string) string {
	n := strings.Index(r.src[r.off:], mark)
	if n < 0 {
		panic(fmt.Errorf("offset %d: no closing %s", r.off, mark))
	}
	text := r.src[r.off : r.off+n]
	r.off += n + len(mark)
	return text
}

func (r *reader) expect(s string) {
	if !r.at(s) {
		panic(fmt.Errorf("line %d: expected %s", 1+strings.Count(r.src[:r.off], "\n"), s))
	}
	r.off += len(s)
}

func (r *reader) name() string {
	r.space()
	start := r.off
	for r.off < len(r.src) && (unicode.IsLetter(rune(r.src[r.off])) || unicode.IsDigit(rune(r.src[r.off]))) {
		r.off++
	}
	return r.src[start:r.off]
}

// Parse reads a grammar.
func Parse(src string) (g *Grammar, err error) {
	defer func() {
		if e, ok := recover().(error); ok {
			err = e
		}
	}()
	g = &Grammar{Rules: map[string]*Node{}}
	r := &reader{src: src}
	for r.space(); r.off < len(src); r.space() {
		if r.at("(*") {
			r.off += 2
			text := strings.TrimSpace(r.until("*)"))
			if title, ok := strings.CutPrefix(text, "== "); ok {
				g.Sections = append(g.Sections, &Section{Title: title})
			} else {
				g.Sections[len(g.Sections)-1].Prose = strings.Join(strings.Fields(text), " ")
			}
			continue
		}
		start := r.off
		name := r.name()
		r.expect("=")
		if name == "" || g.Rules[name] != nil {
			return nil, fmt.Errorf("rule %q has no name or is written twice", name)
		}
		g.Rules[name] = r.alternatives()
		r.expect(";")
		s := g.Sections[len(g.Sections)-1]
		s.Source += src[start:r.off] + "\n"
		s.Rules = append(s.Rules, name)
	}
	return g, nil
}

func (r *reader) alternatives() *Node {
	n := &Node{Kind: Alt, Subs: []*Node{r.sequence()}}
	for r.at("|") {
		r.off++
		n.Subs = append(n.Subs, r.sequence())
	}
	if len(n.Subs) == 1 {
		return n.Subs[0]
	}
	return n
}

func (r *reader) sequence() *Node {
	n := &Node{Kind: Seq}
	for !r.at("|") && !r.at(";") && !r.at(")") && !r.at("]") && !r.at("}") {
		x := r.primary()
		if r.at("-") {
			r.off++
			x = &Node{Kind: Except, Subs: []*Node{x, r.primary()}}
		}
		n.Subs = append(n.Subs, x)
	}
	if len(n.Subs) == 1 {
		return n.Subs[0]
	}
	return n
}

func (r *reader) primary() *Node {
	r.space()
	c := r.src[r.off]
	r.off++
	group := func(kind Kind, end string) *Node {
		x := r.alternatives()
		r.expect(end)
		return &Node{Kind: kind, Subs: []*Node{x}}
	}
	switch c {
	case '"', '\'':
		return &Node{Kind: Lit, Text: r.until(string(c))}
	case '?':
		return &Node{Kind: Special, Text: strings.TrimSpace(r.until("?"))}
	case '(':
		return group(Seq, ")")
	case '[':
		return group(Opt, "]")
	case '{':
		return group(Rep, "}")
	}
	r.off--
	name := r.name()
	if name == "" {
		panic(fmt.Errorf("line %d: unexpected %q", 1+strings.Count(r.src[:r.off], "\n"), c))
	}
	return &Node{Kind: Ref, Text: name}
}

// Walk calls f for the node and everything under it.
func (n *Node) Walk(f func(*Node)) {
	f(n)
	for _, s := range n.Subs {
		s.Walk(f)
	}
}

// Literals returns the texts of the literals under the rule, without going into other rules.
func (g *Grammar) Literals(rule string) []string {
	var out []string
	g.Rules[rule].Walk(func(n *Node) {
		if n.Kind == Lit {
			out = append(out, n.Text)
		}
	})
	return out
}

// input is what the recogniser reads. Every function returns the place after the match, or -1.
type input interface {
	lit(text string, at int) int
	special(text string, at int) int
	// ref matches a rule the input knows itself; known is false for a rule that is to be followed in the grammar.
	ref(rule string, at int) (end int, known bool)
	// allowed is the place for what the notation cannot say about a rule.
	allowed(rule string, from, to int) bool
}

type place struct {
	n  *Node
	at int
}

type matcher struct {
	g    *Grammar
	in   input
	memo map[place][]int
}

func newMatcher(g *Grammar, in input) *matcher {
	return &matcher{g: g, in: in, memo: map[place][]int{}}
}

// whole: the rule describes the input from the start to size.
func (m *matcher) whole(rule string, size int) bool {
	return slices.Contains(m.match(&Node{Kind: Ref, Text: rule}, 0), size)
}

// match returns every place where the node may end when it begins at the given place.
func (m *matcher) match(n *Node, at int) []int {
	if n.Kind == Lit {
		if end := m.in.lit(n.Text, at); end >= 0 {
			return []int{end}
		}
		return nil
	}
	key := place{n, at}
	if ends, ok := m.memo[key]; ok {
		return ends
	}
	var ends []int
	add := func(end int) {
		if end >= 0 && !slices.Contains(ends, end) {
			ends = append(ends, end)
		}
	}
	switch n.Kind {
	case Special:
		add(m.in.special(n.Text, at))
	case Ref:
		if end, known := m.in.ref(n.Text, at); known {
			add(end)
			break
		}
		rule := m.g.Rules[n.Text]
		if rule == nil {
			panic("the grammar has no rule " + n.Text)
		}
		for _, end := range m.match(rule, at) {
			if m.in.allowed(n.Text, at, end) {
				add(end)
			}
		}
	case Seq:
		places := []int{at}
		for _, s := range n.Subs {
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
	case Alt:
		for _, s := range n.Subs {
			for _, end := range m.match(s, at) {
				add(end)
			}
		}
	case Opt:
		add(at)
		for _, end := range m.match(n.Subs[0], at) {
			add(end)
		}
	case Rep:
		add(at)
		for i := 0; i < len(ends); i++ {
			for _, end := range m.match(n.Subs[0], ends[i]) {
				add(end)
			}
		}
	case Except:
		not := m.match(n.Subs[1], at)
		for _, end := range m.match(n.Subs[0], at) {
			if !slices.Contains(not, end) {
				add(end)
			}
		}
	}
	m.memo[key] = ends
	return ends
}

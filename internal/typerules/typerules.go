// Package typerules reads rules about the types of a language, written down in a file, and checks programs with them. It knows nothing of
// slogic: a program comes as a tree of nodes, and the words of the language stand only in the forms of the rules. The tests use it to
// compare docs/types.rules with the package check; no program needs it.
package typerules

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Node is a part of a program: an expression, a command, a name.
type Node struct {
	Kind string   // what it is; the same construct has the same kind in a form and in a program
	Text string   // the operator, the name or the value, when the kind alone does not say everything
	Is   []string // the rules of the grammar the node can stand for: Expression, Variable …
	Subs []*Node
	At   int    // the place in the source
	Part string // in a form: the name of the part that stands here
}

// Rules is a file of rules.
type Rules struct {
	Types     []string
	Groups    []Group
	Scopes    []string // kinds of nodes that hold commands in order and forget the names added inside
	Relations []*Relation
	Rules     []*Rule
}

// Group is a name for several types.
type Group struct {
	Name  string
	Types []string
}

// Relation says something about types, such as: S fits T.
type Relation struct {
	Shape  []string // the words; a place for a type is ""
	Sign   string   // how mathematics writes it, in LaTeX, with # for every type; may be empty
	Holds  []Fact
	tuples [][]string
}

// Fact is one line of a relation: types, groups and variables in the places of its shape.
type Fact struct {
	Terms []string
	If    [][2]string // a variable and the group it belongs to
	line  int
}

// Rule says when a form is right, what type it has and which name it adds.
type Rule struct {
	Name  string
	Forms []string
	Parts [][2]string // the name of a part and the rule of the grammar
	Conds []Cond
	Type  string // empty for a command
	Add   *[2]string
	forms []*Node
	line  int
}

// Cond is a condition of a rule.
type Cond struct {
	Kind  string // "type" (a : T), "relation", "known", "new" or "check"
	Part  string
	Terms []string
	Rel   *Relation
}

func (c *Relation) places() (n int) {
	for _, w := range c.Shape {
		if w == "" {
			n++
		}
	}
	return n
}

// isVar: a name with a capital letter stands for any type.
func isVar(s string) bool { return s != "" && unicode.IsUpper([]rune(s)[0]) }

type field struct {
	name, value string
	line        int
}

// fields splits the file. A field begins a line and ends with the first colon; an indented line goes on with the field above.
func fields(src string) (out []field, err error) {
	for i, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		text := strings.TrimSpace(line)
		switch {
		case text == "" || strings.HasPrefix(line, "#"):
		case line[0] == ' ' || line[0] == '\t':
			if len(out) == 0 {
				return nil, fmt.Errorf("line %d: an indented line has no field above it", i+1)
			}
			out[len(out)-1].value += " " + text
		default:
			name, value, ok := strings.Cut(line, ":")
			if !ok {
				return nil, fmt.Errorf("line %d: a field ends with a colon", i+1)
			}
			out = append(out, field{name, strings.TrimSpace(value), i + 1})
		}
	}
	return out, nil
}

func list(s string) []string {
	var out []string
	for _, item := range strings.Split(s, ",") {
		out = append(out, strings.TrimSpace(item))
	}
	return out
}

// Parse reads the rules. form turns a form into a tree; parts tells it which names in the form are parts, and of what kind.
func Parse(src string, form func(text string, parts map[string]string) (*Node, error)) (*Rules, error) {
	all, err := fields(src)
	if err != nil {
		return nil, err
	}
	r := &Rules{}
	var rule *Rule
	var rel *Relation
	for _, f := range all {
		if err := r.field(f, &rule, &rel); err != nil {
			return nil, fmt.Errorf("line %d: %s: %w", f.line, f.name, err)
		}
	}
	for _, rel := range r.Relations {
		for _, fact := range rel.Holds {
			if err := r.expand(rel, fact); err != nil {
				return nil, fmt.Errorf("line %d: %w", fact.line, err)
			}
		}
	}
	for _, rule := range r.Rules {
		if err := r.finish(rule, form); err != nil {
			return nil, fmt.Errorf("line %d: rule %s: %w", rule.line, rule.Name, err)
		}
	}
	return r, nil
}

func (r *Rules) field(f field, rule **Rule, rel **Relation) error {
	if f.value == "" {
		return fmt.Errorf("the field is empty")
	}
	switch f.name {
	case "types":
		r.Types = append(r.Types, list(f.value)...)
		return nil
	case "scope":
		r.Scopes = append(r.Scopes, list(f.value)...)
		return nil
	case "group":
		name, types, ok := strings.Cut(f.value, "=")
		if !ok {
			return fmt.Errorf("write name = type, type")
		}
		g := Group{Name: strings.TrimSpace(name)}
		for _, t := range list(types) {
			members := r.members(t)
			if members == nil {
				return fmt.Errorf("no type and no group is named %s", t)
			}
			g.Types = append(g.Types, members...)
		}
		if r.members(g.Name) != nil || isVar(g.Name) {
			return fmt.Errorf("%s cannot name a group", g.Name)
		}
		r.Groups = append(r.Groups, g)
		return nil
	case "relation":
		*rel, *rule = &Relation{}, nil
		for _, w := range strings.Fields(f.value) {
			if isVar(w) {
				w = ""
			}
			(*rel).Shape = append((*rel).Shape, w)
		}
		r.Relations = append(r.Relations, *rel)
		return nil
	case "sign":
		if *rel == nil || strings.Count(f.value, "#") != (*rel).places() {
			return fmt.Errorf("write it under a relation, with # for every type")
		}
		(*rel).Sign = f.value
		return nil
	case "holds":
		if *rel == nil {
			return fmt.Errorf("there is no relation above")
		}
		terms := (*rel).match(f.value)
		if terms == nil {
			return fmt.Errorf("%q does not have the shape of the relation", f.value)
		}
		(*rel).Holds = append((*rel).Holds, Fact{Terms: terms, line: f.line})
		return nil
	case "rule":
		*rule, *rel = &Rule{Name: f.value, line: f.line}, nil
		if slices.ContainsFunc(r.Rules, func(o *Rule) bool { return o.Name == f.value }) {
			return fmt.Errorf("the name stands twice")
		}
		r.Rules = append(r.Rules, *rule)
		return nil
	}
	if *rel != nil && f.name == "if" && len((*rel).Holds) > 0 {
		v, group, ok := pair(f.value)
		if !ok || !isVar(v) || r.members(group) == nil {
			return fmt.Errorf("after holds: write S : group")
		}
		fact := &(*rel).Holds[len((*rel).Holds)-1]
		fact.If = append(fact.If, [2]string{v, group})
		return nil
	}
	if *rule == nil {
		return fmt.Errorf("the field is unknown here")
	}
	u := *rule
	switch f.name {
	case "form":
		u.Forms = append(u.Forms, f.value)
	case "parts":
		for _, p := range list(f.value) {
			name, kind, ok := strings.Cut(p, "=")
			if !ok {
				return fmt.Errorf("write name = Rule")
			}
			u.Parts = append(u.Parts, [2]string{strings.TrimSpace(name), strings.TrimSpace(kind)})
		}
	case "if":
		if part, t, ok := pair(f.value); ok {
			u.Conds = append(u.Conds, Cond{Kind: "type", Part: part, Terms: []string{t}})
			break
		}
		for _, rel := range r.Relations {
			if terms := rel.match(f.value); terms != nil {
				u.Conds = append(u.Conds, Cond{Kind: "relation", Terms: terms, Rel: rel})
				return nil
			}
		}
		return fmt.Errorf("%q is neither part : type nor a relation declared above", f.value)
	case "known":
		part, t, ok := pair(f.value)
		if !ok {
			return fmt.Errorf("write x : T")
		}
		u.Conds = append(u.Conds, Cond{Kind: "known", Part: part, Terms: []string{t}})
	case "new", "check":
		u.Conds = append(u.Conds, Cond{Kind: f.name, Part: f.value})
	case "type":
		if u.Type != "" {
			return fmt.Errorf("the rule has a type already")
		}
		u.Type = f.value
	case "add":
		part, t, ok := pair(f.value)
		if !ok || u.Add != nil {
			return fmt.Errorf("write x : T, once in a rule")
		}
		u.Add = &[2]string{part, t}
	default:
		return fmt.Errorf("there is no such field")
	}
	return nil
}

// pair splits x : T.
func pair(s string) (left, right string, ok bool) {
	w := strings.Fields(s)
	if len(w) != 3 || w[1] != ":" {
		return "", "", false
	}
	return w[0], w[2], true
}

// match returns the words that stand in the places of the relation, or nil.
func (c *Relation) match(s string) []string {
	words := strings.Fields(s)
	if len(words) != len(c.Shape) {
		return nil
	}
	var terms []string
	for i, w := range words {
		if c.Shape[i] == "" {
			terms = append(terms, w)
		} else if c.Shape[i] != w {
			return nil
		}
	}
	return terms
}

// members: the types a word stands for, a type or a group; nil when it is neither.
func (r *Rules) members(word string) []string {
	if slices.Contains(r.Types, word) {
		return []string{word}
	}
	for _, g := range r.Groups {
		if g.Name == word {
			return g.Types
		}
	}
	return nil
}

// expand writes out a fact for every type its variables and groups stand for.
func (r *Rules) expand(rel *Relation, fact Fact) error {
	var walk func(i int, vars map[string]string, tuple []string) error
	walk = func(i int, vars map[string]string, tuple []string) error {
		if i == len(fact.Terms) {
			if !slices.ContainsFunc(rel.tuples, func(t []string) bool { return slices.Equal(t, tuple) }) {
				rel.tuples = append(rel.tuples, slices.Clone(tuple))
			}
			return nil
		}
		term := fact.Terms[i]
		choices := r.members(term)
		if isVar(term) {
			choices = r.Types
			if v := vars[term]; v != "" {
				choices = []string{v}
			}
		}
		if choices == nil {
			return fmt.Errorf("no type and no group is named %s", term)
		}
		for _, t := range choices {
			if isVar(term) {
				if slices.ContainsFunc(fact.If, func(c [2]string) bool { return c[0] == term && !slices.Contains(r.members(c[1]), t) }) {
					continue
				}
				if vars[term] == "" {
					vars[term] = t
					defer delete(vars, term)
				} else if len(choices) > 1 {
					vars[term] = t
				}
			}
			if err := walk(i+1, vars, append(tuple, t)); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(0, map[string]string{}, nil)
}

// finish checks that every name of the rule means something and reads its forms.
func (r *Rules) finish(u *Rule, form func(string, map[string]string) (*Node, error)) error {
	parts, used, bound, times := map[string]string{}, map[string]bool{}, map[string]bool{}, map[string]int{}
	for _, p := range u.Parts {
		if parts[p[0]] != "" {
			return fmt.Errorf("the part %s stands twice", p[0])
		}
		parts[p[0]] = p[1]
		if isVar(p[0]) {
			bound[p[0]] = true
			times[p[0]]++
		}
	}
	part := func(name string) error {
		if parts[name] == "" || isVar(name) {
			return fmt.Errorf("the rule has no part %s", name)
		}
		used[name] = true
		return nil
	}
	term := func(t string, binds bool) error {
		switch {
		case isVar(t):
			if !binds && !bound[t] {
				return fmt.Errorf("nothing says what %s is", t)
			}
			bound[t], used[t] = true, true
			times[t]++
		case r.members(t) == nil:
			return fmt.Errorf("no type and no group is named %s", t)
		case !binds && !slices.Contains(r.Types, t):
			return fmt.Errorf("%s is a group and not one type", t)
		}
		return nil
	}
	for _, c := range u.Conds {
		if c.Kind != "relation" {
			if err := part(c.Part); err != nil {
				return err
			}
		}
		for _, t := range c.Terms {
			if err := term(t, true); err != nil {
				return err
			}
		}
	}
	if u.Type != "" {
		if err := term(u.Type, false); err != nil {
			return err
		}
	}
	if u.Add != nil {
		if err := part(u.Add[0]); err != nil {
			return err
		}
		if err := term(u.Add[1], false); err != nil {
			return err
		}
	}
	for _, c := range u.Conds {
		for _, t := range c.Terms {
			if times[t] == 1 {
				return fmt.Errorf("%s stands only once, so it says nothing", t)
			}
		}
	}
	if len(u.Forms) == 0 {
		return fmt.Errorf("the rule has no form")
	}
	for _, text := range u.Forms {
		n, err := form(text, parts)
		if err != nil {
			return fmt.Errorf("form %q: %w", text, err)
		}
		found := map[string]bool{}
		n.walk(func(n *Node) { found[n.Part] = true })
		for name := range parts {
			if !found[name] {
				return fmt.Errorf("the part %s does not stand in the form %q", name, text)
			}
		}
		u.forms = append(u.forms, n)
	}
	for _, p := range u.Parts {
		// a literal has a part only to say what the form is
		if !used[p[0]] && len(u.Conds) > 0 {
			return fmt.Errorf("nothing is said about the part %s", p[0])
		}
	}
	return nil
}

func (n *Node) walk(f func(*Node)) {
	f(n)
	for _, s := range n.Subs {
		s.walk(f)
	}
}

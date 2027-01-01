package typerules

import (
	"fmt"
	"slices"
	"strings"
)

// Problem is a place that no rule describes.
type Problem struct {
	At  int
	Msg string
	// Ambiguous: several rules describe the place and give different types. That is a mistake in the rules, not in the program.
	Ambiguous bool
}

func (p *Problem) Error() string { return p.Msg }

type result struct {
	t       string
	problem *Problem
}

type checker struct {
	r     *Rules
	names []map[string]string // the names known now, from the outer scope to the inner one
	done  map[*Node]result    // a node is read with the same names every time, so its answer is remembered
	used  map[string]bool
}

// Check checks a program and returns its type (empty for commands) and the first problem. used, when not nil, collects the names of the
// rules that described something.
func (r *Rules) Check(n *Node, used map[string]bool) (string, *Problem) {
	c := &checker{r: r, done: map[*Node]result{}, names: []map[string]string{{}}, used: used}
	return c.node(n)
}

func (c *checker) node(n *Node) (string, *Problem) {
	if slices.Contains(c.r.Scopes, n.Kind) {
		c.names = append(c.names, map[string]string{})
		defer func() { c.names = c.names[:len(c.names)-1] }()
		for _, s := range n.Subs {
			if _, problem := c.node(s); problem != nil {
				return "", problem
			}
		}
		return "", nil
	}
	if r, ok := c.done[n]; ok {
		return r.t, r.problem
	}
	t, problem := c.rules(n)
	c.done[n] = result{t, problem}
	return t, problem
}

// binding is what the names of a rule stand for in one place of a program.
type binding struct {
	parts map[string]*Node
	types map[string]string
}

func (c *checker) rules(n *Node) (string, *Problem) {
	type answer struct {
		rule *Rule
		t    string
		name string // the name the rule adds, and its type
		add  string
	}
	var found []answer
	var inner *Problem
	var tried []string
	for _, u := range c.r.Rules {
		for _, form := range u.forms {
			b := binding{map[string]*Node{}, map[string]string{}}
			if !c.match(u, form, n, b) {
				continue
			}
			tried = append(tried, u.Name)
			problem := c.solve(u.Conds, b, func() {
				a := answer{rule: u, t: b.types[u.Type]}
				if a.t == "" {
					a.t = u.Type
				}
				if u.Add != nil {
					a.name = b.parts[u.Add[0]].Text
					if a.add = b.types[u.Add[1]]; a.add == "" {
						a.add = u.Add[1]
					}
				}
				if !slices.ContainsFunc(found, func(o answer) bool { return o.t == a.t && o.add == a.add }) {
					found = append(found, a)
				}
				if c.used != nil {
					c.used[u.Name] = true
				}
			})
			if inner == nil {
				inner = problem
			}
		}
	}
	switch {
	case inner != nil:
		return "", inner
	case len(found) > 1:
		return "", &Problem{At: n.At, Ambiguous: true, Msg: fmt.Sprintf("%s %s: the rules %s and %s give different answers", n.Kind, n.Text, found[0].rule.Name, found[1].rule.Name)}
	case len(found) == 1:
		if found[0].name != "" {
			c.names[len(c.names)-1][found[0].name] = found[0].add
		}
		return found[0].t, nil
	case len(tried) == 0:
		return "", &Problem{At: n.At, Msg: strings.TrimSpace("no rule has the form of " + n.Kind + " " + n.Text)}
	}
	return "", &Problem{At: n.At, Msg: strings.TrimSpace(n.Kind+" "+n.Text) + ": the conditions of no rule are met; tried " + strings.Join(slices.Compact(tried), ", ")}
}

// match compares a form with a place of the program and notes what its parts are.
func (c *checker) match(u *Rule, form, n *Node, b binding) bool {
	if form.Part != "" {
		for _, p := range u.Parts {
			if p[0] != form.Part {
				continue
			}
			if !slices.Contains(n.Is, p[1]) {
				return false
			}
			b.parts[form.Part] = n
			if isVar(form.Part) {
				if !slices.Contains(c.r.Types, n.Text) {
					return false
				}
				b.types[form.Part] = n.Text
			}
			return true
		}
		return false
	}
	if form.Kind != n.Kind || form.Text != n.Text || len(form.Subs) != len(n.Subs) {
		return false
	}
	for i := range form.Subs {
		if !c.match(u, form.Subs[i], n.Subs[i], b) {
			return false
		}
	}
	return true
}

// solve calls found for every way to meet all the conditions. A problem inside a part ends it.
func (c *checker) solve(conds []Cond, b binding, found func()) *Problem {
	if len(conds) == 0 {
		found()
		return nil
	}
	cond, rest := conds[0], conds[1:]
	switch cond.Kind {
	case "type":
		t, problem := c.node(b.parts[cond.Part])
		if problem != nil {
			return problem
		}
		return c.unify(cond.Terms, []string{t}, b, func() *Problem { return c.solve(rest, b, found) })
	case "known":
		name := b.parts[cond.Part].Text
		for i := len(c.names) - 1; i >= 0; i-- {
			if t := c.names[i][name]; t != "" {
				return c.unify(cond.Terms, []string{t}, b, func() *Problem { return c.solve(rest, b, found) })
			}
		}
		return nil
	case "new":
		if c.names[len(c.names)-1][b.parts[cond.Part].Text] != "" {
			return nil
		}
		return c.solve(rest, b, found)
	case "check":
		if _, problem := c.node(b.parts[cond.Part]); problem != nil {
			return problem
		}
		return c.solve(rest, b, found)
	}
	for _, tuple := range cond.Rel.tuples {
		if problem := c.unify(cond.Terms, tuple, b, func() *Problem { return c.solve(rest, b, found) }); problem != nil {
			return problem
		}
	}
	return nil
}

// unify goes on with next when the terms can stand for these types: a type for itself, a group for its members, a variable for one type
// in the whole rule.
func (c *checker) unify(terms, types []string, b binding, next func() *Problem) *Problem {
	var fresh []string
	defer func() {
		for _, v := range fresh {
			delete(b.types, v)
		}
	}()
	for i, term := range terms {
		switch {
		case !isVar(term):
			if !slices.Contains(c.r.members(term), types[i]) {
				return nil
			}
		case b.types[term] == "":
			if types[i] == "" {
				return nil
			}
			b.types[term] = types[i]
			fresh = append(fresh, term)
		case b.types[term] != types[i]:
			return nil
		}
	}
	return next()
}

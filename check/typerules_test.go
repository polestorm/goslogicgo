package check

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/internal/ebnf"
	"github.com/polestorm/goslogicgo/internal/typerules"
	"github.com/polestorm/goslogicgo/syntax"
)

// ADR 0001 point 204: docs/types.rules says the types of slogic as rules, and these tests compare it with the check.

const rulesFile = "../docs/types.rules"

// ruleTree turns the tree of slogic into the tree the rules are about. parts has the places where a form holds a part.
type ruleTree struct {
	parts map[int]string
	kinds map[string]string
	err   error // the first thing the rules do not cover
}

func (r *ruleTree) outside(what any) *typerules.Node {
	if r.err == nil {
		r.err = fmt.Errorf("the rules do not cover %T", what)
	}
	return &typerules.Node{Kind: "?"}
}

func (r *ruleTree) leaf(kind, text string, at int, is ...string) *typerules.Node {
	return &typerules.Node{Kind: kind, Text: text, At: at, Is: is, Part: r.parts[at]}
}

func (r *ruleTree) expr(x syntax.Expr) *typerules.Node {
	node := func(kind, text string, at int, subs ...*typerules.Node) *typerules.Node {
		return &typerules.Node{Kind: kind, Text: text, At: at, Is: []string{"Expression"}, Subs: subs}
	}
	switch x := x.(type) {
	case *syntax.NumberLit:
		if x.Decimal {
			return r.leaf("Number", x.Text, x.Pos.Offset, "Expression", "Decimal")
		}
		return r.leaf("Number", x.Text, x.Pos.Offset, "Expression", "Integer")
	case *syntax.StringLit:
		for _, p := range x.Parts {
			if p.Expr != nil {
				return r.outside(p)
			}
		}
		return r.leaf("Text", "", x.Pos.Offset, "Expression", "Text")
	case *syntax.BoolLit:
		return node("Bool", fmt.Sprint(x.Value), x.Pos.Offset)
	case *syntax.NullLit:
		return node("Null", "", x.Pos.Offset)
	case *syntax.VarRef:
		return r.leaf("Variable", strings.ToLower(x.Name.Text), x.Name.Pos.Offset, "Expression", "Variable")
	case *syntax.ParenExpr:
		return node("Parentheses", "", x.Pos.Offset, r.expr(x.X))
	case *syntax.UnaryExpr:
		return node("Unary", x.Op, x.Pos.Offset, r.expr(x.X))
	case *syntax.BinaryExpr:
		return node("Binary", x.Op, x.Pos.Offset, r.expr(x.X), r.expr(x.Y))
	case *syntax.CondExpr:
		return node("Choice", "", x.Pos.Offset, r.expr(x.Cond), r.expr(x.Then), r.expr(x.Else))
	}
	return r.outside(x)
}

func (r *ruleTree) stmt(s syntax.Stmt) *typerules.Node {
	switch s := s.(type) {
	case *syntax.Block:
		b := r.leaf("Block", "", s.Pos.Offset, "Block")
		for _, s := range s.Stmts {
			b.Subs = append(b.Subs, r.stmt(s))
		}
		return b
	case *syntax.LetStmt:
		n := &typerules.Node{Kind: "Let", At: s.Pos.Offset}
		n.Subs = append(n.Subs, r.leaf("Variable", strings.ToLower(s.Name.Text), s.Name.Pos.Offset, "Variable"))
		if s.Type != nil {
			n.Kind = "Let with a type"
			n.Subs = append(n.Subs, r.leaf("Type", strings.ToLower(s.Type.Text), s.Type.Pos.Offset, "Type"))
		}
		n.Subs = append(n.Subs, r.expr(s.Value))
		return n
	case *syntax.AssignStmt:
		return &typerules.Node{Kind: "Assignment", At: s.Pos.Offset, Subs: []*typerules.Node{r.expr(s.Target), r.expr(s.Value)}}
	case *syntax.IfStmt:
		n := r.leaf("If", "", s.Pos.Offset, "If")
		n.Subs = append(n.Subs, r.expr(s.Cond), r.stmt(s.Then))
		if s.Else != nil {
			n.Subs = append(n.Subs, r.stmt(s.Else))
		}
		return n
	}
	return r.outside(s)
}

// stand are pieces of slogic that stand for a part of a form while the parser reads it.
var stand = map[string]string{"Expression": "$p", "Variable": "$p", "Integer": "1", "Decimal": "1.5", "Text": `"p"`, "Type": "int", "Block": "{ }", "If": "if true { }"}

// ruleForm reads a form as slogic, with a piece of slogic in the place of every part.
func ruleForm(text string, parts map[string]string) (*typerules.Node, error) {
	toks, errs := syntax.Tokens([]byte(text), false, 1)
	if len(errs) > 0 {
		return nil, errs[0]
	}
	var first []*syntax.Error
	for _, frame := range []string{"form [W]; on show { let $f = ", "form [W]; on show { "} {
		var b strings.Builder
		b.WriteString(frame)
		tree := &ruleTree{parts: map[int]string{}}
		for _, t := range toks[:len(toks)-1] {
			piece := text[t.Pos.Offset:t.End]
			if kind := parts[piece]; kind != "" {
				if stand[kind] == "" {
					return nil, fmt.Errorf("the test does not know how to write %s", kind)
				}
				tree.parts[b.Len()] = piece
				piece = stand[kind]
			}
			b.WriteString(piece + " ")
		}
		if strings.Contains(frame, "let") {
			b.WriteString(";")
		}
		b.WriteString(" }")
		file, errs := syntax.Parse([]byte(b.String()), syntax.Options{})
		if len(errs) > 0 {
			first = append(first, errs[0])
			continue
		}
		s := file.Decls[1].(*syntax.HandlerDecl).Body.Stmts[0]
		if strings.Contains(frame, "let") {
			return tree.expr(s.(*syntax.LetStmt).Value), tree.err
		}
		return tree.stmt(s), tree.err
	}
	return nil, first[len(first)-1]
}

func mustRules(t testing.TB) *typerules.Rules {
	t.Helper()
	src, err := os.ReadFile(rulesFile)
	if err != nil {
		t.Fatal(err)
	}
	r, err := typerules.Parse(string(src), ruleForm)
	if err != nil {
		t.Fatalf("%s: %v", rulesFile, err)
	}
	return r
}

// typeErrors are the errors of the check that the rules cover.
var typeErrors = []string{ErrTypeMismatch, ErrNarrowing, ErrCondition, ErrNullNeedsType, ErrUnknownVariable, ErrDuplicateVariable, syntax.ErrTooManyErrors}

// compareTypes checks that the rules and the check give the same answer about the commands of an event, and returns that answer.
func compareTypes(t testing.TB, r *typerules.Rules, used map[string]bool, body string) bool {
	t.Helper()
	src := "form [W]; on show { " + body + " }"
	file, errs := syntax.Parse([]byte(src), syntax.Options{})
	if len(errs) > 0 {
		t.Fatalf("%v\n%s", errs[0], body)
	}
	tree := &ruleTree{}
	node := tree.stmt(file.Decls[1].(*syntax.HandlerDecl).Body)
	if tree.err != nil {
		t.Fatalf("%v\n%s", tree.err, body)
	}
	_, problem := r.Check(node, used)
	if problem != nil && problem.Ambiguous {
		t.Errorf("%v\n%s", problem, body)
		return false
	}
	problems, err := Program(fstest.MapFS{
		"app.slogic": {Data: []byte("start [W];\n")}, "W.sform.xml": {Data: []byte("<form/>")}, "W.slogic": {Data: []byte(src)},
	}, Options{Forms: testForm})
	if err != nil {
		t.Fatal(err)
	}
	var wrong []Problem
	for _, p := range problems {
		if p.Warning || p.File != "W.slogic" {
			continue
		}
		if !slices.Contains(typeErrors, p.Code) {
			t.Fatalf("the program has an error of another kind: %v\n%s", p, body)
		}
		wrong = append(wrong, p)
	}
	if (problem == nil) != (len(wrong) == 0) {
		t.Errorf("the rules say %v, the check %v\n%s", problem, wrong, body)
	}
	return problem == nil
}

var (
	ruleTypes = []string{"text", "int", "decimal", "bool", "date", "datetime", "file"}
	operators = []string{"+", "-", "*", "/", "==", "!=", "<", "<=", ">", ">=", "and", "or", "??"}
)

// everyType declares a variable of every type: $text, $int …
func everyType() string {
	var b strings.Builder
	for _, t := range ruleTypes {
		fmt.Fprintf(&b, "let $%s: %s = null; ", t, t)
	}
	return b.String()
}

// TestTypeRulesPairs: the rules and the check agree about every operator with every pair of types, put into a variable of every type.
// REQ: TYPE-030, TYPE-031
func TestTypeRulesPairs(t *testing.T) {
	r, used := mustRules(t), map[string]bool{}
	atoms := []string{"1", "1.5", `"a"`, "true", "false", "null", "(null + 1)"}
	for _, typ := range ruleTypes {
		atoms = append(atoms, "$"+typ)
	}
	var exprs []string
	for _, a := range atoms {
		exprs = append(exprs, a, "-"+a, "not "+a)
		for _, b := range atoms {
			for _, op := range operators {
				exprs = append(exprs, a+" "+op+" "+b)
			}
			exprs = append(exprs, "if $bool { "+a+" } else { "+b+" }")
		}
	}
	right, all := 0, 0
	for i, x := range exprs {
		if testing.Short() && i%7 != 0 && i > 200 {
			continue
		}
		bodies := []string{"let $r = " + x + ";", "if " + x + " { }"}
		for _, typ := range ruleTypes {
			bodies = append(bodies, "let $r: "+typ+" = "+x+";")
			if !strings.Contains(x, " ") {
				bodies = append(bodies, "$"+typ+" = "+x+";", "if "+x+" { } else { }", "if "+x+" { } else if "+x+" { }")
			}
		}
		for _, body := range bodies {
			all++
			if compareTypes(t, r, used, everyType()+body) {
				right++
			}
		}
	}
	t.Logf("%d programs, %d right", all, right)
	for _, u := range r.Rules {
		if !used[u.Name] && !testing.Short() {
			t.Errorf("no program used the rule %s", u.Name)
		}
	}
}

// TestTypeRulesGrammar: the parts of the rules are rules of the grammar, and none has the name of a word of the language.
func TestTypeRulesGrammar(t *testing.T) {
	src, err := os.ReadFile("../docs/grammar.ebnf")
	if err != nil {
		t.Fatal(err)
	}
	g, err := ebnf.Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	words := g.Words()
	for _, u := range mustRules(t).Rules {
		for _, p := range u.Parts {
			if g.Rules[p[1]] == nil {
				t.Errorf("rule %s: the grammar has no rule %s", u.Name, p[1])
			}
			if slices.Contains(words, p[0]) {
				t.Errorf("rule %s: the part %s has the name of a word of the language", u.Name, p[0])
			}
		}
	}
}

const typesPage = `
# The types of slogic

<!-- Written by go test ./check -run TestTypeRulesPage -rules.update from docs/types.rules. Change that file, not this one. -->

The values, variables, operators and conditions of the simple types. The source is [types.rules](types.rules), which is easier to
read for a programmer; this page says the same in the notation of mathematics. The tests compare the source with the check of types.

Above the line stand the conditions, below it what follows from them. Γ holds the names known in this place, with their types.

| Sign | Meaning |
|---|---|
| Γ ⊢ a : T | with the names of Γ, a has the type T |
| Γ ⊢ b | with the names of Γ, the command b is right |
| (x : T) ∈ Γ | the name x is known and has the type T |
| x ∉ Γ with the index block | the name x is not declared yet in this block |
| ⇒ Γ, x : T | from here on x is known too |
| S ⇝ T | a value of type S may be put where T is expected |
| S ∼ T | the two may be compared |
| S ⊔ T = U | a value that is either S or T has the type U |
`

var rulesUpdate = flag.Bool("rules.update", false, "write docs/types.md again")

// TestTypeRulesPage: docs/types.md is made from docs/types.rules.
func TestTypeRulesPage(t *testing.T) {
	want := mustRules(t).Page(typesPage)
	if *rulesUpdate {
		if err := os.WriteFile("../docs/types.md", []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile("../docs/types.md")
	if err != nil || string(got) != want {
		t.Errorf("docs/types.md is out of date (%v); run go test ./check -run TestTypeRulesPage -rules.update", err)
	}
}

// ruleWriter makes up commands out of variables, operators and blocks.
type ruleWriter struct{ *rand.Rand }

func (w ruleWriter) pick(list ...string) string { return list[w.IntN(len(list))] }

func (w ruleWriter) expr(depth int) string {
	if depth == 0 || w.IntN(4) == 0 {
		return w.pick("1", "2.5", `"a"`, "true", "null", "$a", "$b", "$c", "$d", "$e", "$int", "$decimal", "$text", "$bool", "$date", "$datetime")
	}
	switch w.IntN(9) {
	case 0:
		return "(not " + w.expr(depth-1) + ")"
	case 1:
		return "(-" + w.expr(depth-1) + ")"
	case 2:
		return "(if " + w.expr(depth-1) + " { " + w.expr(depth-1) + " } else { " + w.expr(depth-1) + " })"
	}
	return "(" + w.expr(depth-1) + " " + w.pick(operators...) + " " + w.expr(depth-1) + ")"
}

func (w ruleWriter) block(depth int) string {
	out := w.command(depth)
	for w.IntN(3) == 0 {
		out += w.command(depth)
	}
	return out
}

func (w ruleWriter) command(depth int) string {
	name := w.pick("$a", "$b", "$c", "$d", "$e", "$A")
	switch n := w.IntN(8); {
	case n < 3:
		return "let " + name + " = " + w.expr(w.IntN(3)) + "; "
	case n < 5:
		return "let " + name + ": " + w.pick(ruleTypes...) + " = " + w.expr(w.IntN(3)) + "; "
	case n < 6 || depth == 0:
		return name + " = " + w.expr(w.IntN(3)) + "; "
	case n < 7:
		return "if " + w.expr(1) + " { " + w.block(depth-1) + "} "
	}
	return "if " + w.expr(1) + " { " + w.block(depth-1) + "} else if " + w.expr(1) + " { " + w.block(depth-1) + "} else { " + w.block(depth-1) + "} "
}

var (
	rulesRounds = flag.Int("rules.rounds", 4000, "how many programs TestTypeRulesPrograms makes up")
	rulesSeed   = flag.Uint64("rules.seed", 1, "the seed of these programs")
)

// TestTypeRulesPrograms: the rules and the check agree about programs made up at random, with blocks inside blocks. A random program is
// nearly always wrong somewhere, so a right one grows command by command and keeps only what both accept.
func TestTypeRulesPrograms(t *testing.T) {
	r := mustRules(t)
	w := ruleWriter{rand.New(rand.NewPCG(*rulesSeed, 0))}
	body, right, longest := everyType(), 0, 0
	for range *rulesRounds {
		if t.Failed() {
			return
		}
		next := body + w.command(2)
		if compareTypes(t, r, nil, next) {
			right++
			body = next
			longest = max(longest, len(body))
		}
		if len(body) > 900 {
			body = everyType()
		}
	}
	t.Logf("%d programs, %d right, the longest %d characters", *rulesRounds, right, longest)
	if right < *rulesRounds/50 {
		t.Error("too few right programs to check anything")
	}
}

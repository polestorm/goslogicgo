package typerules

import (
	"strings"
	"testing"
)

// words reads a form or a program of a small language in which every construct is a list of words: "a plus b".
func wordsForm(text string, parts map[string]string) (*Node, error) {
	n := &Node{Kind: "Line", Is: []string{"Thing"}}
	for i, w := range strings.Fields(text) {
		s := &Node{Kind: "Word", Text: w, Is: []string{"Thing"}, At: i}
		if parts[w] != "" {
			s.Part = w
		}
		n.Subs = append(n.Subs, s)
	}
	if len(n.Subs) == 1 {
		return n.Subs[0], nil
	}
	return n, nil
}

const small = "types: int, text\nrule: One\nform: 1\ntype: int\nrule: Word\nform: w\ntype: text\n"

// TestSmallLanguage: the package checks a language that has nothing to do with slogic.
func TestSmallLanguage(t *testing.T) {
	r, err := Parse(small+"rule: Plus\nform: a plus b\nparts: a = Thing,\n  b = Thing\nif: a : int\nif: b : int\ntype: int\n", wordsForm)
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{"1 plus 1": "int", "1": "int", "w": "text", "1 plus w": "!", "1 minus 1": "!", "x": "!"} {
		n, _ := wordsForm(src, nil)
		got, problem := r.Check(n, nil)
		if (problem != nil) != (want == "!") || problem == nil && got != want {
			t.Errorf("%s: %q, %v; want %s", src, got, problem, want)
		}
	}
}

// TestAmbiguous: two rules with different answers are a mistake in the rules.
func TestAmbiguous(t *testing.T) {
	r, err := Parse(small+"rule: Again\nform: 1\ntype: text\n", wordsForm)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := wordsForm("1", nil)
	if _, problem := r.Check(n, nil); problem == nil || !problem.Ambiguous {
		t.Errorf("got %v", problem)
	}
}

// TestMistakes: a mistake in the file of rules is found when it is read.
func TestMistakes(t *testing.T) {
	plus := small + "rule: Plus\nform: a plus b\nparts: a = Thing, b = Thing\n"
	for src, want := range map[string]string{
		"rule":                                  "line 1: a field ends with a colon",
		"  x: 1":                                "line 1: an indented line",
		"form: 1":                               "line 1: form: the field is unknown here",
		"types:":                                "line 1: types: the field is empty",
		"types: int\ngroup: g = txt":            "line 2: group: no type and no group is named txt",
		"types: int\ngroup: int = int":          "int cannot name a group",
		small + "rule: One\nform: 2\ntype: int": "the name stands twice",
		small + "rule: Two\ntype: int":          "the rule has no form",
		small + "rule: Two\nform: 2\ntype: number":                                                        "no type and no group is named number",
		small + "rule: Two\nform: 2\ntype: T":                                                             "nothing says what T is",
		small + "rule: Two\nform: 2\nwhen: a : int":                                                       "there is no such field",
		small + "group: g = int, text\nrule: Two\nform: 2\ntype: g":                                       "g is a group and not one type",
		plus + "if: a : int\ntype: int":                                                                   "nothing is said about the part b",
		plus + "if: a : int\nif: b : T\ntype: int":                                                        "T stands only once",
		plus + "if: a : int\nif: c : int\ntype: int":                                                      "the rule has no part c",
		plus + "if: a likes b\ntype: int":                                                                 "neither part : type nor a relation",
		small + "rule: P\nform: a plus\nparts: a = Thing, b = Thing\nif: a : int\nif: b : int\ntype: int": "the part b does not stand in the form",
		"types: int\nrelation: S fits T\nholds: int goes int":                                             "does not have the shape of the relation",
		"types: int\nrelation: S fits T\nholds: int fits txt":                                             "line 3: no type and no group is named txt",
	} {
		if _, err := Parse(src, wordsForm); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q:\n  got  %v\n  want %s", src, err, want)
		}
	}
}

package syntax

import (
	"strings"
	"testing"
)

// REQ: API-006
func TestVocabulary(t *testing.T) {
	v := Vocab()
	words := map[string]Word{}
	for _, w := range v.Words {
		if _, twice := words[w.Name]; twice {
			t.Errorf("word %s is listed twice", w.Name)
		}
		words[w.Name] = w
		if w.Doc == "" || w.Kind == "" || len(w.Files) == 0 {
			t.Errorf("word %s lacks a description, a kind or its files", w.Name)
		}
		if w.Name != strings.ToLower(w.Name) {
			t.Errorf("word %s is not in lower case", w.Name)
		}
		if w.Insert != "" && strings.Count(w.Insert, Cursor) != 1 {
			t.Errorf("word %s: the pattern %q must mark the caret once", w.Name, w.Insert)
		}
		if w.Reserved != keywords[w.Name] {
			t.Errorf("word %s: Reserved does not follow the keyword list", w.Name)
		}
	}
	for _, k := range Keywords() {
		if _, ok := words[k]; !ok {
			t.Errorf("keyword %s has no entry in the vocabulary", k)
		}
	}
	for _, a := range Actions {
		if words[a].Kind != WordAction {
			t.Errorf("action %s is not described as an action", a)
		}
	}
	for _, name := range Types {
		if words[name].Kind != WordType {
			t.Errorf("type %s is not described as a type", name)
		}
	}

	functions := map[string]Function{}
	for _, f := range v.Functions {
		lower := strings.ToLower(f.Name)
		if _, twice := functions[lower]; twice {
			t.Errorf("function %s is listed twice", f.Name)
		}
		functions[lower] = f
		if f.Doc == "" || f.Result == "" || !strings.HasPrefix(f.Signature, f.Name) {
			t.Errorf("function %s lacks a description, a result or a signature that starts with its name", f.Name)
		}
		if !f.Code && !f.Query {
			t.Errorf("function %s may be called nowhere", f.Name)
		}
		if f.Aggregate && f.Code {
			t.Errorf("function %s: an aggregate works only in a query", f.Name)
		}
		known, inQuery := SQLFunctions[lower]
		switch {
		case lower == "extract" || lower == "cast": // own notation, not in the list
		case inQuery != f.Query:
			t.Errorf("function %s: Query is %v, the parser says %v", f.Name, f.Query, inQuery)
		case inQuery && (known.MinArgs != f.MinArgs || known.MaxArgs != f.MaxArgs || known.Aggregate != f.Aggregate):
			t.Errorf("function %s: arguments %d–%d, the parser has %d–%d", f.Name, f.MinArgs, f.MaxArgs, known.MinArgs, known.MaxArgs)
		}
	}
	for name := range SQLFunctions {
		if _, ok := functions[name]; !ok {
			t.Errorf("function %s has no entry in the vocabulary", name)
		}
	}

	events := map[string]bool{}
	for _, e := range v.Events {
		events[e.Name] = true
		if e.Doc == "" || len(e.Files) == 0 || strings.Count(e.Insert, Cursor) != 1 || !strings.HasPrefix(e.Insert, e.Name) {
			t.Errorf("event %q lacks a description, its files or a pattern that starts with its name", e.Name)
		}
		when, action, _ := strings.Cut(e.Name, " ")
		if when != "on" && !isAction(action) {
			t.Errorf("event %q names no action", e.Name)
		}
	}
	for _, a := range Actions {
		for _, when := range []string{"before ", "after "} {
			if !events[when+a] {
				t.Errorf("no entry for %q", when+a)
			}
		}
	}

	for _, p := range v.Properties {
		if p.Doc == "" || p.Owner == "" || p.Result == "" {
			t.Errorf("property %s lacks a description, an owner or a result", p.Name)
		}
	}

	// a copy: changing the result does not change the next one
	v.Words[0].Files[0] = "x"
	v.Functions[0].Name = "x"
	if again := Vocab(); again.Words[0].Files[0] == "x" || again.Functions[0].Name == "x" {
		t.Error("Vocab does not return a copy")
	}
}

package docs

import (
	"strings"
	"testing"
)

// TestGrammar: every chapter has a title and rules, every rule stands in the text of its chapter and in one chapter only, and only the
// list of reserved words has no diagram.
// REQ: API-008
func TestGrammar(t *testing.T) {
	chapters, err := Grammar()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var plain []string
	for _, c := range chapters {
		if c.Title == "The program file" && strings.Join(c.Uses, " ") != "Text Word Name FormName" {
			t.Errorf("%s uses %v", c.Title, c.Uses)
		}
	}
	for _, c := range chapters {
		if c.Title == "" || len(c.Names) == 0 {
			t.Errorf("an empty chapter: %+v", c)
		}
		for _, name := range c.Names {
			if seen[name] || !strings.Contains("\n"+c.Rules, "\n"+name+" = ") {
				t.Errorf("%s: the rule %s stands twice or is not in the text", c.Title, name)
			}
			seen[name] = true
		}
		if !c.Diagram {
			plain = append(plain, c.Title)
		}
	}
	for _, c := range chapters {
		for _, name := range c.Uses {
			if !seen[name] {
				t.Errorf("%s uses %s, which no chapter describes", c.Title, name)
			}
		}
	}
	if chapters[0].Title != "Files" || len(plain) != 1 || plain[0] != "Reserved words" {
		t.Errorf("the first chapter is %s, without a diagram are %v", chapters[0].Title, plain)
	}
}

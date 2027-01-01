package syntax

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gomermaidgo/mermaid"

	"github.com/polestorm/goslogicgo/internal/ebnf"
)

var updateGrammar = flag.Bool("grammar.update", false, "write docs/grammar.md and its diagrams from docs/grammar.ebnf")

// grammarPage writes the page with the grammar and a picture for each chapter, as file names under docs/.
func grammarPage(g *ebnf.Grammar) (map[string][]byte, error) {
	files := map[string][]byte{}
	var page, contents strings.Builder
	for i, s := range g.Sections {
		slug := strings.ReplaceAll(strings.ToLower(s.Title), " ", "-")
		picture := fmt.Sprintf("grammar/%02d-%s.svg", i+1, strings.ReplaceAll(slug, ",", ""))
		fmt.Fprintf(&contents, "- [%s](#%s): %s\n", s.Title, strings.ReplaceAll(slug, ",", ""), "`"+strings.Join(s.Rules, "`, `")+"`")
		fmt.Fprintf(&page, "\n## %s\n\n", s.Title)
		if s.Prose != "" {
			page.WriteString(s.Prose + "\n\n")
		}
		fmt.Fprintf(&page, "```ebnf\n%s```\n", s.Source)
		if s.Title == "Reserved words" {
			continue // a list of words; a picture would be one tall column
		}
		svg, err := mermaid.Render("railroad-ebnf-beta\n"+s.Source, mermaid.WithBackground("white"))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.Title, err)
		}
		files[picture] = svg
		fmt.Fprintf(&page, "\n![Syntax diagrams: %s](%s)\n", s.Title, picture)
	}
	files["grammar.md"] = []byte(`# The grammar of slogic

<!-- Written by a test from docs/grammar.ebnf. Do not edit: change that file and run
     go test ./syntax -run TestGrammarPage -grammar.update -->

This page gives the whole notation of a ` + "`.slogic`" + ` file: which characters make a word, which words make a statement and which statements make
a file. The source is [` + "`grammar.ebnf`" + `](grammar.ebnf), and the tests compare it with the parsers. What the notation
means is in the [specification](spec.md): the grammar does not say that types agree or that a field exists.

How to read a rule: ` + "`\"let\"`" + ` is written as it stands, ` + "`Expression`" + ` is another rule, ` + "`A | B`" + ` is one of the two, ` + "`[ A ]`" + ` may be left out, ` + "`{ A }`" + ` may
stand any number of times or not at all, ` + "`A - B`" + ` is an A that is not a B, and ` + "`? … ?`" + ` is described in words. How to read a diagram: go along
the line from the dot to the ring; rounded boxes are written as they stand, rectangles are other rules.

` + contents.String() + page.String())
	return files, nil
}

// TestGrammarPage: docs/grammar.md and its diagrams are what docs/grammar.ebnf gives.
// REQ: SYN-013
func TestGrammarPage(t *testing.T) {
	files, err := grammarPage(mustGrammar(t).Grammar)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := filepath.Glob("../docs/grammar/*.svg")
	for _, f := range old {
		if name := "grammar/" + filepath.Base(f); files[name] == nil {
			if *updateGrammar {
				os.Remove(f)
			} else {
				t.Errorf("docs/%s belongs to no chapter", name)
			}
		}
	}
	for name, want := range files {
		path := filepath.Join("../docs", name)
		if *updateGrammar {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if got, _ := os.ReadFile(path); !bytes.Equal(got, want) {
			t.Errorf("docs/%s is not up to date: go test ./syntax -run TestGrammarPage -grammar.update", name)
		}
	}
}

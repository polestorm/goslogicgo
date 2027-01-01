// Package docs gives programs the grammar of slogic, for example an editor that shows it in its help. The chapters come from
// docs/grammar.ebnf, which is built in, and are the same as on the page docs/grammar.md.
package docs

import (
	_ "embed"
	"slices"

	"github.com/polestorm/goslogicgo/internal/ebnf"
)

//go:embed grammar.ebnf
var grammar string

// Chapter is a chapter of the grammar.
type Chapter struct {
	Title string
	// Doc describes the chapter, in Markdown; it may be empty.
	Doc string
	// Rules is the text of the rules in EBNF, each ending with a line break. After a line "railroad-ebnf-beta" it is a diagram for
	// gomermaidgo.
	Rules string
	// Names are the names of the rules, in the order of the text.
	Names []string
	// Uses are the names of the rules that the chapter uses and another chapter describes, in the order of their first use.
	Uses []string
	// Diagram is false for a chapter that is only a long list of words, whose diagram would be one tall column.
	Diagram bool
}

// HowToReadRules explains the notation of the rules, in Markdown.
const HowToReadRules = "How to read a rule: `\"let\"` is written as it stands, `Expression` is another rule, `A | B` is one of the two, `[ A ]` may be left out, `{ A }` may\n" +
	"stand any number of times or not at all, `A - B` is an A that is not a B, and `? … ?` is described in words."

// HowToReadDiagrams explains the diagrams, in Markdown.
const HowToReadDiagrams = "How to read a diagram: go along\n" +
	"the line from the dot to the ring; rounded boxes are written as they stand, rectangles are other rules."

// Grammar returns the chapters of the grammar in the order of the file. An error means that the file built in is damaged; the tests make
// sure that it is not.
func Grammar() ([]Chapter, error) {
	g, err := ebnf.Parse(grammar)
	if err != nil {
		return nil, err
	}
	var out []Chapter
	for _, s := range g.Sections {
		c := Chapter{Title: s.Title, Doc: s.Prose, Rules: s.Source, Names: s.Rules, Diagram: s.Title != "Reserved words"}
		for _, name := range s.Rules {
			g.Rules[name].Walk(func(n *ebnf.Node) {
				if n.Kind == ebnf.Ref && !slices.Contains(c.Names, n.Text) && !slices.Contains(c.Uses, n.Text) {
					c.Uses = append(c.Uses, n.Text)
				}
			})
		}
		out = append(out, c)
	}
	return out, nil
}

//go:build sform

package main

import (
	"bytes"
	"html"

	"github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gomermaidgo/mermaid"
	"github.com/polestorm/goslogicgo/sformbind"
)

// Notatki formularzy: <note format="markdown"> zamienia na stronę gomdgo, a blok ```mermaid w takiej notatce
// i notatkę <note format="mermaid"> rysuje gomermaidgo jako SVG wstawione w stronę. sform i sformbind nie zależą
// od żadnego z tych modułów: narzędzie podaje konwerter przez sformbind.Markdown.

func init() { sformbind.Markdown = Markdown }

var notes = markdown.New(markdown.Config{CodeBlocks: map[string]markdown.CodeBlockFunc{"mermaid": diagram}})

// Markdown turns the Markdown text of a note into HTML; a block of the language mermaid becomes a drawing.
func Markdown(src []byte) []byte {
	out, err := notes.Render(src)
	if err != nil { // diagram nie zgłasza błędów, ale konwerter z punktem rozszerzenia może
		return markdown.Render(src)
	}
	return out
}

// diagram: rysunek jako SVG na białym tle, bo ma czarne kreski, a motywy bywają ciemne. Diagram, którego
// gomermaidgo nie narysuje, zostaje kodem z krótkim komunikatem, a nie znika ani nie psuje całej notatki.
func diagram(b markdown.CodeBlock) ([]byte, error) {
	svg, err := mermaid.Render(string(b.Code), mermaid.WithBackground("white"))
	var out bytes.Buffer
	if err != nil {
		out.WriteString(`<div class="slogic-diagram-error"><p>Diagram: ` + html.EscapeString(err.Error()) + `</p><pre><code>`)
		out.WriteString(html.EscapeString(string(b.Code)))
		out.WriteString("</code></pre></div>")
		return out.Bytes(), nil
	}
	out.WriteString(`<figure class="slogic-diagram">`)
	out.Write(svg)
	out.WriteString("</figure>")
	return out.Bytes(), nil
}

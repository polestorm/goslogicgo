//go:build sform

package main

import (
	"bytes"
	"html"

	"github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gomermaidgo/mermaid"
	"github.com/polestorm/goslogicgo/sformbind"
)

// Notes of forms: gomdgo turns <note format="markdown"> into a page, and gomermaidgo draws a ```mermaid block in
// such a note, and the note <note format="mermaid">, as SVG put into the page. sform and sformbind depend on
// neither of these modules: the tool passes the converter through sformbind.Markdown.

func init() { sformbind.Markdown = Markdown }

var notes = markdown.New(markdown.Config{CodeBlocks: map[string]markdown.CodeBlockFunc{"mermaid": diagram}})

// Markdown turns the Markdown text of a note into HTML; a block of the language mermaid becomes a drawing.
func Markdown(src []byte) []byte {
	out, err := notes.Render(src)
	if err != nil { // diagram reports no errors, but a converter with an extension point can
		return markdown.Render(src)
	}
	return out
}

// diagram: a drawing as SVG on a white background, because its lines are black and themes can be dark. A diagram
// that gomermaidgo cannot draw stays as code with a short message. It does not disappear or break the whole note.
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

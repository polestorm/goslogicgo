// Package label is an example of a library for slogic scripts: it draws a label as a picture. It uses the standard
// library only. tools/slrun/labels builds an slrun that has it.
package label

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/polestorm/goslogicgo/library"
)

// MaxLength is the number of characters a label holds.
const MaxLength = 24

// Library gives the functions to scripts: library label; in app.slogic.
var Library = library.Library{
	Name:    "label",
	Version: "v1.0.0",
	Doc:     "Draws labels as pictures.",
	Functions: []library.Function{
		{Name: "draw", Params: []string{"text"}, Func: draw, Doc: "A picture of the label, as an SVG file."},
		{Name: "fits", Params: []string{"text"}, Func: fits, Doc: "Whether the text can stand on a label."},
	},
}

// fits takes also an empty text, which stands on no label.
func fits(text *string) bool {
	return text != nil && *text != "" && utf8.RuneCountInString(*text) <= MaxLength && !strings.ContainsFunc(*text, unicode.IsControl)
}

func draw(text string) (library.File, error) {
	if !fits(&text) {
		return library.File{}, &library.Refusal{
			Code: "label.text",
			Text: fmt.Sprintf("A label holds up to %d characters in one line.", MaxLength),
			Texts: map[string]string{
				"pl": fmt.Sprintf("Na etykiecie mieszczą się najwyżej %d znaki w jednym wierszu.", MaxLength),
			},
		}
	}
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(text)); err != nil {
		return library.File{}, err
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 120" width="480" height="120">`+
		`<rect x="2" y="2" width="476" height="116" rx="8" fill="#fff" stroke="#000" stroke-width="3"/>`+
		`<text x="240" y="73" text-anchor="middle" font-family="monospace" font-size="32" fill="#000">%s</text></svg>`, escaped.String())
	return library.File{Name: "label.svg", Data: []byte(svg)}, nil
}

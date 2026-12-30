// Package barcode gives slogic programs the barcodes of gobarcodego: library barcode; in app.slogic, and then
// barcode.qr([Number]). The functions are listed in libraries/README.md.
package barcode

import (
	"errors"
	"fmt"
	"image/color"
	"strings"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
	"github.com/polestorm/godecimalgo/decimal"
	"github.com/polestorm/goslogicgo/library"
)

// Limits of the sizes a program may ask for.
const (
	MinModule = "0.1" // millimetres, in svg
	MaxModule = "10"
	MaxPixels = 40 // pixels for a module, in png
)

// kind is one kind of code. The name is at the same time the name of the function and the text for svg, png, fits and caption.
type kind struct {
	name    string
	title   string  // the name for a person
	module  float64 // millimetres of a module when the program does not give a size
	en, pl  string  // what this code accepts; the rest of the sentence of the message
	encode  func(data []byte) (*barcode.Symbol, error)
	element bool // the text is in the GS1 notation with brackets
}

var kinds = []kind{
	{"qr", "QR Code", 0.5, "any text", "dowolny tekst",
		func(d []byte) (*barcode.Symbol, error) { return qr.Encode(d, qr.Options{}) }, false},
	{"dataMatrix", "Data Matrix", 0.5, "any text", "dowolny tekst",
		func(d []byte) (*barcode.Symbol, error) { return datamatrix.Encode(d, datamatrix.Options{}) }, false},
	{"pdf417", "PDF417", 0.33, "any text", "dowolny tekst",
		func(d []byte) (*barcode.Symbol, error) { return pdf417.Encode(d, pdf417.Options{}) }, false},
	{"code128", "Code 128", 0.33, "letters without diacritics, digits and punctuation", "litery bez polskich znaków, cyfry i znaki przestankowe",
		bars(linear.Code128), false},
	{"ean13", "EAN-13", 0.33, "13 digits, or 12 without the check digit", "13 cyfr albo 12 bez cyfry kontrolnej", bars(linear.EAN13), false},
	{"ean8", "EAN-8", 0.33, "8 digits, or 7 without the check digit", "8 cyfr albo 7 bez cyfry kontrolnej", bars(linear.EAN8), false},
	{"upca", "UPC-A", 0.33, "12 digits, or 11 without the check digit", "12 cyfr albo 11 bez cyfry kontrolnej", bars(linear.UPCA), false},
	{"itf14", "ITF-14", 0.5, "14 digits, or 13 without the check digit", "14 cyfr albo 13 bez cyfry kontrolnej", bars(linear.ITF14), false},
	{"gs1qr", "GS1 QR Code", 0.5, elementsEN, elementsPL,
		func(d []byte) (*barcode.Symbol, error) { return qr.Encode(d, qr.Options{GS1: true}) }, true},
	{"gs1DataMatrix", "GS1 DataMatrix", 0.5, elementsEN, elementsPL,
		func(d []byte) (*barcode.Symbol, error) {
			return datamatrix.Encode(d, datamatrix.Options{GS1: true})
		}, true},
	{"gs1128", "GS1-128", 0.33, elementsEN, elementsPL, bars(linear.GS1128), true},
}

const (
	elementsEN = "GS1 elements such as (01)09506000134352(10)AB-12, with correct check digits"
	elementsPL = "elementy GS1, np. (01)09506000134352(10)AB-12, z poprawnymi cyframi kontrolnymi"
)

func bars(encode func([]byte, linear.Options) (*barcode.Symbol, error)) func([]byte) (*barcode.Symbol, error) {
	return func(d []byte) (*barcode.Symbol, error) { return encode(d, linear.Options{}) }
}

// Library is what a program gets with library barcode; in app.slogic.
var Library = library.Library{
	Name: "barcode",
	// the version of gobarcodego also decides about the drawing
	Version: library.ModuleVersion("github.com/polestorm/goslogicgo/libraries") + "+gobarcodego." + library.ModuleVersion("github.com/polestorm/gobarcodego"),
	Doc:     "Barcodes as pictures: QR Code, Data Matrix, PDF417, Code 128, EAN, UPC-A, ITF-14 and the GS1 variants.",
	Functions: append(shortcuts(),
		library.Function{Name: "svg", Params: []string{"kind", "text", "millimetres"}, Func: svg,
			Doc: "A barcode of the kind (\"qr\", \"ean13\"; the names of the other functions) as SVG, with the width of one module in millimetres."},
		library.Function{Name: "png", Params: []string{"kind", "text", "pixels"}, Func: png,
			Doc: "A barcode of the kind as a PNG picture, with the width of one module in pixels."},
		library.Function{Name: "fits", Params: []string{"kind", "text"}, Func: fits,
			Doc: "Whether the text can be written as a barcode of the kind; false for an empty text."},
		library.Function{Name: "caption", Params: []string{"kind", "text"}, Func: caption,
			Doc: "The text to print under a linear barcode, with the check digit; empty for a two-dimensional one."},
	),
}

// shortcuts: a function with the name of every kind, with the usual size.
func shortcuts() []library.Function {
	var out []library.Function
	for _, k := range kinds {
		out = append(out, library.Function{Name: k.name, Params: []string{"text"}, Doc: k.title + " as SVG, for " + k.en + ".",
			Func: func(text string) (library.File, error) { return k.svg(text, k.module) }})
	}
	return out
}

func find(name string) (kind, error) {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		if strings.EqualFold(k.name, name) {
			return k, nil
		}
		names[i] = k.name
	}
	// the author of the program writes the name of the kind, so it is an error of the program, not of the data
	return kind{}, fmt.Errorf("barcode.kind: %q is not a kind of barcode; the kinds are %s", name, strings.Join(names, ", "))
}

func (k kind) symbol(text string) (*barcode.Symbol, error) {
	data, err := []byte(text), error(nil)
	if k.element {
		data, err = gs1.Parse(text)
	}
	if err == nil && text == "" {
		err = &barcode.Error{Code: barcode.InvalidData, Message: "the text is empty"}
	}
	var sym *barcode.Symbol
	if err == nil {
		sym, err = k.encode(data)
	}
	var e *barcode.Error
	switch {
	case err == nil:
		return sym, nil
	case errors.As(err, &e) && e.Code == barcode.TooLarge:
		return nil, &library.Refusal{Code: "barcode.too-long",
			Text:  "The text is too long for " + k.title + ".",
			Texts: map[string]string{"pl": "Tekst jest za długi na kod " + k.title + "."}}
	case errors.As(err, &e) && e.Code == barcode.InvalidData:
		return nil, &library.Refusal{Code: "barcode.text",
			Text:  "This text cannot be written as " + k.title + ". It takes " + k.en + ".",
			Texts: map[string]string{"pl": "Tego tekstu nie da się zapisać jako kod " + k.title + ". Przyjmuje on " + k.pl + "."}}
	}
	return nil, err
}

func (k kind) svg(text string, module float64) (library.File, error) {
	sym, err := k.symbol(text)
	if err != nil {
		return library.File{}, err
	}
	// a white background: a black code on a dark window would be unreadable
	return library.File{Name: k.name + ".svg", Data: render.SVG(sym, render.Options{ModuleMM: module, Background: color.White})}, nil
}

func svg(name, text string, millimetres decimal.Decimal) (library.File, error) {
	k, err := find(name)
	if err != nil {
		return library.File{}, err
	}
	if millimetres.Cmp(decimal.MustParse(MinModule)) < 0 || millimetres.Cmp(decimal.MustParse(MaxModule)) > 0 {
		return library.File{}, fmt.Errorf("barcode.size: a module has from %s to %s millimetres, not %s", MinModule, MaxModule, millimetres)
	}
	var module float64
	if _, err := fmt.Sscan(millimetres.String(), &module); err != nil {
		return library.File{}, err
	}
	return k.svg(text, module)
}

func png(name, text string, pixels int64) (library.File, error) {
	k, err := find(name)
	if err != nil {
		return library.File{}, err
	}
	if pixels < 1 || pixels > MaxPixels {
		return library.File{}, fmt.Errorf("barcode.size: a module has from 1 to %d pixels, not %d", MaxPixels, pixels)
	}
	sym, err := k.symbol(text)
	if err != nil {
		return library.File{}, err
	}
	data, err := render.PNG(sym, int(pixels))
	return library.File{Name: k.name + ".png", Data: data}, err
}

func fits(name string, text *string) (bool, error) {
	k, err := find(name)
	if err != nil || text == nil {
		return false, err
	}
	_, err = k.symbol(*text)
	var refused *library.Refusal
	if errors.As(err, &refused) {
		return false, nil
	}
	return err == nil, err
}

func caption(name, text string) (*string, error) {
	k, err := find(name)
	if err != nil {
		return nil, err
	}
	sym, err := k.symbol(text)
	if err != nil || sym.Text == "" {
		return nil, err
	}
	return &sym.Text, nil
}

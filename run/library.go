package run

import (
	"errors"
	"time"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/syntax"
)

// maxFile ogranicza zawartość pliku z biblioteki; większy zatrzymuje uruchomienie błędem run.limit.
const maxFile = 64 << 20

// librarySteps to koszt wywołania funkcji biblioteki w limicie kroków: maszyna nie widzi, ile taka funkcja liczy,
// a pętla nie może jej wołać bez końca.
const librarySteps = 100

// library woła funkcję biblioteki (ADR 0001 pkt 176). Nieudana zatrzymuje zdarzenie: odmowa danych jak fail,
// każdy inny błąd jak błąd programu.
func (x *exec) library(e *syntax.CallExpr, sig *library.Signature, args []any) any {
	if sig == nil || len(args) != len(sig.Params) {
		x.fail(ErrInternal, "a wrong call of the library %s", e.File.Text)
	}
	x.spend(librarySteps)
	name := sig.Library + "." + sig.Name
	for i, p := range sig.Params {
		args[i] = x.typed(args[i], &syntax.Name{Text: p.Type})
		if s, isText := args[i].(string); isText && s == "" && !p.Optional {
			args[i] = nil // pusty tekst to brak wartości, jak w isEmpty
		}
		if args[i] != nil || p.Optional {
			continue
		}
		stop := &UserError{Code: ErrNoValue, Text: "A value is missing: " + p.Name + " (" + name + ").", Detail: []string{p.Name + " (" + name + ")"},
			File: x.unit.File, Line: x.pos.Line}
		if ref, isField := e.Args[i].(*syntax.FormRef); isField {
			// brakuje wartości pola: komunikat staje przy nim i nie mówi o funkcji, której użytkownik nie zna
			stop.Control, stop.Detail, stop.Text = ref.Name.Text, nil, "A value is missing."
		}
		panic(stopped{stop})
	}
	v, err := sig.Call(args)
	if err != nil {
		var refusal *library.Refusal
		if errors.As(err, &refusal) {
			panic(stopped{&UserError{Code: refusal.Code, Text: refusal.Text, Texts: refusal.Texts, File: x.unit.File, Line: x.pos.Line}})
		}
		x.fail(ErrLibrary, "%s: %v", name, err)
	}
	switch v := v.(type) {
	case string:
		if len(v) > maxText {
			x.fail(ErrLimit, "%s gave a text longer than %d bytes", name, maxText)
		}
	case Decimal:
		return x.sized(v)
	case library.File:
		if len(v.Data) > maxFile {
			x.fail(ErrLimit, "%s gave a file longer than %d bytes", name, maxFile)
		}
	case time.Time:
		if v.IsZero() {
			return nil
		}
	}
	return v
}

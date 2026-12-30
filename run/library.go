package run

import (
	"errors"
	"time"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/syntax"
)

// maxFile limits the contents of a file from a library; a larger one stops the run with the error run.limit.
const maxFile = 64 << 20

// librarySteps is the cost of a call of a library function in the limit of steps: the machine does not see how much
// such a function computes, and a loop must not call it without end.
const librarySteps = 100

// library calls a library function (ADR 0001 point 176). A failed one stops the event: refused data like fail, any
// other error like an error of the program.
func (x *exec) library(e *syntax.CallExpr, sig *library.Signature, args []any) any {
	if sig == nil || len(args) != len(sig.Params) {
		x.fail(ErrInternal, "a wrong call of the library %s", e.File.Text)
	}
	x.spend(librarySteps)
	name := sig.Library + "." + sig.Name
	for i, p := range sig.Params {
		args[i] = x.typed(args[i], &syntax.Name{Text: p.Type})
		if s, isText := args[i].(string); isText && s == "" && !p.Optional {
			args[i] = nil // an empty text is no value, as in isEmpty
		}
		if args[i] != nil || p.Optional {
			continue
		}
		stop := &UserError{Code: ErrNoValue, Text: "A value is missing: " + p.Name + " (" + name + ").", Detail: []string{p.Name + " (" + name + ")"},
			File: x.unit.File, Line: x.pos.Line}
		if ref, isField := e.Args[i].(*syntax.FormRef); isField {
			// the value of a field is missing: the message stands at the field and does not mention the function, which
			// the user does not know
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

package run

import (
	"math"
	"strings"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/syntax"
)

// The limits of one array; a longer or a larger one stops the event with run.limit (point 189).
const (
	maxArray      = MaxRows
	maxArrayBytes = 64 << 20
)

// array is the value of an array (ADR 0001 points 186 to 191). It is copied when it is kept in a second place, but only
// once one of them changes: until then both share the elements, and shared says so.
type array struct {
	elem   string // the type of the elements when it matters: "decimal" takes a whole number as a decimal
	items  []any
	bytes  int
	shared bool
}

// weight is how much of the limit of bytes an element takes.
func weight(v any) int {
	switch v := v.(type) {
	case string:
		return 16 + len(v)
	case library.File:
		return 16 + len(v.Name) + len(v.Data)
	case Decimal:
		return 64
	}
	return 16
}

// wholeOf gives the whole number a value holds; a number field gives a decimal number also for whole ones.
func wholeOf(v any) (int64, bool) {
	switch v := v.(type) {
	case int64:
		return v, true
	case Decimal:
		return v.Int64()
	}
	return 0, false
}

// put adds an element to an array nobody else shares.
func (x *exec) put(a *array, v any) {
	v = x.element(a, v)
	if len(a.items) >= maxArray {
		x.fail(ErrLimit, "an array of more than %d elements", maxArray)
	}
	if a.bytes += weight(v); a.bytes > maxArrayBytes {
		x.fail(ErrLimit, "an array larger than %d MB", maxArrayBytes>>20)
	}
	a.items = append(a.items, v)
}

// element fits a value to the type of the elements.
func (x *exec) element(a *array, v any) any { return x.typed(v, &syntax.Name{Text: a.elem}) }

// spendOn counts the work on n elements in the limit of steps.
func (x *exec) spendOn(n int) { x.spend(n/10 + 1) }

// kept gives the array to a variable, a parameter or a result. elem is the declared type of its elements, empty when
// the place has none.
func (x *exec) kept(a *array, elem string) *array {
	if elem == "" || elem == a.elem {
		a.shared = true
		return a
	}
	x.spendOn(len(a.items))
	out := &array{elem: elem, items: make([]any, 0, len(a.items))}
	for _, v := range a.items {
		x.put(out, v)
	}
	return out
}

// own gives the array of a variable for a change: a shared one is copied first.
func (x *exec) own(slot *variable) *array {
	a, ok := slot.v.(*array)
	if !ok {
		x.fail(ErrInternal, "the variable holds no array")
	}
	if a.shared {
		x.spendOn(len(a.items))
		a = &array{elem: a.elem, items: append([]any(nil), a.items...), bytes: a.bytes}
		slot.v = a
	}
	return a
}

func (x *exec) add(s *syntax.AddStmt) {
	v := x.eval(s.Value)
	ref, ok := bare(s.Target).(*syntax.VarRef)
	if !ok {
		x.fail(ErrInternal, "add needs a variable")
	}
	x.pos = s.Pos
	slot := x.lookup(ref.Name.Text)
	x.varChanged(ref.Name.Text, slot)
	x.put(x.own(slot), v)
}

// place gives the index of the element in Go, from 0.
func (x *exec) place(e *syntax.IndexExpr, a *array) int {
	v := x.eval(e.Index)
	if ref, ok := bare(e.X).(*syntax.VarRef); ok {
		x.pos = ref.Name.Pos
	}
	n, ok := wholeOf(v)
	switch {
	case v == nil:
		x.fail(ErrIndex, "the number of the element is empty")
	case !ok:
		x.fail(ErrIndex, "the number of the element is %s, not a whole number", text(v))
	case n < 1 || n > int64(len(a.items)):
		x.fail(ErrIndex, "there is no element %d in an array of %d", n, len(a.items))
	}
	return int(n - 1)
}

func (x *exec) setElement(e *syntax.IndexExpr, v any) {
	ref, ok := bare(e.X).(*syntax.VarRef)
	if !ok {
		x.fail(ErrInternal, "an element needs a variable")
	}
	slot := x.lookup(ref.Name.Text)
	x.varChanged(ref.Name.Text, slot)
	held, ok := slot.v.(*array)
	if !ok {
		x.fail(ErrInternal, "the variable holds no array")
	}
	i := x.place(e, held)
	a := x.own(slot)
	v = x.element(a, v)
	if a.bytes += weight(v) - weight(a.items[i]); a.bytes > maxArrayBytes {
		x.fail(ErrLimit, "an array larger than %d MB", maxArrayBytes>>20)
	}
	a.items[i] = v
}

// list makes an array of the given values; one decimal number makes all of them decimal.
func (x *exec) list(args []any) *array {
	a := &array{}
	for _, v := range args {
		switch v.(type) {
		case Decimal:
			a.elem = "decimal"
		}
	}
	for _, v := range args {
		x.put(a, v)
	}
	return a
}

func (x *exec) repeated(e *syntax.CallExpr, v, times any) *array {
	n, ok := wholeOf(times)
	switch {
	case times == nil:
		x.fail(ErrIndex, "%s was not told how many times", e.Name.Text)
	case !ok || n < 0:
		x.fail(ErrIndex, "a value cannot be repeated %s times", text(times))
	case n > maxArray:
		x.fail(ErrLimit, "an array of more than %d elements", maxArray)
	}
	x.spendOn(int(n))
	a := x.list([]any{v})
	a.items, a.bytes = a.items[:0], 0
	for range n {
		x.put(a, v)
	}
	return a
}

// split gives the pieces of a text; empty ones stay, and an empty text has none (point 190).
func (x *exec) split(v, by any) *array {
	t, _ := v.(string)
	separator, _ := by.(string)
	if separator == "" {
		x.fail(ErrIndex, "split needs a separator, and it is empty")
	}
	a := &array{elem: "text"}
	if t == "" {
		return a
	}
	pieces := strings.Count(t, separator) + 1
	if pieces > maxArray {
		x.fail(ErrLimit, "an array of more than %d elements", maxArray)
	}
	x.spendOn(pieces)
	for _, piece := range strings.Split(t, separator) {
		x.put(a, piece)
	}
	return a
}

func (x *exec) join(v, by any) string {
	a, _ := v.(*array)
	separator, _ := by.(string)
	if a == nil || len(a.items) == 0 {
		return ""
	}
	x.spendOn(len(a.items))
	size := (len(a.items) - 1) * len(separator)
	texts := make([]string, len(a.items))
	for i, item := range a.items {
		texts[i], _ = item.(string)
		size += len(texts[i])
	}
	if size > maxText {
		x.fail(ErrLimit, "a text longer than %d bytes", maxText)
	}
	return strings.Join(texts, separator)
}

// count runs a counting loop: the bounds and the step are computed once, so it always ends (point 184).
func (x *exec) count(s *syntax.CountStmt) flow {
	bound := func(e syntax.Expr, what string) int64 {
		x.pos = s.Pos
		v := x.eval(e)
		x.pos = s.Pos
		n, ok := wholeOf(v)
		if v == nil {
			x.fail(ErrLoop, "the %s of the loop is empty", what)
		} else if !ok {
			x.fail(ErrLoop, "the %s of the loop is %s, not a whole number", what, text(v))
		}
		return n
	}
	i, to, step := bound(s.From, "first number"), bound(s.To, "last number"), int64(1)
	if s.Step != nil {
		step = bound(s.Step, "step")
	}
	if step == 0 {
		x.fail(ErrLoop, "a step of 0 would never reach the end")
	}
	for step > 0 && i <= to || step < 0 && i >= to {
		x.step()
		x.scopes = append(x.scopes, map[string]*variable{strings.ToLower(s.Var.Text): {i}})
		f := x.block(s.Body)
		x.scopes = x.scopes[:len(x.scopes)-1]
		if f == flowBreak {
			break
		}
		if f != flowNext && f != flowContinue {
			return f
		}
		if step > 0 && i > math.MaxInt64-step || step < 0 && i < math.MinInt64-step {
			break
		}
		i += step
	}
	return flowNext
}

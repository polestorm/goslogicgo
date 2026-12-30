package run

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/library"
)

// A library function gets values of the machine and gives a value of the machine; refused data stops the event like
// fail, any other error like an error of the program.
//
// REQ: LIB-006, LIB-007
func TestLibraryCalls(t *testing.T) {
	set, err := library.NewSet(library.Library{Name: "doc", Version: "v1", Functions: []library.Function{
		{Name: "make", Params: []string{"text"}, Func: func(s string) library.File { return library.File{Name: s + ".txt", Data: []byte(s)} }},
		{Name: "half", Params: []string{"n"}, Func: func(d Decimal) Decimal { return d.Quo(NewDecimal(2, 0), 4, 0) }},
		{Name: "given", Params: []string{"text"}, Func: func(s *string) bool { return s != nil }},
		{Name: "refuse", Func: func() (string, error) {
			return "", &library.Refusal{Code: "doc.bad", Text: "Bad.", Texts: map[string]string{"pl": "Źle."}}
		}},
		{Name: "break", Func: func() error { return errors.New("no key") }},
		{Name: "panic", Func: func() { panic("boom") }},
		{Name: "long", Func: func() string { return strings.Repeat("a", maxText+1) }},
		{Name: "big", Func: func() library.File { return library.File{Name: "big", Data: make([]byte, maxFile+1)} }},
	}})
	if err != nil {
		t.Fatal(err)
	}
	click := func(body string, opts Options) (*fakeWindow, error) {
		t.Helper()
		loaded, problems, err := check.Load(fstest.MapFS{
			"app.slogic":  &fstest.MapFile{Data: []byte("library doc;\nstart [W];")},
			"W.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
			"W.slogic":    &fstest.MapFile{Data: []byte("form [W];\non click in [Go] { " + body + " }\n")},
		}, check.Options{Forms: testReader, Libraries: set})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				t.Fatal(p)
			}
		}
		w := &fakeWindow{props: map[string]any{}}
		in, err := New(loaded, opts).Open("w", w)
		if err != nil {
			t.Fatal(err)
		}
		return w, in.Handle("Go", "click", nil)
	}
	w, err := click(`let $f = doc.make("a"); let $g = doc.make("a"); [Out] = "{$f.name} {$f.size} {$f == $g} {$f == doc.make("b")} {$f.isSet} {doc.given([Name])}"; [Sum] = doc.half(5);`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "out.value=a.txt 1 true false true false sum.value=2.5" {
		t.Error(got)
	}
	var user *UserError
	if _, err := click(`let $x = doc.refuse();`, Options{}); !errors.As(err, &user) || user.Code != "doc.bad" || user.Text != "Bad." || user.Texts["pl"] != "Źle." || user.Line != 2 {
		t.Errorf("a refusal: %#v", err)
	}
	if _, err := click(`let $f = doc.make([Name]);`, Options{}); !errors.As(err, &user) || user.Code != ErrNoValue || user.Control != "Name" || len(user.Detail) != 0 {
		t.Errorf("an empty field: %#v", err)
	}
	if _, err := click(`let $t = ""; let $f = doc.make($t);`, Options{}); !errors.As(err, &user) || user.Code != ErrNoValue || user.Control != "" || len(user.Detail) != 1 {
		t.Errorf("an empty variable: %#v", err)
	}
	var stop *Error
	for body, code := range map[string]string{
		`doc.break();`:                            ErrLibrary,
		`doc.panic();`:                            ErrLibrary,
		`let $x = doc.long();`:                    ErrLimit,
		`let $x = doc.big();`:                     ErrLimit,
		`while true { let $b = doc.given("a"); }`: ErrLimit,
	} {
		if _, err := click(body, Options{MaxSteps: 5000}); !errors.As(err, &stop) || stop.Code != code || stop.File != "W.slogic" || stop.Pos.Line != 2 {
			t.Errorf("%s: %v, want %s", body, err, code)
		}
	}
}

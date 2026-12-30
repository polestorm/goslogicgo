package run

import (
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/check"
)

// customerBase is a database in which every query finds one customer.
type customerBase struct{ emptyBase }

func (customerBase) Begin() (Tx, error) { return customerBase{}, nil }
func (customerBase) Query(string, []any) ([]string, [][]any, error) {
	return []string{"Id", "Name", "City"}, [][]any{{int64(7), "Anna", "Gdynia"}}, nil
}

// TestLookupColumn: a column of the record a lookup field points to, named directly, in quotes and with the form sign
// (ADR 0001 points 117, 131); a column the table does not have is an error of the check.
func TestLookupColumn(t *testing.T) {
	load := func(body string) (*check.Loaded, string) {
		t.Helper()
		file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
		loaded, problems, err := check.Load(fstest.MapFS{
			"app.slogic": file("database \"x\" schema \"schema.sql\";\nstart [W];\n"), "schema.sql": file(fuzzSchema),
			"W.sform.xml": file("<form/>"), "W.slogic": file("form [W];\non click in [Go] { " + body + " }\n"),
		}, check.Options{Forms: fuzzReader})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				return loaded, p.Code
			}
		}
		return loaded, ""
	}
	loaded, code := load(`[Customer] = 7; [Name] = [Customer].City + [Customer]."Name" + [Customer].[City];`)
	if code != "" {
		t.Fatal(code)
	}
	w := &fakeWindow{props: map[string]any{}}
	in, err := New(loaded, Options{Database: customerBase{}}).Open("W", w)
	if err != nil {
		t.Fatal(err)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.props["name.value"]; got != "GdyniaAnnaGdynia" {
		t.Errorf("the columns give %v", got)
	}
	if _, code := load(`[Name] = [Customer].Nope;`); code != check.ErrUnknownColumn {
		t.Errorf("a column the table lacks: %q", code)
	}
}

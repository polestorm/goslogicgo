package library

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// The description of a set comes back as a set with the same signatures whose functions cannot be called.
//
// REQ: LIB-012
func TestDescription(t *testing.T) {
	set, err := NewSet(Library{Name: "doc", Version: "v1.0.0", Doc: "Documents.", Functions: []Function{
		{Name: "sign", Doc: "Signs.", Params: []string{"file", "reason"}, Func: func(File, *string) (File, error) { return File{}, nil }},
		{Name: "ping", Func: func() {}},
	}}, Library{Name: "bare", Version: "v2"})
	if err != nil {
		t.Fatal(err)
	}
	text := set.Describe()
	back, err := FromDescription(text)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Describe(), text) {
		t.Errorf("%s\n%s", text, back.Describe())
	}
	f := back.Library("doc").Function("Sign")
	if f.String() != "sign(file: file, reason: text): file" || !f.Params[1].Optional || f.Doc != "Signs." || f.Library != "doc" {
		t.Errorf("%+v", f)
	}
	if _, err := f.Call([]any{File{Name: "a"}, nil}); !errors.Is(err, ErrNotLinked) {
		t.Errorf("Call: %v", err)
	}
	var none *Set
	if back, err := FromDescription(none.Describe()); err != nil || len(back.Libraries()) != 0 {
		t.Errorf("no libraries: %v", err)
	}
	for _, change := range [][2]string{
		{`"format": 1`, `"format": 2`}, {`"type": "file"`, `"type": "row"`}, {`"result": "file"`, `"result": "x"`},
		{`"name": "sign"`, `"name": "if"`}, {`"name": "ping"`, `"name": "Sign"`}, {`"name": "bare"`, `"name": "doc"`},
		{`"version": "v2"`, `"version": ""`}, {`"name": "reason"`, `"name": "a b"`}, {`{`, `[`},
	} {
		if bad := strings.Replace(string(text), change[0], change[1], 1); bad == string(text) {
			t.Errorf("%s is not in the description", change[0])
		} else if _, err := FromDescription([]byte(bad)); err == nil {
			t.Errorf("%s accepted", change[1])
		}
	}
}

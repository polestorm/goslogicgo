package check

import (
	"fmt"
	"testing"

	"github.com/polestorm/goslogicgo/syntax"
)

// FuzzCompile: any contents of a window in a program with a database and a form end with a list of problems with a code
// and a place, within the limit, the same in two runs.
//
// REQ: SAFE-003, DET-001
func FuzzCompile(f *testing.F) {
	for _, body := range acceptedBodies {
		f.Add(body)
	}
	f.Fuzz(func(t *testing.T, body string) {
		all := func() string {
			problems, err := Program(typesProgram("", body), Options{Forms: testForm})
			if err != nil {
				t.Fatal(err)
			}
			errors := 0
			for _, p := range problems {
				if p.Code == "" || p.Msg == "" || p.Pos.Line < 1 || p.Pos.Col < 1 {
					t.Fatalf("incomplete problem %+v", p)
				}
				if p.File == "W.slogic" && !p.Warning {
					errors++
				}
			}
			if errors > syntax.DefaultMaxErrors+1 {
				t.Fatalf("%d errors", errors)
			}
			return fmt.Sprint(problems)
		}
		if a, b := all(), all(); a != b {
			t.Fatalf("two runs differ:\n%s\n%s", a, b)
		}
	})
}

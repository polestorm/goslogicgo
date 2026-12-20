package syntax

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExamples: każdy plik .slogic z examples/ czyta się bez błędu. Przykłady są pierwszym korpusem parsera.
// REQ: SYN-001
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("../examples/*/*.slogic")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, errs := Parse(src, Options{})
		for _, e := range errs {
			t.Errorf("%s:%v", f, e)
		}
		if len(file.Decls) == 0 {
			t.Errorf("%s: no declarations", f)
		}
	}
	t.Logf("%d example files", len(files))
}

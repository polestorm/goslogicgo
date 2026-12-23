//go:build sform

package sformbind

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/polestorm/goslogicgo/check"
)

// TestExamples: przykłady przechodzą sprawdzenie z prawdziwymi plikami sform.
func TestExamples(t *testing.T) {
	dirs, _ := filepath.Glob("../examples/*")
	n := 0
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		n++
		problems, err := check.Program(os.DirFS(dir), check.Options{Forms: Read})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			t.Errorf("%s: %s", dir, p)
		}
	}
	if n < 4 {
		t.Fatalf("%d examples found", n)
	}
}

// TestModel: model oddaje kontrolki z rodzajem, kontenerem, atrybutami zmiennymi i kolumnami siatki.
func TestModel(t *testing.T) {
	src, err := os.ReadFile("../examples/invoices/InvoiceForm.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Read("InvoiceForm.sform.xml", src)
	if err != nil {
		t.Fatal(err)
	}
	if f.Filled {
		t.Error("a form without <data> reads as filled")
	}
	if src, err = os.ReadFile("../examples/formfill/Hello.sform.xml"); err != nil {
		t.Fatal(err)
	}
	if own, err := Read("Hello.sform.xml", src); err != nil || !own.Filled {
		t.Errorf("a form with <data>: %+v %v", own, err)
	}
	lines := f.Control("lines")
	if f.Name != "InvoiceForm" || lines == nil || lines.Kind != "grid" || len(lines.Columns) != 6 || len(lines.Variable) != 3 {
		t.Fatalf("form %q, Lines %+v", f.Name, lines)
	}
	if k, ok := f.Kind("grid"); !ok || !k.Rows || len(k.Events) == 0 {
		t.Errorf("kind grid: %+v", k)
	}
	if _, err := Read("x", []byte("<nope/>")); err == nil {
		t.Error("a file that is not a form was read")
	}
}

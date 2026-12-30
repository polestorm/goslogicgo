//go:build sform

package sformbind

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
)

// TestExamples: the examples pass the check with real sform files.
func TestExamples(t *testing.T) {
	dirs, _ := filepath.Glob("../examples/*")
	libraries, err := library.NewSet(label.Library)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		n++
		if b, _, _ := check.ReadBuild(os.DirFS(dir)); slices.ContainsFunc(b.Libraries, check.LibrarySource.Included) {
			continue // these libraries are in a separate module; the program is checked by tools/slrun (TestIncludedLibrary)
		}
		problems, err := check.Program(os.DirFS(dir), check.Options{Forms: Read, Libraries: libraries})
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

// TestModel: the model gives the controls with the kind, the container, the variable attributes and the columns of a grid.
func TestModel(t *testing.T) {
	src, err := os.ReadFile("../examples/invoices/InvoiceForm.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Read("InvoiceForm.sform.xml", src)
	if err != nil {
		t.Fatal(err)
	}
	lines := f.Control("lines")
	if f.Name != "InvoiceForm" || lines == nil || lines.Kind != "grid" || len(lines.Columns) != 6 || len(lines.Variable) != 3 {
		t.Fatalf("form %q, Lines %+v", f.Name, lines)
	}
	if k, ok := f.Kind("grid"); !ok || !k.Rows || len(k.Events) == 0 {
		t.Errorf("kind grid: %+v", k)
	}
	// the events of controls for the editor: click of buttons without a row, the events of the grid itself with "as $row"
	// REQ: API-007
	events := map[string]form.Event{}
	for _, e := range f.Events() {
		events[e.Name] = e
	}
	if e := events["click"]; len(e.Controls) == 0 || e.Rows || e.Insert != "on click in [|] {\n  \n}" {
		t.Errorf("click: %+v", e)
	}
	if e := events["open"]; !form.Has(e.Controls, "Lines") || !form.Has(e.Kinds, "grid") || !e.Rows || e.Insert != "on open in [|] as $row {\n  \n}" {
		t.Errorf("open: %+v", e)
	}
	if _, window := events["create"]; window {
		t.Error("an event of the window among the events of controls")
	}
	if _, err := Read("x", []byte("<nope/>")); err == nil {
		t.Error("a file that is not a form was read")
	}
}

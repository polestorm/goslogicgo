//go:build sform

package sformbind

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
)

// TestCalculatorOpens: przykład calculator staje się programem sform, a strona okna ma już wartości
// policzone przez reguły.
// REQ: RUN-008
func TestCalculatorOpens(t *testing.T) {
	dir := os.DirFS("../examples/calculator")
	loaded, problems, err := check.Load(dir, check.Options{Forms: Read})
	if err != nil || len(problems) != 0 {
		t.Fatal(err, problems)
	}
	app, err := App(dir, loaded, run.New(loaded, run.Options{}), "pl")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	page := string(body)
	if resp.StatusCode != 200 || !strings.Contains(page, "Brutto") {
		t.Fatalf("status %d:\n%s", resp.StatusCode, page)
	}
	for _, field := range []string{"Vat", "Gross"} {
		i := strings.Index(page, `name="`+field+`"`)
		if i < 0 {
			t.Fatalf("the page has no field %s:\n%s", field, page)
		}
		tag := page[strings.LastIndex(page[:i], "<"):]
		tag = tag[:strings.Index(tag, ">")+1]
		if !strings.Contains(tag, `value="0`) {
			t.Errorf("%s should show 0 after the rules ran: %s", field, tag)
		}
	}
}

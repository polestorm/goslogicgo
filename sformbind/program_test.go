//go:build sform

package sformbind

import (
	"github.com/polestorm/gosformgo/sform"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/syntax"
)

// TestCalculatorOpens: the example calculator becomes an sform program, and the page of the window already has the values
// computed by the rules.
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

// A message of the machine for the user goes in the language of the program, with the names of fields; a message from fail
// stays as it is.
// REQ: RUN-022
func TestUserText(t *testing.T) {
	old := Language
	defer func() { Language = old }()
	Language = "pl"
	conflict := &run.UserError{Code: run.ErrConflict, Text: "english", Detail: []string{"Miasto", "Rabat %"}}
	if got := userText(conflict); got != "Ten rekord zmienił w międzyczasie ktoś inny. Otwórz go ponownie, żeby zobaczyć aktualne dane. Zmienione pola: Miasto, Rabat %." {
		t.Error(got)
	}
	if got := userText(&run.UserError{Text: "Podaj NIP"}); got != "Podaj NIP" {
		t.Error(got)
	}
	Language = "de"
	if got := userText(conflict); got != "english" {
		t.Error(got)
	}
}

// The debugging log: one line per event, with the time, the element in brackets, the arguments in a fixed order and the
// result of a refusal; the values of a grid row in the order of the names of the columns.
// REQ: RUN-029
func TestDebugValue(t *testing.T) {
	for want, v := range map[string]any{
		`"abc"`:               "abc",
		`[1 "x"]`:             []any{int64(1), "x"},
		`{A:1 B:null C:#7}`:   map[string]any{"B": nil, "A": int64(1), "C": sform.Row{Key: "7"}},
		`2026-12-20`:          time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		`2026-12-20 08:05:00`: time.Date(2026, 12, 20, 8, 5, 0, 0, time.UTC),
		`true`:                true,
	} {
		if got := debugValue(v); got != want {
			t.Errorf("debugValue(%v) = %s, want %s", v, got, want)
		}
	}
	// the receiver gets the entry as data also when the log in the windows is silenced
	var got []DebugEvent
	at := time.Date(2026, 12, 20, 12, 55, 12, 100e6, time.UTC)
	d := &Debug{Now: func() time.Time { return at }, Quiet: true, Sink: func(e DebugEvent) { got = append(got, e) }}
	failed := &run.UserError{Text: "no", File: "W.slogic", Line: 7}
	d.event(nil, "W", "Save", "click", sform.Args{"x": int64(1)}, []run.Block{{Name: "on click [Save]", File: "W.slogic", Line: 5}}, failed)
	d.event(nil, "W", "Save", "click", nil, nil, &run.Error{Code: run.ErrInternal, Msg: "m", File: "F.slogic", Pos: syntax.Pos{Line: 3, Col: 1}})
	// REQ: RUN-037
	d.log(nil, "W", "W.slogic", 9, "x = 1")
	if e := got[2]; e.Kind != DebugLog || e.Text != "log x = 1" || e.File != "W.slogic" || e.Line != 9 || e.Window != "W" {
		t.Errorf("log entry: %+v", e)
	}
	got = got[:2]
	if len(got) != 2 {
		t.Fatalf("events: %v", got)
	}
	if e := got[0]; e.Kind != DebugHandle || !e.Time.Equal(at) || e.Window != "W" || e.Text != "[Save] click x=1 -> no" ||
		!e.Refused || e.ErrorFile != "W.slogic" || e.ErrorLine != 7 || len(e.Blocks) != 1 || e.Blocks[0].Line != 5 {
		t.Errorf("refused event: %+v", e)
	}
	if e := got[1]; e.Refused || e.ErrorFile != "F.slogic" || e.ErrorLine != 3 || e.Error == "" {
		t.Errorf("failed event: %+v", e)
	}
}

// A program has all named styles of sform, not only the basic look (ADR 0066 of sform).
// REQ: RUN-048
func TestNamedStyles(t *testing.T) {
	dir := os.DirFS("../examples/calculator")
	loaded, problems, err := check.Load(dir, check.Options{Forms: Read})
	if err != nil || len(problems) != 0 {
		t.Fatal(err, problems)
	}
	app, err := App(dir, loaded, run.New(loaded, run.Options{}), "pl")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, style := range app.Styles {
		names[style.Name] = true
	}
	for _, name := range []string{"coffee", "storm", "red-tape", "smoke-and-mirrors"} {
		if !names[name] {
			t.Errorf("the program has no style %q: %v", name, names)
		}
	}
}

// TestFieldPlaces: a decimal value typed into a field has at once as many places as the field, so the script and the rules
// go on computing with what the user sees (point 114).
// REQ: RUN-050
func TestFieldPlaces(t *testing.T) {
	dir := fstest.MapFS{
		"W.sform.xml": {Data: []byte(`<form name="W"><number name="A" decimals="2"/><number name="Same"/><number name="Rule" readonly="true"/><number name="Exact"/></form>`)},
		"W.slogic": {Data: []byte(`form [W];
rules { [Rule] = ([A] ?? 0) * 3; }
on create { let $x = 10 / 3; [A] = $x; [Same] = [A]; [Exact] = $x; }
`)},
	}
	loaded, problems, err := check.Load(dir, check.Options{Forms: Read})
	if err != nil || len(problems) != 0 {
		t.Fatal(err, problems)
	}
	app, err := App(dir, loaded, run.New(loaded, run.Options{}), "en")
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
	for name, want := range map[string]string{"A": "3.33", "Same": "3.33", "Rule": "9.99", "Exact": "3.3333333333"} {
		_, tag, _ := strings.Cut(page, `name="`+name+`"`)
		tag, _, _ = strings.Cut(tag, ">")
		if !strings.Contains(tag, `value="`+want+`"`) {
			t.Errorf("%s: want %s in %s", name, want, tag)
		}
	}
}

// The script writes a file into a preview, and the page shows it as an image from a separate address; a message of the
// library goes in the language of the program when the library has its translation.
// REQ: LIB-010
func TestFileInTheWindow(t *testing.T) {
	libraries, err := library.NewSet(label.Library)
	if err != nil {
		t.Fatal(err)
	}
	dir := fstest.MapFS{
		"app.slogic":  {Data: []byte("library label;\nstart [W];")},
		"W.sform.xml": {Data: []byte(`<form name="W"><file name="Up" caption="Up"/><viewer name="View" caption="View"/><viewer name="None" caption="None"/><edit name="Info"/></form>`)},
		"W.slogic": {Data: []byte(`form [W];
on create {
  [Up] = label.draw("<b>");
  let $up = [Up];
  [View] = $up;
  [None] = null;
  let $view = [View];
  [Info] = "{$up.name} {$up == $view} {[None].isEmpty}";
}
`)},
	}
	loaded, problems, err := check.Load(dir, check.Options{Forms: Read, Libraries: libraries})
	if err != nil || len(problems) != 0 {
		t.Fatal(err, problems)
	}
	app, err := App(dir, loaded, run.New(loaded, run.Options{}), "en")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	get := func(url string) (string, *http.Response) {
		t.Helper()
		resp, err := client.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return string(body), resp
	}
	page, resp := get(srv.URL + "/")
	if !strings.Contains(page, `value="label.svg true true"`) {
		t.Errorf("the file in the script:\n%s", page)
	}
	m := regexp.MustCompile(`<img[^>]*src="([^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no picture:\n%s", page)
	}
	at, err := resp.Request.URL.Parse(html.UnescapeString(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	picture, resp := get(at.String())
	header := resp.Header
	if header.Get("Content-Type") != "image/svg+xml" || !strings.Contains(picture, "&lt;b&gt;</text>") {
		t.Errorf("%s: %s", header.Get("Content-Type"), picture)
	}

	old := Language
	defer func() { Language = old }()
	refused := &run.UserError{Code: "label.text", Text: "Too long.", Texts: map[string]string{"pl": "Za długie."}}
	missing := &run.UserError{Code: run.ErrNoValue, Text: "A value is missing."}
	Language = "pl"
	if got := userText(refused) + " " + userText(missing); got != "Za długie. Brakuje wartości." {
		t.Error(got)
	}
	Language = "en"
	if got := userText(refused); got != "Too long." {
		t.Error(got)
	}
}

// TestLanguages: every language that may be written in app.slogic has the texts of the machine, and the other way round.
//
// REQ: NAME-006
func TestLanguages(t *testing.T) {
	for _, lang := range check.Languages {
		if len(Messages[lang]) != len(Messages["en"]) {
			t.Errorf("%s has %d messages of %d", lang, len(Messages[lang]), len(Messages["en"]))
		}
	}
	if len(Messages) != len(check.Languages) {
		t.Errorf("%d languages have messages, app.slogic takes %v", len(Messages), check.Languages)
	}
}

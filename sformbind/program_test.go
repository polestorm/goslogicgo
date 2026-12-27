//go:build sform

package sformbind

import (
	"github.com/polestorm/gosformgo/sform"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/syntax"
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

// Komunikat maszyny dla użytkownika idzie w języku programu, z nazwami pól; komunikat z fail zostaje, jak jest.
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

// Dziennik debugowania: jedna linia na zdarzenie, z godziną, elementem w nawiasach, argumentami w stałym
// porządku i wynikiem odmowy; wartości wiersza siatki w porządku nazw kolumn.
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
	// odbiornik dostaje wpis jako dane także wtedy, gdy dziennik w oknach jest wyciszony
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

// Program ma wszystkie nazwane style sform, nie tylko wygląd podstawowy (ADR 0066 sform).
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

// TestFieldPlaces: wartość dziesiętna wpisana do pola ma od razu tyle miejsc, ile pole, więc skrypt i reguły liczą
// dalej na tym, co widzi użytkownik (pkt 114).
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

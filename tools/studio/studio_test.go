package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/syntax"
)

// project kopiuje przykład z repozytorium do katalogu tymczasowego i zwraca edytor na tej kopii.
func project(t *testing.T, example string) (*studio, string) {
	t.Helper()
	dir := t.TempDir()
	if example != "" {
		src := filepath.Join("..", "..", "examples", example)
		entries, err := os.ReadDir(src)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !editable(e.Name()) {
				continue
			}
			text, err := os.ReadFile(filepath.Join(src, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, e.Name()), text, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return newStudio(dir), dir
}

// call wysyła żądanie tak, jak robi to strona edytora, i czyta odpowiedź JSON.
func call(t *testing.T, s *studio, method, path string, body any, into any) int {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		json.NewEncoder(&payload).Encode(body)
	}
	req := httptest.NewRequest(method, "http://127.0.0.1:8779"+path, &payload)
	req.RemoteAddr = "127.0.0.1:50000"
	if method == http.MethodPost {
		req.Header.Set("Origin", "http://127.0.0.1:8779")
	}
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, req)
	if into != nil && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatalf("%s %s: %v in %s", method, path, err, rec.Body)
		}
	}
	return rec.Code
}

// REQ: STUDIO-001
func TestListing(t *testing.T) {
	s, dir := project(t, "products")
	os.WriteFile(filepath.Join(dir, "shop.sqlite.db"), []byte("x"), 0o644) // baza nie jest plikiem do edycji
	var got struct {
		Dir     string
		App     bool
		Units   []unit
		Others  []string
		Palette []paletteItem
	}
	if code := call(t, s, "GET", "/api/project", nil, &got); code != 200 {
		t.Fatal(code)
	}
	want := []unit{{"ProductForm", "ProductForm.sform.xml", "ProductForm.slogic"},
		{"ProductsWindow", "ProductsWindow.sform.xml", "ProductsWindow.slogic"}}
	if !got.App || len(got.Units) != 2 || got.Units[0] != want[0] || got.Units[1] != want[1] {
		t.Errorf("units: %+v, app %v", got.Units, got.App)
	}
	if strings.Join(got.Others, " ") != "schema.sql seed.sql" {
		t.Errorf("others: %v", got.Others)
	}
	var file struct{ Text, Lang string }
	if call(t, s, "GET", "/api/file?name=app.slogic", nil, &file); !strings.Contains(file.Text, "start [ProductsWindow]") || file.Lang != "slogic" {
		t.Errorf("file: %+v", file)
	}
	for _, name := range []string{"shop.sqlite.db", "../studio.go", ".hidden.sql", "missing.slogic", ""} {
		if code := call(t, s, "GET", "/api/file?name="+name, nil, nil); code == 200 {
			t.Errorf("%q can be read", name)
		}
	}
}

// REQ: STUDIO-002
func TestNewUnit(t *testing.T) {
	s, dir := project(t, "hello") // jedno okno, bez pliku programu
	var made struct{ Created []string }
	if code := call(t, s, "POST", "/api/unit", map[string]string{"name": "Second"}, &made); code != 200 {
		t.Fatal(code)
	}
	if strings.Join(made.Created, " ") != "Second.sform.xml Second.slogic app.slogic" {
		t.Errorf("created: %v", made.Created)
	}
	app, _ := os.ReadFile(filepath.Join(dir, "app.slogic"))
	if !strings.Contains(string(app), "start [Hello];") {
		t.Errorf("app.slogic: %s", app)
	}
	// nowe okno jest od razu poprawnym programem
	if resp := s.check(checkRequest{Form: "Second.sform.xml"}); len(resp.Problems) > 0 || resp.Preview == "" {
		t.Errorf("after a new window: %+v", resp)
	}
	// trzecie okno nie zmienia istniejącego pliku programu
	call(t, s, "POST", "/api/unit", map[string]string{"name": "Third"}, &made)
	if strings.Join(made.Created, " ") != "Third.sform.xml Third.slogic" {
		t.Errorf("created: %v", made.Created)
	}
	for _, name := range []string{"second", "Hello", "app", "1st", "a b", "../x", "", "zażółć"} {
		var failed struct{ Error string }
		if code := call(t, s, "POST", "/api/unit", map[string]string{"name": name}, &failed); code != 400 || failed.Error == "" {
			t.Errorf("%q: %d %q", name, code, failed.Error)
		}
	}
}

// REQ: STUDIO-003
func TestSave(t *testing.T) {
	s, dir := project(t, "hello")
	text := "form [Hello];\n// zmiana\n"
	if code := call(t, s, "POST", "/api/save", map[string]string{"name": "Hello.slogic", "text": text}, nil); code != 200 {
		t.Fatal(code)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "Hello.slogic")); string(got) != text {
		t.Errorf("saved %q", got)
	}
	for _, name := range []string{"New.slogic", "../x.slogic", "notes.txt", "sub/Hello.slogic"} {
		if code := call(t, s, "POST", "/api/save", map[string]string{"name": name, "text": "x"}, nil); code != 400 {
			t.Errorf("%q: %d", name, code)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Errorf("the directory has %d files after refused saves", len(entries))
	}
}

// REQ: STUDIO-004
func TestCheckSeesDrafts(t *testing.T) {
	s, dir := project(t, "products")
	if resp := s.check(checkRequest{}); len(resp.Problems) != 0 {
		t.Fatalf("the example has problems: %+v", resp.Problems)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "ProductForm.slogic"))
	resp := s.check(checkRequest{Drafts: map[string]string{
		"ProductForm.slogic":    "form [ProductForm] for @Nope;\n",
		"ProductForm.sform.xml": "<form name=\"ProductForm\">\n  <check/>\n</form>\n",
		"../outside.slogic":     "x",
	}})
	found := map[string]problem{}
	for _, p := range resp.Problems {
		found[p.Code] = p
	}
	if p := found["name.unknown-table"]; p.File != "ProductForm.slogic" || p.Line != 1 {
		t.Errorf("script problem: %+v in %+v", p, resp.Problems)
	}
	// błąd formularza ma swój wiersz i kod biblioteki formularzy, a nie ogólne „nie da się przeczytać”
	if p := found["sform.missing-attribute"]; p.File != "ProductForm.sform.xml" || p.Line != 2 {
		t.Errorf("form problem: %+v in %+v", p, resp.Problems)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, "ProductForm.slogic")); string(after) != string(before) {
		t.Error("checking a draft changed the file on disk")
	}
}

// REQ: STUDIO-005
func TestPreview(t *testing.T) {
	s, _ := project(t, "products")
	draft := "<form name=\"ProductForm\" caption=\"Szkic\">\n  <edit name=\"OnlyInDraft\" caption=\"Pole\"/>\n</form>\n"
	resp := s.check(checkRequest{Form: "ProductForm.sform.xml", Drafts: map[string]string{"ProductForm.sform.xml": draft}})
	if resp.Preview == "" || resp.PreviewError != "" {
		t.Fatalf("no preview: %+v", resp)
	}
	// każdy element podglądu zna wiersz swojego znacznika w pliku
	if resp.Nodes["OnlyInDraft"] != (node{Line: 2}) || len(resp.Nodes) != 2 {
		t.Errorf("nodes: %v", resp.Nodes)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8779"+resp.Preview, nil)
	req.RemoteAddr = "127.0.0.1:50000"
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `data-sf-node="OnlyInDraft"`) {
		t.Errorf("preview page: %d", rec.Code)
	}
	broken := s.check(checkRequest{Form: "ProductForm.sform.xml", Drafts: map[string]string{"ProductForm.sform.xml": "<form name=\"X\"><nope/></form>"}})
	if broken.Preview != "" || !strings.Contains(broken.PreviewError, "wiersz 1") {
		t.Errorf("broken form: %+v", broken)
	}
}

// REQ: STUDIO-006
func TestRunsTheProgram(t *testing.T) {
	s, dir := project(t, "hello")
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8779"+path, nil)
		req.RemoteAddr = "127.0.0.1:50000"
		rec := httptest.NewRecorder()
		s.handler().ServeHTTP(rec, req)
		return rec
	}
	// program prowadzi od korzenia do okna startowego, a od okna do jego egzemplarza; idziemy za nim jak przeglądarka
	at, page := "/run/", get("/run/")
	for hops := 0; page.Code == http.StatusSeeOther && hops < 5; hops++ {
		at = at[:strings.LastIndex(at, "/")+1] + page.Header().Get("Location")
		page = get(at)
	}
	if page.Code != 200 || !strings.HasPrefix(at, "/run/Hello/") || !strings.Contains(page.Body.String(), "Hello, world!") {
		t.Errorf("window at %s: %d", at, page.Code)
	}
	// program z błędami od początku dostaje ich listę zamiast okna
	broken, brokenDir := project(t, "hello")
	os.WriteFile(filepath.Join(brokenDir, "Hello.slogic"), []byte("form [Hello];\nrules { [Nope] = 1; }\n"), 0o644)
	req := httptest.NewRequest("GET", "http://127.0.0.1:8779/run/", nil)
	req.RemoteAddr = "127.0.0.1:50000"
	rec := httptest.NewRecorder()
	broken.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Hello.slogic:2") {
		t.Errorf("broken program: %d %s", rec.Code, rec.Body)
	}
	_ = dir
}

// REQ: STUDIO-007
func TestHighlight(t *testing.T) {
	s, _ := project(t, "")
	var got struct{ HTML string }
	call(t, s, "POST", "/api/highlight", map[string]string{"name": "A.slogic", "text": "form [A] for @T; // x\nlet $n = \"a {1} <b>\";"}, &got)
	for _, want := range []string{`<span class="hl-kw">form</span>`, `<span class="hl-type">@T</span>`, `<span class="hl-com">// x</span>`,
		`<span class="hl-attr">$n</span>`, `<span class="hl-esc">{1}</span>`, "&lt;b&gt;"} {
		if !strings.Contains(got.HTML, want) {
			t.Errorf("no %s in %s", want, got.HTML)
		}
	}
	call(t, s, "POST", "/api/highlight", map[string]string{"name": "A.sform.xml", "text": "<edit name=\"A\"/>"}, &got)
	if !strings.Contains(got.HTML, "hl-tag") || !strings.Contains(got.HTML, "hl-attr") {
		t.Errorf("xml: %s", got.HTML)
	}
	// każde słowo języka jest w opisie dla podświetlania, bez osobnej listy w edytorze
	definition := slogicDefinition()
	for _, word := range append(syntax.Keywords(), syntax.Types...) {
		if !strings.Contains(definition, " "+word) {
			t.Errorf("the definition has no %q", word)
		}
	}
}

// REQ: STUDIO-008
func TestLocalOnly(t *testing.T) {
	s, dir := project(t, "hello")
	send := func(remote, host, origin string) int {
		body := strings.NewReader(`{"name":"Hello.slogic","text":"x"}`)
		req := httptest.NewRequest("POST", "http://"+host+"/api/save", body)
		req.RemoteAddr = remote
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		s.handler().ServeHTTP(rec, req)
		return rec.Code
	}
	before, _ := os.ReadFile(filepath.Join(dir, "Hello.slogic"))
	for _, c := range [][3]string{
		{"192.168.1.20:50000", "127.0.0.1:8779", "http://127.0.0.1:8779"},        // inna maszyna
		{"127.0.0.1:50000", "studio.example:8779", "http://studio.example:8779"}, // obca nazwa wskazująca na tę maszynę
		{"127.0.0.1:50000", "127.0.0.1:8779", "http://evil.example"},             // obca strona w przeglądarce
	} {
		if code := send(c[0], c[1], c[2]); code != http.StatusForbidden {
			t.Errorf("%v: %d", c, code)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(dir, "Hello.slogic")); string(after) != string(before) {
		t.Error("a refused request changed the file")
	}
	if code := send("127.0.0.1:50000", "localhost:8779", "http://localhost:8779"); code != 200 {
		t.Errorf("own page: %d", code)
	}
}

// REQ: STUDIO-009
func TestPalette(t *testing.T) {
	items := palette()
	byName := map[string]string{}
	for _, item := range items {
		byName[item.Name] = item.Snippet
	}
	if byName["edit"] != `<edit name="Edit1" caption="Edit"/>` {
		t.Errorf("edit: %s", byName["edit"])
	}
	for i, name := range common {
		if items[i].Name != name {
			t.Errorf("palette starts with %s at %d, want %s", items[i].Name, i, name)
		}
	}
	if _, root := byName["form"]; root || len(items) < 20 {
		t.Errorf("%d items, form listed: %v", len(items), root)
	}
	// zapis z palety wstawiony w pusty formularz daje poprawny plik dla zwykłych kontrolek
	s, _ := project(t, "")
	for _, name := range []string{"edit", "number", "check", "date", "button"} {
		text := "<form name=\"F\">\n  " + byName[name] + "\n</form>\n"
		if _, _, problem := s.preview([]byte(text)); problem != "" {
			t.Errorf("%s: %s: %s", name, byName[name], problem)
		}
	}
}

// REQ: STUDIO-010
func TestProperties(t *testing.T) {
	text := "<?xml version=\"1.0\"?>\n<form name=\"F\">\n  <!-- <edit name=\"Ghost\"/> -->\n" +
		"  <edit name=\"Żółw\" caption='A &amp; \"B\"' />\n  <number name=\"N\"\n          decimals=\"2\"/>\n</form>\n"
	edit := strings.Index(text, "<edit name=\"Ż")
	e, ok := elementAt(text, edit+3)
	if !ok || e.Name != "edit" || len(e.Attrs) != 2 || e.Attrs[1].Value != `A & "B"` {
		t.Fatalf("edit: %+v", e)
	}
	// kursor w komentarzu nie wybiera znacznika z komentarza; kursor we wcięciu wybiera znacznik tego wiersza
	if ghost, ok := elementAt(text, strings.Index(text, "Ghost")); ok && ghost.Start < edit && ghost.Name == "edit" {
		t.Errorf("an element inside a comment: %+v", ghost)
	}
	if e, ok := elementAt(text, edit-1); !ok || e.Name != "edit" {
		t.Errorf("from the indent: %+v", e)
	}
	// znacznik na dwóch wierszach to jeden znacznik
	if n, ok := elementAt(text, strings.Index(text, "decimals")); !ok || n.Name != "number" || len(n.Attrs) != 2 {
		t.Errorf("number: %+v", n)
	}
	for _, c := range []struct{ name, value, want string }{
		{"caption", `X<"1">`, `<edit name="Żółw" caption="X&lt;&quot;1&quot;>" />`},
		{"caption", "", `<edit name="Żółw" />`},
		{"readonly", "true", `<edit name="Żółw" caption='A &amp; "B"' readonly="true" />`},
		{"readonly", "", `<edit name="Żółw" caption='A &amp; "B"' />`},
	} {
		if got := withAttribute(text, e, c.name, c.value); got != c.want {
			t.Errorf("%s=%q: %s", c.name, c.value, got)
		}
	}
	// pozycje strony liczą litery spoza ASCII jako jedną jednostkę
	units := toUnits(text, strings.Index(text, "caption='"))
	if toBytes(text, units) != strings.Index(text, "caption='") || units >= strings.Index(text, "caption='") {
		t.Errorf("units %d", units)
	}
	sel := selectionAt(text, toUnits(text, edit+3))
	if !sel.Found || !sel.Known || sel.Name != "edit" || sel.Properties[0].Name != "name" || sel.Properties[0].Value != "Żółw" {
		t.Fatalf("selection: %+v", sel)
	}
	if sel.Control != "Żółw" || !strings.Contains(" "+strings.Join(sel.Events, " ")+" ", " change ") {
		t.Errorf("control %q, events %v", sel.Control, sel.Events)
	}
	for _, p := range sel.Properties {
		if p.Type == "event" || strings.HasPrefix(p.Name, "on") {
			t.Errorf("an event among the properties: %s", p.Name)
		}
	}
	// tekst w trakcie pisania nie wywraca czytania
	for _, broken := range []string{"<", "<edit", "<edit name", "<edit name=", "<edit name=\"A", "<edit name=\"A\" <b/>", "<!-- x", ""} {
		elements(broken)
		selectionAt(broken, len(broken))
	}
	s, _ := project(t, "")
	var changed struct {
		Start, End int
		Tag        string
	}
	code := call(t, s, "POST", "/api/attribute", map[string]any{"text": text, "offset": toUnits(text, edit+3), "name": "hint", "value": "ok"}, &changed)
	if code != 200 || changed.Tag != `<edit name="Żółw" caption='A &amp; "B"' hint="ok" />` || changed.Start != toUnits(text, edit) {
		t.Errorf("attribute: %d %+v", code, changed)
	}
}

// REQ: STUDIO-011
func TestPlace(t *testing.T) {
	text := "<form name=\"F\">\n  <group as=\"area\">\n    <edit name=\"A\"/>\n    <!-- </group> -->\n  </group>\n  <row><edit name=\"B\"/></row>\n  <check name=\"C\"/>\n</form>\n"
	apply := func(line int, where string) string {
		in, ok := place(text, line, where, "<date name=\"D\"/>")
		if !ok {
			t.Fatalf("line %d %s: no place", line, where)
		}
		out := text[:in.Offset] + in.Text + text[in.Offset:]
		if at := in.Offset + in.Caret; out[at-1] != '<' || !strings.HasPrefix(out[at:], "date") {
			t.Errorf("line %d %s: the caret is at %q", line, where, out[at-1:at+4])
		}
		// wynik jest dalej poprawnym formularzem
		s, _ := project(t, "")
		if _, _, problem := s.preview([]byte(out)); problem != "" {
			t.Errorf("line %d %s: %s in\n%s", line, where, problem, out)
		}
		return out
	}
	for _, c := range []struct {
		line        int
		where, want string
	}{
		{3, "before", "  <group as=\"area\">\n    <date name=\"D\"/>\n    <edit name=\"A\"/>"},
		{3, "after", "    <edit name=\"A\"/>\n    <date name=\"D\"/>\n    <!--"},
		// za grupą znaczy za jej zamknięciem; komentarz z fałszywym zamknięciem nie myli
		{2, "after", "  </group>\n  <date name=\"D\"/>\n  <row>"},
		{2, "inside", "    <!-- </group> -->\n    <date name=\"D\"/>\n  </group>"},
		{6, "inside", "  <row><edit name=\"B\"/>\n    <date name=\"D\"/>\n  </row>"},
		{7, "inside", "  <check name=\"C\"/>\n  <date name=\"D\"/>\n</form>"}, // element bez środka: obok
		{1, "inside", "  <check name=\"C\"/>\n  <date name=\"D\"/>\n</form>"},
	} {
		if out := apply(c.line, c.where); !strings.Contains(out, c.want) {
			t.Errorf("line %d %s:\n%s", c.line, c.where, out)
		}
	}
	if _, ok := place(text, 4, "after", "<x/>"); ok {
		t.Error("a place next to a comment line")
	}
}

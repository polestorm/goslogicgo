package runner

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

func writeProgram(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := ""
	if name != "" {
		src = "program \"" + name + "\" version \"1\";\n"
	}
	if err := os.WriteFile(filepath.Join(dir, appFile), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

// REQ: DEP-004
func TestPrograms(t *testing.T) {
	base := t.TempDir()
	if got := programs(base); len(got) != 0 {
		t.Fatalf("empty directory: %v", got)
	}
	writeProgram(t, filepath.Join(base, "stock"), "Magazyn")
	writeProgram(t, filepath.Join(base, "invoices"), "Faktury")
	writeProgram(t, filepath.Join(base, "plain"), "")
	writeProgram(t, filepath.Join(base, ".hidden"), "Ukryty")
	os.MkdirAll(filepath.Join(base, "notes"), 0o755) // a directory without app.slogic is not a program
	got := programs(base)
	want := []found{
		{filepath.Join(base, "invoices"), "Faktury"},
		{filepath.Join(base, "plain"), "plain"},
		{filepath.Join(base, "stock"), "Magazyn"},
	}
	if len(got) != len(want) {
		t.Fatalf("programs: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("program %d: %v, want %v", i, got[i], want[i])
		}
	}
	// a directory that is itself a program wins over the programs inside it
	writeProgram(t, base, "Jedyny")
	if got := programs(base); len(got) != 1 || got[0].Dir != base || got[0].Name != "Jedyny" {
		t.Fatalf("program in the directory itself: %v", got)
	}
}

// REQ: DEP-004
func TestListHandler(t *testing.T) {
	list := []found{{"/p/invoices", "Faktury <1>"}, {"/p/stock", "Magazyn"}}
	started, finished, alive := "", 0, 0
	h := listHandler(list, func(dir string) error { started = dir; return nil }, func() { alive++ }, func(error) { finished++ })
	do := func(method, path, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:9000"+path, nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	page := do("GET", "/", "").Body.String()
	if !strings.Contains(page, "Faktury &lt;1&gt;") || !strings.Contains(page, "Magazyn") {
		t.Fatalf("page: %s", page)
	}
	if do("GET", "/alive", ""); alive != 1 {
		t.Fatal("alive was not counted")
	}
	if w := do("POST", "/start/1", "http://evil.example"); w.Code != http.StatusForbidden || started != "" {
		t.Fatalf("a request from another page: %d, started %q", w.Code, started)
	}
	if w := do("POST", "/start/7", ""); w.Code != http.StatusNotFound || started != "" {
		t.Fatalf("a number outside the list: %d", w.Code)
	}
	if w := do("GET", "/start/1", ""); w.Code == http.StatusNoContent || started != "" {
		t.Fatalf("GET started a program: %d", w.Code)
	}
	if w := do("POST", "/start/1", "http://127.0.0.1:9000"); w.Code != http.StatusNoContent || started != "/p/stock" || finished != 1 {
		t.Fatalf("start: %d, started %q, finished %d", w.Code, started, finished)
	}
}

// REQ: DEP-005
func TestSparePort(t *testing.T) {
	first, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	addr := first.Addr().String()
	if l, err := listen(addr, false); err == nil {
		l.Close()
		t.Fatal("an exact address that is taken was accepted")
	}
	l, err := listen(addr, true)
	if err != nil {
		t.Fatalf("no spare port: %v", err)
	}
	defer l.Close()
	if l.Addr().String() == addr {
		t.Fatal("the same address twice")
	}
}

// REQ: DEP-007
func TestSessionCookieSecure(t *testing.T) {
	cookie := func(header, value string) string {
		store := program.NewSessions("/")
		store.Use(true)
		h := store.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		r := httptest.NewRequest("GET", "http://example.test/", nil)
		if header != "" {
			r.Header.Set(header, value)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Header().Get("Set-Cookie")
	}
	if c := cookie("", ""); c == "" || strings.Contains(c, "Secure") || !strings.Contains(c, "HttpOnly") {
		t.Errorf("plain HTTP: %q", c)
	}
	if c := cookie("X-Forwarded-Proto", "https"); !strings.Contains(c, "Secure") || !strings.Contains(c, "HttpOnly") {
		t.Errorf("HTTPS at the proxy: %q", c)
	}
	if c := cookie("X-Forwarded-Proto", "http"); strings.Contains(c, "Secure") {
		t.Errorf("HTTP at the proxy: %q", c)
	}
}

// REQ: DEP-008
func TestSessionCookiePerProgram(t *testing.T) {
	serve := func(store *program.Sessions, cookies ...*http.Cookie) *http.Response {
		h := store.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		r := httptest.NewRequest("GET", "http://example.test/", nil)
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Result()
	}
	a, b := program.NewSessions("/"), program.NewSessions("/")
	a.Use(true)
	b.Use(true)
	a.For("3fa9c1")
	b.For("77 b0/e2") // characters other than letters and digits are left out of the name
	first := serve(a).Cookies()
	second := serve(b).Cookies()
	if len(first) != 1 || first[0].Name != "slogic-session-3fa9c1" || len(second) != 1 || second[0].Name != "slogic-session-77b0e2" {
		t.Fatalf("cookies: %v, %v", first, second)
	}
	// the browser carries both cookies to both programs: neither starts a new session
	if got := serve(a, first[0], second[0]).Cookies(); len(got) != 0 {
		t.Errorf("the first program made a new session: %v", got)
	}
	if got := serve(b, first[0], second[0]).Cookies(); len(got) != 0 {
		t.Errorf("the second program made a new session: %v", got)
	}
	// without a key the name stays as it was
	plain := program.NewSessions("/")
	plain.Use(true)
	plain.For("")
	if got := serve(plain).Cookies(); len(got) != 1 || got[0].Name != "slogic-session" {
		t.Errorf("a store without a key: %v", got)
	}
}
